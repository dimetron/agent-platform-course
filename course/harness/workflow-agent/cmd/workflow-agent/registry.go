package main

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"github.com/openai/openai-go/v3/option"
	adkmodel "google.golang.org/adk/v2/model"
	"google.golang.org/adk/v2/model/openaimodel"

	configv1 "github.com/kagent-dev/kagent/go/api/gen/kagent/config/v1"

	"example.invalid/course/workflow-agent/internal/declarative"
)

// settings are the process knobs, all read from Harness.spec.env.
type settings struct {
	ExpectSHA256 string
	EnableBash   bool
	StubModel    bool
	BaseURL      string
	Workspace    string // empty: the actor workspace; tests set a temp dir
}

func settingsFromEnv(getenv func(string) string) settings {
	return settings{
		ExpectSHA256: getenv(envDocumentSHA),
		EnableBash:   getenv(envEnableBash) == "true",
		StubModel:    getenv(envStubModel) == "true",
		BaseURL:      getenv(envOpenAIBaseURL),
	}
}

// newRegistry returns the generic library every document may use. model is the
// delivered ModelConfig, nil when the Agent has none.
func newRegistry(model *configv1.ADKModelConfig, s settings) (*declarative.Registry, error) {
	reg := declarative.NewRegistry()
	switch {
	case s.StubModel:
		reg.SetModelResolver(func(_ context.Context, name string) (adkmodel.LLM, error) {
			return declarative.NewStubModel(name), nil
		})
	default:
		reg.SetModelResolver(modelResolver(model, s.BaseURL, createLLM))
	}
	if err := reg.RegisterHarnessTools(declarative.HarnessConfig{Workspace: s.Workspace, DisableShell: !s.EnableBash}); err != nil {
		return nil, err
	}
	return reg, nil
}

// llmFactory creates the model of a ModelConfig.
type llmFactory func(context.Context, *configv1.ADKModelConfig) (adkmodel.LLM, error)

// modelResolver maps every model name a document uses to the delivered
// ModelConfig's model, created once and shared by all nodes: the name in the
// document is a label, the Platform decides the model (ADR 0020 and the
// kagent docs: the base URL is agentgateway, the key stays out of the pod).
// Without a ModelConfig the name is an OpenAI model at baseURL, with no key.
func modelResolver(model *configv1.ADKModelConfig, baseURL string, create llmFactory) declarative.ModelResolver {
	if model == nil {
		return func(ctx context.Context, name string) (adkmodel.LLM, error) {
			if baseURL == "" {
				return nil, fmt.Errorf("model %q: the Agent has no modelConfig and %s is not set", name, envOpenAIBaseURL)
			}
			return newOpenAI(ctx, name, baseURL, "", nil)
		}
	}
	var (
		mu  sync.Mutex
		llm adkmodel.LLM
	)
	return func(ctx context.Context, _ string) (adkmodel.LLM, error) {
		mu.Lock()
		defer mu.Unlock()
		if llm != nil {
			return llm, nil
		}
		created, err := create(ctx, model)
		if err != nil {
			return nil, fmt.Errorf("create model from ModelConfig: %w", err)
		}
		llm = created
		return llm, nil
	}
}

// createLLM builds the model of a delivered ModelConfig with ADK's own OpenAI
// client. Course change (CHANGES.md): kagent v1.0.1's agent.CreateLLM returns
// kagent's model types, which do not satisfy ADK Go v2.9.0's model.LLM
// (no Capabilities method). Only the OpenAI-compatible provider is supported,
// which is what the Platform's agentgateway ModelConfig is; any other provider
// is an error that says so.
func createLLM(ctx context.Context, m *configv1.ADKModelConfig) (adkmodel.LLM, error) {
	p := m.GetOpenai()
	if p == nil {
		return nil, fmt.Errorf("the ModelConfig provider is not OpenAI-compatible; this harness supports only an OpenAI-compatible endpoint such as agentgateway")
	}
	return newOpenAI(ctx, m.GetModel(), p.GetBaseUrl(), p.GetApiFormat(), m.GetHeaders())
}

func newOpenAI(ctx context.Context, name, baseURL, apiFormat string, headers map[string]string) (adkmodel.LLM, error) {
	api := openaimodel.APIChatCompletions // the surface agentgateway routes serve
	if strings.EqualFold(apiFormat, "responses") {
		api = openaimodel.APIResponses
	}
	cfg := &openaimodel.ClientConfig{BaseURL: baseURL, API: api}
	for k, v := range headers {
		cfg.Options = append(cfg.Options, option.WithHeader(k, v))
	}
	return openaimodel.NewModel(ctx, name, cfg)
}
