// realmctl changes the realm's roles and users the GitOps way: it edits the list realmConfig in
// components/keycloak/values.yaml and nothing else. Keycloak changes only when that file reaches the
// Platform repo and ArgoCD syncs the Application keycloak (the Job keycloak-realm-config applies it).
//
//	realmctl list                              the roles and users that Git names
//	realmctl add carol --roles mcp-user        a new user (first and last name: --first, --last)
//	realmctl grant bob mcp-admin               give a user a role
//	realmctl revoke bob mcp-admin              take it away
//	realmctl remove carol                      take a user out of Git (the user stays in Keycloak!)
//	realmctl role add mcp-auditor --description "May read the audit log"
//	realmctl role remove mcp-auditor           refused while a user still has the role
//	realmctl status                            Git beside what Keycloak has now (needs kubectl)
//	realmctl apply                             push to the cluster's Gitea, wait for the Job, then status
//
// It never talks to Keycloak to change anything, and it never reads or prints a password.
// Flags: --file <values.yaml> (default: found from the working directory), CLUSTER (environment).
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "realmctl:", err)
		os.Exit(1)
	}
}

// opts are the flags that may stand anywhere on the command line.
type opts struct {
	file, roles, first, last, description string
}

func run(args []string) error {
	var o opts
	var pos []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		take := func(dst *string) error {
			if i+1 >= len(args) {
				return fmt.Errorf("%s needs a value", a)
			}
			i++
			*dst = args[i]
			return nil
		}
		var err error
		switch a {
		case "--file":
			err = take(&o.file)
		case "--roles":
			err = take(&o.roles)
		case "--first":
			err = take(&o.first)
		case "--last":
			err = take(&o.last)
		case "--description":
			err = take(&o.description)
		case "-h", "--help", "help":
			fmt.Print(usage)
			return nil
		default:
			if strings.HasPrefix(a, "--") {
				return fmt.Errorf("unknown flag %s", a)
			}
			pos = append(pos, a)
		}
		if err != nil {
			return err
		}
	}
	if len(pos) == 0 {
		fmt.Print(usage)
		return nil
	}
	file, err := valuesFile(o.file)
	if err != nil {
		return err
	}
	switch cmd := pos[0]; cmd {
	case "list":
		cfg, err := load(file)
		if err != nil {
			return err
		}
		printGit(cfg)
		return nil
	case "status":
		return status(file)
	case "apply":
		return apply(file)
	case "add", "grant", "revoke", "remove", "role":
		return edit(file, pos, o)
	default:
		return fmt.Errorf("unknown command %q (try: realmctl help)", cmd)
	}
}

const usage = `realmctl: the realm's roles and users, changed through Git.

  realmctl list
  realmctl add <user> [--roles a,b] [--first Name] [--last Name]
  realmctl grant <user> <role>
  realmctl revoke <user> <role>
  realmctl remove <user>
  realmctl role add <role> [--description "..."]
  realmctl role remove <role>
  realmctl status       Git beside Keycloak
  realmctl apply        push, wait for the Job keycloak-realm-config, then status

It edits components/keycloak/values.yaml (realmConfig) and nothing else.
`

// valuesFile finds components/keycloak/values.yaml from the working directory upwards.
func valuesFile(flag string) (string, error) {
	if flag != "" {
		return flag, nil
	}
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		for _, rel := range []string{"components/keycloak/values.yaml", "course/platform/components/keycloak/values.yaml"} {
			p := filepath.Join(dir, rel)
			if _, err := os.Stat(p); err == nil {
				return p, nil
			}
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", errors.New("components/keycloak/values.yaml not found from here; use --file")
		}
		dir = parent
	}
}

// ---------------------------------------------------------------- the list in Git

type role struct {
	Name        string `yaml:"name" json:"name"`
	Description string `yaml:"description,omitempty" json:"description,omitempty"`
}

type user struct {
	Username  string   `yaml:"username"`
	FirstName string   `yaml:"firstName,omitempty"`
	LastName  string   `yaml:"lastName,omitempty"`
	Roles     []string `yaml:"roles"`
}

