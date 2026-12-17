package main

import (
	"context"
	"iter"
	"strings"

	"google.golang.org/genai"

	"google.golang.org/adk/v2/model"
)

// scripted is a model without a network: reply turns the last user text into the answer. It keeps the demo
// and the tests independent of a cluster and a key.
type scripted struct {
	name  string
	reply func(string) string
}

func (s scripted) Name() string                     { return "offline/" + s.name }
func (s scripted) Capabilities() model.Capabilities { return model.Capabilities{} }

func (s scripted) GenerateContent(_ context.Context, req *model.LLMRequest, _ bool) iter.Seq2[*model.LLMResponse, error] {
	return func(yield func(*model.LLMResponse, error) bool) {
		yield(&model.LLMResponse{
			Content:      genai.NewContentFromText(s.reply(lastUserText(req)), genai.RoleModel),
			TurnComplete: true,
		}, nil)
	}
}

func lastUserText(req *model.LLMRequest) string {
	for i := len(req.Contents) - 1; i >= 0; i-- {
		c := req.Contents[i]
		if c == nil || c.Role == genai.RoleModel {
			continue
		}
		var b strings.Builder
		for _, p := range c.Parts {
			b.WriteString(p.Text)
		}
		if b.Len() > 0 {
			return b.String()
		}
	}
	return ""
}

const (
	offlineDraft1 = "Уночі впав кластер. Агенти підняли його до світанку."
	offlineDraft2 = "Уночі впав кластер, і перший агент помилився. Другий знайшов причину, і до світанку все працювало. А кому з них довірилися б ви?"
)

// offlineModel refuses the first draft twice, and passes all three on the second.
func offlineModel(name string) model.LLM {
	return scripted{name, func(in string) string {
		switch {
		case name == "writer" && strings.Contains(in, "Notes of the critics:"):
			return offlineDraft2
		case name == "writer":
			return offlineDraft1
		case name == "critic_accuracy" && !strings.Contains(in, "помилився"):
			return "REVISE: Поясніть, як саме агенти знайшли причину."
		case name == "critic_style" && !strings.HasSuffix(strings.TrimSpace(in), "?"):
			return "REVISE: Закінчіть запитанням до читача."
		default:
			return "APPROVE"
		}
	}}
}
