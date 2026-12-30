#!/usr/bin/env bash
# Production install bootstrap (ADR-0002): the only imperative steps of the Platform.
#   1. kind cluster on the pinned node image, proxy ARP on each node; or a cluster you already have: k3s as
#      the current kubectl context, or the one KUBE_CONTEXT names (bootstrap/kube-context.sh)
#   2. ArgoCD at the pinned version
#   3. the provider key as a Secret (from your shell, never from Git)
#   4. the root Application; from here on ArgoCD installs everything, in sync-wave order
#
# Usage:  PLATFORM_REPO_URL=https://github.com/<you>/<platform-repo>.git ./bootstrap/bootstrap.sh
#         ./bootstrap/bootstrap.sh            # no URL: Gitea in the cluster serves this working tree
#         ENV_FILE=/path/to/.env ./bootstrap/bootstrap.sh   # take the provider key from an env file
#         LLM_PROVIDER=gemini ./bootstrap/bootstrap.sh           # choose the provider when several keys are set
#         KUBE_CONTEXT=my-k3s ./bootstrap/bootstrap.sh           # install on this cluster, no kind
#         CLUSTER=platform ./bootstrap/bootstrap.sh              # kind, also when the current context is k3s
# Status: see the Day 1 lab L1.1 README for what a recorded run has proven.
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
LOCK="$ROOT/platform-lock.json"
KIND_CONFIG="${KIND_CONFIG:-$ROOT/kind/kind-config.yaml}"
PLATFORM_REPO_URL="${PLATFORM_REPO_URL:-}"
PLATFORM_REPO_REVISION="${PLATFORM_REPO_REVISION:-HEAD}"

lock() { jq -er "$1" "$LOCK"; }
step() { printf '\n==> %s\n' "$*"; }

# Settings come from your shell, or from an env file (KEY=value lines; default: .env in this folder).
ENV_FILE="${ENV_FILE:-$ROOT/.env}"
from_env_file() { # VAR: the last VAR=value line of ENV_FILE, quotes removed
  [[ -r "$ENV_FILE" ]] || return 0
  sed -n "s/^[[:space:]]*\(export[[:space:]]\{1,\}\)\{0,1\}$1=//p" "$ENV_FILE" | tail -n1 | sed -e 's/^"\(.*\)"$/\1/' -e "s/^'\(.*\)'\$/\1/"
}
key_for() { # VAR: the value from the shell, else from ENV_FILE
  local v="${!1:-}"
  [[ -n "$v" ]] || v="$(from_env_file "$1")"
  printf '%s' "$v"
}

# The cluster: one you already have (k3s is found by itself), else a kind cluster named $CLUSTER, made here.
# With your own cluster nothing is created or deleted, kind and Docker are not needed, and KUBE_CONTEXT is
# its kubectl context from here on.
KUBE_CONTEXT="$("$ROOT/bootstrap/kube-context.sh")"
CLUSTER="${CLUSTER:-platform}"
CTX="${KUBE_CONTEXT:-kind-$CLUSTER}"
tools="kubectl jq git curl"; [[ -n "$KUBE_CONTEXT" ]] || tools="docker kind $tools"
for tool in $tools; do
  command -v "$tool" >/dev/null || { echo "error: $tool not found (versions: see platform-lock.json and lab L1.0)" >&2; exit 1; }
done
k() { kubectl --context "$CTX" "$@"; }

# The port of your machine that leads to the Platform: http://<name>.localhost:<port>. The default is
# access.hostPort in platform-lock.json (8080); HOST_PORT (shell or .env) names another one when 8080 is
# taken. It is fixed when the cluster is created: the sign-in of every UI is bound to it.
# On a cluster of your own (KUBE_CONTEXT) no port is mapped for you: the default is then the NodePort of
# the entry point itself (access.nodePort, 30080). k3s serves a NodePort on 127.0.0.1 of its node; when the
# node is another machine or a VM, publish that port to your machine, or use task forward.
DEFAULT_PORT="$(lock .access.hostPort)"
HOST_PORT="$(key_for HOST_PORT)"
[[ -n "$HOST_PORT" || -z "$KUBE_CONTEXT" ]] || HOST_PORT="$(lock .access.nodePort)"
HOST_PORT="${HOST_PORT:-$DEFAULT_PORT}"
if ! [[ "$HOST_PORT" =~ ^[0-9]+$ ]] || (( HOST_PORT < 1024 || HOST_PORT > 65535 )); then
  echo "error: HOST_PORT must be a port number from 1024 to 65535, got '$HOST_PORT'" >&2; exit 1
fi