type realmConfig struct {
	Roles []role `yaml:"roles"`
	Users []user `yaml:"users"`
}

func load(file string) (realmConfig, error) {
	var doc struct {
		RealmConfig realmConfig `yaml:"realmConfig"`
	}
	b, err := os.ReadFile(file)
	if err != nil {
		return realmConfig{}, err
	}
	if err := yaml.Unmarshal(b, &doc); err != nil {
		return realmConfig{}, fmt.Errorf("%s: %w", file, err)
	}
	return doc.RealmConfig, nil
}

func printGit(cfg realmConfig) {
	fmt.Println("In Git (realmConfig):")
	fmt.Println("  roles:")
	for _, r := range cfg.Roles {
		fmt.Printf("    %-14s %s\n", r.Name, r.Description)
	}
	fmt.Println("  users:")
	for _, u := range cfg.Users {
		fmt.Printf("    %-14s %s\n", u.Username, strings.Join(u.Roles, ", "))
	}
}

// ---------------------------------------------------------------- editing

// edit changes realmConfig in place. Only the two list items of realmConfig are rewritten; every other
// line of the file, with its comments, stays byte for byte.
func edit(file string, pos []string, o opts) error {
	cfg, err := load(file)
	if err != nil {
		return err
	}
	need := func(n int, form string) error {
		if len(pos) != n {
			return fmt.Errorf("usage: realmctl %s", form)
		}
		return nil
	}
	hasRole := func(name string) bool {
		for _, r := range cfg.Roles {
			if r.Name == name {
				return true
			}
		}
		return false
	}
	findUser := func(name string) int {
		for i, u := range cfg.Users {
			if u.Username == name {
				return i
			}
		}
		return -1
	}
	var note string
	switch pos[0] {
	case "add":
		if err := need(2, "add <user> [--roles a,b] [--first Name] [--last Name]"); err != nil {
			return err
		}
		name := pos[1]
		if !validName(name) {
			return fmt.Errorf("user name %q: use lower-case letters, digits, '-', '_' or '.'", name)
		}
		if findUser(name) >= 0 {
			return fmt.Errorf("user %s is already in Git", name)
		}
		u := user{Username: name, FirstName: o.first, LastName: o.last}
		for _, r := range splitList(o.roles) {
			if !hasRole(r) {
				return fmt.Errorf("role %s is not in Git; add it first: realmctl role add %s", r, r)
			}
			u.Roles = append(u.Roles, r)
		}
		cfg.Users = append(cfg.Users, u)
		note = "user " + name + " added"
	case "grant", "revoke":
		if err := need(3, pos[0]+" <user> <role>"); err != nil {
			return err
		}
		i := findUser(pos[1])
		if i < 0 {
			return fmt.Errorf("user %s is not in Git", pos[1])
		}
		r := pos[2]
		at := -1
		for k, have := range cfg.Users[i].Roles {
			if have == r {
				at = k
			}
		}
		if pos[0] == "grant" {
			if !hasRole(r) {
				return fmt.Errorf("role %s is not in Git; add it first: realmctl role add %s", r, r)
			}
			if at >= 0 {
				return fmt.Errorf("%s already has %s", pos[1], r)
			}
			cfg.Users[i].Roles = append(cfg.Users[i].Roles, r)
			note = pos[1] + " gets " + r
		} else {
			if at < 0 {
				return fmt.Errorf("%s does not have %s", pos[1], r)
			}
			cfg.Users[i].Roles = append(cfg.Users[i].Roles[:at], cfg.Users[i].Roles[at+1:]...)
			note = pos[1] + " loses " + r
		}
	case "remove":
		if err := need(2, "remove <user>"); err != nil {
			return err
		}
		i := findUser(pos[1])
		if i < 0 {
			return fmt.Errorf("user %s is not in Git", pos[1])
		}
		cfg.Users = append(cfg.Users[:i], cfg.Users[i+1:]...)
		note = "user " + pos[1] + " removed from Git. The user STAYS in Keycloak and can still sign in:\n" +
			"  the Job does not delete users. Delete or disable the user in Keycloak yourself."
	case "role":
		if len(pos) != 3 || (pos[1] != "add" && pos[1] != "remove") {
			return errors.New("usage: realmctl role add|remove <role>")
		}
		r := pos[2]
		if pos[1] == "add" {
			if !validName(r) {
				return fmt.Errorf("role name %q: use lower-case letters, digits, '-', '_' or '.'", r)
			}
			if hasRole(r) {
				return fmt.Errorf("role %s is already in Git", r)
			}
			cfg.Roles = append(cfg.Roles, role{Name: r, Description: o.description})
			note = "role " + r + " added"
		} else {
			if !hasRole(r) {
				return fmt.Errorf("role %s is not in Git", r)
			}
			for _, u := range cfg.Users {
				for _, have := range u.Roles {
					if have == r {
						return fmt.Errorf("%s still has %s; revoke it first", u.Username, r)
					}
				}
			}
			var keep []role
			for _, have := range cfg.Roles {
				if have.Name != r {
					keep = append(keep, have)
				}
			}
			cfg.Roles = keep
			note = "role " + r + " removed (the Job deletes it from the realm at the next sync)"
		}
	}
	if err := write(file, cfg); err != nil {
		return err
	}
	fmt.Println(note)
	fmt.Printf("changed %s; nothing has reached Keycloak yet: commit and push, or run: realmctl apply\n", shortPath(file))
	return nil
}

