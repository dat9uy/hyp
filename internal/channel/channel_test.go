package channel

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/dat9uy/hyp/internal/events"
	"github.com/dat9uy/hyp/internal/fault"
	"github.com/dat9uy/hyp/internal/spec"
	"github.com/dat9uy/hyp/internal/tables"
	"github.com/dat9uy/hyp/internal/testutil"
)

func run(t *testing.T, args ...string) (code int, stdout, stderr string) {
	t.Helper()
	var out, errb bytes.Buffer
	code = Run(args, &out, &errb)
	return code, out.String(), errb.String()
}

// setTip points origin/HEAD, the clone's default tip, at HEAD, as a fetch of
// the default branch would: an add with a draft and the place that opens a
// written Goal read it as H0.
func setTip(t *testing.T, dir string) {
	t.Helper()
	c := strings.TrimSpace(testutil.Git(t, dir, "rev-parse", "HEAD"))
	testutil.Git(t, dir, "update-ref", "refs/remotes/origin/main", c)
	testutil.Git(t, dir, "symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/origin/main")
}

// homeOfItsOwn gives the test a home folder of its own, so it sees only the
// traces it writes: hyp status warns of every gone clone whose trace holds a
// Goal in work.
func homeOfItsOwn(t *testing.T) {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
}

func inRepo(t *testing.T) *testutil.Repo {
	t.Helper()
	homeOfItsOwn(t)
	r := testutil.NewRepo(t)
	r.Commit(t, map[string]string{"main.go": "package main"})
	setTip(t, r.Dir)
	t.Chdir(r.Dir)
	t.Setenv("HYP_ACTOR", "owner-1")
	t.Setenv("HYP_ROLE", "owner")
	return r
}

func TestVersionLine(t *testing.T) {
	code, out, _ := run(t, "version")
	if code != 0 || !strings.HasPrefix(out, "hyp 0.2.0-dev (events v2)") {
		t.Fatalf("code %d, stdout %q", code, out)
	}
}

func TestUnknownCommandExit2(t *testing.T) {
	code, out, errs := run(t, "frobnicate")
	if code != 2 || out != "" || !strings.Contains(errs, "usage: hyp") {
		t.Fatalf("code %d, stdout %q, stderr %q", code, out, errs)
	}
	if code, _, _ := run(t); code != 2 {
		t.Fatalf("no command: code %d, want 2", code)
	}
	if code, _, _ := run(t, "add"); code != 2 {
		t.Fatalf("add alone: code %d, want 2", code)
	}
}

func TestHelpExit0(t *testing.T) {
	code, out, _ := run(t, "help")
	if code != 0 || !strings.Contains(out, "add goal") {
		t.Fatalf("code %d, stdout %q", code, out)
	}
}

func TestAddGoalRecordsExit0(t *testing.T) {
	r := inRepo(t)
	before := testutil.Snapshot(t, r.Dir)
	code, out, errs := run(t, "add", "goal", "--words", "Find it.",
		"--line", "gap:it fails: with a colon", "--line", "guard:it holds")
	if code != 0 || !strings.Contains(out, "G-") || !strings.Contains(out, "line-1 gap: it fails: with a colon") {
		t.Fatalf("code %d, stdout %q, stderr %q", code, out, errs)
	}
	if testutil.Snapshot(t, r.Dir) != before {
		t.Fatal("add goal changed the repository's git state")
	}
}

func TestAddGoalRefusalExit1(t *testing.T) {
	inRepo(t)
	code, _, errs := run(t, "add", "goal", "--words", "w", "--line", "guard:it holds")
	if code != 1 || !strings.Contains(errs, "Whole lines") {
		t.Fatalf("code %d, stderr %q", code, errs)
	}
}

