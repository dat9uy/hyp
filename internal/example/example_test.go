package example

import (
	"strings"
	"testing"
)

func TestChecksHold(t *testing.T) {
	c := func(k Kind, s string) Check { return Check{Kind: k, Text: s} }
	tests := []struct {
		name  string
		out   string
		check Check
		holds bool
	}{
		{"see a word", "say hi there\n", c(See, "hi"), true},
		{"see is case sensitive", "HI\n", c(See, "hi"), false},
		{"see beside a comma", "hi, Ann\n", c(See, "hi"), true},
		{"see in a hyphen word", "hi-fi\n", c(See, "hi"), false},
		{"see in an underscore word", "hi_fi\n", c(See, "hi"), false},
		{"see before a digit", "hi2\n", c(See, "hi"), false},
		{"see at the end of a word", "oh-hi\n", c(See, "hi"), false},
		{"see a later whole word", "hi-fi hi\n", c(See, "hi"), true},
		{"see words with a comma", "hi, Ann\n", c(See, "hi, Ann"), true},
		{"see text that ends in no word rune", "hi, Ann\n", c(See, "hi,"), true},
		{"see a letter that is not ASCII", "héllo\n", c(See, "h"), false},
		{"never see in a longer word", "goodbye\n", c(NeverSee, "bye"), true},
		{"never see a word", "good bye\n", c(NeverSee, "bye"), false},
		{"see only the whole output", "hi\nexit 0\n", c(SeeOnly, "hi\nexit 0"), true},
		{"see only with more after", "hi\nbye\nexit 0\n", c(SeeOnly, "hi\nexit 0"), false},
		{"see only with more before", "bye\nhi\nexit 0\n", c(SeeOnly, "hi\nexit 0"), false},
	}
	for _, tc := range tests {
		if got := tc.check.Holds([]byte(tc.out)); got != tc.holds {
			t.Errorf("%s: Holds = %v, want %v", tc.name, got, tc.holds)
		}
	}
}

func TestParseForm(t *testing.T) {
	good := "\n-- words --\nw\n-- input/a/b --\nx\n-- calls --\n./a/b one\n\n./a/b two\n-- see --\nx\n-- never see --\ny\n-- see only --\nx\nexit 0\n"
	ex, err := Parse([]byte(good))
	if err != nil {
		t.Fatal(err)
	}
	if ex.Words != "w\n" || len(ex.Calls) != 2 || len(ex.Inputs) != 1 || ex.Inputs[0].Path != "a/b" || len(ex.Checks) != 3 || ex.Checks[2].Text != "x\nexit 0" {
		t.Fatalf("parsed %+v", ex)
	}
	if _, err := Parse([]byte("-- words --\nw\n-- calls --\n./x\n")); err != nil {
		t.Fatalf("an example with no check: %v", err)
	}
	bad := map[string]string{
		"-- words --\nw\n-- run --\nx\n-- floor: contains --\na\n":                   "has an unknown section run",
		"-- words --\nw\n-- calls --\nx\n-- floor: contains --\na\n":                 "has an unknown section floor: contains",
		"x\n-- words --\nw\n-- calls --\nx\n-- see --\na\n":                          "has text before its first section",
		"-- words --\nw\n-- see --\na\n":                                             "has no calls",
		"-- calls --\nx\n-- see --\na\n":                                             "has no words",
		"-- words --\nw\n-- look --\nx\n-- see --\na\n":                              "has a do or a look, the old form",
		"-- words --\nw\n-- do --\na\n-- calls --\nx\n-- see --\na\n":                "has a do or a look, the old form",
		"-- look --\nx\n-- words --\nw\n-- words --\nv\n":                            "has a do or a look, the old form",
		"-- words --\nw\n-- calls --\nx\n-- calls --\ny\n-- see --\na\n":             "has two calls sections",
		"-- words --\nw\n-- input/../a --\n-- calls --\nx\n-- see --\na\n":           "has a bad input path ../a",
		"-- words --\nw\n-- calls --\nx\n-- see --\na\n-- see --\na\n":               "has the check see a twice",
		"-- words --\nw\n-- calls --\nx\n-- see only --\na\n-- see only --\nb\n":     "has two see only checks that differ",
		"-- words --\nw\n-- calls --\nx\n-- see only --\na\n-- see --\nb\n":          "has a see only that see b does not hold on",
		"-- words --\nw\n-- calls --\nx\n-- see --\nhi, Ann\n-- never see --\nAnn\n": "has see hi, Ann that holds never see Ann",
	}
	for in, want := range bad {
		if _, err := Parse([]byte(in)); err == nil || err.Error() != want {
			t.Errorf("Parse(%q) = %v, want %q", in, err, want)
		}
	}
}

