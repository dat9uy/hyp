package kernel

import (
	"strings"
	"testing"
)

// TestSpecDiff gives a row that only one side has, and a row that the two
// sides word otherwise, past the request and move rows of each reply, and
// marks each row that the build adds or rewords and that no line names.
func TestSpecDiff(t *testing.T) {
	build := "call spec: HYP_ACTOR=r hyp spec\nmove absent-to-absent: none\nkind a: one\nrule b: two\nrule new: only here\nmove x-to-x: from x to x\n"
	land := "call spec: HYP_ACTOR=r hyp spec\nmove absent-to-absent: none\nkind a: one\nrule gone: only there\nrule b: three\nmove x-to-x: from x to x\n"
	got := strings.Join(specDiff([]byte(build), []byte(land), []LineDef{{Kind: "gap", Text: "b reads two"}}), "\n")
	want := "state last-land rule gone: only there\n" +
		"state build rule b: two\nstate last-land rule b: three\n" +
		"state build rule new: only here\nstate unnamed rule new"
	if got != want {
		t.Fatalf("got\n%s\nwant\n%s", got, want)
	}
	if d := specDiff([]byte(build), []byte(build), nil); len(d) != 0 {
		t.Fatalf("one spec differs from itself: %v", d)
	}
}
