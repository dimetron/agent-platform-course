// UNTESTED draft 2026-12-07 — offline unit tests for agent.go: a fake model, no network, no cluster, no kagent runtime.
package main

import (
	"context"
	"iter"
	"strings"
	"testing"

	"google.golang.org/genai"

	"google.golang.org/adk/v2/agent"
	"google.golang.org/adk/v2/model"
	"google.golang.org/adk/v2/runner"
	"google.golang.org/adk/v2/session"
)

// scripted yields one response per model call: first a function call, then the final text.
type scripted struct{ turns []*genai.Content }

func (*scripted) Name() string                     { return "scripted" }
func (*scripted) Capabilities() model.Capabilities { return model.Capabilities{} }
func (s *scripted) GenerateContent(_ context.Context, _ *model.LLMRequest, _ bool) iter.Seq2[*model.LLMResponse, error] {
	var c *genai.Content
	if len(s.turns) > 0 {
		c, s.turns = s.turns[0], s.turns[1:]
	} else {
		c = genai.NewContentFromText("done", genai.RoleModel)
	}
	return func(yield func(*model.LLMResponse, error) bool) { yield(&model.LLMResponse{Content: c}, nil) }
}

// callDescribe runs one conversation in which the model asks for describe_namespace(ns). It returns the text of
// the tool result and the session state afterwards.
func callDescribe(t *testing.T, ns string) (toolResult string, state session.State) {
	t.Helper()
	m := &scripted{turns: []*genai.Content{
		genai.NewContentFromFunctionCall("describe_namespace", map[string]any{"namespace": ns}, genai.RoleModel),
	}}
	root, err := newLoop(m, "byo", "test", "You describe namespaces.")
	if err != nil {
		t.Fatalf("newLoop: %v", err)
	}
	sessions := session.InMemoryService()
	r, err := runner.New(runner.Config{AppName: "t", Agent: root, SessionService: sessions, AutoCreateSession: true})
	if err != nil {
		t.Fatalf("runner.New: %v", err)
	}
	var sb strings.Builder
	for ev, err := range r.Run(t.Context(), "u", "s", genai.NewContentFromText("describe it", genai.RoleUser), agent.RunConfig{}) {
		if err != nil {
			t.Fatalf("run: %v", err)
		}
		if ev == nil || ev.Content == nil {
			continue
		}
		for _, p := range ev.Content.Parts {
			if p.FunctionResponse != nil {
				sb.WriteString(strings.TrimSpace(strings.Join(flatten(p.FunctionResponse.Response), " ")))
			}
		}
	}
	got, err := sessions.Get(t.Context(), &session.GetRequest{AppName: "t", UserID: "u", SessionID: "s"})
	if err != nil {
		t.Fatalf("session get: %v", err)
	}
	return sb.String(), got.Session.State()
}

func flatten(m map[string]any) []string {
	var out []string
	for _, v := range m {
		if s, ok := v.(string); ok {
			out = append(out, s)
		}
	}
	return out
}

func TestToolRunsAndWritesState(t *testing.T) {
	res, st := callDescribe(t, "demo")
	if !strings.Contains(res, "3 pods") {
		t.Fatalf("tool did not run, result = %q", res)
	}
	v, err := st.Get(StateKeyLastNamespace)
	if err != nil || v != "demo" {
		t.Fatalf("state %q = %v, %v; want demo", StateKeyLastNamespace, v, err)
	}
}

func TestBeforeToolRejectsBlockedNamespace(t *testing.T) {
	res, st := callDescribe(t, "kube-system")
	if !strings.Contains(res, "blocked by policy") {
		t.Fatalf("callback did not reject, result = %q", res)
	}
	if strings.Contains(res, "3 pods") {
		t.Fatal("the tool ran although the callback rejected it")
	}
	if v, err := st.Get(StateKeyLastNamespace); err == nil {
		t.Fatalf("state was written for a blocked call: %v", v)
	}
}

func TestDemoToolsOffGivesPlainAgent(t *testing.T) {
	t.Setenv("DEMO_TOOLS", "off")
	if _, err := newLoop(&scripted{}, "byo", "test", "x"); err != nil {
		t.Fatal(err)
	}
}
