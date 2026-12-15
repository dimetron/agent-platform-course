// versionctl prints, for every component pinned in platform-lock.json, the pinned version and the newest
// one its source publishes. It reads only: it never changes the lock file. A pin moves with a dated
// proposal and the owner's approval, not with this command.
//
//	go run . check            the table (task check-versions)
//	go run . check --behind   only the components that have something newer
//
// Sources: the tag list of an OCI registry (charts and images), the index of a Helm repository, the
// releases of a GitHub repository. GITHUB_TOKEN, when set, is sent to api.github.com only (60 requests an
// hour without it; one run makes about eight).
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"sort"
	"strings"
	"sync"
	"text/tabwriter"
	"time"

	"gopkg.in/yaml.v3"
)

type chartPin struct {
	Repo, Chart, Version string
}

type lock struct {
	Kind struct {
		Version   string
		NodeImage string `json:"nodeImage"`
	}
	Argocd, Keycloak, KubectlAte, KagentCli, GatewayApi struct{ Version string }
	Harnesses                                           struct {
		PiGo struct{ Version string } `json:"piGo"`
	}
	MetricsServer struct{ Image string } `json:"metricsServer"`
	Charts        map[string]chartPin
	Images        map[string]string
}

type row struct {
	name, kind, current, latest, patch, note string
}

var client = &http.Client{Timeout: 40 * time.Second}

func get(u string, hdr map[string]string) (*http.Response, error) {
	req, err := http.NewRequest("GET", u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "versionctl")
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	return client.Do(req)
}

// splitImage reads registry, repository and tag from an image reference. The tag is "" for a
// reference that names only a digest.
func splitImage(ref string) (reg, repo, tag string) {
	if i := strings.Index(ref, "@"); i >= 0 {
		ref = ref[:i]
	}
	if i := strings.LastIndex(ref, ":"); i > strings.LastIndex(ref, "/") {
		ref, tag = ref[:i], ref[i+1:]
	}
	first, rest, ok := strings.Cut(ref, "/")
	if ok && strings.ContainsAny(first, ".:") {
		return first, rest, tag
	}
	return "registry-1.docker.io", ref, tag
}

var authRE = regexp.MustCompile(`(\w+)="([^"]*)"`)

// ociTags lists the tags of a repository, asking for an anonymous pull token when the registry wants one.
func ociTags(reg, repo string) ([]string, error) {
	var tags []string
	hdr := map[string]string{}
	next := "https://" + reg + "/v2/" + repo + "/tags/list?n=1000"
	for page := 0; next != "" && page < 30; page++ {
		resp, err := get(next, hdr)
		if err != nil {
			return nil, err
		}
		if resp.StatusCode == http.StatusUnauthorized && hdr["Authorization"] == "" {
			resp.Body.Close()
			p := map[string]string{}
			for _, m := range authRE.FindAllStringSubmatch(resp.Header.Get("Www-Authenticate"), -1) {
				p[m[1]] = m[2]
			}
			if p["realm"] == "" {
				return nil, fmt.Errorf("%s asks for a sign-in", reg)
			}
			q := url.Values{"service": {p["service"]}, "scope": {"repository:" + repo + ":pull"}}
			tr, err := get(p["realm"]+"?"+q.Encode(), nil)
			if err != nil {
				return nil, err
			}
			var tok struct{ Token, AccessToken string }
			err = json.NewDecoder(tr.Body).Decode(&tok)
			tr.Body.Close()
			if err != nil || tok.Token+tok.AccessToken == "" {
				return nil, fmt.Errorf("%s gave no anonymous token (HTTP %d)", reg, tr.StatusCode)
			}
			hdr["Authorization"] = "Bearer " + tok.Token + tok.AccessToken
			page--
			continue
		}
		if resp.StatusCode != http.StatusOK {
			resp.Body.Close()
			return nil, fmt.Errorf("%s: HTTP %d", reg, resp.StatusCode)
		}
		var out struct{ Tags []string }
		err = json.NewDecoder(resp.Body).Decode(&out)
		resp.Body.Close()
		if err != nil {
			return nil, err
		}
		tags = append(tags, out.Tags...)
		next = ""
		if l := resp.Header.Get("Link"); strings.Contains(l, `rel="next"`) {
			if a, b := strings.Index(l, "<"), strings.Index(l, ">"); a >= 0 && b > a {
				next = l[a+1 : b]
				if strings.HasPrefix(next, "/") {
					next = "https://" + reg + next
				}
			}
		}
	}
	return tags, nil
}

var (
	indexMu    sync.Mutex
	indexCache = map[string]map[string][]string{}
)

// helmVersions lists the versions of one chart in a Helm repository's index.
func helmVersions(repo, chart string) ([]string, error) {
	indexMu.Lock()
	defer indexMu.Unlock()
	if indexCache[repo] == nil {
		resp, err := get(strings.TrimSuffix(repo, "/")+"/index.yaml", nil)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("index.yaml: HTTP %d", resp.StatusCode)
		}
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return nil, err
		}
		var idx struct {
			Entries map[string][]struct{ Version string }
		}
		if err := yaml.Unmarshal(body, &idx); err != nil {
			return nil, err
		}
		m := map[string][]string{}
		for name, es := range idx.Entries {
			for _, e := range es {
				m[name] = append(m[name], e.Version)
			}
		}
		indexCache[repo] = m
	}
	vs := indexCache[repo][chart]
	if len(vs) == 0 {
		return nil, fmt.Errorf("no chart %s in the index", chart)
	}
	return vs, nil
}