func TestAddGoalReplaceForm(t *testing.T) {
	inRepo(t)
	_, out, _ := run(t, "add", "goal", "--words", "w", "--line", "gap:a")
	id := strings.Fields(out)[1]
	code, out, errs := run(t, "add", "goal", id, "--words", "new", "--line", "gap:a", "--line", "gap:b")
	if code != 0 || !strings.Contains(out, id) || !strings.Contains(out, "replaced") {
		t.Fatalf("code %d, stdout %q, stderr %q", code, out, errs)
	}
}

func TestWriteWithoutActorExit2(t *testing.T) {
	inRepo(t)
	t.Setenv("HYP_ACTOR", "")
	code, _, errs := run(t, "add", "goal", "--words", "w", "--line", "gap:a")
	if code != 2 || !strings.Contains(errs, "actor") {
		t.Fatalf("code %d, stderr %q", code, errs)
	}
	t.Setenv("HYP_ACTOR", "owner-1")
	t.Setenv("HYP_ROLE", "")
	if code, _, errs := run(t, "add", "goal", "--words", "w", "--line", "gap:a"); code != 2 || !strings.Contains(errs, "role") {
		t.Fatalf("no role: code %d, stderr %q", code, errs)
	}
	// the flag beats the environment
	t.Setenv("HYP_ROLE", "king")
	if code, _, _ := run(t, "add", "goal", "--words", "w", "--line", "gap:a", "--role", "owner"); code != 0 {
		t.Fatalf("--role owner: code %d", code)
	}
}

func TestAddGoalBadArgumentsExit2(t *testing.T) {
	inRepo(t)
	for _, args := range [][]string{
		{"add", "goal", "--line", "gap:a"},                                   // no --words
		{"add", "goal", "--words", "w", "--line", "maybe:a"},                 // kind
		{"add", "goal", "--words", "w", "--line", "nocolon"},                 // no kind
		{"add", "goal", "--base", "HEAD", "--words", "w", "--line", "gap:a"}, // no such flag: H0 is the default tip
		{"add", "goal", "--words", "w", "--line", "gap:a", "--bogus"},        // unknown flag
		{"add", "goal", "a", "b", "--words", "w", "--line", "gap:a"},         // two positionals
		{"add", "goal", "--words", "w", "--line", "gap:a", "--why", strings.Repeat("x", 601)},
	} {
		if code, _, errs := run(t, args...); code != 2 {
			t.Errorf("%v: code %d, stderr %q; want 2", args, code, errs)
		}
	}
}

func TestOutsideRepoExit3(t *testing.T) {
	t.Setenv("GIT_CEILING_DIRECTORIES", t.TempDir())
	t.Chdir(t.TempDir())
	t.Setenv("HYP_ACTOR", "owner-1")
	t.Setenv("HYP_ROLE", "owner")
	if code, _, errs := run(t, "add", "goal", "--words", "w", "--line", "gap:a"); code != 3 {
		t.Fatalf("code %d, stderr %q; want 3", code, errs)
	}
}

func TestV1CommandGone(t *testing.T) {
	for _, c := range []string{"sandbox", "init", "signals", "events"} {
		if code, _, _ := run(t, c); code != 2 {
			t.Errorf("hyp %s: code %d, want 2", c, code)
		}
	}
}

func TestCommandsAreSorted(t *testing.T) {
	got := Commands()
	if !slices.Equal(got, []string{"add", "close", "draft", "finding", "help", "land", "model", "open", "place", "prune", "run", "select", "show", "spec", "status", "try", "unselect", "version"}) {
		t.Fatalf("Commands = %v", got)
	}
}

const fixtureProbe = `#!/bin/sh
o=$(mktemp); sh -c "$HYP_RUN" >"$o"; c=$?; cat "$o"; [ -s "$o" ] && [ -n "$(tail -c1 "$o")" ] && echo; rm -f "$o"; echo "exit $c"
`