# ArgoCD and its configuration as one set of manifests (bootstrap/argocd/kustomization.yaml): the
# upstream manifest, the three ConfigMaps (URL, Dex connector, health checks, plain http, RBAC) and the
# Dex patch. Applied in one go, the pods start once, already configured; a later run restarts the
# server and the controller only when the configuration changed (the checksum annotation).
# install.yaml is downloaded with curl first: kubectl's own URL fetch timed out on the TLS handshake in
# the 2026-12-04 run.
render_argocd() {
  local dir checksum
  dir="$(mktemp -d)"
  cp "$ROOT"/bootstrap/argocd/*.yaml "$dir/"
  curl -fsSL --retry 3 --connect-timeout 15 --max-time 120 -o "$dir/install.yaml" \
    "https://raw.githubusercontent.com/argoproj/argo-cd/$(lock .argocd.version)/manifests/install.yaml"
  checksum="$(cat "$ROOT"/bootstrap/argocd/argocd-*cm.yaml | cksum | cut -d' ' -f1)"
  sed -i.bak -e "s|ARGOCD_VERSION|$(lock .argocd.version)|" -e "s|CONFIG_CHECKSUM|\"$checksum\"|" \
    "$dir/argocd-dex-server.yaml" "$dir/restart-on-config.yaml"
  sed -i.bak -e "s|localhost:$DEFAULT_PORT|localhost:$HOST_PORT|g" "$dir/argocd-cm.yaml"
  rm -f "$dir"/*.bak
  kubectl kustomize "$dir"
  rm -rf "$dir"
}
# ARGOCD_RENDER_ONLY=1: print those manifests and stop; no cluster is needed or touched.
if [[ -n "${ARGOCD_RENDER_ONLY:-}" ]]; then render_argocd; exit 0; fi

if [[ -n "$KUBE_CONTEXT" ]]; then
  step "1/4 your cluster: context $CTX"
  k get --raw=/readyz >/dev/null 2>&1 || { echo "error: the cluster of context $CTX does not answer (kubectl --context $CTX get nodes)" >&2; exit 1; }
  # Agent Substrate needs the pod certificate APIs (Kubernetes 1.35 or newer, or the feature gates on).
  for r in clustertrustbundles podcertificaterequests; do
    k api-resources --api-group=certificates.k8s.io -o name | grep -q "^$r\." ||
      { echo "error: the cluster does not serve $r.certificates.k8s.io: Agent Substrate needs it (Kubernetes 1.35 or newer)" >&2; exit 1; }
  done
  CLUSTER_DISTRIBUTION="$(k get nodes -o jsonpath='{.items[0].status.nodeInfo.kubeletVersion}' | grep -q '+k3s' && echo k3s || echo other)"
  echo "    distribution: $CLUSTER_DISTRIBUTION, node $(k get nodes -o jsonpath='{.items[0].status.nodeInfo.kubeletVersion}')"
  # The Substrate workers (gVisor) need proxy ARP on every node. kind's node is set by docker exec; here a
  # short pod on each node checks it, and sets it when it is 0 and the node lets a privileged pod do that.
  arp_script='f=/proc/sys/net/ipv4/conf/all/proxy_arp; [ "$(cat $f)" = 1 ] || echo 1 > $f 2>/dev/null; cat $f'
  for node in $(k get nodes -o jsonpath='{.items[*].metadata.name}'); do
    overrides="$(jq -cn --arg node "$node" --arg image "$(lock .images.tools)" --arg script "$arp_script" '{spec: {
      nodeName: $node, hostNetwork: true, tolerations: [{operator: "Exists"}],
      containers: [{name: "c", image: $image, command: ["sh", "-c", $script], securityContext: {privileged: true}}]}}')"
    arp="$(k run "proxy-arp-$RANDOM" -n default --rm -i --quiet --restart=Never --image="$(lock .images.tools)" \
      --overrides="$overrides" 2>/dev/null | tr -d '\r' | grep -E '^[0-9]+$' | tail -n1 || true)"
    case "$arp" in
      1) echo "    node $node: proxy ARP on" ;;
      *) echo "warning: node $node: proxy ARP is '${arp:-unknown}', not 1; Substrate sessions may not reach their actor (set net.ipv4.conf.all.proxy_arp=1 on the node)" >&2 ;;
    esac
  done
  # Where the node's containerd looks for CNI plugins and their config, for the Istio Add-on's CNI agent.
  # k3s's own containerd uses /var/lib/rancher/k3s (the chart's k3s profile); a node with a containerd of its
  # own does not (seen 2026-12-28: /usr/libexec/cni). ISTIO_CNI_BIN_DIR and ISTIO_CNI_CONF_DIR in .env win.
  ISTIO_CNI_BIN_DIR="$(key_for ISTIO_CNI_BIN_DIR)"; ISTIO_CNI_CONF_DIR="$(key_for ISTIO_CNI_CONF_DIR)"
  if [[ -z "$ISTIO_CNI_BIN_DIR$ISTIO_CNI_CONF_DIR" ]]; then
    node="$(k get nodes -o jsonpath='{.items[0].metadata.name}')"
    cni_script='for f in /h/etc/containerd/*.toml /h/var/lib/rancher/k3s/agent/etc/containerd/config.toml; do [ -r "$f" ] || continue; awk "/^[[:space:]]*\\[/ { s = (\$0 ~ /\\.cni\\]/) } s && /^[[:space:]]*(bin_dirs?|conf_dir)[[:space:]]*=/" "$f"; done'
    overrides="$(jq -cn --arg node "$node" --arg image "$(lock .images.tools)" --arg script "$cni_script" '{spec: {
      nodeName: $node, hostNetwork: true, tolerations: [{operator: "Exists"}],
      containers: [{name: "c", image: $image, command: ["sh", "-c", $script], volumeMounts: [{name: "h", mountPath: "/h", readOnly: true}]}],
      volumes: [{name: "h", hostPath: {path: "/"}}]}}')"
    cni="$(k run "cni-dirs-$RANDOM" -n default --rm -i --quiet --restart=Never --image="$(lock .images.tools)" \
      --overrides="$overrides" 2>/dev/null | tr -d '\r' || true)"
    bin="$(printf '%s\n' "$cni" | sed -nE "s/^[[:space:]]*bin_dirs?[^'\"]*['\"]([^'\"]+)['\"].*/\1/p" | sed -n 1p)"   # empty when no file names one
    conf="$(printf '%s\n' "$cni" | sed -nE "s/^[[:space:]]*conf_dir[^'\"]*['\"]([^'\"]+)['\"].*/\1/p" | sed -n 1p)"
    if [[ "$bin" == /* && "$bin" != /var/lib/rancher/* ]]; then ISTIO_CNI_BIN_DIR="$bin"; ISTIO_CNI_CONF_DIR="${conf:-/etc/cni/net.d}"; fi
  fi
  [[ -n "$ISTIO_CNI_BIN_DIR" ]] && echo "    CNI of the node's containerd: plugins $ISTIO_CNI_BIN_DIR, config ${ISTIO_CNI_CONF_DIR:-/etc/cni/net.d}"
else
  CLUSTER_DISTRIBUTION=kind
  step "1/4 kind cluster '$CLUSTER' on $(lock .kind.nodeImage)"
  # A GitHub Codespace puts a default ACL on Docker's disk that stops every container that is not root
  # ("stat /usr/bin/tini: permission denied"). Repaired here, before the node unpacks its first image;
  # on a machine without that ACL this does nothing (bootstrap/docker-host-fix.sh).
  "$ROOT/bootstrap/docker-host-fix.sh" || true
  if ! kind get clusters 2>/dev/null | grep -qx "$CLUSTER"; then
    kind_config="$(mktemp)"
    sed "s/hostPort: $DEFAULT_PORT\$/hostPort: $HOST_PORT/" "$KIND_CONFIG" > "$kind_config"
    kind create cluster --name "$CLUSTER" --image "${KIND_NODE_IMAGE:-$(lock .kind.nodeImage)}" --config "$kind_config" --wait 180s
    rm -f "$kind_config"
  else
    # The port of an existing cluster cannot change: kind maps it when the node container is created.
    mapped="$(docker port "$CLUSTER-control-plane" "$(lock .access.nodePort)/tcp" 2>/dev/null | head -n1 | sed 's/.*://')"
    if [[ -n "$mapped" && "$mapped" != "$HOST_PORT" ]]; then
      echo "error: cluster '$CLUSTER' was created with host port $mapped, and HOST_PORT is $HOST_PORT." >&2
      echo "       Set HOST_PORT=$mapped, or delete the cluster (kind delete cluster --name $CLUSTER) and run again." >&2
      exit 1
    fi
  fi
  # gVisor pod-to-pod traffic needs proxy ARP on the node; kind does not set it (book setup-kind.sh:38).
  for node in $(kind get nodes --name "$CLUSTER"); do
    # NODE_MEMORY (for example 10g): cap the node container's memory, to try the Platform as on a smaller
    # machine. The kubelet still reports the host's memory, so this limits what the pods can use together,
    # not what the scheduler places. Unset: no cap.
    if [[ -n "${NODE_MEMORY:-}" ]]; then
      docker update --memory "$NODE_MEMORY" --memory-swap "$NODE_MEMORY" "$node" >/dev/null
      echo "    node $node: memory capped at $NODE_MEMORY"
    fi
    # systemd-sysctl reloads this file on node startup, including after a Docker or WSL restart.
    # Without the file the value was 0 after every restart (observed 2026-12-13; the check of the
    # effective value and the file name are from a learner's pull request, 2026-12-14).
    docker exec "$node" sh -ec '
      config=/etc/sysctl.d/90-kind-platform-proxy-arp.conf
      printf "%s\n" "net.ipv4.conf.all.proxy_arp = 1" > "$config"
      sysctl -q -p "$config"
    '
    if [[ "$(docker exec "$node" sysctl -n net.ipv4.conf.all.proxy_arp)" != 1 ]]; then
      echo "error: could not enable proxy ARP on $node" >&2
      exit 1
    fi
    # kube-proxy needs inotify instances. On WSL the limit can be 128 and kube-proxy then crashes
    # (reported by a learner on WSL, 2026-12-10). Raise it when it is lower than 512; never lower it.
    inotify="$(docker exec "$node" sysctl -n fs.inotify.max_user_instances 2>/dev/null || echo 0)"
    if [[ "$inotify" -lt 512 ]]; then
      docker exec --privileged "$node" sysctl -q -w fs.inotify.max_user_instances=512 ||
        echo "warning: could not raise fs.inotify.max_user_instances on $node (it is $inotify)" >&2
    fi
  done
  "$ROOT/bootstrap/docker-host-fix.sh" verify "$CLUSTER" || exit 1

fi

step "2/4 ArgoCD $(lock .argocd.version)"
for _ in $(seq 1 30); do k get --raw=/readyz >/dev/null 2>&1 && break; sleep 2; done
k create namespace argocd --dry-run=client -o yaml | k apply -f - >/dev/null
# On kind, pull ArgoCD's images into the node first. One failed pull from a public registry otherwise waits
# out the kubelet's back-off and the rollout below times out. public.ecr.aws refuses some machines for
# minutes at a time, so its copies of the Docker Official Images (Redis) have two other sources with the same
# tag. A cluster of your own (KUBE_CONTEXT) pulls by itself.
node_pull() { # node_pull IMAGE: pull it into the kind node; on failure print the last line of the error
  local out
  out="$(docker exec "$CLUSTER-control-plane" crictl pull "$1" 2>&1)" && return 0
  echo "    $1: pull failed: $(printf '%s\n' "$out" | tail -n1)" >&2
  return 1
}
preload_image() { # preload_image IMAGE: the image is in the kind node under this name afterwards
  local image="$1" try source out
  for try in 1 2 3; do
    node_pull "$image" && return 0
    [[ "$try" == 3 ]] || sleep $((try * 5))
  done
  if [[ "$image" == public.ecr.aws/docker/library/* ]]; then
    for source in mirror.gcr.io/library docker.io/library; do
      source="$source/${image#public.ecr.aws/docker/library/}"
      if node_pull "$source" &&
        docker exec "$CLUSTER-control-plane" ctr -n k8s.io images tag --force "$source" "$image" >/dev/null; then
        echo "    $image: taken from $source"
        return 0
      fi
    done
  fi
  # Last try: the host's Docker pulls it, kind loads it into the node.
  if out="$(docker pull -q "$image" 2>&1 && kind load docker-image --name "$CLUSTER" "$image" 2>&1)"; then
    echo "    $image: pulled by the host's Docker and loaded into the node"
    return 0
  fi
  echo "warning: could not get $image into the node, the kubelet will try again: $(printf '%s\n' "$out" | tail -n1)" >&2
}
argocd_manifest="$(render_argocd)"
if [[ -z "$KUBE_CONTEXT" ]]; then
  for image in $(printf '%s\n' "$argocd_manifest" | sed -n 's/^[[:space:]]*image:[[:space:]]*"\{0,1\}\([^"[:space:]]*\)"\{0,1\}.*/\1/p' | sort -u); do
    preload_image "$image"
  done
fi
printf '%s\n' "$argocd_manifest" | k apply -n argocd --server-side --force-conflicts -f - >/dev/null
# Gitea starts now too, so its image is pulled while ArgoCD comes up (it is set up further down).
if [[ -z "$PLATFORM_REPO_URL" ]]; then
  sed -e "s|GITEA_IMAGE|$(lock .images.gitea)|" -e "s|localhost:$DEFAULT_PORT|localhost:$HOST_PORT|g" "$ROOT/bootstrap/gitea.yaml" | k apply -f - >/dev/null
fi
# Only the server and Redis are waited for: the next lines log in to make a token. The repo server, the
# controller and Dex come up on their own; Dex waits for Keycloak, which ArgoCD installs later.
for d in argocd-server argocd-redis; do k rollout status "deployment/$d" -n argocd --timeout=300s >/dev/null; done

# The Argo CD MCP server for agents (behind agentgateway). Two secrets, made once and never in Git:
# an Argo CD API token of the account "agents", and the key agentgateway must show the MCP server.
if ! k get secret argocd-mcp -n argocd >/dev/null 2>&1; then
  argocd_token="$(k get secret argocd-initial-admin-secret -n argocd -o jsonpath='{.data.password}' | base64 -d |
    k exec -i -n argocd deploy/argocd-server -- sh -c 'read -r pw
      argocd login localhost:8080 --plaintext --username admin --password "$pw" >/dev/null 2>&1 &&
      argocd account generate-token --account agents' | tail -n1 | tr -d '[:space:]')"
  if [[ -n "$argocd_token" ]]; then
    mcp_key="$(head -c 24 /dev/urandom | od -An -tx1 | tr -d ' \n')"   # 48 hex characters
    k create secret generic argocd-mcp -n argocd --from-literal=api-token="$argocd_token" --from-literal=auth-token="$mcp_key" >/dev/null
    k create namespace agentgateway-system --dry-run=client -o yaml | k apply -f - >/dev/null
    k create secret generic argocd-mcp-token -n agentgateway-system --from-literal=Authorization="$mcp_key" \
      --dry-run=client -o yaml | k apply -f - >/dev/null
    unset mcp_key
  else
    echo "    no Argo CD token for agents (the admin password was changed?): the Argo CD MCP server will not start"
  fi
  unset argocd_token
fi

if [[ -z "$PLATFORM_REPO_URL" ]]; then
  step "    no PLATFORM_REPO_URL: Gitea in the cluster serves this working tree"
  k rollout status deployment/gitea -n gitea --timeout=300s >/dev/null
  # The admin account is created once; its password stays in a Secret in the cluster, never in Git.
  if ! k get secret gitea-admin -n gitea >/dev/null 2>&1; then
    k create secret generic gitea-admin -n gitea --from-literal=username=platform \
      --from-literal=password="$(LC_ALL=C tr -dc 'a-f0-9' </dev/urandom | head -c 32)" >/dev/null
  fi
  gitea_pass="$(k get secret gitea-admin -n gitea -o jsonpath='{.data.password}' | base64 -d)"
  if ! k exec -n gitea deploy/gitea -- gitea admin user list | grep -qw platform; then
    k exec -n gitea deploy/gitea -- gitea admin user create --admin --username platform \
      --password "$gitea_pass" --email platform@localhost --must-change-password=false >/dev/null
  fi
  CLUSTER="$CLUSTER" KUBE_CONTEXT="$KUBE_CONTEXT" "$ROOT/bootstrap/push-to-gitea.sh"
  # A Gitea token for agents (the Gitea MCP server behind agentgateway): repository access only. It is
  # made once and lives only in the Secret agentgateway-system/gitea-mcp-token; the gateway adds it.
  k create namespace agentgateway-system --dry-run=client -o yaml | k apply -f - >/dev/null
  if ! k get secret gitea-mcp-token -n agentgateway-system >/dev/null 2>&1; then
    k create secret generic gitea-mcp-token -n agentgateway-system --from-literal=Authorization="$(
      k exec -n gitea deploy/gitea -- gitea admin user generate-access-token --username platform \
        --token-name "agents-$(date +%s)" --scopes write:repository,read:user --raw | tail -n1 | tr -d '[:space:]')" >/dev/null
  fi
  PLATFORM_REPO_URL="http://gitea.gitea.svc.cluster.local:3000/platform/platform.git"
  PLATFORM_REPO_REVISION=main
  LOCAL_GITEA=true
fi

step "3/4 model provider and key"
# One provider for every agent. The key comes from your shell, or from an env file (KEY=value lines):
#   ENV_FILE=$HOME/Agentgateway/.env ./bootstrap/bootstrap.sh      default: .env in this folder, if it exists
# LLM_PROVIDER picks the provider; without it the first provider whose key is found is used, in this order.
# LLM_MODEL overrides the provider's default model (apps/values.yaml, model.providers).
providers="ollama:OLLAMA_API_KEY openai:OPENAI_API_KEY anthropic:ANTHROPIC_API_KEY gemini:GEMINI_API_KEY openrouter:OPENROUTER_API_KEY"
LLM_MODEL="$(key_for LLM_MODEL)"
# LLM_PROVIDER may be in the env file too (.env.example names it there); before 2026-12-28 only the shell counted.
LLM_PROVIDER="$(key_for LLM_PROVIDER)"
LLM_KEY=""
for pair in $providers; do
  name="${pair%%:*}"; var="${pair#*:}"
  [[ -n "${LLM_PROVIDER:-}" && "$LLM_PROVIDER" != "$name" ]] && continue
  LLM_KEY="$(key_for "$var")"
  if [[ -n "$LLM_KEY" ]]; then LLM_PROVIDER="$name"; LLM_KEY_VAR="$var"; break; fi
done
if [[ -n "${LLM_PROVIDER:-}" && -z "$LLM_KEY" ]]; then
  case " $providers " in *" $LLM_PROVIDER:"*) ;; *) { echo "LLM_PROVIDER=$LLM_PROVIDER: use one of ollama, openai, anthropic, gemini, openrouter" >&2; exit 1; } ;; esac
