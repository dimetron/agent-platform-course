// wfeval runs an eval set against a declarative workflow Agent on the Platform and grades each run
// with deterministic graders: the answer's shape and the path of the workflow read from its trace in Phoenix.
//
//	wfeval apply  -name zz-opt-r1 -doc writer-critics.yaml     an Agent from a workflow document; waits for Ready
//	wfeval run    -agent zz-opt-r1 -set tune -repeat 3         run and grade; -set tune | heldout | all
//	wfeval delete -name zz-opt-r1
//	wfeval show results/round0-tune.json results/round2-tune.json   one line for each stored evaluation
//	wfeval regrade -in results/round1-tune.json            grade the stored replies again, after a case was corrected
//
// It needs kubectl (context kind-platform), the kagent CLI and Phoenix at http://phoenix.localhost:8080.
package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

const kctx = "kind-platform"

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: wfeval apply|run|regrade|show|delete [flags]")
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "apply":
		err = cmdApply(os.Args[2:])
	case "run":
		err = cmdRun(os.Args[2:])
	case "regrade":
		err = cmdRegrade(os.Args[2:])
	case "show":
		err = cmdShow(os.Args[2:])
	case "delete":
		fs := flag.NewFlagSet("delete", flag.ExitOnError)
		name := fs.String("name", "", "Agent name")
		fs.Parse(os.Args[2:])
		err = kubectl(nil, "-n", "kagent", "delete", "agent", *name, "--ignore-not-found")
	default:
		err = fmt.Errorf("unknown command %q", os.Args[1])
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func kubectl(stdin []byte, args ...string) error {
	cmd := exec.Command("kubectl", append([]string{"--context", kctx}, args...)...)
	if stdin != nil {
		cmd.Stdin = bytes.NewReader(stdin)
	}
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("kubectl %s: %v: %s", strings.Join(args, " "), err, clip(string(out), 300))
	}
	return nil
}

// cmdApply makes an Agent on the Platform's `workflow` Harness whose system prompt is the document, as the Platform does.
func cmdApply(args []string) error {
	fs := flag.NewFlagSet("apply", flag.ExitOnError)
	name := fs.String("name", "", "Agent name (use a zz- prefix for a throwaway Agent)")
	doc := fs.String("doc", "", "workflow document")
	modelConfig := fs.String("model-config", "default-model-config", "ModelConfig of the Agent")
	fs.Parse(args)
	if !strings.HasPrefix(*name, "zz-") {
		return fmt.Errorf("-name must start with zz-: this command is for throwaway Agents only")
	}
	body, err := os.ReadFile(*doc)
	if err != nil {
		return err
	}
	manifest, _ := json.Marshal(map[string]any{
		"apiVersion": "api.kagent.dev/v1alpha3", "kind": "Agent",
		"metadata": map[string]any{"name": *name, "namespace": "kagent"},
		"spec": map[string]any{
			"harnessRef": map[string]any{"name": "workflow"},
			"template": map[string]any{"inline": map[string]any{
				"description":  "Throwaway Agent of the eval loop, from " + *doc,
				"modelConfig":  map[string]any{"name": *modelConfig},
				"systemPrompt": string(body),
			}},
		},
	})
	if err := kubectl(manifest, "apply", "-f", "-"); err != nil {
		return err
	}
	start := time.Now()
	if err := kubectl(nil, "-n", "kagent", "wait", "agent/"+*name, "--for=condition=Ready", "--timeout=240s"); err != nil {
		return err
	}
	fmt.Printf("Agent %s Ready after %.0f s\n", *name, time.Since(start).Seconds())
	return nil
}

