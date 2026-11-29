package acts

import (
	"slices"
	"testing"
)

func TestRunCommands(t *testing.T) {
	cases := []struct {
		run  string
		want []string
	}{
		{"toy list\n", []string{"toy list"}},
		{"hyp finding add --fact 'a; b' 2>&1; echo \"exit: $?\"; hyp finding list",
			[]string{"hyp finding add --fact 'a; b' 2>&1", "echo \"exit: $?\"", "hyp finding list"}},
		{"# a comment\ntoy add && toy list || toy fold | cat &\n\n",
			[]string{"toy add", "toy list", "toy fold", "cat"}},
		{"", nil},
	}
	for _, c := range cases {
		if got := RunCommands(c.run); !slices.Equal(got, c.want) {
			t.Errorf("RunCommands(%q) = %q, want %q", c.run, got, c.want)
		}
	}
}

func TestCommandWords(t *testing.T) {
	got := commandWords(`HYP_ACTOR=a hyp finding add --fact 'two words' "x"`)
	want := []string{"hyp", "finding", "add", "--fact", "two words", "x"}
	if !slices.Equal(got, want) {
		t.Errorf("commandWords = %q, want %q", got, want)
	}
}

func TestWalkOnOwnBuild(t *testing.T) {
	steps := []keptStep{{name: "SpecRead", words: []string{"hyp", "spec"}}}
	cases := []struct{ run, want string }{
		{"hyp spec", "SpecRead"},
		{"go run ./cmd/hyp spec", "SpecRead"},
		{"go run -race ./cmd/hyp/ spec --x", "SpecRead"},
		{"bin/hyp spec", "SpecRead"},
		{"\"$work/bin/hyp\" spec", "SpecRead"},
		{"echo hyp spec", ""},
		{"go run ./cmd/hyp", ""},
		{"go run example.com/hyp spec", ""},
		{"bin/hyp status", ""},
		{"go run . spec", ""},
	}
	for _, c := range cases {
		w := walkOn(steps, "", c.run)
		if len(w.Steps) != 1 || w.Steps[0].Step != c.want {
			t.Errorf("walkOn(%q) = %+v, want step %q", c.run, w.Steps, c.want)
		}
	}
}

func TestWalkOnModuleRoot(t *testing.T) {
	steps := []keptStep{{name: "SpecRead", words: []string{"hyp", "spec"}}}
	cases := []struct{ module, run, want string }{
		{"example.com/hyp", "go run . spec", "SpecRead"},
		{"example.com/hyp", "go run ./ spec", "SpecRead"},
		{"example.com/hyp", "go run example.com/hyp spec", "SpecRead"},
		{"example.com/hyp/v2", "go run . spec", "SpecRead"},
		{"github.com/dat9uy/hyp", "go run ./cmd/hyp spec", "SpecRead"},
		{"example.com/other", "go run . spec", ""},
		{"example.com/other", "go run example.com/hyp spec", ""},
	}
	for _, c := range cases {
		w := walkOn(steps, c.module, c.run)
		if len(w.Steps) != 1 || w.Steps[0].Step != c.want {
			t.Errorf("walkOn(%q, %q) = %+v, want step %q", c.module, c.run, w.Steps, c.want)
		}
	}
}

func TestModulePath(t *testing.T) {
	for in, want := range map[string]string{
		"module example.com/hyp\n\ngo 1.22\n":   "example.com/hyp",
		"// x\nmodule \"example.com/q\" // c\n": "example.com/q",
		"go 1.22\n":                             "",
	} {
		if got := modulePath(in); got != want {
			t.Errorf("modulePath(%q) = %q, want %q", in, got, want)
		}
	}
}