fi
k create namespace agentgateway-system --dry-run=client -o yaml | k apply -f - >/dev/null
if [[ -n "$LLM_KEY" ]]; then
  k create secret generic llm-secret -n agentgateway-system \
    --from-literal=Authorization="$LLM_KEY" --dry-run=client -o yaml | k apply -f - >/dev/null
  echo "provider $LLM_PROVIDER: Secret agentgateway-system/llm-secret written from $LLM_KEY_VAR${LLM_MODEL:+, model $LLM_MODEL}"
else
  LLM_PROVIDER="${LLM_PROVIDER:-ollama}"
  echo "no provider key found (shell or $ENV_FILE): the Platform installs, but no agent can reach a model"
  echo "until you run this again with one of: OLLAMA_API_KEY, OPENAI_API_KEY, ANTHROPIC_API_KEY, GEMINI_API_KEY, OPENROUTER_API_KEY"
fi
unset LLM_KEY

# More than one key: every other provider with a key becomes an extra provider with its own Secret
# (llm-secret-<provider>), gateway route (/<provider>/v1) and ModelConfig (<provider>-model-config).
# LLM_EXTRA_PROVIDERS narrows it: a list like "gemini,openai", or "none". LLM_MODEL_<PROVIDER>
# (for example LLM_MODEL_GEMINI) overrides that provider's default model. The default provider stays as chosen above.
EXTRA_WANTED="$(key_for LLM_EXTRA_PROVIDERS)"; EXTRA_PARAMS=""; EXTRA_NAMES=""
if [[ -n "${LLM_KEY_VAR:-}" && "$EXTRA_WANTED" != none ]]; then
  for pair in $providers; do
    name="${pair%%:*}"; var="${pair#*:}"
    [[ "$name" == "$LLM_PROVIDER" ]] && continue
    [[ -z "$EXTRA_WANTED" || ",$EXTRA_WANTED," == *",$name,"* ]] || continue
    extra_key="$(key_for "$var")"
    if [[ -z "$extra_key" ]]; then
      [[ -z "$EXTRA_WANTED" ]] || echo "LLM_EXTRA_PROVIDERS names $name, but $var has no value: skipped" >&2
      continue
    fi
    k create secret generic "llm-secret-$name" -n agentgateway-system \
      --from-literal=Authorization="$extra_key" --dry-run=client -o yaml | k apply -f - >/dev/null
    extra_model="$(key_for "LLM_MODEL_$(printf '%s' "$name" | tr '[:lower:]' '[:upper:]')")"
    EXTRA_PARAMS+="        - { name: model.extra.$name.enabled, value: \"true\" }"$'\n'
    [[ -z "$extra_model" ]] || EXTRA_PARAMS+="        - { name: model.extra.$name.name, value: \"$extra_model\" }"$'\n'
    EXTRA_NAMES+="$name "
    echo "extra provider $name: Secret agentgateway-system/llm-secret-$name written from $var, ModelConfig $name-model-config${extra_model:+, model $extra_model}"
  done
  unset extra_key