// Run is one run of one case.
type Run struct {
	Case    string   `json:"case"`
	Kind    string   `json:"kind"`
	Repeat  int      `json:"repeat"`
	Grade   Grade    `json:"grade"`
	Turns   int      `json:"turns"`
	Calls   int      `json:"model_calls"`
	Tokens  int      `json:"tokens"`
	Seconds float64  `json:"seconds"`
	Steps   []string `json:"steps,omitempty"`
	Error   string   `json:"error,omitempty"`
	Draft   string   `json:"draft,omitempty"`
	Reply   string   `json:"reply,omitempty"` // the whole reply: every draft and every critic verdict, for reading failures
}

// Summary is what a round is compared by.
type Summary struct {
	Label     string             `json:"label"`
	Agent     string             `json:"agent"`
	Set       string             `json:"set"`
	Cases     int                `json:"cases"`
	Repeat    int                `json:"repeat"`
	Runs      int                `json:"runs"`
	Passed    int                `json:"passed"`
	Score     float64            `json:"score"`
	PerRepeat []float64          `json:"score_per_repeat"`
	Graders   map[string]int     `json:"failures_per_grader"`
	PerCase   map[string]string  `json:"passes_per_case"`
	FirstPass float64            `json:"first_pass_rate"` // share of runs that pass every grader after one turn
	MeanTurns float64            `json:"mean_turns"`
	MeanCalls float64            `json:"mean_model_calls"`
	MeanTok   float64            `json:"mean_tokens"`
	MeanSec   float64            `json:"mean_seconds"`
	Extra     map[string]float64 `json:"extra,omitempty"`
	Results   []Run              `json:"runs_detail"`
}

func cmdRun(args []string) error {
	fs := flag.NewFlagSet("run", flag.ExitOnError)
	agent := fs.String("agent", "", "Agent to evaluate")
	casesPath := fs.String("cases", "cases.jsonl", "eval set")
	set := fs.String("set", "tune", "tune, heldout or all")
	repeat := fs.Int("repeat", 1, "runs per case")
	parallel := fs.Int("parallel", 3, "runs at the same time")
	label := fs.String("label", "", "name of this evaluation (in the report and the result file)")
	out := fs.String("out", "", "write the summary as JSON to this file")
	phoenix := fs.String("phoenix", "http://phoenix.localhost:8080", "Phoenix URL")
	fs.Parse(args)

	cases, err := loadCases(*casesPath)
	if err != nil {
		return err
	}
	tune, held := Split(cases)
	switch *set {
	case "tune":
		cases = tune
	case "heldout":
		cases = held
	case "all":
	default:
		return fmt.Errorf("-set must be tune, heldout or all")
	}

	url, stop, err := portForward()
	if err != nil {
		return err
	}
	defer stop()

	type job struct {
		c Case
		r int
	}
	jobs := make(chan job)
	var mu sync.Mutex
	var runs []Run
	var wg sync.WaitGroup
	for w := 0; w < *parallel; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobs {
				r := runCase(url, *phoenix, *agent, j.c, j.r)
				mu.Lock()
				runs = append(runs, r)
				mu.Unlock()
			}
		}()
	}
	start := time.Now()
	for r := 1; r <= *repeat; r++ {
		for _, c := range cases {
			jobs <- job{c, r}
		}
	}
	close(jobs)
	wg.Wait()

	s := summarise(runs, *label, *agent, *set, len(cases), *repeat)
	report(s, *set != "heldout")
	fmt.Printf("wall time %.0f s\n", time.Since(start).Seconds())
	if *out != "" {
		if *set == "heldout" { // the held-out set gives a score only: no drafts, no reasons on disk
			for i := range s.Results {
				s.Results[i].Draft, s.Results[i].Reply, s.Results[i].Steps = "", "", nil
				for g := range s.Results[i].Grade.Fails {
					s.Results[i].Grade.Fails[g] = ""
				}
			}
		}
		b, _ := json.MarshalIndent(s, "", "  ")
		if err := os.WriteFile(*out, append(b, '\n'), 0o644); err != nil {
			return err
		}
	}
	return nil
}

