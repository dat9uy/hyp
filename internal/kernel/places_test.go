package kernel

import (
	"strings"
	"testing"

	"github.com/dat9uy/hyp/internal/example"
	"github.com/dat9uy/hyp/internal/files"
)

// A call row takes each word that is a place from the earlier replies of
// its example, and a place that no earlier reply holds blocks the call.
func TestCallTakesPlaces(t *testing.T) {
	ex, err := example.Parse([]byte("-- words --\nw\n-- calls --\necho rakip-lusip abcdef012345\necho NAME1 ID1 'NAME1 x'\necho ID2\n"))
	if err != nil {
		t.Fatal(err)
	}
	steps, err := RunSh(files.Set{}, ex, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(steps) != 3 {
		t.Fatalf("steps: %v", steps)
	}
	if steps[1].Output != "rakip-lusip abcdef012345 NAME1 x\n" || steps[1].Exit != 0 {
		t.Errorf("filled call: %+v", steps[1])
	}
	if steps[2].Output != "guard Places: ID2 is in no earlier reply\n" || steps[2].Exit != 2 {
		t.Errorf("blocked call: %+v", steps[2])
	}
	out := string(outputOf(steps, ex))
	if !strings.Contains(out, "$ echo NAME1 ID1 'NAME1 x'\nNAME1 ID1 NAME1 x\nexit 0\n") {
		t.Errorf("output: %q", out)
	}
}
