package main

import (
	"context"
	"iter"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	adkagent "google.golang.org/adk/v2/agent"
	adkmodel "google.golang.org/adk/v2/model"
	"google.golang.org/adk/v2/runner"
	adksession "google.golang.org/adk/v2/session"
	"google.golang.org/genai"

	"example.invalid/course/workflow-agent/internal/declarative"
)

// scriptedModel answers by the node's instruction: the first rule whose
// substring occurs in the system instruction wins. It records every call, so a
// test can check which model nodes ran.
type scriptedModel struct {
	rules []rule
	calls []string
}

type rule struct{ instructionContains, reply string }

func (m *scriptedModel) Name() string { return "scripted" }

func (m *scriptedModel) GenerateContent(_ context.Context, req *adkmodel.LLMRequest, _ bool) iter.Seq2[*adkmodel.LLMResponse, error] {
	return func(yield func(*adkmodel.LLMResponse, error) bool) {
		var sys strings.Builder
		if req.Config != nil && req.Config.SystemInstruction != nil {
			for _, p := range req.Config.SystemInstruction.Parts {
				sys.WriteString(p.Text)
			}
		}
		reply := "[unscripted]"
		for _, r := range m.rules {
			if strings.Contains(sys.String(), r.instructionContains) {
				reply = r.reply
				break
			}
		}
		m.calls = append(m.calls, reply)
		yield(&adkmodel.LLMResponse{Content: genai.NewContentFromText(reply, genai.RoleModel), TurnComplete: true}, nil)
	}
}

// turn is what one user message did: the node (or agent) that produced each
// event, in order, and the text of the last event that carried text. CEL and
// function nodes emit events authored by the workflow, so the node id comes from
// NodeInfo.Path ("llm_router@1/route@1" is node "route"); a plain agent node's
// events are authored by that agent.
type turn struct {
	authors []string
	final   string
}

func (t turn) ran(who string) bool { return t.count(who) > 0 }

func (t turn) count(who string) int {
	n := 0
	for _, a := range t.authors {
		if a == who {
			n++
		}
	}
	return n
}

// nodeOf returns the id of the node that produced ev.
func nodeOf(ev *adksession.Event) string {
	if ev.NodeInfo != nil && ev.NodeInfo.Path != "" {
		path := ev.NodeInfo.Path
		last := path[strings.LastIndex(path, "/")+1:]
		if at := strings.Index(last, "@"); at >= 0 {
			last = last[:at]
		}
		return last
	}
	return ev.Author
}

// runExample loads examples/<file> through the same registry and parser the
// image uses (model resolver replaced by the scripted model) and runs one turn.
func runExample(t *testing.T, file string, model adkmodel.LLM, input string) turn {
	t.Helper()
	data, err := os.ReadFile("../../examples/" + file)
	require.NoError(t, err)
	reg, err := newRegistry(nil, settings{Workspace: t.TempDir()})
	require.NoError(t, err)
	reg.SetModelResolver(func(context.Context, string) (adkmodel.LLM, error) { return model, nil })
	spec, err := reg.ParseDocument(data, "")
	require.NoError(t, err)
	system, err := declarative.Build(t.Context(), spec, reg)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, system.Close()) })
	got, err := play(t, system, input)
	require.NoError(t, err)
	return got
}

// play runs one user message through the root agent and returns what happened,
// or the first error the run reported.
func play(t *testing.T, system *declarative.System, input string) (turn, error) {
	t.Helper()
	sessions := adksession.InMemoryService()
	created, err := sessions.Create(t.Context(), &adksession.CreateRequest{AppName: "test", UserID: "user"})
	require.NoError(t, err)
	r, err := runner.New(runner.Config{AppName: "test", Agent: system.Root(), SessionService: sessions})
	require.NoError(t, err)

	var got turn
	content := genai.NewContentFromText(input, genai.RoleUser)
	for ev, err := range r.Run(t.Context(), "user", created.Session.ID(), content, adkagent.RunConfig{}) {
		if err != nil {
			return got, err
		}
		got.authors = append(got.authors, ev.Author)
		if node := nodeOf(ev); node != ev.Author {
			got.authors = append(got.authors, node)
		}
		if ev.Content != nil {
			for _, p := range ev.Content.Parts {
				if p != nil && p.Text != "" {
					got.final = p.Text
				}
			}
		}
	}
	return got, nil
}