fi

# Optional: the Tailscale Add-on (ADR-0003). Both variables set (shell or ENV_FILE) turn it on; the OAuth
# client goes to the Secret the operator chart mounts, never to Git. Without them the Add-on stays off.
TS_ID="$(key_for TS_OAUTH_CLIENT_ID)"; TS_SECRET="$(key_for TS_OAUTH_CLIENT_SECRET)"
TAILSCALE_ENABLED=false
if [[ -n "$TS_ID" && -n "$TS_SECRET" ]]; then
  TAILSCALE_ENABLED=true
  k create namespace tailscale --dry-run=client -o yaml | k apply -f - >/dev/null
  k create secret generic operator-oauth -n tailscale \
    --from-literal=client_id="$TS_ID" --from-literal=client_secret="$TS_SECRET" --dry-run=client -o yaml | k apply -f - >/dev/null
  echo "Tailscale Add-on: on, Secret tailscale/operator-oauth written"
elif [[ -n "$TS_ID$TS_SECRET" ]]; then
  echo "Tailscale Add-on: off, it needs both TS_OAUTH_CLIENT_ID and TS_OAUTH_CLIENT_SECRET" >&2
fi
unset TS_ID TS_SECRET

# Optional: the Istio Add-on (ISTIO=true, shell or ENV_FILE; default off): Istio in ambient mode, mutual TLS
# between the pods of the namespaces in istio.ambientNamespaces (apps/values.yaml).
ISTIO="$(key_for ISTIO)"; [[ "$ISTIO" == true ]] || ISTIO=false
[[ "$ISTIO" == false ]] || echo "Istio Add-on: on (ambient mode)"
# Optional: HTTPS on the browser entry point (INGRESS_TLS=true; default off): a second listener on
# platform-ingress with a certificate from cert-manager (ingressTls in apps/values.yaml).
INGRESS_TLS="$(key_for INGRESS_TLS)"; [[ "$INGRESS_TLS" == true ]] || INGRESS_TLS=false
[[ "$INGRESS_TLS" == false ]] || echo "HTTPS listener on platform-ingress: on"
# Optional: Grafana (GRAFANA=true; default off), dashboards over the Prometheus of the Istio Add-on. Without the
# Add-on there is nothing to read, so it stays off (grafana in apps/values.yaml).
GRAFANA="$(key_for GRAFANA)"; [[ "$GRAFANA" == true ]] || GRAFANA=false
if [[ "$GRAFANA" == true && "$ISTIO" == false ]]; then
  echo "Grafana: off, GRAFANA=true also needs ISTIO=true (it reads the Prometheus of the Istio Add-on)" >&2
  GRAFANA=false
