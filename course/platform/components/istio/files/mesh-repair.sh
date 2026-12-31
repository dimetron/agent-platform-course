# Runs in the pod mesh-repair (templates/mesh-repair.yaml). The same check as the Go command meshctl (course/platform/tools/meshctl),
# from inside the cluster and in a loop: a pod of a mesh namespace that ztunnel does not serve is deleted,
# so that its owner starts a new one, which joins the mesh.
#
# Why: after the node (or Docker) restarts, pods that come up before the istio-cni agent is ready start
# without redirection, while the mesh still sends traffic for them to port 15008. Nothing in Istio repairs
# that; its agent logs "try restarting the pod" (observed 2026-12-13).
# A pod is deleted only when it was missing from ztunnel's list in three checks in a row (6 min with the
# default 120 s interval; it was 30 s until 2026-12-30, which cost ~100-200 m CPU on one node), only when
# every ztunnel answered, and never in the first two minutes of a ztunnel's
# life: a ztunnel that is starting, or a pod that is just joining, is left alone. (With two checks and no
# waiting it deleted four pods 94 s after a restart of the node, perhaps too early: 2026-12-13.)
set -u
interval="${INTERVAL_SECONDS:-120}"
prev=""; prev2=""
while true; do
  sleep "$interval"
  served=""; ok=1
  ztjson="$(kubectl get pods -n istio-system -l app=ztunnel -o json)"
  zts="$(printf '%s' "$ztjson" | jq -r '.items[] | select(.status.phase == "Running") | select([.status.containerStatuses[]?.ready] | all) | .metadata.name')"
  [ -n "$zts" ] || { prev=""; prev2=""; continue; }
  # The youngest ztunnel container must have run for two minutes.
  young="$(printf '%s' "$ztjson" | jq -r '[.items[].status.containerStatuses[]?.state.running.startedAt // empty | fromdateiso8601] | (now - max) < 120')"
  [ "$young" = false ] || { prev=""; prev2=""; continue; }
  for z in $zts; do
    dump="$(kubectl exec -n istio-system "$z" -- curl -s --max-time 5 localhost:15000/config_dump 2>/dev/null)" || { ok=0; break; }
    list="$(printf '%s' "$dump" | jq -r '.workloadState // {} | to_entries[] | select(.value.state == "Up") | .key' 2>/dev/null)" || { ok=0; break; }
    served="$served $list"
  done
  [ "$ok" = 1 ] || { prev=""; prev2=""; continue; }
  missing=""
  for ns in $(kubectl get ns -l istio.io/dataplane-mode=ambient -o jsonpath='{.items[*].metadata.name}'); do
    for entry in $(kubectl get pods -n "$ns" --field-selector=status.phase=Running -o json | jq -r '.items[]
        | select(.spec.hostNetwork != true)
        | select((.metadata.labels["gateway.networking.k8s.io/gateway-name"] // "") != "waypoint")
        | select((.metadata.labels["istio.io/dataplane-mode"] // "") != "none")
        | "\(.metadata.namespace)/\(.metadata.name)/\(.metadata.uid)"'); do
      uid="${entry##*/}"
      echo "$served" | grep -qw -- "$uid" || missing="$missing $entry"
    done
  done
  for entry in $missing; do
    if printf '%s\n' $prev | grep -qxF -- "$entry" && printf '%s\n' $prev2 | grep -qxF -- "$entry"; then
      ns="${entry%%/*}"; rest="${entry#*/}"; name="${rest%%/*}"
      echo "$(date -u +%FT%TZ) $ns/$name is in a mesh namespace but ztunnel does not serve it: deleting it"
      kubectl delete pod "$name" -n "$ns" --wait=false >/dev/null 2>&1 || true
    fi
  done
  prev2="$prev"; prev="$missing"
done
