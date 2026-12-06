// UNTESTED draft 2026-11-15 — kagent v1.0.1 / agentgateway v1.7.0 (GA candidate, pending approval)
//
// Day 2 / L2.4 - an ADK Go workflow graph: routing + parallel fan-out/join + a human-in-the-loop step.
// No LLM, no network, no cluster: every node is a plain Go function.
//
//   START -> classify --REFUND--> prepare --> check_policy  --\
//                |                     `----> check_history --+--> gather (join) --> approve (HITL) --> finish_refund
//                |--BUG-----> handle_bug
//                `--OTHER---> handle_other
//
// Run:   go run . console
// Then:  type "refund for invoice 42", answer the prompt with "yes".
//
// API shape from google/adk-go examples/workflow/{routing/string,hitl_simple}/main.go and
// workflow/{join_node,validation}.go (v2.5.0). The module is pinned to v2.5.0, which Day 1 compiled on; it also
// compiles and passes on v2.6.0, the version kagent v1.0.1 links in go/go.mod. Provenance: demos/day2/adk-go/workflow-routing/main.go.
//
// Teaching point: this graph runs in YOUR process. The managed kagent harness does not run a graph yet;
// to host one on kagent you ship it as a byo harness (L2.3 wiring) or wait for a graph-capable harness.
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/google/uuid"

	"google.golang.org/adk/v2/agent"
	"google.golang.org/adk/v2/agent/workflowagent"
	"google.golang.org/adk/v2/cmd/launcher"
	"google.golang.org/adk/v2/cmd/launcher/full"
	"google.golang.org/adk/v2/session"
	"google.golang.org/adk/v2/workflow"
)

// route maps free text to a routing key. Plain keyword matching keeps the lab deterministic.
func route(msg string) string {
	m := strings.ToLower(msg)
	switch {
	case strings.Contains(m, "invoice") || strings.Contains(m, "refund"):
		return "REFUND"
	case strings.Contains(m, "crash") || strings.Contains(m, "error"):
		return "BUG"
	default:
		return "OTHER"
	}
}

// classify emits one routing key. Returning (nil, nil) suppresses the default terminal event,
// so only the explicit event below drives the graph.
func classify(ctx agent.Context, msg string, emit func(*session.Event) error) (any, error) {
	ev := session.NewEvent(ctx, ctx.InvocationID())
	ev.Routes = []string{route(msg)}
	ev.Output = msg // typed input of the successor
	if err := emit(ev); err != nil {
		return nil, err
	}
	return nil, nil
}

func prepare(_ agent.Context, msg string) (string, error) { return msg, nil }

func checkPolicy(_ agent.Context, msg string) (string, error) {
	return "policy: refunds under 100 EUR need no manager (request: " + msg + ")", nil
}

func checkHistory(_ agent.Context, msg string) (string, error) {
	return "history: customer has 0 refunds in 90 days (request: " + msg + ")", nil
}

// approve is the HITL step: it emits a request-input event and interrupts the run. The run resumes
// when the client answers; the answer becomes the input of finish_refund.
func approve(ctx agent.Context, gathered map[string]any, emit func(*session.Event) error) (any, error) {
	summary := fmt.Sprintf("%v | %v", gathered["check_policy"], gathered["check_history"])
	if err := emit(workflow.NewRequestInputEvent(ctx, session.RequestInput{
		// A fresh InterruptID per request: a reused ID could look already answered.
		InterruptID: "approve-" + uuid.NewString(),
		Message:     "Approve refund? (" + summary + ") Answer yes or no.",
	})); err != nil {
		return nil, err
	}
	return nil, workflow.ErrNodeInterrupted
}

func finishRefund(_ agent.Context, reply string) (string, error) {
	if strings.EqualFold(strings.TrimSpace(reply), "yes") {
		return "refund issued", nil
	}
	return "refund declined", nil
}

func handleBug(_ agent.Context, msg string) (string, error)   { return "bug queue: " + msg, nil }
func handleOther(_ agent.Context, msg string) (string, error) { return "general queue: " + msg, nil }

// buildEdges returns the graph. Rules the validator enforces (workflow/validation.go):
//   - fan-in to a non-JoinNode over more than one unconditional edge is rejected (ErrUnsupportedFanIn);
//   - an unconditional cycle is rejected (ErrUnconditionalCycle);
//   - a task-mode agent node is rejected;
//   - nodes must be reachable from START.
// Course rules that ADK does NOT enforce (so review them yourself): never route conditionally INTO a
// JoinNode (the barrier waits for a predecessor that never fires), and every fan-out should end in a join.
func buildEdges() []workflow.Edge {
	cls := workflow.NewEmittingFunctionNode("classify", classify, workflow.NodeConfig{})
	prep := workflow.NewFunctionNode("prepare", prepare, workflow.NodeConfig{})
	pol := workflow.NewFunctionNode("check_policy", checkPolicy, workflow.NodeConfig{})
	his := workflow.NewFunctionNode("check_history", checkHistory, workflow.NodeConfig{})
	gather := workflow.NewJoinNode("gather")
	appr := workflow.NewEmittingFunctionNode("approve", approve, workflow.NodeConfig{})
	fin := workflow.NewFunctionNode("finish_refund", finishRefund, workflow.NodeConfig{})
	bug := workflow.NewFunctionNode("handle_bug", handleBug, workflow.NodeConfig{})
	oth := workflow.NewFunctionNode("handle_other", handleOther, workflow.NodeConfig{})

	return workflow.Concat(
		workflow.Chain(workflow.Start, cls),
		// Routed branches: each ends in its own terminal node (no convergence of exclusive routes).
		[]workflow.Edge{
			{From: cls, To: prep, Route: workflow.StringRoute("REFUND")},
			{From: cls, To: bug, Route: workflow.StringRoute("BUG")},
			{From: cls, To: oth, Route: workflow.StringRoute("OTHER")},
		},
		// Parallel fan-out from prepare: both checks always run; the join gathers them.
		[]workflow.Edge{
			{From: prep, To: pol},
			{From: prep, To: his},
			{From: pol, To: gather},
			{From: his, To: gather},
		},
		workflow.Chain(gather, appr, fin),
	)
}

func newAgent() (agent.Agent, error) {
	return workflowagent.New(workflowagent.Config{
		Name:        "refund_router",
		Description: "Routes a ticket; refunds fan out to two checks, join, and wait for human approval.",
		Edges:       buildEdges(),
	})
}

func main() {
	root, err := newAgent()
	if err != nil {
		log.Fatalf("workflow agent: %v", err)
	}
	l := full.NewLauncher()
	cfg := &launcher.Config{AgentLoader: agent.NewSingleLoader(root)}
	if err := l.Execute(context.Background(), cfg, os.Args[1:]); err != nil {
		log.Fatalf("run failed: %v\n\n%s", err, l.CommandLineSyntax())
	}
}
