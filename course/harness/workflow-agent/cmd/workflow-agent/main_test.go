package main

import (
	"context"
	"errors"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"testing"

	a2atype "github.com/a2aproject/a2a-go/v2/a2a"
	"github.com/a2aproject/a2a-go/v2/a2asrv"
	"github.com/stretchr/testify/require"
	adkmodel "google.golang.org/adk/v2/model"
	"google.golang.org/adk/v2/runner"
	adksession "google.golang.org/adk/v2/session"

	"github.com/kagent-dev/kagent/go/adk/pkg/a2a"
	configv1 "github.com/kagent-dev/kagent/go/api/gen/kagent/config/v1"

	"example.invalid/course/workflow-agent/internal/declarative"
)

const soloDocument = `apiVersion: adk.declarative/v0.2
kind: AgentSystem
agents:
  - name: solo
    agent_class: LlmAgent
    model: stub
    instruction: hi
`

func fakeFS(files map[string]string) func(string) ([]byte, error) {
	return func(path string) ([]byte, error) {
		if data, ok := files[path]; ok {
			return []byte(data), nil
		}
		return nil, &fs.PathError{Op: "open", Path: path, Err: fs.ErrNotExist}
	}
}

func env(m map[string]string) func(string) string { return func(k string) string { return m[k] } }

func TestResolveDocumentOrder(t *testing.T) {
	files := fakeFS(map[string]string{
		"/custom/doc.yaml":  "from custom file",
		defaultDocumentPath: "from baked file",
	})
	instruction := "apiVersion: adk.declarative/v0.2 ... from instruction"

	for _, tc := range []struct {
		name        string
		env         map[string]string
		files       func(string) ([]byte, error)
		instruction string
		want        string
		wantSource  string
	}{
		{"explicit path wins over everything", map[string]string{envDocumentPath: "/custom/doc.yaml", envDocumentYAML: "inline"}, files, instruction, "from custom file", "file /custom/doc.yaml"},
		{"inline env beats the instruction and the baked file", map[string]string{envDocumentYAML: "inline"}, files, instruction, "inline", "env WORKFLOW_DOCUMENT_YAML"},
		{"a document in the instruction beats the baked file", nil, files, instruction, instruction, "agent instruction (AgentTemplate systemPrompt or systemPromptFrom)"},
		{"the baked file is the fallback", nil, files, "You are a concise assistant.", "from baked file", "file " + defaultDocumentPath},
	} {
		t.Run(tc.name, func(t *testing.T) {
			doc, err := resolveDocument(env(tc.env), tc.files, tc.instruction)
			require.NoError(t, err)
			require.Equal(t, tc.want, string(doc.Data))
			require.Equal(t, tc.wantSource, doc.Source)
		})
	}

	t.Run("a requested path that is missing is an error, not a fallback", func(t *testing.T) {
		_, err := resolveDocument(env(map[string]string{envDocumentPath: "/nope.yaml"}), files, instruction)
		require.ErrorContains(t, err, "WORKFLOW_DOCUMENT=/nope.yaml")
	})
	t.Run("an ordinary instruction is not a document", func(t *testing.T) {
		_, err := resolveDocument(env(nil), fakeFS(nil), "You are a concise assistant.")
		require.ErrorContains(t, err, "no workflow document")
	})
	t.Run("an unreadable baked file is an error", func(t *testing.T) {
		_, err := resolveDocument(env(nil), func(string) ([]byte, error) { return nil, errors.New("permission denied") }, "")
		require.ErrorContains(t, err, "permission denied")
	})
}

func TestDigestPinCatchesASwappedDocument(t *testing.T) {
	reg, err := newRegistry(nil, settings{StubModel: true, Workspace: t.TempDir()})
	require.NoError(t, err)
	doc := Document{Data: []byte(soloDocument)}

	_, err = reg.ParseDocument(doc.Data, doc.SHA256())
	require.NoError(t, err)
	_, err = reg.ParseDocument(doc.Data, "0000")
	require.ErrorContains(t, err, "does not match the expected digest")
}

// What a document that leans on the controller can and cannot do on stock kagent.
func TestDocumentFeaturesThatNeedTheBranchControllerAreRefused(t *testing.T) {
	reg, err := newRegistry(nil, settings{StubModel: true, Workspace: t.TempDir()})
	require.NoError(t, err)

	t.Run("a ConfigMap prompt source is refused at load", func(t *testing.T) {
		_, err := reg.ParseDocument([]byte(`apiVersion: adk.declarative/v0.2
kind: AgentSystem
agents:
  - name: solo
    agent_class: LlmAgent
    model: stub
    instruction_from: { config_map: { name: prompts, key: solo } }
`), "")
		require.ErrorContains(t, err, "must be resolved by the kagent controller")
	})
	t.Run("an env prompt source is accepted by the validator", func(t *testing.T) {
		_, err := reg.ParseDocument([]byte(`apiVersion: adk.declarative/v0.2
kind: AgentSystem
agents:
  - name: solo
    agent_class: LlmAgent
    model: stub
    instruction_from: { env: SOLO_PROMPT }
`), "")
		require.NoError(t, err)
	})
	t.Run("a misspelled key is an error", func(t *testing.T) {
		_, err := reg.ParseDocument([]byte(soloDocument+"    instrcution: typo\n"), "")
		require.Error(t, err)
	})
	t.Run("bash is not registered unless WORKFLOW_ENABLE_BASH=true", func(t *testing.T) {
		off, err := newRegistry(nil, settings{StubModel: true, Workspace: t.TempDir()})
		require.NoError(t, err)
		on, err := newRegistry(nil, settings{StubModel: true, EnableBash: true, Workspace: t.TempDir()})
		require.NoError(t, err)
		llmWithBash := []byte(soloDocument + "    tools: [bash]\n")
		_, err = off.ParseDocument(llmWithBash, "")
		require.Error(t, err)
		_, err = on.ParseDocument(llmWithBash, "")
		require.NoError(t, err)
	})
}

