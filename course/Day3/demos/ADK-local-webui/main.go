// Day 3 demo: a writer and three critics in parallel, in a loop, as an ADK Go workflow, shown in the ADK web UI
// on your own machine.
//
//	START -> topic --WRITE--> writer --> critic_clarity ---+
//	           |                ^  |---> critic_accuracy --+--> gather -> decide --DONE-----> publish
//	           +--ASK--> ask    |  +---> critic_style -----+     (join)     |-----GIVE_UP--> give_up
//	                            +------------------REVISE-------------------+
//
// It is the Platform's declarative workflow writer-critics written in Go, with the same critics, join and
// routes: course/platform/components/agents/workflows/writer-critics.yaml. Two differences: the first message of
// a session gets a question back (what should the story be about?), and only three approvals publish a story. The
// YAML also publishes at the turn limit.
//
// The critics do not see each other. decide is plain Go. The agent writes and answers in Ukrainian.
//
// Run it with the Taskfile: `task web` (model behind agentgateway) or `task web:offline` (scripted model).
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strings"

	"google.golang.org/genai"

	"google.golang.org/adk/v2/agent"
	"google.golang.org/adk/v2/agent/llmagent"
	"google.golang.org/adk/v2/agent/workflowagent"
	"google.golang.org/adk/v2/cmd/launcher"
	"google.golang.org/adk/v2/cmd/launcher/full"
	"google.golang.org/adk/v2/model"
	"google.golang.org/adk/v2/model/openaimodel"
	"google.golang.org/adk/v2/session"
	"google.golang.org/adk/v2/workflow"
)

// maxDrafts is the hard limit of the loop: ADK accepts a routed cycle and does not limit it for you.
const maxDrafts = 5

// Session state keys.
const (
	keyAsked  = "asked" // the agent has asked for a topic in this session
	keyTopic  = "topic"
	keyDraft  = "draft" // written by the writer (OutputKey)
	keyDrafts = "drafts_reviewed"
)

// Routes of topic (ASK, WRITE) and of decide.
const (
	routeAsk    = "ASK"
	routeWrite  = "WRITE"
	routeDone   = "DONE"
	routeRevise = "REVISE"
	routeGiveUp = "GIVE_UP"
)

const (
	question     = "Привіт! Про що написати історію?"
	nextQuestion = "Про що написати наступну історію?"
)

const writerInstruction = `You write very short stories: three to five sentences.
The message is the topic, or your last draft with the notes of the critics. With notes, fix every one and follow all the rules.
Always write in Ukrainian, whatever language the message is in.
Reply with the text of the story only.`

// critics run at the same time; each checks one rule. The writer sees the rules only after the first review, so
// the first draft usually fails and the loop is visible in the UI.
var critics = []struct{ name, rule string }{
	{"critic_clarity", "Every sentence is easy to follow: at most 20 words, and no technical term without a simple word beside it."},
	{"critic_accuracy", "The story does not contradict itself, and every event in it has a cause."},
	{"critic_style", "Natural Ukrainian with no words in Latin letters; three to five sentences; the last one is a question to the reader."},
}

const criticInstruction = `You are a critic of very short stories. The message is a draft. Check this rule only:
%s
Answer with APPROVE if the draft follows the rule; do not ask for anything beyond it. Otherwise answer
REVISE: followed by one short sentence in Ukrainian saying what to change.
Your first word must be APPROVE or REVISE.`

// approved reads a critic's answer: its first word decides. Anything else than APPROVE is a refusal, never a
// silent approval.
func approved(answer string) bool {
	return strings.HasPrefix(strings.ToUpper(strings.TrimSpace(answer)), "APPROVE")
}

// openNotes returns the notes of every critic that did not approve. A critic without an answer did not approve.
func openNotes(joined map[string]any) []string {
	var notes []string
	for _, c := range critics {
		if answer := fmt.Sprint(joined[c.name]); !approved(answer) {
			notes = append(notes, c.name+": "+answer)
		}
	}
	return notes
}