fi
[[ "$GRAFANA" == false ]] || echo "Grafana: on"

# Optional: how many Substrate workers the pool kagent-default has (WORKERS, shell or ENV_FILE; default 1).
# One worker runs one actor at a time. An idle worker is small (about 15 Mi observed); an agent's own
# memory comes on top while it runs.
WORKERS="$(key_for WORKERS)"; WORKERS="${WORKERS:-1}"
[[ "$WORKERS" =~ ^[1-9][0-9]*$ ]] || { echo "WORKERS=$WORKERS: use a whole number, 1 or more" >&2; exit 1; }
[[ "$WORKERS" == 1 ]] || echo "workers: $WORKERS in the pool kagent-default"
# Optional: the pi-go Harness (HARNESS_PI_GO=true, shell or ENV_FILE; default off).
HARNESS_PI_GO="$(key_for HARNESS_PI_GO)"; [[ "$HARNESS_PI_GO" == true ]] || HARNESS_PI_GO=false
# Its model, for every Agent on that Harness (PI_GO_MODEL; empty = the default provider's model).
PI_GO_MODEL="$(key_for PI_GO_MODEL)"

# The trace store (OBSERVABILITY_PROVIDER, shell or ENV_FILE): phoenix (the default), tempo or langfuse.
# The OTel Collector sends every trace to it. Phoenix and Tempo need no key.
OBSERVABILITY_PROVIDER="$(key_for OBSERVABILITY_PROVIDER)"; OBSERVABILITY_PROVIDER="${OBSERVABILITY_PROVIDER:-phoenix}"
case "$OBSERVABILITY_PROVIDER" in
  phoenix|tempo|langfuse) echo "observability provider: $OBSERVABILITY_PROVIDER" ;;
  *) echo "OBSERVABILITY_PROVIDER=$OBSERVABILITY_PROVIDER: use one of phoenix, tempo, langfuse" >&2; exit 1 ;;
