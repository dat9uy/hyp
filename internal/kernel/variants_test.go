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

// TestDiffCalls compares a landed example call by call: a call whose rows
// differ gives its $ row, then each row of the build that differs, then
// each row of the last land, and an id is in place by its order in a row.
func TestDiffCalls(t *testing.T) {
	build := rowMasks([]byte("$ ./hyp wave\nstate wave: waves\nexit 0\n$ ./hyp greet\nstate greet: hello\nstate when: ba9876543210\nstate bow: bows\nexit 0\n"))
	land := rowMasks([]byte("$ ./hyp wave\nstate wave: waves\nexit 0\n$ ./hyp greet\nstate greet: hi\nstate when: 0123456789ab\nstate smile: smiles\nexit 0\n$ ./hyp nod\nstate nod: nods\nexit 0\n"))
	var got []string
	for _, r := range diffCalls(build, land) {
		got = append(got, r.out+" | "+r.mark)
	}
	want := []string{
		"state call: $ ./hyp greet | ",
		"state side build: state greet: hello | state greet",
		"state side build: state bow: bows | state bow",
		"state side last-land: state greet: hi | state greet",
		"state side last-land: state smile: smiles | state smile",
		"state call: $ ./hyp nod | ",
		"state side last-land: state nod: nods | state nod",
		"state side last-land: exit 0 | exit 0",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if d := diffCalls(build, build); len(d) != 0 {
		t.Fatalf("one output differs from itself: %v", d)
	}
}