// nextRoute is the rule of decide, free of ADK types so that it is easy to test.
func nextRoute(open, reviewed int) string {
	switch {
	case open == 0:
		return routeDone
	case reviewed >= maxDrafts:
		return routeGiveUp
	default:
		return routeRevise
	}
}

// topic starts every turn. The first message of a session only leads to the question; every later one is a topic:
// it is stored, and the draft counter of the previous story starts again.
func topic(ctx agent.Context, msg string) (*session.Event, error) {
	ev := session.NewEvent(ctx, ctx.InvocationID())
	_, err := ctx.State().Get(keyAsked)
	switch {
	case errors.Is(err, session.ErrStateKeyNotExist):
		ev.Actions.StateDelta = map[string]any{keyAsked: true}
		ev.Routes = []string{routeAsk}
	case err != nil:
		return nil, fmt.Errorf("state %q: %w", keyAsked, err)
	default:
		ev.Actions.StateDelta = map[string]any{keyTopic: msg, keyDrafts: 0}
		ev.Routes = []string{routeWrite}
		ev.Output = msg
	}
	return ev, nil
}

// decide counts the draft and routes on the three answers. Its output is the input of the next node.
func decide(ctx agent.Context, joined map[string]any) (*session.Event, error) {
	n, err := draftsReviewed(ctx)
	if err != nil {
		return nil, err
	}
	n++
	open := openNotes(joined)
	route := nextRoute(len(open), n)

	ev := session.NewEvent(ctx, ctx.InvocationID())
	ev.Actions.StateDelta = map[string]any{keyDrafts: n}
	ev.Routes = []string{route}
	ev.Output = strings.Join(open, "\n")
	if route == routeRevise {
		draft, err := stateText(ctx, keyDraft)
		if err != nil {
			return nil, err
		}
		// Every rule, not only the broken ones: otherwise a fix for one critic breaks another's.
		var rules strings.Builder
		for _, c := range critics {
			fmt.Fprintf(&rules, "- %s\n", c.rule)
		}
		ev.Output = fmt.Sprintf("Your last draft:\n%s\n\nNotes of the critics:\n%s\n\nRules of all critics:\n%s",
			draft, strings.Join(open, "\n"), rules.String())
	}
	return ev, nil
}

// publish returns the text that the critics approved, unchanged.
func publish(ctx agent.Context, _ any) (*session.Event, error) {
	n, err := draftsReviewed(ctx)
	if err != nil {
		return nil, err
	}
	draft, err := stateText(ctx, keyDraft)
	if err != nil {
		return nil, err
	}
	return say(ctx, fmt.Sprintf("Усі три критики схвалили чернетку %d:\n\n%s\n\n%s", n, draft, nextQuestion)), nil
}

func giveUp(ctx agent.Context, notes any) (*session.Event, error) {
	draft, err := stateText(ctx, keyDraft)
	if err != nil {
		return nil, err
	}
	return say(ctx, fmt.Sprintf("Після %d чернеток згоди немає, має вирішити людина.\n\nОстання чернетка:\n%s\n\nВідкриті зауваження:\n%v\n\n%s",
		maxDrafts, draft, notes, nextQuestion)), nil
}

func ask(ctx agent.Context, _ any) (*session.Event, error) { return say(ctx, question), nil }

// say answers the user. A node's Output is data for the next node, and the UI shows it as JSON; Content is what
// the UI and the console show as a chat message.
func say(ctx agent.Context, text string) *session.Event {
	ev := session.NewEvent(ctx, ctx.InvocationID())
	ev.Content = genai.NewContentFromText(text, genai.RoleModel)
	return ev
}

func stateText(ctx agent.Context, key string) (string, error) {
	v, err := ctx.State().Get(key)
	if err != nil {
		return "", fmt.Errorf("state %q: %w", key, err)
	}
	return fmt.Sprint(v), nil
}

// draftsReviewed reads the counter; a session store that goes through JSON returns it as float64.
func draftsReviewed(ctx agent.Context) (int, error) {
	v, err := ctx.State().Get(keyDrafts)
	if err != nil {
		return 0, fmt.Errorf("state %q: %w", keyDrafts, err)
	}
	switch n := v.(type) {
	case int:
		return n, nil
	case float64:
		return int(n), nil
	default:
		return 0, fmt.Errorf("state %q: unexpected type %T", keyDrafts, v)
	}
}