func loadCases(path string) ([]Case, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var cases []Case
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		if strings.TrimSpace(sc.Text()) == "" {
			continue
		}
		var c Case
		if err := json.Unmarshal(sc.Bytes(), &c); err != nil {
			return nil, fmt.Errorf("%s: %v", path, err)
		}
		cases = append(cases, c)
	}
	return cases, sc.Err()
}

var forwarding = regexp.MustCompile(`Forwarding from 127\.0\.0\.1:(\d+)`)

// portForward opens one port-forward to the kagent controller for the whole evaluation.
func portForward() (string, func(), error) {
	cmd := exec.Command("kubectl", "--context", kctx, "-n", "kagent", "port-forward", "svc/kagent-controller", ":8083")
	pipe, err := cmd.StdoutPipe()
	if err != nil {
		return "", nil, err
	}
	if err := cmd.Start(); err != nil {
		return "", nil, err
	}
	stop := func() { cmd.Process.Kill(); cmd.Wait() }
	line := make(chan string, 1)
	go func() {
		sc := bufio.NewScanner(pipe)
		for sc.Scan() {
			if m := forwarding.FindStringSubmatch(sc.Text()); m != nil {
				line <- m[1]
				break
			}
		}
		for sc.Scan() {
		}
	}()
	select {
	case port := <-line:
		return "http://127.0.0.1:" + port, stop, nil
	case <-time.After(30 * time.Second):
		stop()
		return "", nil, fmt.Errorf("no port-forward to kagent-controller after 30 s")
	}
}

func kagent(url string, timeout time.Duration, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	full := append([]string{"--api-url", url, "--gateway-url", url, "-n", "kagent"}, args...)
	out, err := exec.CommandContext(ctx, "kagent", full...).CombinedOutput()
	return string(out), err
}

func runCase(url, phoenix, agent string, c Case, repeat int) Run {
	r := Run{Case: c.ID, Kind: c.Kind, Repeat: repeat}
	var sid string
	for try := 0; try < 4 && sid == ""; try++ { // a full worker pool answers Unavailable; a place frees in seconds
		out, err := kagent(url, time.Minute, "agent", "session", "create", "--agent", agent, "-o", "json")
		var created struct {
			Session struct {
				ID string `json:"id"`
			} `json:"session"`
		}
		if err == nil && json.Unmarshal([]byte(out), &created) == nil {
			sid = created.Session.ID
		}
		if sid == "" {
			r.Error = "session create: " + clip(out, 200)
			time.Sleep(5 * time.Second)
		}
	}
	if sid == "" {
		r.Grade = Grade{Fails: map[string]string{"answer": "no Session"}}
		return r
	}
	r.Error = ""
	defer kagent(url, time.Minute, "agent", "session", "delete", sid, "--force")

	start := time.Now()
	reply, err := kagent(url, 5*time.Minute, "agent", "invoke", "--session", sid, "--task", c.Input)
	r.Seconds = time.Since(start).Seconds()
	if err != nil {
		r.Error = "invoke: " + clip(reply, 200)
	}
	steps, calls, tokens, ok := readTrace(phoenix, sid)
	r.Steps, r.Calls, r.Tokens = steps, calls, tokens
	var a Answer
	r.Grade, a = GradeRun(c, reply, steps, ok)
	r.Turns, r.Draft, r.Reply = a.Turns, a.Draft, reply
	return r
}

