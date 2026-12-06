// UNTESTED draft 2026-11-15 — kagent v1.0.1 / agentgateway v1.7.0 (GA candidate, pending approval)
// Day 1 / L1.6 - ADK Go hello agent whose model calls go through agentgateway.
// UNTESTED (never run). Compile check only: go build and go vet passed against google.golang.org/adk/v2 v2.5.0
// in a scratch module on 2026-11-15 (Go 1.27.4). A successful build is not a TESTED run.
//
// Derived from google/adk-go v2.5.0 examples/openai/completions/main.go (see demos/day1/adk-go/hello-via-gateway).
// NOTE: kagent v1.0.1 go/go.mod links google.golang.org/adk/v2 v2.6.0 (observed), not v2.5.0. This lab keeps v2.5.0
// because that is the version the sample was compiled against; the course choice is open (PLAN.md question 2).
//
// What this shows:
//   - openaimodel.ClientConfig.BaseURL points the OpenAI client at agentgateway instead of api.openai.com.
//   - The gateway holds the provider key, so the agent process holds none (APIKey stays empty).
//   - functiontool.New turns a plain Go function into a tool.
//
// Run locally against a port-forwarded gateway (no cluster-internal DNS needed):
//
//	kubectl -n agentgateway-system port-forward svc/agentgateway-proxy 8090:80 &
//	OPENAI_BASE_URL=http://localhost:8090/v1 go run . console
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"google.golang.org/adk/v2/agent"
	"google.golang.org/adk/v2/agent/llmagent"
	"google.golang.org/adk/v2/cmd/launcher"
	"google.golang.org/adk/v2/cmd/launcher/full"
	"google.golang.org/adk/v2/model/openaimodel"
	"google.golang.org/adk/v2/tool"
	"google.golang.org/adk/v2/tool/functiontool"
)

type clusterInput struct {
	Name string `json:"name"`
}

type clusterOutput struct {
	Summary string `json:"summary"`
}

// describeCluster is a stand-in for a real lookup. Replace it with an MCP toolset on Day 3.
func describeCluster(_ agent.Context, in clusterInput) (clusterOutput, error) {
	return clusterOutput{Summary: fmt.Sprintf("cluster %q: 1 control-plane node, kind, gVisor workers", in.Name)}, nil
}

func main() {
	ctx := context.Background()

	baseURL := os.Getenv("OPENAI_BASE_URL") // e.g. http://agentgateway-proxy.agentgateway-system.svc.cluster.local/v1
	if baseURL == "" {
		log.Fatal("set OPENAI_BASE_URL to the agentgateway /v1 endpoint")
	}
	modelName := os.Getenv("OPENAI_MODEL")
	if modelName == "" {
		modelName = "gpt-4.1-mini"
	}

	m, err := openaimodel.NewModel(ctx, modelName, &openaimodel.ClientConfig{
		BaseURL: baseURL,
		API:     openaimodel.APIChatCompletions,
	})
	if err != nil {
		log.Fatalf("model: %v", err)
	}

	clusterTool, err := functiontool.New(functiontool.Config{
		Name:        "describe_cluster",
		Description: "Returns a one-line description of a named cluster.",
	}, describeCluster)
	if err != nil {
		log.Fatalf("tool: %v", err)
	}

	a, err := llmagent.New(llmagent.Config{
		Name:        "day1_hello",
		Model:       m,
		Description: "Day 1 hello agent.",
		Instruction: "Answer briefly. Call describe_cluster when asked about a cluster.",
		Tools:       []tool.Tool{clusterTool},
	})
	if err != nil {
		log.Fatalf("agent: %v", err)
	}

	l := full.NewLauncher()
	cfg := &launcher.Config{AgentLoader: agent.NewSingleLoader(a)}
	if err := l.Execute(ctx, cfg, os.Args[1:]); err != nil {
		log.Fatalf("run failed: %v\n\n%s", err, l.CommandLineSyntax())
	}
}