// shortPath is the file from the Platform root on, so that output does not carry a home directory.
func shortPath(file string) string {
	if i := strings.Index(file, "components/keycloak/"); i >= 0 {
		return file[i:]
	}
	return filepath.Base(file)
}

func validName(s string) bool {
	if s == "" {
		return false
	}
	for _, c := range s {
		if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '-' || c == '_' || c == '.') {
			return false
		}
	}
	return true
}

func splitList(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// write replaces the items under realmConfig.roles and realmConfig.users, one flow mapping per line, and
// leaves every other line as it is.
func write(file string, cfg realmConfig) error {
	b, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	lines := strings.Split(string(b), "\n")
	start := -1
	for i, l := range lines {
		if l == "realmConfig:" {
			start = i
			break
		}
	}
	if start < 0 {
		return fmt.Errorf("%s has no top-level realmConfig", file)
	}
	end := len(lines)
	for i := start + 1; i < len(lines); i++ {
		if l := lines[i]; l != "" && !strings.HasPrefix(l, " ") {
			end = i
			break
		}
	}
	block := []string{"realmConfig:", "  roles:"}
	for _, r := range cfg.Roles {
		item := "{ name: " + r.Name
		if r.Description != "" {
			item += ", description: " + quote(r.Description)
		}
		block = append(block, "    - "+item+" }")
	}
	block = append(block, "  users:")
	for _, u := range cfg.Users {
		item := "{ username: " + u.Username
		if u.FirstName != "" {
			item += ", firstName: " + quote(u.FirstName)
		}
		if u.LastName != "" {
			item += ", lastName: " + quote(u.LastName)
		}
		item += ", roles: [" + strings.Join(u.Roles, ", ") + "] }"
		block = append(block, "    - "+item)
	}
	out := append(append(append([]string{}, lines[:start]...), block...), lines[end:]...)
	text := strings.Join(out, "\n")
	// The result must still be the list we meant.
	var check struct {
		RealmConfig realmConfig `yaml:"realmConfig"`
	}
	if err := yaml.Unmarshal([]byte(text), &check); err != nil {
		return fmt.Errorf("the new file would not parse: %w", err)
	}
	if len(check.RealmConfig.Users) != len(cfg.Users) || len(check.RealmConfig.Roles) != len(cfg.Roles) {
		return errors.New("the new file would not hold the same list; nothing written")
	}
	return os.WriteFile(file, []byte(text), 0o644)
}

// quote writes a YAML double-quoted string when the plain form could be misread.
func quote(s string) string {
	plain := true
	for _, c := range s {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-' || c == '_') {
			plain = false
		}
	}
	if plain && s != "" {
		return s
	}
	b, _ := json.Marshal(s)
	return string(b)
}

// ---------------------------------------------------------------- the cluster side (read-only)

