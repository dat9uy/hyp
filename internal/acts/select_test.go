package acts

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/dat9uy/hyp/internal/events"
	"github.com/dat9uy/hyp/internal/gitread"
	"github.com/dat9uy/hyp/internal/logstore"
	"github.com/dat9uy/hyp/internal/tables"
	"github.com/dat9uy/hyp/internal/testutil"
)

func (e *runEnv) selectOpts(tree, actor, role string) SelectOpts {
	return SelectOpts{Dir: e.root, Actor: actor, Role: role, Goal: e.goal, Tree: tree}
}

// metLeaf runs line-1 on a leaf from H0 that prints value, and returns its
// commit and row tree. The leaf also holds a spec.
func (e *runEnv) metLeaf(t *testing.T, value string, withSpec bool) (commit, tree string) {
	t.Helper()
	files := map[string]string{"counter": value + "\n"}
	if withSpec {
		files["goals/"+e.goal+"/specs/spec.md"] = "spec\n"
	} else {
		// a leaf held back by Spec: it adds a rule to the kept model, and
		// the Goal, which has no model, names it in no variant config
		files[heldRuleCfg] = "INVARIANTS\n    HeldRule\n"
	}
	commit = e.child(t, e.base, files)
	if _, err := e.run(commit); err != nil {
		t.Fatal(err)
	}
	tree, err := gitread.RowTree(e.root, commit)
	if err != nil {
		t.Fatal(err)
	}
	return commit, tree
}

// heldRuleCfg is a check config of the kept model that a held-back leaf
// adds, with the rule HeldRule.
const heldRuleCfg = "goals/model/held.cfg"

// namingSpec is a spec folder of Goal g that names HeldRule in a variant
// config and holds a chart: a commit that adds it passes Spec.
func namingSpec(g string) map[string]string {
	return map[string]string{
		"goals/" + g + "/specs/variants/V.cfg": "INVARIANTS\n    HeldRule\n",
		"goals/" + g + "/specs/chart.mmd":      "stateDiagram-v2\n",
	}
}

// twoCandidates runs line-1 on two met leaves from H0 and returns the row
// tree of the second, which holds a spec, and of the first, which holds none.
// The first is run first: a candidate with no spec is held back, so the Goal
// shows no select before the second run, and the run is not refused.
func (e *runEnv) twoCandidates(t *testing.T) (withSpec, noSpec string) {
	t.Helper()
	_, noSpec = e.metLeaf(t, "ok2", false)
	_, withSpec = e.metLeaf(t, "ok", true)
	return withSpec, noSpec
}

func (e *runEnv) selects(t *testing.T) []events.Event {
	t.Helper()
	evs, _ := e.log(t)
	var out []events.Event
	for _, ev := range evs {
		if ev.Type == events.TypeSelect {
			out = append(out, ev)
		}
	}
	return out
}

// shown is the Goal as this clone shows it: replayed, with the select its
// Results show calculated.
func (e *runEnv) shown(t *testing.T) *tables.Goal {
	t.Helper()
	tb, _, err := ReadTables(e.root)
	if err != nil {
		t.Fatal(err)
	}
	g := tb.ByID(e.goal)
	if g == nil {
		t.Fatal("no Goal")
	}
	return g
}

// A lone candidate is selected by the Results that show it: no event holds
// the select, and no act of the runner writes one.
func TestOneCandidateIsSelectedWithNoEvent(t *testing.T) {
	e := newRunEnv(t)
	c, tree := e.metLeaf(t, "ok", true)
	g := e.shown(t)
	if g.State != tables.StateSelected || g.Select == nil || !g.Select.Calculated || g.Select.Commit != c || g.Select.RowTree != tree {
		t.Fatalf("state = %s, select = %+v; want selected on %s", g.State, g.Select, c)
	}
	if n := len(e.selects(t)); n != 0 {
		t.Fatalf("%d select events, want none", n)
	}
	// replay alone, as a clone that lacks the Results reads git, does not
	// show the select
	if r := e.goalRow(t); r.Select != nil {
		t.Fatalf("replay holds a select: %+v", r.Select)
	}
	// the runner selects nothing, and the owner's select is refused by
	// Selected
	_, err := Select(e.selectOpts(tree, "runner-1", "runner"))
	refusedBy(t, err, "Candidate")
	_, err = Select(e.selectOpts(tree, "owner-1", "owner"))
	refusedBy(t, err, "Selected")
	// the runner stops at the select: a run on a second leaf is refused by
	// Selected and records no Result
	c2 := e.child(t, e.base, map[string]string{"counter": "ok2\n", "goals/" + e.goal + "/specs/spec.md": "spec\n"})
	_, err = e.run(c2)
	refusedBy(t, err, "Selected")
	if n := len(e.results(t)); n != 1 {
		t.Fatalf("%d Results, want only the one of C1", n)
	}
	if g := e.shown(t); g.State != tables.StateSelected || g.Select == nil || g.Select.Commit != c {
		t.Fatalf("state = %s, select = %+v, want still selected on %s", g.State, g.Select, c)
	}
}

func TestSelectRefusesNonCandidate(t *testing.T) {
	e := newRunEnv(t)
	okTree, _ := e.twoCandidates(t)
	// a failed leaf is a row of the Goal but not a candidate
	bad := e.child(t, e.base, map[string]string{"counter": "nope\n", "goals/" + e.goal + "/specs/spec.md": "s\n"})
	if _, err := e.run(bad); err != nil {
		t.Fatal(err)
	}
	badTree, _ := gitread.RowTree(e.root, bad)
	_, err := Select(e.selectOpts(badTree, "owner-1", "owner"))
	refusedBy(t, err, "Candidate")
	_, err = Select(e.selectOpts(strings.Repeat("0", 40), "owner-1", "owner"))
	refusedBy(t, err, "Candidate")
	if _, err := Select(e.selectOpts(okTree, "owner-1", "owner")); err != nil {
		t.Fatalf("the candidate itself was refused: %v", err)
	}
}

