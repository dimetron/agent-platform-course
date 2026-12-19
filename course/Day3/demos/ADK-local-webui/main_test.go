package main

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"

	"google.golang.org/genai"

	"google.golang.org/adk/v2/agent"
	"google.golang.org/adk/v2/model"
	"google.golang.org/adk/v2/runner"
	"google.golang.org/adk/v2/session"
)

// run sends each message as one turn of the same session and returns, per turn, the routes and the last chat message.
func run(t *testing.T, modelFor func(string) model.LLM, msgs ...string) (routes [][]string, finals []string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	a, err := newAgent(modelFor)
	if err != nil {
		t.Fatal(err)
	}
	svc := session.InMemoryService()
	r, err := runner.New(runner.Config{AppName: "test", Agent: a, SessionService: svc})
	if err != nil {
		t.Fatal(err)
	}
	s, err := svc.Create(ctx, &session.CreateRequest{AppName: "test", UserID: "u"})
	if err != nil {
		t.Fatal(err)
	}
	for _, msg := range msgs {
		var got []string
		final := ""
		for ev, err := range r.Run(ctx, "u", s.Session.ID(), genai.NewContentFromText(msg, genai.RoleUser), agent.RunConfig{}) {
			if err != nil {
				t.Fatal(err)
			}
			got = append(got, ev.Routes...)
			if ev.Content != nil && len(ev.Content.Parts) > 0 {
				final = ev.Content.Parts[0].Text
			}
		}
		routes, finals = append(routes, got), append(finals, final)
	}
	return routes, finals
}

// The first message only gets the question. Every story needs a second draft, also the second story: the counter
// starts again.
func TestAsksFirstThenLoopsUntilAllApprove(t *testing.T) {
	routes, finals := run(t, offlineModel, "Привіт", "Про нічне чергування", "Про реліз")
	if finals[0] != question || !slices.Equal(routes[0], []string{routeAsk}) {
		t.Errorf("first turn = %v %q, want only the question", routes[0], finals[0])
	}
	for i := 1; i < len(finals); i++ {
		if want := []string{routeWrite, routeRevise, routeDone}; !slices.Equal(routes[i], want) {
			t.Errorf("story %d: routes = %v, want %v", i, routes[i], want)
		}
		if !strings.Contains(finals[i], "схвалили чернетку 2") || !strings.Contains(finals[i], offlineDraft2) {
			t.Errorf("story %d = %q", i, finals[i])
		}
	}
}

// Two approvals are not enough, whichever critic refuses; the loop stops at maxDrafts.
func TestOneRefusalStopsTheStory(t *testing.T) {
	for _, c := range critics {
		routes, finals := run(t, func(name string) model.LLM {
			return scripted{name, func(string) string {
				switch name {
				case "writer":
					return offlineDraft1
				case c.name:
					return "REVISE: ні"
				default:
					return "APPROVE"
				}
			}}
		}, "Привіт", "Про реліз")
		if want := []string{routeWrite, routeRevise, routeRevise, routeRevise, routeRevise, routeGiveUp}; !slices.Equal(routes[1], want) {
			t.Errorf("%s refuses: routes = %v, want %v", c.name, routes[1], want)
		}
		if !strings.Contains(finals[1], c.name+": REVISE: ні") {
			t.Errorf("%s refuses: final = %q", c.name, finals[1])
		}
	}
}

// Each critic waits until all three have started, so the run ends only if they overlap.
func TestCriticsRunInParallel(t *testing.T) {
	started, all := make(chan struct{}, len(critics)), make(chan struct{})
	go func() {
		for range critics {
			<-started
		}
		close(all)
	}()
	run(t, func(name string) model.LLM {
		return scripted{name, func(string) string {
			if name == "writer" {
				return offlineDraft2
			}
			started <- struct{}{}
			select {
			case <-all:
			case <-time.After(5 * time.Second):
				t.Errorf("%s ran alone", name)
			}
			return "APPROVE"
		}}
	}, "Привіт", "Про нічне чергування")
}

func TestApproved(t *testing.T) {
	for text, want := range map[string]bool{
		"APPROVE":                true,
		" approve.\n":            true,
		"REVISE: ні":             false,
		"I would not APPROVE it": false,
		"":                       false,
		"<nil>":                  false,
	} {
		if got := approved(text); got != want {
			t.Errorf("approved(%q) = %v, want %v", text, got, want)
		}
	}
}