// newAgent builds the graph. modelFor returns the model of an LLM agent by the agent's name.
func newAgent(modelFor func(name string) model.LLM) (agent.Agent, error) {
	var agents []agent.Agent
	llmNode := func(name, description, instruction, outputKey string) (workflow.Node, error) {
		a, err := llmagent.New(llmagent.Config{
			Name:        name,
			Description: description,
			Model:       modelFor(name),
			Instruction: instruction,
			Mode:        llmagent.ModeSingleTurn,
			OutputKey:   outputKey,
		})
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		agents = append(agents, a)
		return workflow.NewAgentNode(a, workflow.NodeConfig{})
	}

	writer, err := llmNode("writer", "Writes a story in Ukrainian, or rewrites it from the notes of the critics.", writerInstruction, keyDraft)
	if err != nil {
		return nil, err
	}
	var criticNodes []workflow.Node
	for _, c := range critics {
		n, err := llmNode(c.name, "Checks one rule: "+c.rule, fmt.Sprintf(criticInstruction, c.rule), "")
		if err != nil {
			return nil, err
		}
		criticNodes = append(criticNodes, n)
	}

	topicNode := workflow.NewFunctionNode("topic", topic, workflow.NodeConfig{})
	decideNode := workflow.NewFunctionNode("decide", decide, workflow.NodeConfig{})
	// The join runs once per draft, when every critic is done. Its output is a map: the critic's name and its answer.
	gather := workflow.NewJoinNode("gather")

	return workflowagent.New(workflowagent.Config{
		Name:        "writer_critics",
		Description: "A writer and three parallel critics in a loop: publish needs all three approvals.",
		SubAgents:   agents,
		Edges: workflow.NewEdgeBuilder().
			Add(workflow.Start, topicNode).
			AddRoute(topicNode, workflow.NewFunctionNode("ask", ask, workflow.NodeConfig{}), workflow.StringRoute(routeAsk)).
			AddRoute(topicNode, writer, workflow.StringRoute(routeWrite)).
			AddFanOut(writer, criticNodes...).
			AddFanIn(gather, criticNodes...).
			Add(gather, decideNode).
			AddRoute(decideNode, writer, workflow.StringRoute(routeRevise)).
			AddRoute(decideNode, workflow.NewFunctionNode("publish", publish, workflow.NodeConfig{}), workflow.StringRoute(routeDone)).
			AddRoute(decideNode, workflow.NewFunctionNode("give_up", giveUp, workflow.NodeConfig{}), workflow.StringRoute(routeGiveUp)).
			Build(),
	})
}

// models returns the scripted models when OFFLINE=1, otherwise one model behind agentgateway for every agent.
func models(ctx context.Context) (func(string) model.LLM, error) {
	if os.Getenv("OFFLINE") == "1" {
		return offlineModel, nil
	}
	baseURL, name := os.Getenv("OPENAI_BASE_URL"), os.Getenv("OPENAI_MODEL")
	if baseURL == "" || name == "" || os.Getenv("OPENAI_API_KEY") == "" {
		return nil, errors.New("set OPENAI_BASE_URL, OPENAI_MODEL and OPENAI_API_KEY (task web does it), or OFFLINE=1")
	}
	m, err := openaimodel.NewModel(ctx, name, &openaimodel.ClientConfig{
		BaseURL: baseURL,
		API:     openaimodel.APIChatCompletions,
	})
	if err != nil {
		return nil, err
	}
	return func(string) model.LLM { return m }, nil
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	modelFor, err := models(ctx)
	if err != nil {
		log.Fatalf("model: %v", err)
	}
	root, err := newAgent(modelFor)
	if err != nil {
		log.Fatalf("agent: %v", err)
	}
	l := full.NewLauncher()
	if err := l.Execute(ctx, &launcher.Config{AgentLoader: agent.NewSingleLoader(root)}, os.Args[1:]); err != nil {
		log.Fatalf("run failed: %v\n\n%s", err, l.CommandLineSyntax())
	}
}
