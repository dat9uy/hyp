package kernel

import (
	"strings"
	"testing"
)

// TestChoiceRows gives the rows of a call that differ from the build's,
// apart from hashes and Goal names, and a call that one build did not run.
func TestChoiceRows(t *testing.T) {
	sides := []side{{name: "build", hash: "aaaaaaaaaaaa"}, {name: "s2", hash: "bbbbbbbbbbbb"}, {name: "last-land", hash: "cccccccccccc"}}
	out := func(s string) []string { return normalRows([]byte(s)) }
	rows := [][]string{
		out("$ hyp a\ncall a: x\nevent new 0123456789ab in fobab-kodiz\nexit 0\n$ hyp b\ncall b: x\nexit 0\n"),
		out("$ hyp a\ncall a: x\nevent new fedcba987654 in dutoz-mavip\nexit 0\n$ hyp b\nexit 127\n"),
		out("$ hyp a\ncall a: x\nevent old 0123456789ab\nexit 0\n$ hyp b\ncall b: x\nexit 0\n"),
	}
	d := draftChoice{key: "line-1/v", calls: compareCalls(sides, rows)}
	got := strings.Join(choiceRows("state when", sides, []draftChoice{d})[2:], "\n")
	want := "state switched s2: build=bbbbbbbbbbbb\n" +
		"state draft line-1/v\n" +
		"state call: $ hyp a\n" +
		"state side build: event new ID1 in NAME1\n" +
		"state side last-land: event old ID1\n" +
		"state not-tried s2: $ hyp b\n" +
		"state side s2: exit 127"
	if got != want {
		t.Fatalf("got\n%s\nwant\n%s", got, want)
	}
	same := draftChoice{key: "line-1/v", calls: compareCalls(sides, [][]string{rows[0], rows[0], rows[0]})}
	if got := choiceRows("w", sides, []draftChoice{same}); got[len(got)-1] != "state choice: none" {
		t.Fatalf("a draft with no differing row gives %v", got)
	}
}