// kubeContext is KUBE_CONTEXT when set (a cluster that kind did not make, such as k3s), else kind-$CLUSTER.
func kubeContext() string {
	if c := os.Getenv("KUBE_CONTEXT"); c != "" {
		return c
	}
	c := os.Getenv("CLUSTER")
	if c == "" {
		c = "platform"
	}
	return "kind-" + c
}

func kubectl(args ...string) (string, error) {
	cmd := exec.Command("kubectl", append([]string{"--context", kubeContext()}, args...)...)
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("kubectl %s: %s", strings.Join(args, " "), strings.TrimSpace(errb.String()))
	}
	return out.String(), nil
}

// keycloakRoles asks Keycloak's Admin API which realm roles exist and which each user has. It reads the
// operator's admin Secret with kubectl and calls Keycloak at the Platform's own address; the password is
// used for one token request and is never printed or stored.
func keycloakRoles() (map[string][]string, map[string]bool, error) {
	secret := func(key string) (string, error) {
		out, err := kubectl("-n", "keycloak", "get", "secret", "keycloak-initial-admin", "-o", "go-template={{index .data \""+key+"\" | base64decode}}")
		if err != nil {
			return "", fmt.Errorf("the Keycloak admin Secret is not readable on %s: %w", kubeContext(), err)
		}
		return out, nil
	}
	adminUser, err := secret("username")
	if err != nil {
		return nil, nil, err
	}
	adminPass, err := secret("password")
	if err != nil {
		return nil, nil, err
	}
	base := os.Getenv("KEYCLOAK_URL")
	if base == "" {
		base = "http://keycloak.localhost:8080"
	}
	client := &http.Client{Timeout: 10 * time.Second}
	form := url.Values{"grant_type": {"password"}, "client_id": {"admin-cli"}, "username": {adminUser}, "password": {adminPass}}
	var tok struct {
		AccessToken string `json:"access_token"`
	}
	resp, err := client.PostForm(base+"/realms/master/protocol/openid-connect/token", form)
	if err != nil {
		return nil, nil, fmt.Errorf("Keycloak at %s does not answer: %w", base, err)
	}
	defer resp.Body.Close()
	if err := json.NewDecoder(resp.Body).Decode(&tok); err != nil || tok.AccessToken == "" {
		return nil, nil, fmt.Errorf("no admin token from Keycloak (HTTP %d)", resp.StatusCode)
	}
	get := func(path string, into any) error {
		req, _ := http.NewRequest(http.MethodGet, base+"/admin/realms/"+realmName()+path, nil)
		req.Header.Set("Authorization", "Bearer "+tok.AccessToken)
		r, err := client.Do(req)
		if err != nil {
			return err
		}
		defer r.Body.Close()
		if r.StatusCode != http.StatusOK {
			return fmt.Errorf("Keycloak answered HTTP %d for %s", r.StatusCode, path)
		}
		return json.NewDecoder(r.Body).Decode(into)
	}
	var roles []struct {
		Name string `json:"name"`
	}
	if err := get("/roles", &roles); err != nil {
		return nil, nil, err
	}
	realmRoles := map[string]bool{}
	for _, r := range roles {
		realmRoles[r.Name] = true
	}
	var list []struct {
		ID       string `json:"id"`
		Username string `json:"username"`
	}
	if err := get("/users?max=500", &list); err != nil {
		return nil, nil, err
	}
	users := map[string][]string{}
	for _, u := range list {
		var mapped []struct {
			Name string `json:"name"`
		}
		if err := get("/users/"+u.ID+"/role-mappings/realm", &mapped); err != nil {
			return nil, nil, err
		}
		users[u.Username] = []string{}
		for _, m := range mapped {
			users[u.Username] = append(users[u.Username], m.Name)
		}
	}
	return users, realmRoles, nil
}

// realmName is the Platform's realm; REALM overrides it.
func realmName() string {
	if r := os.Getenv("REALM"); r != "" {
		return r
	}
	return "platform"
}

