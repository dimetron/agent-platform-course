#!/usr/bin/env bash
# Starts a one-node k3s on a GitHub runner (linux/arm64) with a containerd that k3s does not manage: crun as the
# default runtime, CNI plugins in /usr/libexec/cni, no Traefik and no ServiceLB. This is how the app
# go-workspace runs k3s; its other half, a gVisor kernel under all of it, is not here.
# Afterwards k3s is the current kubectl context, under the name k3s.
set -euo pipefail
K3S=v1.37.4+k3s1 CONTAINERD=2.4.4 CRUN=1.31 CNI=v1.10.0 FLANNEL=v1.8.0-flannel1
engine=/run/containerd/containerd.sock
[[ "$(uname -m)" == aarch64 ]] || { echo "error: the checksums below are for arm64" >&2; exit 1; }

dir="$(mktemp -d)"; trap 'rm -rf "$dir"' EXIT
fetch() { # fetch FILE SHA256 URL
  curl -fsSL --retry 3 -o "$dir/$1" "$3"
  echo "$2  $dir/$1" | sha256sum -c --quiet -
}
gh=https://github.com
fetch k3s 01b36617b995c4f796072a711c52eb82631cb7340e0de07884b80ff6125118f0 "$gh/k3s-io/k3s/releases/download/${K3S/+/%2B}/k3s-arm64"
fetch containerd.tgz e103a31bb430f621cab5491fae107446de4692ca4e4324e12f316a6169c63ed1 "$gh/containerd/containerd/releases/download/v$CONTAINERD/containerd-$CONTAINERD-linux-arm64.tar.gz"
fetch crun f54fd58603ae031aa7a255af550bcffb035f28058aa1a971e6691b53f7f5a32e "$gh/containers/crun/releases/download/$CRUN/crun-$CRUN-linux-arm64"
fetch cni.tgz 4f25d7f136be368746185fba6557d799cf3e1890f7556d450744ea20d300d68c "$gh/containernetworking/plugins/releases/download/$CNI/cni-plugins-linux-arm64-$CNI.tgz"
fetch flannel fe9ebf22c1c44b09ecd2dbdeb2361bf71baca9eae09bab7b56a0d622f4815798 "$gh/flannel-io/cni-plugin/releases/download/$FLANNEL/cni-plugin-flannel-linux-arm64-$FLANNEL.tgz"

# The runner's own Docker and containerd use the same socket, and Docker drops forwarded packets.
sudo systemctl stop docker.socket docker containerd
sudo iptables -P FORWARD ACCEPT

sudo install -m 0755 "$dir/k3s" /usr/local/bin/k3s
sudo install -m 0755 "$dir/crun" /usr/local/bin/crun
sudo tar -xzf "$dir/containerd.tgz" -C /usr/local
sudo mkdir -p /usr/libexec/cni /etc/containerd /run/k3s/containerd
sudo tar -xzf "$dir/cni.tgz" -C /usr/libexec/cni
sudo tar -xzf "$dir/flannel" -C /usr/libexec/cni
sudo ln -sf flannel-arm64 /usr/libexec/cni/flannel

# The settings of go-workspace. AppArmor is off, because its kernel has none.
sudo tee /etc/containerd/addon.toml >/dev/null <<EOF
version = 3
root = "/var/lib/k3s-containerd"
state = "/run/containerd"
[grpc]
address = "$engine"
[plugins.'io.containerd.cri.v1.images']
snapshotter = "overlayfs"
[plugins.'io.containerd.cri.v1.images'.pinned_images]
sandbox = "rancher/mirrored-pause:3.6"
[plugins.'io.containerd.cri.v1.images'.registry]
config_path = "/etc/containerd/certs.d"
[plugins.'io.containerd.cri.v1.runtime']
enable_unprivileged_ports = true
enable_unprivileged_icmp = true
disable_apparmor = true
[plugins.'io.containerd.cri.v1.runtime'.cni]
bin_dirs = ["/usr/libexec/cni"]
conf_dir = "/var/lib/rancher/k3s/agent/etc/cni/net.d"
[plugins.'io.containerd.cri.v1.runtime'.containerd]
default_runtime_name = "crun"
[plugins.'io.containerd.cri.v1.runtime'.containerd.runtimes.crun]
runtime_type = "io.containerd.runc.v2"
[plugins.'io.containerd.cri.v1.runtime'.containerd.runtimes.crun.options]
BinaryName = "/usr/local/bin/crun"
EOF
daemon() { # daemon NAME COMMAND...: in the background, as root, with its log in /var/log/NAME.log
  local name="$1"; shift
  sudo setsid env PATH="/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin:/usr/libexec/cni" bash -c 'log="$1"; shift; exec "$@" >"$log" 2>&1 </dev/null' _ "/var/log/$name.log" "$@" &
}
daemon containerd /usr/local/bin/containerd -c /etc/containerd/addon.toml
for _ in $(seq 60); do sudo /usr/local/bin/ctr -a "$engine" version >/dev/null 2>&1 && break; sleep 0.5; done
sudo /usr/local/bin/ctr -a "$engine" version >/dev/null || { sudo tail -n 20 /var/log/containerd.log; exit 1; }
sudo ln -sf "$engine" /run/k3s/containerd/containerd.sock

# Agent Substrate needs proxy ARP on every node.
sudo mount --make-rshared /
sudo sysctl -qw net.ipv4.conf.all.proxy_arp=1 net.ipv4.ip_forward=1
read -r iface ip < <(ip -4 -j route get 1.1.1.1 | jq -r '.[0] | "\(.dev) \(.prefsrc)"')
daemon k3s /usr/local/bin/k3s server --node-name gvx --node-ip "$ip" --flannel-iface "$iface" --disable=traefik,servicelb \
  --container-runtime-endpoint "unix://$engine" --write-kubeconfig-mode 0644 \
  --kubelet-arg=image-gc-high-threshold=100 '--kubelet-arg=eviction-hard=memory.available<100Mi'

mkdir -p "$HOME/.kube"
for _ in $(seq 120); do
  if [[ -s /etc/rancher/k3s/k3s.yaml ]]; then
    install -m 0600 /etc/rancher/k3s/k3s.yaml "$HOME/.kube/config"
    kubectl config rename-context default k3s >/dev/null
    kubectl wait node/gvx --for=condition=Ready --timeout=5s >/dev/null 2>&1 &&
      kubectl get serviceaccount default >/dev/null 2>&1 && ready=1 && break
  fi
  sleep 1
done
[[ -n "${ready:-}" ]] || { echo "error: k3s is not ready"; sudo tail -n 40 /var/log/k3s.log; sudo tail -n 20 /var/log/containerd.log; exit 1; }
kubectl get nodes -o wide

# On kind bootstrap.sh brings ArgoCD's Redis image into the node, because public.ecr.aws refuses some runners.
# Here that is this script's job: the same tag from Google's mirror of Docker Hub.
redis="$(KUBE_CONTEXT=k3s ARGOCD_RENDER_ONLY=1 course/platform/bootstrap/bootstrap.sh | sed -n 's/^ *image: *\(public.ecr.aws[^ ]*\)$/\1/p' | sort -u)"
[[ -n "$redis" ]] || { echo "no image from public.ecr.aws in ArgoCD's manifest"; exit 0; }
source="mirror.gcr.io/library/${redis#public.ecr.aws/docker/library/}"
sudo /usr/local/bin/k3s crictl --runtime-endpoint "unix://$engine" pull "$source"
sudo /usr/local/bin/ctr -a "$engine" -n k8s.io images tag --force "$source" "$redis"