// goalWithExample adds a one-line gap Goal as the owner, commits an example
// folder for line-1/a whose floor fails on H0, and switches to the grill. It
// returns the Goal id.
func goalWithExample(t *testing.T, r *testutil.Repo, commit bool) string {
	t.Helper()
	_, out, errs := run(t, "add", "goal", "--words", "w", "--line", "gap:it fails")
	fields := strings.Fields(out)
	if len(fields) < 2 {
		t.Fatalf("add goal printed %q, %q", out, errs)
	}
	goal := fields[1]
	dir := filepath.Join("goals", goal, "line-1", "a")
	if err := os.MkdirAll(filepath.Join(r.Dir, dir), 0o755); err != nil {
		t.Fatal(err)
	}
	txtar := "-- words --\nw\n-- run --\necho hi\n-- floor: contains --\nnope\n"
	if err := os.WriteFile(filepath.Join(r.Dir, dir, "example.txtar"), []byte(txtar), 0o644); err != nil {
		t.Fatal(err)
	}
	r.WriteExec(t, filepath.Join(dir, "probe", "run"), fixtureProbe)
	if commit {
		testutil.Git(t, r.Dir, "add", "-A")
		testutil.Git(t, r.Dir, "commit", "-q", "-m", "example")
	}
	t.Setenv("HYP_ACTOR", "owner-1")
	t.Setenv("HYP_ROLE", "owner")
	return goal
}

func TestPlaceRecordsExit0(t *testing.T) {
	r := inRepo(t)
	goal := goalWithExample(t, r, true)
	before := testutil.Snapshot(t, r.Dir)
	code, out, errs := run(t, "place", goal)
	if code != 0 || !strings.Contains(out, "placed "+goal+": 1 example\nline-1/a @1  hash: ") || !strings.Contains(out, "H0: failed (exit 0)") || !strings.Contains(out, goal+" is open") {
		t.Fatalf("code %d, stdout %q, stderr %q", code, out, errs)
	}
	if testutil.Snapshot(t, r.Dir) != before {
		t.Fatal("place changed the repository's git state")
	}
}

func TestPlaceFlagsMayFollowThePositionals(t *testing.T) {
	r := inRepo(t)
	goal := goalWithExample(t, r, true)
	t.Setenv("HYP_ROLE", "runner")
	code, out, errs := run(t, "place", goal, "--role", "owner", "--why", "first")
	if code != 0 {
		t.Fatalf("code %d, stdout %q, stderr %q", code, out, errs)
	}
}

func TestPlaceRefusalExit1(t *testing.T) {
	r := inRepo(t)
	goal := goalWithExample(t, r, false)
	code, out, errs := run(t, "place", goal)
	if code != 1 || !strings.HasPrefix(out, goal+"  written  runs: 0 of 3 used\n") || !strings.Contains(errs, "Committed") {
		t.Fatalf("code %d, stdout %q, stderr %q; want the refusal on stderr and the state block on stdout", code, out, errs)
	}
	t.Setenv("HYP_ROLE", "runner")
	if code, _, errs := run(t, "place", goal); code != 1 || !strings.Contains(errs, "Owner places") {
		t.Fatalf("runner: code %d, stderr %q", code, errs)
	}
}

func TestPlaceBadArgumentsExit2(t *testing.T) {
	r := inRepo(t)
	goal := goalWithExample(t, r, true)
	for _, args := range [][]string{
		{"place"},
		{"place", goal, "line-1/a"}, // the old form, one example per place
		{"place", goal, "line-1"},
		{"place", "G-NOPE00"},
		{"place", goal, "--bogus"},
		{"place", goal, "--why", strings.Repeat("x", 601)},
	} {
		if code, _, errs := run(t, args...); code != 2 {
			t.Errorf("%v: code %d, stderr %q; want 2", args, code, errs)
		}
	}
	t.Setenv("HYP_ROLE", "")
	if code, _, errs := run(t, "place", goal); code != 2 || !strings.Contains(errs, "role") {
		t.Fatalf("no role: code %d, stderr %q", code, errs)
	}
}