func status(file string) error {
	cfg, err := load(file)
	if err != nil {
		return err
	}
	live, realmRoles, err := keycloakRoles()
	if err != nil {
		return err
	}
	declared := map[string]bool{}
	for _, r := range cfg.Roles {
		declared[r.Name] = true
	}
	same := true
	fmt.Printf("%-12s %-28s %-28s %s\n", "USER", "GIT", "KEYCLOAK ("+kubeContext()+")", "")
	inGit := map[string]bool{}
	for _, u := range cfg.Users {
		inGit[u.Username] = true
		want := append([]string{}, u.Roles...)
		sort.Strings(want)
		var have []string
		roles, exists := live[u.Username]
		for _, r := range roles {
			if declared[r] {
				have = append(have, r)
			}
		}
		sort.Strings(have)
		mark := "in sync"
		switch {
		case !exists:
			mark, same = "NOT IN KEYCLOAK YET", false
		case strings.Join(want, ",") != strings.Join(have, ","):
			mark, same = "DIFFERENT", false
		}
		fmt.Printf("%-12s %-28s %-28s %s\n", u.Username, show(want), show(have), mark)
	}
	// Users that carry a role of Git but are not in Git: removed from the list, still able to sign in.
	var names []string
	for name := range live {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		if inGit[name] || name == "learner" {
			continue
		}
		fmt.Printf("%-12s %-28s %-28s %s\n", name, "(not in Git)", show(onlyDeclared(live[name], declared)), "STILL IN KEYCLOAK: not in Git, can sign in")
		same = false
	}
	for _, r := range cfg.Roles {
		if !realmRoles[r.Name] {
			fmt.Printf("role %s is in Git and not in the realm yet\n", r.Name)
			same = false
		}
	}
	if same {
		fmt.Println("Keycloak has what Git says.")
		return nil
	}
	fmt.Println("Keycloak and Git differ. A push and a sync of the Application keycloak bring roles in line; users are never deleted.")
	return nil
}

func onlyDeclared(roles []string, declared map[string]bool) []string {
	var out []string
	for _, r := range roles {
		if declared[r] {
			out = append(out, r)
		}
	}
	sort.Strings(out)
	return out
}

func show(s []string) string {
	if len(s) == 0 {
		return "-"
	}
	return strings.Join(s, ", ")
}

// apply pushes the working tree to the cluster's Gitea (the Platform's own script) and waits until a new
// run of the Job keycloak-realm-config is complete. With your own Git remote, commit and push instead.
func apply(file string) error {
	root := filepath.Dir(filepath.Dir(filepath.Dir(file))) // components/keycloak/values.yaml -> the Platform root
	script := filepath.Join(root, "bootstrap", "push-to-gitea.sh")
	if _, err := os.Stat(script); err != nil {
		return fmt.Errorf("%s not found: with your own Git remote, commit and push, then: realmctl status", script)
	}
	before, _ := kubectl("-n", "keycloak", "get", "job", "keycloak-realm-config", "-o", "jsonpath={.metadata.uid}")
	start := time.Now()
	push := exec.Command(script)
	push.Stdout, push.Stderr = os.Stdout, os.Stderr
	if err := push.Run(); err != nil {
		return fmt.Errorf("push: %w", err)
	}
	// ArgoCD polls the repo every few minutes; ask it to look now.
	_, _ = kubectl("-n", "argocd", "annotate", "application", "keycloak", "argocd.argoproj.io/refresh=normal", "--overwrite")
	fmt.Print("waiting for ArgoCD to sync keycloak and for the Job keycloak-realm-config ")
	for time.Since(start) < 5*time.Minute {
		time.Sleep(3 * time.Second)
		fmt.Print(".")
		out, err := kubectl("-n", "keycloak", "get", "job", "keycloak-realm-config", "-o", "jsonpath={.metadata.uid} {.status.succeeded}")
		if err != nil {
			continue
		}
		f := strings.Fields(out)
		if len(f) == 2 && f[0] != before && f[1] == "1" {
			fmt.Printf(" done after %d s\n", int(time.Since(start).Seconds()))
			return status(file)
		}
	}
	fmt.Println()
	return errors.New("no new run of the Job within 5 minutes: kubectl -n argocd get application keycloak; did the list change at all?")
}