func TestModelResolverMapsEveryNameToTheModelConfig(t *testing.T) {
	model := &configv1.ADKModelConfig{}
	created := 0
	resolve := modelResolver(model, "", func(_ context.Context, got *configv1.ADKModelConfig) (adkmodel.LLM, error) {
		require.Same(t, model, got)
		created++
		return declarative.NewStubModel("configured"), nil
	})

	first, err := resolve(t.Context(), "reviewer")
	require.NoError(t, err)
	second, err := resolve(t.Context(), "gpt-4o")
	require.NoError(t, err)
	require.Equal(t, first, second)
	require.Equal(t, 1, created)
}

func TestModelResolverWithoutModelConfig(t *testing.T) {
	t.Run("uses the name as an OpenAI model at the gateway, with no key", func(t *testing.T) {
		t.Setenv("OPENAI_API_KEY", "")
		llm, err := modelResolver(nil, "http://agentgateway.invalid/v1", nil)(t.Context(), "gpt-5-mini")
		require.NoError(t, err)
		require.Equal(t, "gpt-5-mini", llm.Name())
	})
	t.Run("refuses to guess an endpoint", func(t *testing.T) {
		_, err := modelResolver(nil, "", nil)(t.Context(), "gpt-5-mini")
		require.ErrorContains(t, err, "OPENAI_BASE_URL is not set")
	})
}

func TestStubModelModeAnswersEveryName(t *testing.T) {
	reg, err := newRegistry(nil, settingsFromEnv(env(map[string]string{envStubModel: "true"})))
	require.NoError(t, err)
	_, err = reg.ParseDocument([]byte(soloDocument), "")
	require.NoError(t, err)
}

func TestAppName(t *testing.T) {
	require.Equal(t, "kagent__NS__writer_critics", appName("kagent", "writer-critics", "root"))
	require.Equal(t, "root", appName("", "writer-critics", "root"))
}

// TestExamplesServeThroughTheKagentExecutor runs each example offline through
// the executor the image serves with: every reply reaches the chat as its own
// artifact naming the node that wrote it.
func TestExamplesServeThroughTheKagentExecutor(t *testing.T) {
	for _, file := range []string{"llm-router.yaml", "writer-critics.yaml"} {
		t.Run(file, func(t *testing.T) {
			document, err := os.ReadFile(filepath.Join("..", "..", "examples", file))
			require.NoError(t, err)
			reg, err := newRegistry(nil, settings{StubModel: true, Workspace: t.TempDir()})
			require.NoError(t, err)
			spec, err := reg.ParseDocument(document, "")
			require.NoError(t, err)
			system, err := declarative.Build(t.Context(), spec, reg)
			require.NoError(t, err)
			t.Cleanup(func() { require.NoError(t, system.Close()) })

			sessions := adksession.InMemoryService()
			executor, err := a2a.NewKAgentExecutor(a2a.KAgentExecutorConfig{
				RunnerConfig:   runner.Config{AppName: "test", Agent: system.Root(), SessionService: sessions},
				SessionService: sessions,
				AppName:        "test",
				Logger:         slog.New(slog.DiscardHandler),
			})
			require.NoError(t, err)

			reqCtx := &a2asrv.ExecutorContext{
				TaskID:    "task-1",
				ContextID: "context-1",
				Message:   a2atype.NewMessage(a2atype.MessageRoleUser, a2atype.NewTextPart("why is the sky blue")),
			}
			artifacts := map[a2atype.ArtifactID]bool{}
			var last a2atype.TaskState
			for event, err := range executor.Execute(t.Context(), reqCtx) {
				require.NoError(t, err)
				switch ev := event.(type) {
				case *a2atype.TaskArtifactUpdateEvent:
					if ev.Artifact != nil {
						artifacts[ev.Artifact.ID] = true
					}
				case *a2atype.TaskStatusUpdateEvent:
					last = ev.Status.State
				}
			}
			// kagent v1.0.1 does not label artifacts with their author (that is a
			// later kagent change), so this checks that several replies stream and
			// the task finishes, not who wrote them.
			require.GreaterOrEqual(t, len(artifacts), 2, "artifacts: %v", artifacts)
			require.Equal(t, a2atype.TaskStateCompleted, last)
		})
	}
}
