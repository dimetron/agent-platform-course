#!/usr/bin/env bash
# Production install bootstrap (ADR-0002): the only imperative steps of the Platform.
#   1. kind cluster on the pinned node image, proxy ARP on each node
#   2. ArgoCD at the pinned version
#   3. the provider key as a Secret (from your shell, never from Git)
#   4. the root Application; from here on ArgoCD installs everything, in sync-wave order
#
# Usage:  PLATFORM_REPO_URL=https://github.com/<you>/<platform-repo>.git ./bootstrap/bootstrap.sh
#         ./bootstrap/bootstrap.sh            # no URL: Gitea in the cluster serves this working tree
#         ENV_FILE=/path/to/.env ./bootstrap/bootstrap.sh   # take the provider key from an env file
#         LLM_PROVIDER=gemini ./bootstrap/bootstrap.sh           # choose the provider when several keys are set
# Status: see the Day 1 lab L1.1 README for what a recorded run has proven.
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
LOCK="$ROOT/platform-lock.json"
CLUSTER="${CLUSTER:-platform}"
CTX="kind-$CLUSTER"
KIND_CONFIG="${KIND_CONFIG:-$ROOT/kind/kind-config.yaml}"
PLATFORM_REPO_URL="${PLATFORM_REPO_URL:-}"
PLATFORM_REPO_REVISION="${PLATFORM_REPO_REVISION:-HEAD}"

for tool in docker kind kubectl jq git curl; do
  command -v "$tool" >/dev/null || { echo "error: $tool not found (versions: see platform-lock.json and lab L1.0)" >&2; exit 1; }
done
lock() { jq -er "$1" "$LOCK"; }
k() { kubectl --context "$CTX" "$@"; }
step() { printf '\n==> %s\n' "$*"; }

step "1/4 kind cluster '$CLUSTER' on $(lock .kind.nodeImage)"
if ! kind get clusters 2>/dev/null | grep -qx "$CLUSTER"; then
  kind create cluster --name "$CLUSTER" --image "${KIND_NODE_IMAGE:-$(lock .kind.nodeImage)}" --config "$KIND_CONFIG" --wait 180s
fi
# gVisor pod-to-pod traffic needs proxy ARP on the node; kind does not set it (book setup-kind.sh:38).
for node in $(kind get nodes --name "$CLUSTER"); do
  docker exec "$node" sysctl -q -w net.ipv4.conf.all.proxy_arp=1
done

step "2/4 ArgoCD $(lock .argocd.version)"
for _ in $(seq 1 30); do k get --raw=/readyz >/dev/null 2>&1 && break; sleep 2; done
k create namespace argocd --dry-run=client -o yaml | k apply -f - >/dev/null
# Downloaded with curl first: kubectl's own URL fetch timed out on the TLS handshake in the 2026-12-04 run.
argocd_manifest="$(mktemp)"
curl -fsSL --retry 3 --connect-timeout 15 --max-time 120 -o "$argocd_manifest" \
  "https://raw.githubusercontent.com/argoproj/argo-cd/$(lock .argocd.version)/manifests/install.yaml"
k apply -n argocd --server-side --force-conflicts -f "$argocd_manifest" >/dev/null
rm -f "$argocd_manifest"
k patch configmap argocd-cm -n argocd --type merge --patch-file "$ROOT/bootstrap/argocd-cm-patch.yaml" >/dev/null
# Plain http behind the Gateway (localhost only), and the Keycloak group platform-admins is ArgoCD admin.
k patch configmap argocd-cmd-params-cm -n argocd --type merge -p '{"data":{"server.insecure":"true"}}' >/dev/null
k patch configmap argocd-rbac-cm -n argocd --type merge \
  -p '{"data":{"policy.csv":"g, platform-admins, role:admin\n","scopes":"[groups]"}}' >/dev/null
k rollout restart statefulset/argocd-application-controller deployment/argocd-server -n argocd >/dev/null
for d in argocd-repo-server argocd-server argocd-redis; do k rollout status "deployment/$d" -n argocd --timeout=300s >/dev/null; done
k rollout status statefulset/argocd-application-controller -n argocd --timeout=300s >/dev/null

if [[ -z "$PLATFORM_REPO_URL" ]]; then
  step "    no PLATFORM_REPO_URL: Gitea in the cluster serves this working tree"
  sed "s|GITEA_IMAGE|$(lock .images.gitea)|" "$ROOT/bootstrap/gitea.yaml" | k apply -f - >/dev/null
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
  CLUSTER="$CLUSTER" "$ROOT/bootstrap/push-to-gitea.sh"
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
      valueFiles: ["../platform-lock.json"]
      parameters:
        - { name: repoURL, value: "$PLATFORM_REPO_URL" }
        - { name: targetRevision, value: "$PLATFORM_REPO_REVISION" }
        - { name: localGitea, value: "${LOCAL_GITEA:-false}" }
        - { name: model.provider, value: "$LLM_PROVIDER" }
        - { name: model.name, value: "${LLM_MODEL:-}" }
  syncPolicy:
    automated: { prune: true, selfHeal: true }
    retry: { limit: 10, backoff: { duration: 10s, factor: 2, maxDuration: 2m } }
YAML

port="$(lock .access.hostPort)"
learner_cmd="kubectl --context $CTX get secret platform-realm-secrets -n keycloak -o jsonpath='{.data.LEARNER_PASSWORD}' | base64 -d"
cat <<MSG

ArgoCD now installs the Platform. Watch it:
  kubectl --context $CTX get applications -n argocd -w

When every Application is Synced and Healthy, open (user "learner", the same login everywhere):
  http://argocd.localhost:$port         ArgoCD        "Log in via Keycloak"
  http://kagent.localhost:$port         kagent UI
  http://agentgateway.localhost:$port   agentgateway UI
  http://keycloak.localhost:$port       Keycloak      (admin console: Secret keycloak/keycloak-initial-admin)
The learner's password:
  $learner_cmd
ArgoCD's own admin still works:
  kubectl --context $CTX get secret argocd-initial-admin-secret -n argocd -o jsonpath='{.data.password}' | base64 -d
MSG
if [[ "${LOCAL_GITEA:-}" == true ]]; then cat <<MSG
Gitea (the Platform repo ArgoCD reads): http://gitea.localhost:$port, user "platform"
  kubectl --context $CTX get secret gitea-admin -n gitea -o jsonpath='{.data.password}' | base64 -d
After you change a file:  CLUSTER=$CLUSTER ./bootstrap/push-to-gitea.sh
MSG
fi
