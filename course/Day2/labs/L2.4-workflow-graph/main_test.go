// UNTESTED draft 2026-11-15 — kagent v1.0.1 / agentgateway v1.7.0 (GA candidate, pending approval)
//
// Day 2 / L2.4 - graph validation tests. They compile graphs and check what the ADK validator accepts
// and rejects; they do not run the graph (no model, no network).
package main

import (
	"errors"
	"testing"

	"google.golang.org/adk/v2/agent"
	"google.golang.org/adk/v2/agent/llmagent"
	"google.golang.org/adk/v2/workflow"
)

func fn(name string) *workflow.FunctionNode {
	return workflow.NewFunctionNode(name, func(_ agent.Context, in string) (string, error) { return in, nil }, workflow.NodeConfig{})
}

func TestLabGraphIsValid(t *testing.T) {
	if _, err := newAgent(); err != nil {
		t.Fatalf("lab graph rejected: %v", err)
	}
}

// Rule: fan-in to a non-join node over unconditional edges is rejected.
func TestFanInWithoutJoinIsRejected(t *testing.T) {
	a, b, c := fn("a"), fn("b"), fn("c")
	_, err := workflow.New("bad-fanin", []workflow.Edge{
		{From: workflow.Start, To: a}, {From: workflow.Start, To: b},
		{From: a, To: c}, {From: b, To: c},
	})
	if !errors.Is(err, workflow.ErrUnsupportedFanIn) {
		t.Fatalf("want ErrUnsupportedFanIn, got %v", err)
	}
}

// Rule: an unconditional loop is rejected; a loop needs a conditional (routed) back-edge.
func TestUnconditionalLoopIsRejected(t *testing.T) {
	a, b := fn("a"), fn("b")
	_, err := workflow.New("bad-loop", []workflow.Edge{
		{From: workflow.Start, To: a}, {From: a, To: b}, {From: b, To: a},
	})
	if !errors.Is(err, workflow.ErrUnconditionalCycle) {
		t.Fatalf("want ErrUnconditionalCycle, got %v", err)
	}
}

// Rule: a task-mode LlmAgent cannot be a static graph node.
func TestTaskModeNodeIsRejected(t *testing.T) {
	la, err := llmagent.New(llmagent.Config{Name: "doer", Mode: llmagent.ModeTask})
	if err != nil {
		t.Fatal(err)
	}
	n, err := workflow.NewAgentNode(la, workflow.NodeConfig{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := workflow.New("bad-task", []workflow.Edge{{From: workflow.Start, To: n}}); err == nil {
		t.Fatal("task-mode agent node accepted")
	}
}

// Rule: every node must be reachable from START.
func TestUnreachableNodeIsRejected(t *testing.T) {
	a, orphan1, orphan2 := fn("a"), fn("o1"), fn("o2")
	_, err := workflow.New("bad-reach", []workflow.Edge{
		{From: workflow.Start, To: a}, {From: orphan1, To: orphan2},
	})
	if err == nil {
		t.Fatal("unreachable nodes accepted")
	}
}
