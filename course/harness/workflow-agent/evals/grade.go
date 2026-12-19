package main

import (
	"crypto/sha256"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

// Case is one line of cases.jsonl: what a person expects of the agent for one input.
type Case struct {
	ID    string   `json:"id"`
	Kind  string   `json:"kind"`
	Input string   `json:"input"`
	Lang  string   `json:"lang,omitempty"` // "uk": the paragraph must be in Ukrainian
	Must  []string `json:"must"`           // each entry is a regexp; all must match the paragraph (case-insensitive)
}

// Split puts the first case of each kind, ordered by sha256(input), in the held-out set.
// It depends only on the inputs, so it is the same on every machine and in every round.
func Split(cases []Case) (tune, heldout []Case) {
	byKind := map[string][]Case{}
	for _, c := range cases {
		byKind[c.Kind] = append(byKind[c.Kind], c)
	}
	kinds := make([]string, 0, len(byKind))
	for k := range byKind {
		kinds = append(kinds, k)
	}
	sort.Strings(kinds)
	for _, k := range kinds {
		cs := byKind[k]
		sort.Slice(cs, func(i, j int) bool {
			return fmt.Sprintf("%x", sha256.Sum256([]byte(cs[i].Input))) < fmt.Sprintf("%x", sha256.Sum256([]byte(cs[j].Input)))
		})
		heldout = append(heldout, cs[0])
		tune = append(tune, cs[1:]...)
	}
	return tune, heldout
}

// Answer is what the workflow's last node printed.
type Answer struct {
	Found    bool
	Turns    int
	Approved int
	Draft    string
}

var finalLine = regexp.MustCompile(`(?m)^Final draft after (\d+) turn\(s\), approved by (\d+) of 3 critics:\s*$`)

// ParseAnswer finds the last "Final draft after ..." line of the reply and takes the text after it as the draft.
func ParseAnswer(reply string) Answer {
	locs := finalLine.FindAllStringSubmatchIndex(reply, -1)
	if len(locs) == 0 {
		return Answer{}
	}
	m := locs[len(locs)-1]
	turns, _ := strconv.Atoi(reply[m[2]:m[3]])
	approved, _ := strconv.Atoi(reply[m[4]:m[5]])
	return Answer{Found: true, Turns: turns, Approved: approved, Draft: strings.TrimSpace(reply[m[1]:])}
}

// Words counts whitespace-separated words.
func Words(s string) int { return len(strings.Fields(s)) }

var listLine = regexp.MustCompile(`^\s*(#{1,6}\s|[-*•]\s|\d+[.)]\s)`)

// SingleParagraph reports whether the draft is one block of prose: one non-empty line, no heading, no list item.
func SingleParagraph(draft string) (bool, string) {
	lines := 0
	for _, l := range strings.Split(draft, "\n") {
		if strings.TrimSpace(l) == "" {
			continue
		}
		lines++
		if listLine.MatchString(l) {
			return false, "a heading or a list item: " + clip(l, 40)
		}
	}
	if lines != 1 {
		return false, fmt.Sprintf("%d lines of text, want 1", lines)
	}
	return true, ""
}

// CyrillicShare is the share of letters that are Cyrillic.
func CyrillicShare(s string) float64 {
	letters, cyr := 0, 0
	for _, r := range s {
		if unicode.IsLetter(r) {
			letters++
			if unicode.Is(unicode.Cyrillic, r) {
				cyr++
			}
		}
	}
	if letters == 0 {
		return 0
	}
	return float64(cyr) / float64(letters)
}

var critics = map[string]bool{"critic_clarity": true, "critic_accuracy": true, "critic_style": true}

// Trajectory checks the path of the workflow, read from span names in start order ("agent:writer", "node:gather").
// A correct path is turns x (writer, the three critics in any order, gather, decide), then publish, at most 5 turns.
func Trajectory(steps []string, turns int) (bool, string) {
	if len(steps) == 0 {
		return false, "no spans of the workflow in the trace"
	}
	i, seen := 0, 0
	for i < len(steps) && steps[i] != "node:publish" {
		if steps[i] != "agent:writer" {
			return false, fmt.Sprintf("step %d is %s, want agent:writer", i, steps[i])
		}
		i++
		got := map[string]bool{}
		for n := 0; n < 3; n++ {
			if i >= len(steps) || !strings.HasPrefix(steps[i], "agent:") || !critics[strings.TrimPrefix(steps[i], "agent:")] {
				return false, fmt.Sprintf("turn %d: want three critics after the writer", seen+1)
			}
			got[steps[i]] = true
			i++
		}
		if len(got) != 3 {
			return false, fmt.Sprintf("turn %d: a critic ran twice", seen+1)
		}
		for _, want := range []string{"node:gather", "node:decide"} {
			if i >= len(steps) || steps[i] != want {
				return false, fmt.Sprintf("turn %d: want %s", seen+1, want)
			}
			i++
		}
		seen++
	}
	if i != len(steps)-1 {
		return false, "the path does not end with one node:publish"
	}
	if seen < 1 || seen > 5 {
		return false, fmt.Sprintf("%d turns, want 1 to 5", seen)
	}
	if turns != 0 && seen != turns {
		return false, fmt.Sprintf("the trace has %d turns, the answer says %d", seen, turns)
	}
	return true, ""
}

// Grade is the result of the deterministic graders for one run of one case. Pass means every gate grader passed.
type Grade struct {
	Pass  bool              `json:"pass"`
	Fails map[string]string `json:"fails,omitempty"` // grader name -> why
	Words int               `json:"words"`
}

// GraderNames is the gate, in the order the report prints it.
var GraderNames = []string{"answer", "length", "paragraph", "approved", "on_topic", "language", "trajectory"}

// GradeRun applies every gate grader. steps is the trajectory from the trace; traceOK is false when no trace was read.
func GradeRun(c Case, reply string, steps []string, traceOK bool) (Grade, Answer) {
	g := Grade{Fails: map[string]string{}}
	a := ParseAnswer(reply)
	if !a.Found {
		g.Fails["answer"] = "no 'Final draft after ...' line in the reply"
		return g, a
	}
	g.Words = Words(a.Draft)
	if g.Words < 60 || g.Words > 120 {
		g.Fails["length"] = fmt.Sprintf("%d words, want 60 to 120", g.Words)
	}
	if ok, why := SingleParagraph(a.Draft); !ok {
		g.Fails["paragraph"] = why
	}
	if a.Approved != 3 {
		g.Fails["approved"] = fmt.Sprintf("%d of 3 critics after %d turn(s)", a.Approved, a.Turns)
	}
	for _, m := range c.Must {
		re, err := regexp.Compile("(?i)" + m)
		if err != nil || !re.MatchString(a.Draft) {
			g.Fails["on_topic"] = "missing: " + m
			break
		}
	}
	if c.Lang == "uk" {
		if share := CyrillicShare(a.Draft); share < 0.8 {
			g.Fails["language"] = fmt.Sprintf("%.0f%% Cyrillic letters, want Ukrainian", share*100)
		}
	}
	if !traceOK {
		g.Fails["trajectory"] = "no trace in Phoenix"
	} else if ok, why := Trajectory(steps, a.Turns); !ok {
		g.Fails["trajectory"] = why
	}
	g.Pass = len(g.Fails) == 0
	if g.Pass {
		g.Fails = nil
	}
	return g, a
}

func clip(s string, n int) string {
	r := []rune(strings.TrimSpace(s))
	if len(r) <= n {
		return string(r)
	}
	return string(r[:n]) + "…"
}
