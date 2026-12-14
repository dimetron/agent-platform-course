package main

import (
	"errors"
	"strings"
	"testing"
)

func fake(t *testing.T, answers map[string]string) runner {
	t.Helper()
	return func(args ...string) (string, error) {
		key := strings.Join(args, " ")
		for prefix, out := range answers {
			if strings.HasPrefix(key, prefix) {
				return out, nil
			}
		}
		return "", errors.New("unexpected kubectl call: " + key)
	}
}

const podsJSON = `{"items":[
 {"metadata":{"name":"kagent-pg-1","namespace":"kagent","uid":"u-pg"},"spec":{}},
 {"metadata":{"name":"kagent-controller-x","namespace":"kagent","uid":"u-ctl"},"spec":{}},
 {"metadata":{"name":"waypoint-y","namespace":"kagent","uid":"u-wp","labels":{"gateway.networking.k8s.io/gateway-name":"waypoint"}},"spec":{}},
 {"metadata":{"name":"host-z","namespace":"kagent","uid":"u-host"},"spec":{"hostNetwork":true}},
 {"metadata":{"name":"opted-out","namespace":"kagent","uid":"u-out","labels":{"istio.io/dataplane-mode":"none"}},"spec":{}}
]}`

func TestComparePicksThePodZtunnelDoesNotServe(t *testing.T) {
	k := fake(t, map[string]string{
		"get pods -n istio-system":       "ztunnel-a",
		"exec -n istio-system ztunnel-a": `{"workloadState":{"u-ctl":{"state":"Up"},"u-pg":{"state":"Down"},"u-other":{"state":"Up"}}}`,
		"get ns":                         "kagent",
		"get pods -n kagent":             podsJSON,
	})
	missing, served, err := compare(k)
	if err != nil {
		t.Fatal(err)
	}
	if served != 1 || len(missing) != 1 || missing[0].Name != "kagent-pg-1" {
		t.Errorf("served=%d missing=%+v; want the controller served and only kagent-pg-1 missing", served, missing)
	}
}

func TestNoZtunnelMeansNoAddOn(t *testing.T) {
	_, _, err := compare(fake(t, map[string]string{"get pods -n istio-system": ""}))
	if !errors.Is(err, errNoMesh) {
		t.Errorf("err = %v, want errNoMesh", err)
	}
}

func TestABrokenDumpIsAnErrorNotAnEmptyList(t *testing.T) {
	k := fake(t, map[string]string{"get pods -n istio-system": "ztunnel-a", "exec -n istio-system ztunnel-a": "not json"})
	if _, _, err := compare(k); err == nil {
		t.Error("a ztunnel that does not answer with JSON must stop the check: otherwise every pod would look unserved")
	}
}