// readTrace reads the Session's trace from Phoenix: the workflow's steps in start order, the model calls and their tokens.
// It waits until the span of the last node (publish) has arrived, at most 60 s.
func readTrace(phoenix, sid string) (steps []string, calls, tokens int, ok bool) {
	client := &http.Client{Timeout: 15 * time.Second}
	get := func(url string, v any) bool {
		resp, err := client.Get(url)
		if err != nil {
			return false
		}
		defer resp.Body.Close()
		return resp.StatusCode == 200 && json.NewDecoder(resp.Body).Decode(v) == nil
	}
	for try := 0; try < 12; try++ {
		if try > 0 {
			time.Sleep(5 * time.Second)
		}
		var sess struct {
			Data struct {
				Traces []struct {
					TraceID string `json:"trace_id"`
				} `json:"traces"`
			} `json:"data"`
		}
		if !get(phoenix+"/v1/sessions/"+sid, &sess) || len(sess.Data.Traces) == 0 {
			continue
		}
		tid := sess.Data.Traces[0].TraceID
		var spans struct {
			Data []struct {
				Name      string         `json:"name"`
				StartTime time.Time      `json:"start_time"`
				Context   map[string]any `json:"context"`
				Attrs     map[string]any `json:"attributes"`
			} `json:"data"`
		}
		if !get(phoenix+"/v1/projects/kagent/spans?trace_id="+tid+"&limit=1000", &spans) {
			continue
		}
		sort.SliceStable(spans.Data, func(i, j int) bool { return spans.Data[i].StartTime.Before(spans.Data[j].StartTime) })
		steps, calls, tokens = nil, 0, 0
		for _, s := range spans.Data {
			if s.Context["trace_id"] != tid {
				continue
			}
			switch {
			case strings.HasPrefix(s.Name, "invoke_agent ") && s.Name != "invoke_agent writer_critics":
				steps = append(steps, "agent:"+strings.TrimPrefix(s.Name, "invoke_agent "))
			case strings.HasPrefix(s.Name, "invoke_node "):
				steps = append(steps, "node:"+strings.TrimPrefix(s.Name, "invoke_node "))
			case strings.HasPrefix(s.Name, "generate_content "):
				calls++
				for _, k := range []string{"gen_ai.usage.input_tokens", "gen_ai.usage.output_tokens"} {
					if v, isNum := s.Attrs[k].(float64); isNum {
						tokens += int(v)
					}
				}
			}
		}
		if len(steps) > 0 && steps[len(steps)-1] == "node:publish" {
			return steps, calls, tokens, true
		}
	}
	return steps, calls, tokens, len(steps) > 0
}

func summarise(runs []Run, label, agent, set string, cases, repeat int) Summary {
	sort.Slice(runs, func(i, j int) bool {
		if runs[i].Case != runs[j].Case {
			return runs[i].Case < runs[j].Case
		}
		return runs[i].Repeat < runs[j].Repeat
	})
	s := Summary{Label: label, Agent: agent, Set: set, Cases: cases, Repeat: repeat, Runs: len(runs),
		Graders: map[string]int{}, PerCase: map[string]string{}, Results: runs}
	passCase, perRepeat := map[string]int{}, make([]int, repeat+1)
	var turns, calls, tok, sec, first float64
	for _, r := range runs {
		if r.Grade.Pass {
			s.Passed++
			passCase[r.Case]++
			perRepeat[r.Repeat]++
			if r.Turns == 1 {
				first++
			}
		} else if _, seen := passCase[r.Case]; !seen {
			passCase[r.Case] = 0
		}
		for g := range r.Grade.Fails {
			s.Graders[g]++
		}
		turns += float64(r.Turns)
		calls += float64(r.Calls)
		tok += float64(r.Tokens)
		sec += r.Seconds
	}
	n := float64(len(runs))
	if n > 0 {
		s.Score, s.MeanTurns, s.MeanCalls, s.MeanTok, s.MeanSec = float64(s.Passed)/n, turns/n, calls/n, tok/n, sec/n
		s.FirstPass = first / n
	}
	for r := 1; r <= repeat; r++ {
		s.PerRepeat = append(s.PerRepeat, float64(perRepeat[r])/float64(cases))
	}
	for c, p := range passCase {
		s.PerCase[c] = fmt.Sprintf("%d/%d", p, repeat)
	}
	return s
}