esac

# Optional: the Claude Harness. It only runs on an Anthropic model, so it gets its own key and route:
# with ANTHROPIC_API_KEY (shell or ENV_FILE) the key goes to the Secret agentgateway-system/claude-secret
# and the Platform adds the route /v1/messages, the ModelConfig claude-model-config and the Agent "claude".
# This is independent of the provider chosen above. CLAUDE_MODEL overrides the model.
CLAUDE_KEY="$(key_for ANTHROPIC_API_KEY)"; CLAUDE_MODEL="$(key_for CLAUDE_MODEL)"
HARNESS_CLAUDE=false
if [[ -n "$CLAUDE_KEY" ]]; then
  HARNESS_CLAUDE=true
  k create secret generic claude-secret -n agentgateway-system \
    --from-literal=Authorization="$CLAUDE_KEY" --dry-run=client -o yaml | k apply -f - >/dev/null
  echo "Claude Harness: on, Secret agentgateway-system/claude-secret written from ANTHROPIC_API_KEY${CLAUDE_MODEL:+, model $CLAUDE_MODEL}"
fi
unset CLAUDE_KEY

# Optional: GitHub's MCP server for agents. With GITHUB_TOKEN (shell or ENV_FILE) the token goes to the
# Secret agentgateway-system/github-mcp-token, and the Platform adds the route /mcp/github on agentgateway
# and the RemoteMCPServer "github", and gives it to its own agents. The gateway adds the token; an agent
# only has a virtual key.
GITHUB_MCP_TOKEN="$(key_for GITHUB_TOKEN)"
GITHUB_MCP=false
if [[ -n "$GITHUB_MCP_TOKEN" ]]; then
  GITHUB_MCP=true
  k create secret generic github-mcp-token -n agentgateway-system \
    --from-literal=Authorization="$GITHUB_MCP_TOKEN" --dry-run=client -o yaml | k apply -f - >/dev/null
  echo "GitHub MCP: on, Secret agentgateway-system/github-mcp-token written from GITHUB_TOKEN"
