// versionctl prints, for every component pinned in platform-lock.json, the pinned version and the newest
// one its source publishes. It reads only: it never changes the lock file. A pin moves with a dated
// proposal and the owner's approval, not with this command.
//
//	go run . check            the table (task check-versions)
//	go run . check --behind   only the components that have something newer
//	go run . verify           every chart with an "ociDigest": is the pinned version still that digest? (task verify-digests)
//
// "verify" is the only reader of ociDigest. ArgoCD pulls a chart by its version, not by the digest, so the
// digest is a record of what was pinned; verify tells you when a registry now serves something else under
// the same version. It exits 1 when a digest differs.
//
// Sources: the tag list of an OCI registry (charts and images), the index of a Helm repository, the
// releases of a GitHub repository. GITHUB_TOKEN, when set, is sent to api.github.com only (60 requests an
// hour without it; one run makes about eight).
package main

import (
	"crypto/sha256"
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
	OciDigest            string `json:"ociDigest"`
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

// ociScheme is "https://" everywhere but in the tests.
var ociScheme = "https://"

// ociGet asks an OCI registry for one URL of a repository. When the registry wants a token it asks for an
// anonymous pull token once, keeps it in hdr and asks again.
func ociGet(reg, repo, u string, hdr map[string]string) (*http.Response, error) {
	resp, err := get(u, hdr)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusUnauthorized || hdr["Authorization"] != "" {
		return resp, nil
	}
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
	var tok struct {
		Token       string `json:"token"`
		AccessToken string `json:"access_token"`
	}
	err = json.NewDecoder(tr.Body).Decode(&tok)
	tr.Body.Close()
	if err != nil || tok.Token+tok.AccessToken == "" {
		return nil, fmt.Errorf("%s gave no anonymous token (HTTP %d)", reg, tr.StatusCode)
	}
	if tok.Token != "" {
		hdr["Authorization"] = "Bearer " + tok.Token
	} else {
		hdr["Authorization"] = "Bearer " + tok.AccessToken
	}
	return get(u, hdr)
}

// ociTags lists the tags of a repository.
func ociTags(reg, repo string) ([]string, error) {
	var tags []string
	hdr := map[string]string{}
	next := ociScheme + reg + "/v2/" + repo + "/tags/list?n=1000"
	for page := 0; next != "" && page < 30; page++ {
		resp, err := ociGet(reg, repo, next, hdr)
		if err != nil {
			return nil, err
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
					next = ociScheme + reg + next
				}
			}
		}
	}
	return tags, nil
}

// ociDigest is the digest of the manifest a registry serves for one tag: the digest "helm pull" prints.
// It is the SHA-256 of the manifest's bytes, so it is computed here and does not depend on a header.
func ociDigest(reg, repo, tag string) (string, error) {
	hdr := map[string]string{"Accept": "application/vnd.oci.image.manifest.v1+json, application/vnd.oci.image.index.v1+json, application/vnd.docker.distribution.manifest.v2+json"}
	resp, err := ociGet(reg, repo, ociScheme+reg+"/v2/"+repo+"/manifests/"+tag, hdr)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("%s: HTTP %d for %s:%s", reg, resp.StatusCode, repo, tag)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("sha256:%x", sha256.Sum256(body)), nil
}

// verify compares every chart's ociDigest with what its registry serves now. It returns the number of
// charts that differ or could not be asked.
func verify(l lock, w io.Writer) int {
	names := make([]string, 0, len(l.Charts))
	for n, c := range l.Charts {
		if c.OciDigest != "" {
			names = append(names, n)
		}
	}
	sort.Strings(names)
	type res struct{ got, err string }
	out := make([]res, len(names))
	var wg sync.WaitGroup
	for i, n := range names {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c := l.Charts[n]
			reg, path, _ := strings.Cut(c.Repo, "/")
			d, err := ociDigest(reg, path+"/"+c.Chart, c.Version)
			if err != nil {
				out[i].err = err.Error()
			}
			out[i].got = d
		}()
	}
	wg.Wait()
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "CHART	VERSION	RESULT	")
	bad := 0
	for i, n := range names {
		c := l.Charts[n]
		result := "same digest"
		switch {
		case out[i].err != "":
			bad++
			result = "could not ask: " + out[i].err
		case out[i].got != c.OciDigest:
			bad++
			result = "DIFFERENT: the lock file says " + c.OciDigest + ", the registry serves " + out[i].got
		}
		fmt.Fprintf(tw, "%s	%s	%s	\n", n, c.Version, result)
	}
	tw.Flush()
	fmt.Fprintf(w, "\n%d charts with a digest in the lock file, %d differ or could not be asked. Charts from a Helm repository (https) carry no digest and are not checked.\n", len(names), bad)
	return bad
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
	if len(os.Args) < 2 || (os.Args[1] != "check" && os.Args[1] != "verify") {
		fmt.Fprintln(os.Stderr, "usage: versionctl check [--behind] [LOCK_FILE]\n       versionctl verify [LOCK_FILE]")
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
	if os.Args[1] == "verify" {
		if verify(l, os.Stdout) > 0 {
			os.Exit(1)
		}
		return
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
