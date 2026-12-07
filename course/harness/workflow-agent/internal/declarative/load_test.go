package declarative

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"

	"github.com/stretchr/testify/require"
)

func digest(document string) string {
	sum := sha256.Sum256([]byte(document))
	return hex.EncodeToString(sum[:])
}

func TestParseDocument(t *testing.T) {
	const document = `{"apiVersion":"adk.declarative/v0.2","kind":"AgentSystem","agents":[{"name":"solo","agent_class":"LlmAgent","model":"stub","instruction":"hi"}]}`

	spec, err := NewRegistry().ParseDocument([]byte(document), digest(document))
	require.NoError(t, err)
	require.Equal(t, "solo", spec.Agents[0].Name)

	t.Run("empty document", func(t *testing.T) {
		_, err := NewRegistry().ParseDocument(nil, "")
		require.ErrorContains(t, err, "workflow document is empty")
	})
	t.Run("no digest given", func(t *testing.T) {
		_, err := NewRegistry().ParseDocument([]byte(document), "")
		require.NoError(t, err)
	})
	t.Run("digest mismatch", func(t *testing.T) {
		_, err := NewRegistry().ParseDocument([]byte(document+" "), digest(document))
		require.ErrorContains(t, err, "does not match the expected digest")
	})
	t.Run("document is validated against the registry", func(t *testing.T) {
		unregistered := `{"apiVersion":"adk.declarative/v0.2","kind":"AgentSystem","agents":[{"name":"solo","agent_class":"LlmAgent","model":"nope","instruction":"hi"}]}`
		_, err := NewRegistry().ParseDocument([]byte(unregistered), digest(unregistered))
		require.True(t, IsValidation(err))
		require.ErrorContains(t, err, `agents[0].model: model "nope" is not registered`)
	})
}
