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
	ex, err := example.Parse([]byte("-- words --\nw\n-- input/e --\n#!/bin/sh\necho \"$@\"\n-- calls --\n./e rakip-lusip abcdef012345\n./e NAME1 ID1 'NAME1 x'\n./e ID2\n"))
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
	if !strings.Contains(out, "$ ./e NAME1 ID1 'NAME1 x'\nNAME1 ID1 NAME1 x\nexit 0\n") {
		t.Errorf("output: %q", out)
	}
}

// Each call runs the one program of its example: the program of its first
// call, which is an input or a file that the build call made.
func TestCallRunsOneProgram(t *testing.T) {
	ex, err := example.Parse([]byte("-- words --\nw\n-- calls --\n./p\n./q\ncat p\n"))
	if err != nil {
		t.Fatal(err)
	}
	ex.Build = "sh -c 'printf \"#!/bin/sh\\necho made\\n\" > p && chmod 755 p'"
	set := files.Set{{Path: "q", Exec: true, Data: []byte("#!/bin/sh\necho q\n")}}
	steps, err := RunSh(set, ex, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := []Step{{Exit: 0}, {Exit: 0, Output: "made\n"},
		{Exit: 2, Output: "guard Program: ./q is not ./p, the one program of the example\n"},
		{Exit: 2, Output: "guard Program: cat is not ./p, the one program of the example\n"}}
	if len(steps) != len(want) {
		t.Fatalf("steps: %+v", steps)
	}
	for i := range want {
		if steps[i] != want[i] {
			t.Errorf("step %d: %+v, want %+v", i, steps[i], want[i])
		}
	}
	ex2, _ := example.Parse([]byte("-- words --\nw\n-- calls --\n./q\n"))
	steps, err = RunSh(set, ex2, nil)
	if err != nil || len(steps) != 1 || steps[0].Output != "guard Program: ./q is no input and no file that the build call made\n" || steps[0].Exit != 2 {
		t.Errorf("a file of the build: %+v %v", steps, err)
	}
}
