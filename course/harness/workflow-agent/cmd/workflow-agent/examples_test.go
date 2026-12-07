package main

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// The llm-router document: classify (model) -> route (CEL) -> one handler.
func TestLLMRouterTakesTheRouteTheClassifierPicks(t *testing.T) {
	for _, tc := range []struct {
		label       string
		taken       string
		notTaken    []string
		handlerNote string
	}{
		{"question", "answer_question", []string{"react_exclamation", "comment_statement"}, "The user asked a question"},
		{"exclamation", "react_exclamation", []string{"answer_question", "comment_statement"}, "strong emotion"},
		{"statement", "comment_statement", []string{"answer_question", "react_exclamation"}, "neutral statement"},
		{"banana", "comment_statement", []string{"answer_question", "react_exclamation"}, "neutral statement"}, // off-script reply takes DEFAULT
	} {
		t.Run(tc.label, func(t *testing.T) {
			model := &scriptedModel{rules: []rule{
				{"Classify the user's message", tc.label},
				{tc.handlerNote, "handled by " + tc.taken},
			}}
			got := runExample(t, "llm-router.yaml", model, "why is the sky blue?")
			require.True(t, got.ran("classify"), "authors: %v", got.authors)
			require.True(t, got.ran("route"), "authors: %v", got.authors)
			require.True(t, got.ran(tc.taken), "authors: %v", got.authors)
			for _, other := range tc.notTaken {
				require.False(t, got.ran(other), "%s must not run for %q; authors: %v", other, tc.label, got.authors)
			}
			require.Equal(t, "handled by "+tc.taken, got.final)
			require.Len(t, model.calls, 2, "one classifier call and one handler call")
		})
	}
}

// The writer-critics document: three critics in parallel, a join, and a loop
// bounded by state.turn rather than by trust in the model.
func TestWriterCriticsPublishesWhenAllApproveAndStopsAtTurnFive(t *testing.T) {
	t.Run("all approve on the first draft", func(t *testing.T) {
		model := &scriptedModel{rules: []rule{
			{"You are the Writer", "A short paragraph."},
			{"critic", "APPROVE"},
		}}
		got := runExample(t, "writer-critics.yaml", model, "the sky")
		require.Equal(t, 1, got.count("writer"), "authors: %v", got.authors)
		require.True(t, got.ran("publish"), "authors: %v", got.authors)
		require.Contains(t, got.final, "Final draft after 1 turn(s), approved by 3 of 3 critics")
	})
	t.Run("critics never approve", func(t *testing.T) {
		model := &scriptedModel{rules: []rule{
			{"You are the Writer", "A paragraph."},
			{"critic", "REVISE: more detail"},
		}}
		got := runExample(t, "writer-critics.yaml", model, "the sky")
		require.Equal(t, 5, got.count("writer"), "the loop is bounded at 5 turns; authors: %v", got.authors)
		require.True(t, got.ran("publish"), "authors: %v", got.authors)
		require.Contains(t, got.final, "Final draft after 5 turn(s), approved by 0 of 3 critics")
	})
}