func TestRunnerCannotSelectAmongTwo(t *testing.T) {
	e := newRunEnv(t)
	t1, _ := e.twoCandidates(t)
	if g := e.shown(t); len(tables.Candidates(g)) != 2 || g.State != tables.StateOpen {
		t.Fatalf("test setup: want two candidates and an open Goal, state %s", g.State)
	}
	_, err := Select(e.selectOpts(t1, "runner-1", "runner"))
	refusedBy(t, err, "Candidate")
	if n := len(e.selects(t)); n != 0 {
		t.Fatalf("%d selects recorded", n)
	}
}

func TestOwnerSelectsAmongTwo(t *testing.T) {
	e := newRunEnv(t)
	t1, _ := e.twoCandidates(t)
	rep, err := Select(e.selectOpts(t1, "owner-1", "owner"))
	if err != nil || rep.RowTree != t1 {
		t.Fatalf("report = %+v, %v", rep, err)
	}
	var p events.Select
	_ = json.Unmarshal(e.selects(t)[0].Payload, &p)
	if p.Role != "owner" {
		t.Fatalf("role = %s", p.Role)
	}
}

func TestOwnerOfOtherGoalRefused(t *testing.T) {
	e := newRunEnv(t)
	tree, _ := e.twoCandidates(t)
	_, err := Select(e.selectOpts(tree, "owner-2", "owner"))
	refusedBy(t, err, "Goal's actor")
	if _, err := Select(e.selectOpts(tree, "owner-1", "owner")); err != nil {
		t.Fatalf("the Goal's own owner was refused: %v", err)
	}
}

// A lone candidate with no spec is not selected: hyp status holds it back
// with the Spec refusal.
func TestUnnamedKeptRuleHoldsTheSelectBack(t *testing.T) {
	e := newRunEnv(t)
	e.metLeaf(t, "ok", false)
	g := e.shown(t)
	if g.State != tables.StateOpen {
		t.Fatalf("state = %s, want open", g.State)
	}
	held := tables.HeldBack(g)
	if len(held) != 1 {
		t.Fatalf("held back = %+v, want one", held)
	}
	refusedBy(t, held[0].Err, "Spec")
}

func TestOtherGoalPathHoldsTheSelectBack(t *testing.T) {
	e := newRunEnvOn(t, map[string]string{"goals/G-OTHER1/note": "m\n"})
	// A Result recorded on a commit whose own change writes a file of
	// another Goal that H0 holds: run would refuse it, so the Result is
	// appended by hand.
	c := e.child(t, e.base, map[string]string{
		"counter": "ok\n", "goals/" + e.goal + "/specs/spec.md": "s\n", "goals/G-OTHER1/note": "n\n",
	})
	tree, _ := gitread.RowTree(e.root, c)
	cur, _ := e.goalRow(t).Current("line-1/a")
	payload, _ := json.Marshal(events.ResultRecord{Role: "runner", Line: "line-1", Commit: c, RowTree: tree,
		Cells: []events.ExampleCell{{Example: "a", Hash: cur.Hash, Probe: "p", Output: "o", Stderr: "e", Verdict: "met"}}})
	if _, err := logstore.Append(e.root, "runner-1", func([]events.Event) (events.Event, error) {
		return events.Event{Type: events.TypeResultRecord, Node: e.goalRow(t).EventID, Payload: payload}, nil
	}); err != nil {
		t.Fatal(err)
	}
	// hyp status reads no git: a Result that carries no read of its commit
	// is held back by Spec until a run records one; run checks Own path on
	// the commit before it records, and the owner's select checks it on git.
	g := e.shown(t)
	held := tables.HeldBack(g)
	if g.State != tables.StateOpen || len(held) != 1 {
		t.Fatalf("state = %s, held back = %+v", g.State, held)
	}
	refusedBy(t, held[0].Err, "Spec")
	_, err := Select(e.selectOpts(tree, "owner-1", "owner"))
	refusedBy(t, err, "Own path")
}

func TestSelectReturnsTheSelectedGoal(t *testing.T) {
	e := newRunEnv(t)
	tree, _ := e.twoCandidates(t)
	rep, err := Select(e.selectOpts(tree, "owner-1", "owner"))
	if err != nil {
		t.Fatal(err)
	}
	// the channel prints the PR body from the Goal as the log holds it now
	g := rep.Selected
	if g == nil || g.Select == nil || g.ID != e.goal || g.Select.Commit != rep.Commit || g.Select.RowTree != tree || rep.RowTree != tree {
		t.Fatalf("report = %+v", rep)
	}
}

func TestSelectWritesNoGitState(t *testing.T) {
	e := newRunEnv(t)
	tree, _ := e.twoCandidates(t)
	before := testutil.Snapshot(t, e.root)
	rep, err := Select(e.selectOpts(tree, "owner-1", "owner"))
	if err != nil || len(e.selects(t)) != 1 || rep.Selected == nil {
		t.Fatalf("select did not record: %v", err)
	}
	if testutil.Snapshot(t, e.root) != before {
		t.Fatal("select changed the repository's git state")
	}
}