fi
unset GITHUB_MCP_TOKEN

step "4/4 root Application -> $PLATFORM_REPO_URL ($PLATFORM_REPO_REVISION)"
k apply -f - <<YAML
apiVersion: argoproj.io/v1alpha1
kind: Application
metadata:
  name: platform
  namespace: argocd
spec:
  project: default
  destination: { server: https://kubernetes.default.svc, namespace: argocd }
  source:
    repoURL: $PLATFORM_REPO_URL
    targetRevision: $PLATFORM_REPO_REVISION
    path: apps
    helm:
      # learners/names.yaml lists the folders under learners/: task push writes it (push-to-gitea.sh).
      valueFiles: ["../platform-lock.json", "../learners/names.yaml"]
      ignoreMissingValueFiles: true
      parameters:
        - { name: repoURL, value: "$PLATFORM_REPO_URL" }
        - { name: targetRevision, value: "$PLATFORM_REPO_REVISION" }
        - { name: localGitea, value: "${LOCAL_GITEA:-false}" }
        - { name: access.hostPort, value: "$HOST_PORT" }
        - { name: cluster.distribution, value: "$CLUSTER_DISTRIBUTION" }
        - { name: istio.cni.binDir, value: "${ISTIO_CNI_BIN_DIR:-}" }
        - { name: istio.cni.confDir, value: "${ISTIO_CNI_CONF_DIR:-}" }
        - { name: model.provider, value: "$LLM_PROVIDER" }
        - { name: model.name, value: "${LLM_MODEL:-}" }
        - { name: tailscale.enabled, value: "$TAILSCALE_ENABLED" }
        - { name: istio.enabled, value: "$ISTIO" }
        - { name: ingressTls.enabled, value: "$INGRESS_TLS" }
        - { name: grafana.enabled, value: "$GRAFANA" }
        - { name: workerPool.replicas, value: "$WORKERS" }
        - { name: harnesses.piGo.enabled, value: "$HARNESS_PI_GO" }
        - { name: harnesses.claude.enabled, value: "$HARNESS_CLAUDE" }
        - { name: githubMcp.enabled, value: "$GITHUB_MCP" }
        - { name: observability.provider, value: "$OBSERVABILITY_PROVIDER" }
${PI_GO_MODEL:+        - { name: harnesses.piGo.model, value: "$PI_GO_MODEL" \}}
${CLAUDE_MODEL:+        - { name: harnesses.claude.model, value: "$CLAUDE_MODEL" \}}
$EXTRA_PARAMS
  syncPolicy:
    automated: { prune: true, selfHeal: true }
    retry: { limit: 10, backoff: { duration: 10s, factor: 2, maxDuration: 2m } }
YAML

port="$HOST_PORT"
learner_cmd="kubectl --context $CTX get secret platform-realm-secrets -n keycloak -o jsonpath='{.data.LEARNER_PASSWORD}' | base64 -d"
cat <<MSG

ArgoCD now installs the Platform. Watch it:
  kubectl --context $CTX get applications -n argocd -w

When every Application is Synced and Healthy, open (user "learner", the same login everywhere):
  http://argocd.localhost:$port         ArgoCD        "Log in via Keycloak"
  http://kagent.localhost:$port         kagent UI
  http://agentgateway.localhost:$port   agentgateway UI
  http://kagent-api.localhost:$port     kagent API, no login (kagent --api-url http://kagent-api.localhost:$port)
  http://keycloak.localhost:$port       Keycloak      (admin console: Secret keycloak/keycloak-initial-admin)
The learner's password:
  $learner_cmd
ArgoCD's own admin still works:
  kubectl --context $CTX get secret argocd-initial-admin-secret -n argocd -o jsonpath='{.data.password}' | base64 -d
MSG
if [[ "$TAILSCALE_ENABLED" == true ]]; then cat <<MSG
Tailscale Add-on: the tailnet addresses appear here once the operator has joined your tailnet:
  kubectl --context $CTX get ingress -A
MSG
fi
case "$OBSERVABILITY_PROVIDER" in
  phoenix)  echo "Traces: http://phoenix.localhost:$port   Phoenix (no sign-in)" ;;
  tempo)    echo "Traces: http://tempo.localhost:$port/api/search   Tempo's query API (no UI)" ;;
  langfuse) echo "Traces: http://langfuse.localhost:$port   Langfuse (the button Keycloak, or learner@platform.localhost)" ;;
esac
if [[ "${LOCAL_GITEA:-}" == true ]]; then cat <<MSG
Gitea (the Platform repo ArgoCD reads): http://gitea.localhost:$port, user "platform"
  kubectl --context $CTX get secret gitea-admin -n gitea -o jsonpath='{.data.password}' | base64 -d
After you change a file:  task push   (or: CLUSTER=$CLUSTER KUBE_CONTEXT=$KUBE_CONTEXT ./bootstrap/push-to-gitea.sh)
MSG
fi