// The trace of a clone with no Goal holds no store to refuse from: an
// unknown Goal is a bad argument.
func TestPlaceUnknownGoalExit2(t *testing.T) {
	inRepo(t)
	t.Setenv("HYP_ROLE", "owner")
	if code, _, errs := run(t, "place", "G-AAAAAA"); code != 2 || !strings.Contains(errs, "no Goal G-AAAAAA") {
		t.Fatalf("code %d, stderr %q", code, errs)
	}
}

func TestPlaceProbeFailureExit3(t *testing.T) {
	r := inRepo(t)
	goal := goalWithExample(t, r, false)
	r.WriteExec(t, filepath.Join("goals", goal, "line-1", "a", "probe", "run"), "#!/bin/sh\nexit 7\n")
	testutil.Git(t, r.Dir, "add", "-A")
	testutil.Git(t, r.Dir, "commit", "-q", "-m", "example")
	if code, _, errs := run(t, "place", goal); code != 3 {
		t.Fatalf("code %d, stderr %q; want 3", code, errs)
	}
}

// placed adds a Goal with a placed example and returns its id and a new commit
// on top of it, ready for run.
func placed(t *testing.T) (r *testutil.Repo, goal, commit string) {
	t.Helper()
	r = inRepo(t)
	goal = goalWithExample(t, r, true)
	if code, out, errs := run(t, "place", goal); code != 0 {
		t.Fatalf("place: code %d, stdout %q, stderr %q", code, out, errs)
	}
	commit = r.Commit(t, map[string]string{"x.go": "package x"})
	t.Setenv("HYP_ACTOR", "runner-1")
	t.Setenv("HYP_ROLE", "runner")
	return r, goal, commit
}

func TestRunRecordsExit0(t *testing.T) {
	r, goal, commit := placed(t)
	before := testutil.Snapshot(t, r.Dir)
	code, out, errs := run(t, "run", commit, goal+"/line-1")
	if code != 0 || !strings.Contains(out, "line-1/a") || !strings.Contains(out, "failed") || !strings.Contains(out, "runs: 1 of 3 used\n") {
		t.Fatalf("code %d, stdout %q, stderr %q", code, out, errs)
	}
	if testutil.Snapshot(t, r.Dir) != before {
		t.Fatal("run changed the repository's git state")
	}
}

func TestRunFlagsMayFollowThePositionals(t *testing.T) {
	_, goal, commit := placed(t)
	t.Setenv("HYP_ROLE", "")
	if code, out, errs := run(t, "run", commit, goal+"/line-1", "--role", "runner", "--why", "first"); code != 0 {
		t.Fatalf("code %d, stdout %q, stderr %q", code, out, errs)
	}
}

func TestRunRefusalExit1(t *testing.T) {
	_, goal, _ := placed(t)
	code, out, errs := run(t, "run", "no-such-commit", goal+"/line-1")
	if code != 1 || !strings.HasPrefix(out, goal+"  open  runs: 0 of 3 used\n") || !strings.Contains(errs, "Bytes") {
		t.Fatalf("code %d, stdout %q, stderr %q", code, out, errs)
	}
}

func TestRunBadArgumentsExit2(t *testing.T) {
	_, goal, commit := placed(t)
	for _, args := range [][]string{
		{"run"},
		{"run", commit},
		{"run", commit, goal + "/line-1", "extra"},
		{"run", commit, goal},
		{"run", commit, "G-NOPE00/line-1"},
		{"run", commit, goal + "/line-9"},
		{"run", commit, goal + "/line-1", "--bogus"},
		{"run", commit, goal + "/line-1", "--why", strings.Repeat("x", 601)},
	} {
		if code, _, errs := run(t, args...); code != 2 {
			t.Errorf("%v: code %d, stderr %q; want 2", args, code, errs)
		}
	}
}

func TestRunUnknownGoalExit2(t *testing.T) {
	inRepo(t)
	t.Setenv("HYP_ROLE", "runner")
	if code, _, errs := run(t, "run", "HEAD", "G-AAAAAA/line-1"); code != 2 || !strings.Contains(errs, "no Goal G-AAAAAA") {
		t.Fatalf("code %d, stderr %q", code, errs)
	}
}

