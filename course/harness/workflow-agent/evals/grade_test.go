package main

import (
	"strings"
	"testing"
)

func para(n int) string { return strings.TrimSpace(strings.Repeat("bee ", n)) }

func reply(turns, approved int, draft string) string {
	return "draft\nAPPROVE\nFinal draft after " + string(rune('0'+turns)) + " turn(s), approved by " + string(rune('0'+approved)) + " of 3 critics:\n\n" + draft + "\n"
}

var oneTurn = []string{"agent:writer", "agent:critic_style", "agent:critic_clarity", "agent:critic_accuracy", "node:gather", "node:decide", "node:publish"}

func TestGradeRun(t *testing.T) {
	c := Case{ID: "x", Must: []string{"bee"}}
	tests := []struct {
		name  string
		reply string
		steps []string
		trace bool
		fail  string // "" means pass
	}{
		{"pass", reply(1, 3, para(80)), oneTurn, true, ""},
		{"too long", reply(1, 3, para(121)), oneTurn, true, "length"},
		{"too short", reply(1, 3, para(59)), oneTurn, true, "length"},
		{"two paragraphs", reply(1, 3, para(40)+"\n\n"+para(40)), oneTurn, true, "paragraph"},
		{"bullets", reply(1, 3, "- "+para(80)), oneTurn, true, "paragraph"},
		{"not approved", reply(1, 2, para(80)), oneTurn, true, "approved"},
		{"off topic", reply(1, 3, strings.ReplaceAll(para(80), "bee", "cat")), oneTurn, true, "on_topic"},
		{"no final line", "just text", oneTurn, true, "answer"},
		{"no trace", reply(1, 3, para(80)), nil, false, "trajectory"},
		{"turn count differs", reply(2, 3, para(80)), oneTurn, true, "trajectory"},
	}
	for _, tt := range tests {
		g, _ := GradeRun(c, tt.reply, tt.steps, tt.trace)
		if tt.fail == "" && !g.Pass {
			t.Errorf("%s: want pass, got %v", tt.name, g.Fails)
		}
		if tt.fail != "" && (g.Pass || g.Fails[tt.fail] == "") {
			t.Errorf("%s: want a %s failure, got pass=%v %v", tt.name, tt.fail, g.Pass, g.Fails)
		}
	}
}

func TestTrajectory(t *testing.T) {
	two := append(append([]string{}, oneTurn[:6]...), oneTurn...)
	if ok, why := Trajectory(two, 2); !ok {
		t.Errorf("two turns: %s", why)
	}
	bad := [][]string{
		{"agent:writer", "node:publish"},
		{"agent:writer", "agent:critic_style", "agent:critic_style", "agent:critic_accuracy", "node:gather", "node:decide", "node:publish"},
		oneTurn[:6],
		append(append([]string{}, oneTurn...), "node:publish"),
	}
	for i, steps := range bad {
		if ok, _ := Trajectory(steps, 0); ok {
			t.Errorf("bad path %d passed", i)
		}
	}
}

func TestLanguageAndSplit(t *testing.T) {
	c := Case{ID: "uk", Lang: "uk", Must: []string{"неб"}}
	uk := strings.TrimSpace(strings.Repeat("небо ", 80))
	if g, _ := GradeRun(c, reply(1, 3, uk), oneTurn, true); !g.Pass {
		t.Errorf("Ukrainian paragraph: %v", g.Fails)
	}
	c.Must = []string{"sky"}
	if g, _ := GradeRun(c, reply(1, 3, strings.TrimSpace(strings.Repeat("sky ", 80))), oneTurn, true); g.Fails["language"] == "" {
		t.Error("English paragraph for a Ukrainian case passed the language grader")
	}
	cases := []Case{{Kind: "a", Input: "1"}, {Kind: "a", Input: "2"}, {Kind: "a", Input: "3"}, {Kind: "b", Input: "4"}, {Kind: "b", Input: "5"}}
	tune, held := Split(cases)
	tune2, held2 := Split([]Case{cases[4], cases[2], cases[0], cases[3], cases[1]})
	if len(tune) != 3 || len(held) != 2 || held[0].Input != held2[0].Input || held[1].Input != held2[1].Input || len(tune2) != 3 {
		t.Errorf("split is not one per kind or depends on the order: %v %v / %v %v", tune, held, tune2, held2)
	}
}
