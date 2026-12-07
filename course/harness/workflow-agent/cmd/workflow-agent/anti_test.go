package main

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/adk/v2/agent"

	"example.invalid/course/workflow-agent/internal/declarative"
)

var functionName = regexp.MustCompile(`function: ([a-z_]+)`)

// TestAntiPatternDocumentsAreRejected feeds the engine documents whose graph
// shape is wrong. The Go functions they name are no-ops, so only the engine can
// reject them. The parser accepts all four (they are well-formed); the ADK
// workflow engine refuses three when the graph is built and one when it runs.
// Either way the pod would fail and the reason is in its log.
func TestAntiPatternDocumentsAreRejected(t *testing.T) {
	for _, tc := range []struct {
		file, wantErr string
		atRun         bool
	}{
		{"unconditional_cycle", "unconditional cycle", false},
		{"converging_routes", "non-JoinNode fan-in", false},
		{"schema_mismatch", "schema mismatch", false},
		{"fan_out_without_gather", "multiple terminal nodes produced output", true},
	} {
		t.Run(tc.file, func(t *testing.T) {
			data, err := os.ReadFile(filepath.Join("..", "..", "examples", "anti", tc.file+".yaml"))
			require.NoError(t, err)

			reg := declarative.NewRegistry()
			registered := map[string]bool{}
			for _, m := range functionName.FindAllSubmatch(data, -1) {
				if name := string(m[1]); !registered[name] {
					registered[name] = true
					require.NoError(t, reg.RegisterFunction(name, func(agent.Context, any) (declarative.Result, error) {
						return declarative.Output("x"), nil
					}))
				}
			}
			spec, err := reg.ParseDocument(data, "")
			require.NoError(t, err, "a well-formed document parses; the graph is what is wrong")

			system, err := declarative.Build(t.Context(), spec, reg)
			if !tc.atRun {
				require.ErrorContains(t, err, tc.wantErr)
				return
			}
			require.NoError(t, err)
			t.Cleanup(func() { _ = system.Close() })
			_, err = play(t, system, "hello")
			require.ErrorContains(t, err, tc.wantErr)
		})
	}
}

func TestEveryExampleDocumentValidates(t *testing.T) {
	paths, err := filepath.Glob("../../examples/*.yaml")
	require.NoError(t, err)
	require.NotEmpty(t, paths)
	for _, path := range paths {
		t.Run(filepath.Base(path), func(t *testing.T) {
			data, err := os.ReadFile(path)
			require.NoError(t, err)
			reg, err := newRegistry(nil, settings{StubModel: true, Workspace: t.TempDir()})
			require.NoError(t, err)
			_, err = reg.ParseDocument(data, "")
			require.NoError(t, err)
		})
	}
}
