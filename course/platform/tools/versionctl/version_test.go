package main

import "testing"

func TestNewest(t *testing.T) {
	cases := []struct {
		cur           string
		tags          []string
		latest, patch string
	}{
		{"1.30.9", []string{"1.30.8", "1.30.9", "1.31.5", "1.32.1", "1.33.0-rc.1", "1.32.0"}, "1.32.1", "1.30.9"},
		{"v1.8.1", []string{"v1.8.0", "v1.8.3", "v1.9.0", "1.9.9", "v2.0.0-beta.1"}, "v1.9.0", "v1.8.3"},
		{"28.4.0-rootless", []string{"28.4.1", "28.4.1-rootless", "29.0.0-rootless", "29.1.0"}, "29.0.0-rootless", "28.4.1-rootless"},
		{"6.6.0-26.8.1", []string{"6.6.0-26.8.2", "6.6.0-26.7.4", "6.7.0-26.8.0", "6.7.0"}, "6.7.0-26.8.0", "6.6.0-26.8.2"},
		{"1.0.1", []string{"1.0.1", "1.0.2", "latest", "sha-abc"}, "1.0.2", "1.0.2"},
		{"0.0.8", []string{"0.0.8"}, "0.0.8", "0.0.8"},
		{"main", []string{"1.0.0"}, "", ""},
	}
	for _, c := range cases {
		latest, patch := newest(c.cur, c.tags)
		if latest != c.latest || patch != c.patch {
			t.Errorf("newest(%q) = %q, %q; want %q, %q", c.cur, latest, patch, c.latest, c.patch)
		}
	}
}

func TestSplitImage(t *testing.T) {
	cases := []struct{ ref, reg, repo, tag string }{
		{"prom/prometheus:v3.17.0", "registry-1.docker.io", "prom/prometheus", "v3.17.0"},
		{"ghcr.io/kagent-dev/kagent/sandbox-guest:1.0.1@sha256:abc", "ghcr.io", "kagent-dev/kagent/sandbox-guest", "1.0.1"},
		{"ghcr.io/x/y@sha256:abc", "ghcr.io", "x/y", ""},
		{"docker.gitea.com/gitea:28.4.0-rootless", "docker.gitea.com", "gitea", "28.4.0-rootless"},
		{"kindest/node:v1.37.0", "registry-1.docker.io", "kindest/node", "v1.37.0"},
	}
	for _, c := range cases {
		reg, repo, tag := splitImage(c.ref)
		if reg != c.reg || repo != c.repo || tag != c.tag {
			t.Errorf("splitImage(%q) = %q %q %q", c.ref, reg, repo, tag)
		}
	}
}
