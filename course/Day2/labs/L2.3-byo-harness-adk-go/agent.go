// UNTESTED draft 2026-12-07 — kagent v1.0.1 / ADK Go v2.9.0 (Day 2 / L2.3 Part B: what is inside an ADK agent)
//
// The agent loop of the byo harness, split out of main.go so the unit test can build it with a fake model.
// It shows three ADK Go building blocks, none of which touches the kagent wiring in main.go:
//  1. a function tool        describe_namespace   (functiontool.New)
//  2. a before_tool callback blockNamespaces      (llmagent.Config.BeforeToolCallbacks)
//  3. a value in session state  last_namespace    (agent.Context.State().Set inside the tool)
//
// Turn the three off with DEMO_TOOLS=off: the agent is then the plain llmagent of Part A.
package main

import (
	"fmt"
	"os"
	"slices"

	"google.golang.org/adk/v2/agent"
	"google.golang.org/adk/v2/agent/llmagent"
	"google.golang.org/adk/v2/model"
	"google.golang.org/adk/v2/tool"
	"google.golang.org/adk/v2/tool/functiontool"
)

// StateKeyLastNamespace is the session-state key written by describe_namespace.
const StateKeyLastNamespace = "last_namespace"

// blockedNamespaces are rejected by the before_tool callback before the tool runs.
var blockedNamespaces = []string{"kube-system", "kagent", "agentgateway-system"}

type describeArgs struct {
	Namespace string `json:"namespace" jsonschema:"the Kubernetes namespace to describe"`
}

type describeResult struct {
	Namespace string `json:"namespace"`
	Summary   string `json:"summary"`
}

// describeNamespace is a canned tool: no cluster access, so it runs offline. It records the namespace in
// session state, which survives the turn (and, with a durable session service, a suspend).
func describeNamespace(ctx agent.Context, a describeArgs) (describeResult, error) {
	if err := ctx.State().Set(StateKeyLastNamespace, a.Namespace); err != nil {
		return describeResult{}, fmt.Errorf("state: %w", err)
	}
	return describeResult{Namespace: a.Namespace, Summary: "namespace " + a.Namespace + ": 3 pods, all Ready (canned demo data)"}, nil
}

// blockNamespaces is a before_tool callback. Returning a non-nil result skips the tool call and the result is
// handed to the model as the tool's answer; returning (nil, nil) lets the tool run (llmagent.BeforeToolCallback).
func blockNamespaces(_ agent.Context, t tool.Tool, args map[string]any) (map[string]any, error) {
	if t.Name() != "describe_namespace" {
		return nil, nil
	}
	if ns, _ := args["namespace"].(string); slices.Contains(blockedNamespaces, ns) {
		return map[string]any{"error": fmt.Sprintf("namespace %q is blocked by policy; ask for another namespace", ns)}, nil
	}
	return nil, nil
}

// newLoop builds the llmagent of the byo harness: with DEMO_TOOLS unset it adds the tool, the callback and the
// state write; with DEMO_TOOLS=off it is the plain agent from Part A.
func newLoop(m model.LLM, name, description, instruction string) (agent.Agent, error) {
	cfg := llmagent.Config{Name: name, Model: m, Description: description, Instruction: instruction}
	if os.Getenv("DEMO_TOOLS") != "off" {
		describe, err := functiontool.New(functiontool.Config{
			Name:        "describe_namespace",
			Description: "Describe a Kubernetes namespace (canned demo data).",
		}, describeNamespace)
		if err != nil {
			return nil, fmt.Errorf("tool: %w", err)
		}
		cfg.Tools = []tool.Tool{describe}
		cfg.BeforeToolCallbacks = []llmagent.BeforeToolCallback{blockNamespaces}
	}
	return llmagent.New(cfg)
}
