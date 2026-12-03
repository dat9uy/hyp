package example

import "testing"

// The compare cases come from the v2 compare test, moved to the kernel's
// output rule: an equals floor matches its text plus one newline.
func TestCompareContainsEqualsCeiling(t *testing.T) {
	ex := func(checks ...Check) *Example { return &Example{Checks: checks} }
	floor := func(k Kind, n int, s string) Check { return Check{Kind: k, N: n, Text: s} }
	ceil := func(n int, s string) Check { return Check{Kind: Ceiling, N: n, Text: s} }
	tests := []struct {
		name  string
		out   string
		ex    *Example
		met   bool
		check string
	}{
		{"contains met", "say hi there", ex(floor(Contains, 1, "hi")), true, ""},
		{"contains failed", "say ho there", ex(floor(Contains, 1, "hi")), false, "floor 1: contains hi"},
		{"contains is case sensitive", "HI", ex(floor(Contains, 1, "hi")), false, "floor 1: contains hi"},
		{"equals met", "abc\n", ex(floor(Equals, 1, "abc")), true, ""},
		{"equals failed on extra", "abc \n", ex(floor(Equals, 1, "abc")), false, "floor 1: equals abc"},
		{"every floor must hold", "a", ex(floor(Contains, 1, "a"), floor(Contains, 2, "b")), false, "floor 2: contains b"},
		{"all floors hold", "ab", ex(floor(Contains, 1, "a"), floor(Contains, 2, "b")), true, ""},
		{"ceiling present fails", "ab", ex(floor(Contains, 1, "a"), ceil(1, "b")), false, "ceiling 1: b"},
		{"ceiling absent holds", "a", ex(floor(Contains, 1, "a"), ceil(1, "b")), true, ""},
		{"first check in file order", "x", ex(ceil(1, "x"), floor(Contains, 1, "y")), false, "ceiling 1: x"},
	}
	for _, tc := range tests {
		met, check := Compare([]byte(tc.out), tc.ex)
		if met != tc.met || check != tc.check {
			t.Errorf("%s: Compare = %v %q, want %v %q", tc.name, met, check, tc.met, tc.check)
		}
	}
}

func TestParseForm(t *testing.T) {
	good := "\n-- words --\nw\n-- input/a/b --\nx\n-- run --\ncat a/b\n-- floor: contains --\nx\n-- ceiling --\ny"
	ex, err := Parse([]byte(good))
	if err != nil {
		t.Fatal(err)
	}
	if ex.Words != "w\n" || ex.Run != "cat a/b\n" || len(ex.Inputs) != 1 || ex.Inputs[0].Path != "a/b" || len(ex.Checks) != 2 || ex.Checks[1].Text != "y" {
		t.Fatalf("parsed %+v", ex)
	}
	bad := map[string]string{
		"-- words --\nw\n-- run --\nx\n":                                                   "has no floor",
		"x\n-- words --\nw\n-- run --\nx\n-- floor: contains --\na\n":                      "has text before its first section",
		"-- words --\nw\n-- run --\nx\n-- floor: contains --\na\n-- other --\n":            "has an unknown section other",
		"-- words --\nw\n-- input/../a --\n-- run --\nx\n-- floor: contains --\na\n":       "has a bad input path ../a",
		"-- words --\nw\n-- run --\nx\n-- floor: equals --\na\n-- floor: equals --\nb\n":   "has two equals floors that differ",
		"-- words --\nw\n-- run --\nx\n-- floor: equals --\na\n-- floor: contains --\nb\n": "has an equals floor that lacks floor 2",
		"-- words --\nw\n-- run --\nx\n-- floor: contains --\nab\n-- ceiling --\nb\n":      "has floor 1 that holds ceiling 1",
	}
	for in, want := range bad {
		if _, err := Parse([]byte(in)); err == nil || err.Error() != want {
			t.Errorf("Parse(%q) = %v, want %q", in, err, want)
		}
	}
}