func report(s Summary, details bool) {
	fmt.Printf("\n%s  agent %s  set %s: %d cases x %d\n", s.Label, s.Agent, s.Set, s.Cases, s.Repeat)
	fmt.Printf("score %.3f (%d of %d runs pass every grader)  per repeat %v\n", s.Score, s.Passed, s.Runs, fmtFloats(s.PerRepeat))
	fmt.Printf("first-pass rate %.3f (pass after one turn)\n", s.FirstPass)
	fmt.Printf("cost per run: %.2f turns, %.1f model calls, %.0f tokens, %.1f s\n", s.MeanTurns, s.MeanCalls, s.MeanTok, s.MeanSec)
	fmt.Print("failures per grader:")
	for _, g := range GraderNames {
		fmt.Printf(" %s %d", g, s.Graders[g])
	}
	fmt.Println()
	if !details {
		fmt.Println("(held-out set: the score only, no cases and no reasons are printed)")
		return
	}
	ids := make([]string, 0, len(s.PerCase))
	for id := range s.PerCase {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		fmt.Printf("  %-12s %s", id, s.PerCase[id])
		why := map[string]bool{}
		for _, r := range s.Results {
			if r.Case == id {
				for g, w := range r.Grade.Fails {
					why[g+": "+w] = true
				}
				if r.Error != "" {
					why["error: "+r.Error] = true
				}
			}
		}
		reasons := make([]string, 0, len(why))
		for w := range why {
			reasons = append(reasons, w)
		}
		sort.Strings(reasons)
		if len(reasons) > 0 {
			fmt.Printf("   %s", clip(strings.Join(reasons, " | "), 170))
		}
		fmt.Println()
	}
}

func fmtFloats(f []float64) string {
	parts := make([]string, len(f))
	for i, v := range f {
		parts[i] = fmt.Sprintf("%.2f", v)
	}
	return "[" + strings.Join(parts, " ") + "]"
}

// cmdRegrade grades the stored replies of an evaluation again with the current cases.jsonl and rewrites the file.
// The graders are deterministic, so no model is called. It is for the step "the case was wrong, not the agent":
// correct the case in its own commit, then regrade every round so that the rounds stay comparable.
func cmdRegrade(args []string) error {
	fs := flag.NewFlagSet("regrade", flag.ExitOnError)
	in := fs.String("in", "", "result file of a tuning evaluation (it stores the replies)")
	casesPath := fs.String("cases", "cases.jsonl", "eval set")
	fs.Parse(args)
	b, err := os.ReadFile(*in)
	if err != nil {
		return err
	}
	var old Summary
	if err := json.Unmarshal(b, &old); err != nil {
		return err
	}
	cases, err := loadCases(*casesPath)
	if err != nil {
		return err
	}
	byID := map[string]Case{}
	for _, c := range cases {
		byID[c.ID] = c
	}
	for i, r := range old.Results {
		if r.Reply == "" {
			return fmt.Errorf("%s stores no replies (a held-out file?): it cannot be regraded", *in)
		}
		traceOK := r.Grade.Fails["trajectory"] != "no trace in Phoenix"
		old.Results[i].Grade, _ = GradeRun(byID[r.Case], r.Reply, r.Steps, traceOK)
	}
	s := summarise(old.Results, old.Label, old.Agent, old.Set, old.Cases, old.Repeat)
	report(s, true)
	out, _ := json.MarshalIndent(s, "", "  ")
	return os.WriteFile(*in, append(out, '\n'), 0o644)
}

// cmdShow prints one line for each stored evaluation, so two rounds can be read side by side.
func cmdShow(files []string) error {
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			return err
		}
		var s Summary
		if err := json.Unmarshal(b, &s); err != nil {
			return fmt.Errorf("%s: %v", f, err)
		}
		fmt.Printf("%-16s %-7s %3d runs  gate %.3f  first-pass %.3f  %.2f turns  %5.0f tokens  %4.1f s\n",
			s.Label, s.Set, s.Runs, s.Score, s.FirstPass, s.MeanTurns, s.MeanTok, s.MeanSec)
	}
	return nil
}