// TestHelpAndSpecShareEachEntry: hyp help prints each command's help block
// from its entry, and hyp spec prints each command's usage line from the same
// entry, and each exit code its entry gives.
func TestHelpAndSpecShareEachEntry(t *testing.T) {
	_, help, _ := run(t, "help")
	code, out, _ := run(t, "spec")
	if code != 0 {
		t.Fatalf("hyp spec: code %d", code)
	}
	for _, c := range spec.Commands {
		if !strings.Contains(help, c.Help) {
			t.Errorf("hyp help lacks the block of %s", c.Name)
		}
		if !strings.Contains(out, "  "+c.Name+"  usage: "+c.Usage()+"  ") {
			t.Errorf("hyp spec lacks the usage of %s: %s", c.Name, c.Usage())
		}
	}
	for _, e := range spec.Exits {
		if !strings.Contains(out, fmt.Sprintf("  exit %d  %s: ", e.Code, e.Name)) {
			t.Errorf("hyp spec lacks exit %d", e.Code)
		}
	}
	for _, k := range events.Kinds {
		if !strings.Contains(out, "  stored in "+k.Home()+"  ") || !strings.Contains(out, "  "+k.Type+"  changes a Goal's state: ") {
			t.Errorf("hyp spec lacks where %s is stored", k.Type)
		}
	}
	if code, _, _ := run(t, "spec", "extra"); code != 2 {
		t.Errorf("hyp spec extra: code %d, want 2", code)
	}
}

// TestSpecPrintsEachGuardFromItsEntry: hyp spec prints each guard's line from
// its entry, with yes or no from the replay entries and the entry's words
// after it; every code of an entry has words in the channel; and a guard
// replay does not check says why.
func TestSpecPrintsEachGuardFromItsEntry(t *testing.T) {
	_, out, _ := run(t, "spec")
	for _, g := range spec.Guards {
		name := string(g.Name)
		if g.Name == fault.NoGuard {
			name = "(no guard)"
		}
		word := "no"
		if tables.ChecksAtReplay(g.Name) {
			word = "yes"
		} else if g.ReplayWhy == "" {
			t.Errorf("guard %q is not checked at replay, and its entry does not say why", name)
		}
		if want := "  " + name + "  rule: " + g.Rule + "  checked at replay: " + word + g.ReplayWhy + "  codes: "; !strings.Contains(out, want) {
			t.Errorf("hyp spec lacks %q", want)
		}
		for _, c := range g.Codes {
			if _, ok := words[c]; !ok && !shaped[c] {
				t.Errorf("guard %q names code %s, which has no words in the channel", name, c)
			}
		}
	}
	if !shaped[fault.SetNotPlaced] {
		t.Errorf("%s has no words in the channel", fault.SetNotPlaced)
	}
}

// TestSpecPrintsOneGoalFirst: hyp spec prints its head, then the states with
// their beliefs, before any event kind, and has no part for rules of two
// Goals: no rule reads a second Goal.
func TestSpecPrintsOneGoalFirst(t *testing.T) {
	_, out, _ := run(t, "spec")
	events, guards := strings.Index(out, "\nevents:"), strings.Index(out, "\nguards:")
	if events < 0 || guards < 0 {
		t.Fatalf("hyp spec lacks a part")
	}
	if strings.Contains(out, "rules of two Goals") || strings.Contains(out, "exception to:") {
		t.Fatalf("hyp spec prints a rule of two Goals")
	}
	for _, h := range spec.Head {
		if i := strings.Index(out, "  "+h.Text+"  rests on: "+strings.Join(h.States, ", ")+"\n"); i < 0 || i > events {
			t.Errorf("hyp spec does not print before the events the head sentence %q", h.Text)
		}
	}
	for _, s := range spec.States {
		if i := strings.Index(out, "  "+s.Name+"  belief: "+s.Belief+"\n"); i < 0 || i > events {
			t.Errorf("hyp spec does not print before the events the belief of %s", s.Name)
		}
	}
}
