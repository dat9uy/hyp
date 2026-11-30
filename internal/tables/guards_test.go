package tables

import (
	"encoding/json"
	"testing"

	"github.com/dat9uy/hyp/internal/events"
	"github.com/dat9uy/hyp/internal/fault"
	"github.com/dat9uy/hyp/internal/gitread"
	"github.com/dat9uy/hyp/internal/testutil"
)

func refusedWith(t *testing.T, err error, guard string) {
	t.Helper()
	if err == nil || fault.KindOf(err) != fault.Refusal || string(fault.GuardOf(err)) != guard {
		t.Fatalf("err = %v, want a %s refusal", err, guard)
	}
}

// openGoal is an open Goal on the abstract commit "c" and H0 row tree "t",
// with line-1/a placed under hashA and failing on H0, followed by evs.
func openGoal(t *testing.T, evs ...events.Event) (Tables, *Goal) {
	t.Helper()
	all := append([]events.Event{goalAdd(t, id1, "", "w", gap), placeEv(t, idP1, "line-1", "a", hashA, "failed")}, evs...)
	tb := Replay(all)
	if len(tb.RefusedAtReplay) != 0 {
		t.Fatalf("refused at replay: %+v", tb.RefusedAtReplay)
	}
	g := tb.Goals[id1]
	if g.State != StateOpen {
		t.Fatalf("test setup: Goal is %s, want open", g.State)
	}
	return tb, g
}

func run(t *testing.T, tree, verdict string) events.Event {
	t.Helper()
	return result(t, id1, "line-1", "commit-"+tree, tree, cell(hashA, verdict))
}

func TestGuardOpenSkipsH0(t *testing.T) {
	// line-2 has no placed example, so the Goal is written.
	tb := Replay([]events.Event{goalAdd(t, id1, "", "w", gap, guard), placeEv(t, idP1, "line-1", "a", hashA, "failed")})
	g := tb.Goals[id1]
	if g.State != StateWritten {
		t.Fatalf("test setup: Goal is %s, want written", g.State)
	}
	if err := GuardOpen(g, "t", "line-1"); err != nil {
		t.Fatalf("a run on H0 with a placed example was refused: %v", err)
	}
	refusedWith(t, GuardOpen(g, "other", "line-1"), "Open")
	refusedWith(t, GuardOpen(g, "t", "line-2"), "Open") // nothing to run, even on H0
	_, open := openGoal(t)
	if err := GuardOpen(open, "other", "line-1"); err != nil {
		t.Fatalf("an open Goal refused a run: %v", err)
	}
}

type fakeAnc struct {
	has  map[string]bool
	desc map[[2]string]bool // [a, b]: a is an ancestor of b
}

func (f fakeAnc) HasCommit(c string) (bool, error) { return f.has[c], nil }

func (f fakeAnc) IsAncestor(a, b string) (bool, error) {
	if !f.has[a] || !f.has[b] {
		return false, fault.EnvFault(fault.Code("missing"))
	}
	return a == b || f.desc[[2]string{a, b}], nil
}

func TestGuardBytesMissingCommit(t *testing.T) {
	anc := fakeAnc{has: map[string]bool{"c1": true}}
	if err := GuardBytes(anc, "c1"); err != nil {
		t.Fatalf("a commit this clone holds was refused: %v", err)
	}
	refusedWith(t, GuardBytes(anc, "c2"), "Bytes")
}

func TestGuardStableRefusesDifferingVerdict(t *testing.T) {
	_, g := openGoal(t, run(t, "t1", "met"))
	same := []events.ExampleCell{cell(hashA, "met")}
	if err := GuardStable(g, "line-1", "t1", same); err != nil {
		t.Fatalf("a repeat with the same verdict was refused: %v", err)
	}
	refusedWith(t, GuardStable(g, "line-1", "t1", []events.ExampleCell{cell(hashA, "failed")}), "Stable")
	// A tree with no cell yet has nothing to differ from.
	if err := GuardStable(g, "line-1", "t2", []events.ExampleCell{cell(hashA, "failed")}); err != nil {
		t.Fatalf("a first run was refused: %v", err)
	}
}

func TestGuardStableCountsPlacementCellOnH0(t *testing.T) {
	_, g := openGoal(t) // the placement's H0 cell: failed on tree "t"
	if err := GuardStable(g, "line-1", "t", []events.ExampleCell{cell(hashA, "failed")}); err != nil {
		t.Fatalf("a repeat on H0 with the same verdict was refused: %v", err)
	}
	refusedWith(t, GuardStable(g, "line-1", "t", []events.ExampleCell{cell(hashA, "met")}), "Stable")
}

func TestGuardBudgetRefusesFourthTree(t *testing.T) {
	_, g := openGoal(t, run(t, "t1", "met"), run(t, "t2", "met"))
	if err := GuardBudget(g, "t3"); err != nil {
		t.Fatalf("the third tree was refused: %v", err)
	}
	_, g = openGoal(t, run(t, "t1", "met"), run(t, "t2", "met"), run(t, "t3", "met"))
	if n := RunsUsed(g); n != 3 {
		t.Fatalf("RunsUsed = %d, want 3", n)
	}
	if err := GuardBudget(g, "t2"); err != nil {
		t.Fatalf("a tree already counted was refused: %v", err)
	}
	refusedWith(t, GuardBudget(g, "t4"), "Budget")
}

