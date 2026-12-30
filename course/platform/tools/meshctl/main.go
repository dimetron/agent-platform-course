// meshctl answers one question about the Istio Add-on: which pods does ztunnel really serve, and which
// only look as if they were in the mesh?
//
//	meshctl check     list the pods of the mesh namespaces that ztunnel does not serve; exit 1 if any
//	meshctl repair    also delete them; their owners start new pods, which join the mesh
//
// Why: a pod joins the mesh when the istio-cni node agent sets up its network. After the node (or Docker)
// restarts, pods that come up before that agent is ready start without it, while their annotation from
// before the restart still says "enabled" and istiod still tells every other pod to reach them over the
// mesh (port 15008). Calls to such a pod are refused or reset (observed 2026-12-13: the kagent controller
// could not reach its database). ztunnel's own list (its admin endpoint, workloadState) is the truth; the
// annotation is not. The Add-on's pod mesh-repair does the same in the cluster by itself; this command is
// for looking, and for doing it once by hand.
//
// CLUSTER names the kind cluster (default: platform). It needs kubectl.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"sort"
	"strings"
)

func main() {
	cmd := "check"
	if len(os.Args) > 1 {
		cmd = os.Args[1]
	}
	if cmd != "check" && cmd != "repair" {
		fmt.Fprintln(os.Stderr, "usage: meshctl check | repair")
		os.Exit(2)
	}
	missing, served, err := compare(kubectl)
	if err != nil {
		if errors.Is(err, errNoMesh) {
			fmt.Println(err)
			return
		}
		fmt.Fprintln(os.Stderr, "meshctl:", err)
		os.Exit(2)
	}
	fmt.Printf("served by ztunnel: %d pods\n", served)
	if len(missing) == 0 {
		fmt.Println("every running pod of the mesh namespaces is served")
		return
	}
	fmt.Println("NOT served by ztunnel (they look enrolled, calls to them from the mesh fail):")
	for _, p := range missing {
		fmt.Println("  " + p.Namespace + "/" + p.Name)
	}
	if cmd == "check" {
		fmt.Println("repair: meshctl repair   (task mesh-repair)")
		os.Exit(1)
	}
	for _, p := range missing {
		if _, err := kubectl("delete", "pod", p.Name, "-n", p.Namespace, "--wait=false"); err != nil {
			fmt.Fprintln(os.Stderr, "meshctl:", err)
			os.Exit(2)
		}
		fmt.Println("deleted " + p.Namespace + "/" + p.Name)
	}
	fmt.Println("their owners start new pods, which join the mesh. Check again in a minute.")
}

var errNoMesh = errors.New("the Istio Add-on is not installed on this cluster")

type pod struct{ Namespace, Name, UID string }

// runner runs kubectl with the given arguments and returns its output; tests replace it.
type runner func(args ...string) (string, error)

func kubectl(args ...string) (string, error) {
	cluster := os.Getenv("CLUSTER")
	if cluster == "" {
		cluster = "platform"
	}
	ctx := "kind-" + cluster
	if c := os.Getenv("KUBE_CONTEXT"); c != "" { // a cluster that kind did not make, such as k3s
		ctx = c
	}
	c := exec.Command("kubectl", append([]string{"--context", ctx}, args...)...)
	var out, errb bytes.Buffer
	c.Stdout, c.Stderr = &out, &errb
	if err := c.Run(); err != nil {
		return "", fmt.Errorf("kubectl %s: %s", strings.Join(args, " "), strings.TrimSpace(errb.String()))
	}
	return out.String(), nil
}

// compare returns the running pods of the mesh namespaces that no ztunnel serves, and how many are served.
func compare(k runner) (missing []pod, served int, err error) {
	zt, err := k("get", "pods", "-n", "istio-system", "-l", "app=ztunnel", "-o", "jsonpath={.items[*].metadata.name}")
	if err != nil || strings.TrimSpace(zt) == "" {
		return nil, 0, errNoMesh
	}
	up := map[string]bool{}
	for _, z := range strings.Fields(zt) {
		dump, err := k("exec", "-n", "istio-system", z, "--", "curl", "-s", "--max-time", "5", "localhost:15000/config_dump")
		if err != nil {
			return nil, 0, err
		}
		ids, err := servedUIDs(dump)
		if err != nil {
			return nil, 0, fmt.Errorf("ztunnel %s: %w", z, err)
		}
		for _, id := range ids {
			up[id] = true
		}
	}
	ns, err := k("get", "ns", "-l", "istio.io/dataplane-mode=ambient", "-o", "jsonpath={.items[*].metadata.name}")
	if err != nil {
		return nil, 0, err
	}
	for _, n := range strings.Fields(ns) {
		out, err := k("get", "pods", "-n", n, "--field-selector=status.phase=Running", "-o", "json")
		if err != nil {
			return nil, 0, err
		}
		pods, err := meshPods(out)
		if err != nil {
			return nil, 0, err
		}
		for _, p := range pods {
			if up[p.UID] {
				served++
			} else {
				missing = append(missing, p)
			}
		}
	}
	sort.Slice(missing, func(i, j int) bool {
		return missing[i].Namespace+"/"+missing[i].Name < missing[j].Namespace+"/"+missing[j].Name
	})
	return missing, served, nil
}

// servedUIDs reads ztunnel's config dump: the keys of workloadState whose state is "Up" are pod UIDs.
func servedUIDs(dump string) ([]string, error) {
	var d struct {
		WorkloadState map[string]struct {
			State string `json:"state"`
		} `json:"workloadState"`
	}
	if err := json.Unmarshal([]byte(dump), &d); err != nil {
		return nil, fmt.Errorf("its config dump is not JSON: %w", err)
	}
	var ids []string
	for id, w := range d.WorkloadState {
		if w.State == "Up" {
			ids = append(ids, id)
		}
	}
	return ids, nil
}

// meshPods picks the pods that ztunnel should serve: not on the host network, not a waypoint (a proxy of
// the mesh, not a pod in it), and not opted out with the label istio.io/dataplane-mode=none.
func meshPods(list string) ([]pod, error) {
	var l struct {
		Items []struct {
			Metadata struct {
				Name, Namespace, UID string
				Labels               map[string]string
			}
			Spec struct {
				HostNetwork bool `json:"hostNetwork"`
			}
		}
	}
	if err := json.Unmarshal([]byte(list), &l); err != nil {
		return nil, err
	}
	var out []pod
	for _, it := range l.Items {
		lab := it.Metadata.Labels
		if it.Spec.HostNetwork || lab["gateway.networking.k8s.io/gateway-name"] == "waypoint" || lab["istio.io/dataplane-mode"] == "none" {
			continue
		}
		out = append(out, pod{it.Metadata.Namespace, it.Metadata.Name, it.Metadata.UID})
	}
	return out, nil
}