// githubReleases lists the tags of a repository's published releases that are not pre-releases.
func githubReleases(repo string) ([]string, error) {
	hdr := map[string]string{"Accept": "application/vnd.github+json"}
	if t := os.Getenv("GITHUB_TOKEN"); t != "" {
		hdr["Authorization"] = "Bearer " + t
	}
	resp, err := get("https://api.github.com/repos/"+repo+"/releases?per_page=100", hdr)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GitHub: HTTP %d", resp.StatusCode)
	}
	var rs []struct {
		TagName    string `json:"tag_name"`
		Prerelease bool
		Draft      bool
	}
	if err := json.NewDecoder(resp.Body).Decode(&rs); err != nil {
		return nil, err
	}
	var tags []string
	for _, r := range rs {
		if !r.Prerelease && !r.Draft {
			tags = append(tags, r.TagName)
		}
	}
	return tags, nil
}

func fill(r *row, tags []string, err error) {
	if err != nil {
		r.note = "could not ask: " + err.Error()
		return
	}
	r.latest, r.patch = newest(r.current, tags)
	if r.latest == "" {
		r.note = "the pin is not a version number"
	}
}

func rows(l lock) []*row {
	var rs []*row
	var wg sync.WaitGroup
	add := func(name, kind, current string, tags func() ([]string, error)) {
		r := &row{name: name, kind: kind, current: current}
		rs = append(rs, r)
		wg.Add(1)
		go func() {
			defer wg.Done()
			t, err := tags()
			fill(r, t, err)
		}()
	}
	gh := func(repo string) func() ([]string, error) {
		return func() ([]string, error) { return githubReleases(repo) }
	}
	image := func(name, ref string) {
		reg, repo, tag := splitImage(ref)
		if tag == "" {
			rs = append(rs, &row{name: name, kind: "image", current: "(digest only)", note: "pinned by digest: nothing to compare"})
			return
		}
		add(name, "image", tag, func() ([]string, error) { return ociTags(reg, repo) })
	}

	add("kind", "release", l.Kind.Version, gh("kubernetes-sigs/kind"))
	image("kind node image", l.Kind.NodeImage)
	add("argocd", "release", l.Argocd.Version, gh("argoproj/argo-cd"))
	add("keycloak", "release", l.Keycloak.Version, gh("keycloak/keycloak"))
	add("gatewayApi", "release", l.GatewayApi.Version, gh("kubernetes-sigs/gateway-api"))
	add("kagentCli", "release", l.KagentCli.Version, gh("kagent-dev/kagent"))
	add("kubectlAte", "release", l.KubectlAte.Version, gh("kagent-dev/substrate"))
	add("harness pi-go", "release", l.Harnesses.PiGo.Version, gh("dimetron/pi-go"))
	image("metricsServer", l.MetricsServer.Image)

	names := make([]string, 0, len(l.Charts))
	for n := range l.Charts {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		c := l.Charts[n]
		if strings.HasPrefix(c.Repo, "http") {
			add(n, "chart", c.Version, func() ([]string, error) { return helmVersions(c.Repo, c.Chart) })
		} else {
			reg, path, _ := strings.Cut(c.Repo, "/")
			add(n, "chart", c.Version, func() ([]string, error) { return ociTags(reg, path+"/"+c.Chart) })
		}
	}
	names = names[:0]
	for n := range l.Images {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		image(n, l.Images[n])
	}
	wg.Wait()
	return rs
}

func main() {
	if len(os.Args) < 2 || os.Args[1] != "check" {
		fmt.Fprintln(os.Stderr, "usage: versionctl check [--behind] [LOCK_FILE]")
		os.Exit(2)
	}
	onlyBehind, path := false, "../../platform-lock.json"
	for _, a := range os.Args[2:] {
		if a == "--behind" {
			onlyBehind = true
		} else {
			path = a
		}
	}
	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	var l lock
	if err := json.Unmarshal(data, &l); err != nil {
		fmt.Fprintln(os.Stderr, "error: "+path+":", err)
		os.Exit(1)
	}
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "COMPONENT\tKIND\tCURRENT\tLATEST\tLATEST PATCH\t")
	behind, unknown := 0, 0
	for _, r := range rows(l) {
		state := ""
		switch {
		case r.note != "":
			unknown++
			state = r.note
		case r.latest != r.current:
			behind++
			state = "newer exists"
		}
		if onlyBehind && r.latest == r.current {
			continue
		}
		latest, patch := r.latest, r.patch
		if latest == "" {
			latest, patch = "?", "?"
		}
		if patch == r.current {
			patch = "="
		}
		if latest == r.current {
			latest = "="
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%s\n", r.name, r.kind, r.current, latest, patch, state)
	}
	w.Flush()
	fmt.Printf("\n%d components have a newer version, %d could not be compared. \"=\" means the pin is the newest.\n", behind, unknown)
	fmt.Println("This command changes nothing: a pin moves with a dated proposal and the owner's approval.")
}