func TestPairLeavesOutWordsAndChecks(t *testing.T) {
	a, _ := Parse([]byte("-- words --\none\n-- calls --\nx\ny\n-- see --\nz\n"))
	b, _ := Parse([]byte("-- words --\ntwo\n-- calls --\nx\ny\n-- see --\nq\n"))
	c, _ := Parse([]byte("-- words --\none\n-- calls --\ny\n-- see --\nz\n"))
	if a.Pair() != b.Pair() || a.Pair() == c.Pair() {
		t.Fatal("the pair hash reads the words or the checks, or misses a call")
	}
	if a.Checks[0].Hash() != c.Checks[0].Hash() || a.Checks[0].Hash() == b.Checks[0].Hash() {
		t.Fatal("the check hash reads more than the check")
	}
	d, _ := Parse([]byte("-- words --\nw\n-- calls --\ny\n-- see --\nonly hi\n"))
	e, _ := Parse([]byte("-- words --\nw\n-- calls --\ny\n-- see only --\nhi\n"))
	if d.Checks[0].Hash() == e.Checks[0].Hash() {
		t.Fatal("a see of \"only hi\" and a see only of \"hi\" get one check hash")
	}
}

func TestSplitCall(t *testing.T) {
	tests := []struct {
		row       string
		env, argv []string
		bad       bool
	}{
		{"cat greeting", nil, []string{"cat", "greeting"}, false},
		{"echo 'a | b' > c", nil, []string{"echo", "a | b", ">", "c"}, false},
		{`HYP_ACTOR=r ./hyp version`, []string{"HYP_ACTOR=r"}, []string{"./hyp", "version"}, false},
		{`echo "a \"b\" $c" d\ e`, nil, []string{"echo", `a "b" $c`, "d e"}, false},
		{`echo ''`, nil, []string{"echo", ""}, false},
		{"echo 'open", nil, nil, true},
		{"A=1", nil, nil, true},
	}
	for _, tc := range tests {
		env, argv, err := SplitCall(tc.row)
		if (err != nil) != tc.bad {
			t.Fatalf("%q: err %v", tc.row, err)
		}
		if tc.bad {
			continue
		}
		if strings.Join(env, "|") != strings.Join(tc.env, "|") || strings.Join(argv, "|") != strings.Join(tc.argv, "|") || len(argv) != len(tc.argv) {
			t.Errorf("%q: env %q argv %q", tc.row, env, argv)
		}
	}
}

func TestParseCalls(t *testing.T) {
	ex, err := Parse([]byte("-- words --\nw\n-- calls --\ncat a\n\necho b\n-- see --\nb\n"))
	if err != nil || len(ex.Calls) != 2 {
		t.Fatalf("calls: %v %+v", err, ex)
	}
	old, _ := Parse([]byte("-- words --\nw\n-- calls --\ncat a\n"))
	p := old.Pair()
	old.Build = "make"
	if old.Pair() == p {
		t.Errorf("a build call leaves the pair hash as it was")
	}
	for _, bad := range []string{
		"-- words --\nw\n-- calls --\ncat a\n-- look --\ncat a\n",
		"-- words --\nw\n-- do --\ntrue\n-- calls --\ncat a\n",
		"-- words --\nw\n-- calls --\necho 'a\n",
		"-- words --\nw\n-- calls --\n\n",
	} {
		if _, err := Parse([]byte(bad)); err == nil {
			t.Errorf("parsed %q", bad)
		}
	}
}

func TestMask(t *testing.T) {
	got := string(Mask([]byte("a abcdef012345 b 0123456789ab abcdef012345 rakip-lusip\n")))
	if got != "a ID1 b ID2 ID1 NAME1\n" {
		t.Errorf("mask: %q", got)
	}
}

func TestPlaces(t *testing.T) {
	got := Places([]byte("a abcdef012345 b 0123456789ab abcdef012345 rakip-lusip\n"))
	want := map[string]string{"ID1": "abcdef012345", "ID2": "0123456789ab", "NAME1": "rakip-lusip"}
	if len(got) != len(want) {
		t.Fatalf("places: %v", got)
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("places %s: %q, want %q", k, got[k], v)
		}
	}
	for w, ok := range map[string]bool{"NAME1": true, "ID12": true, "FILE3": true, "NAME0": false, "NAME": false, "xNAME1": false, "ID1x": false} {
		if IsPlace(w) != ok {
			t.Errorf("IsPlace(%q) = %v", w, !ok)
		}
	}
}