func TestGuardBudgetIgnoresH0(t *testing.T) {
	_, g := openGoal(t, run(t, "t", "failed"), run(t, "t1", "met"), run(t, "t", "failed"))
	if n := RunsUsed(g); n != 1 {
		t.Fatalf("RunsUsed = %d, want 1: H0's tree never counts", n)
	}
	_, g = openGoal(t, run(t, "t1", "met"), run(t, "t2", "met"), run(t, "t3", "met"))
	if err := GuardBudget(g, "t"); err != nil {
		t.Fatalf("a run on H0 was refused by Budget: %v", err)
	}
}

func TestGuardBudgetResetsOnChangedExample(t *testing.T) {
	_, g := openGoal(t, run(t, "t1", "met"), run(t, "t2", "met"), run(t, "t3", "met"),
		placeEv(t, idP2, "line-1", "b", hashB, "failed"))
	if n := RunsUsed(g); n != 0 {
		t.Fatalf("RunsUsed = %d after a new example key, want 0", n)
	}
	if err := GuardBudget(g, "t4"); err != nil {
		t.Fatalf("a fourth tree after the boundary was refused: %v", err)
	}
}

func TestGuardBudgetCountsOldTreeRerunAfterBoundary(t *testing.T) {
	_, g := openGoal(t, run(t, "t1", "met"), placeEv(t, idP2, "line-1", "b", hashB, "failed"))
	if n := RunsUsed(g); n != 0 {
		t.Fatalf("RunsUsed = %d right after the boundary, want 0", n)
	}
	_, g = openGoal(t, run(t, "t1", "met"), placeEv(t, idP2, "line-1", "b", hashB, "failed"), run(t, "t1", "met"))
	if n := RunsUsed(g); n != 1 {
		t.Fatalf("RunsUsed = %d after t1 ran again, want 1: it is run against the new evidence", n)
	}
}

func TestGuardBudgetSkipsStableRefusal(t *testing.T) {
	refused := resultRefused(t, id1, "line-1", "commit-t3", "t3", "Stable", cell(hashA, "failed"))
	_, g := openGoal(t, run(t, "t1", "met"), run(t, "t2", "met"), refused)
	if n := RunsUsed(g); n != 2 {
		t.Fatalf("RunsUsed = %d, want 2: a Result refused by Stable counts nothing", n)
	}
	if err := GuardBudget(g, "t4"); err != nil {
		t.Fatalf("a third counted tree was refused: %v", err)
	}
}

func TestGuardOwnPathRefusesOtherGoal(t *testing.T) {
	g := &Goal{ID: "G-NXHHVA"}
	own := []gitread.OwnPath{{Path: "goals/G-NXHHVA/line-1/a/example.txtar"}, {Path: "goals/model/m.tla"}}
	if err := GuardOwnPath(g, own, false); err != nil {
		t.Fatalf("the Goal's own folder was refused: %v", err)
	}
	err := GuardOwnPath(g, append(own, gitread.OwnPath{Path: "goals/G-OTHER00/line-1/a/probe/run"}), false)
	refusedWith(t, err, "Own path")
	if !testutil.Mentions(err, "goals/G-OTHER00/line-1/a/probe/run") || !testutil.Mentions(err, "other-goal-path") {
		t.Fatalf("err = %v, want the path of another Goal", err)
	}
	// a file the commit lacks is no write, and a file H0 lacks, such as the
	// record of another Goal that newer default code brings, is no change of
	// H0's
	for _, c := range []gitread.OwnPath{{Path: "goals/G-OTHER00/specs/s", Deleted: true}, {Path: "goals/G-OTHER00/events/o/x.json", Added: true}} {
		if err := GuardOwnPath(g, []gitread.OwnPath{c}, false); err != nil {
			t.Fatalf("%+v was refused: %v", c, err)
		}
	}
	// at the land the commit holds no newer default code, so a file H0 lacks
	// outside the Goal's folder is the Goal's own write of a folder of no Goal
	err = GuardOwnPath(g, []gitread.OwnPath{{Path: "goals/G-OTHER00/x.txt", Added: true}}, true)
	refusedWith(t, err, "Own path")
	if !testutil.Mentions(err, "goals/G-OTHER00/x.txt") || !testutil.Mentions(err, "added-goal-path") {
		t.Fatalf("err = %v, want the added path at the land", err)
	}
	if err := GuardOwnPath(g, append(own, gitread.OwnPath{Path: "goals/G-NXHHVA/record.txt", Added: true}), true); err != nil {
		t.Fatalf("the Goal's own new file was refused at the land: %v", err)
	}
}

func TestGuardBudgetIgnoresAnEarlierH0(t *testing.T) {
	// line-2 has no example, so the Goal stays written and a Draft replace may
	// move its base from tree "t" to tree "n".
	p, err := json.Marshal(events.GoalAdd{Role: "owner", Words: "w", Base: "c2", BaseTree: "n", Budget: 3, Lines: []events.Line{gap}})
	if err != nil {
		t.Fatal(err)
	}
	replace := events.Event{V: 2, ID: "01M661QG800000000000REPLAC", Actor: "a", Type: events.TypeGoalAdd, Node: id1, Payload: p}
	tb := Replay([]events.Event{
		goalAdd(t, id1, "", "w", gap, guard),
		placeEv(t, idP1, "line-1", "a", hashA, "failed"),
		run(t, "t", "failed"), // a run on H0 when it ran
		replace,
	})
	if len(tb.RefusedAtReplay) != 0 {
		t.Fatalf("refused at replay: %+v", tb.RefusedAtReplay)
	}
	if n := RunsUsed(tb.Goals[id1]); n != 0 {
		t.Fatalf("RunsUsed = %d, want 0: a tree that was H0 when it ran never counts", n)
	}
}
