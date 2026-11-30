package acts

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dat9uy/hyp/internal/fault"
	"github.com/dat9uy/hyp/internal/tables"
	"github.com/dat9uy/hyp/internal/testutil"
)

// newerTip commits files on H0 as the default branch's next commit, moves
// the default tip there, as a fetch would, and returns it.
func (e *runEnv) newerTip(t *testing.T, files map[string]string) string {
	t.Helper()
	tip := e.child(t, e.base, files)
	setTip(e.root, tip)
	return tip
}

// A land on a tip newer than H0 runs every example there: when each gives
// the verdict its line needs and the build merges cleanly, the Goal lands,
// and its record is written into the worktree, uncommitted.
func TestLandOnANewerTipThatAgrees(t *testing.T) {
	e := newRunEnv(t)
	commit, _ := e.selected(t)
	e.newerTip(t, map[string]string{"other.go": "package other\n"})
	e.checkout(t, commit)
	before := testutil.Snapshot(t, e.root)
	rep, err := Land(e.landOpts("owner-1", "owner"))
	if err != nil {
		t.Fatal(err)
	}
	if rep.Commit != commit || rep.Record != "goals/"+e.goal {
		t.Fatalf("report = %+v", rep)
	}
	if testutil.Snapshot(t, e.root) != before {
		t.Fatal("the land changed the repository's git state")
	}
	g := e.goalRow(t)
	if g.State != tables.StateEnded || g.Land == nil {
		t.Fatalf("state = %s", g.State)
	}
	if _, err := os.Stat(filepath.Join(e.root, "goals", e.goal, "line-1", "a", "example.txtar")); err != nil {
		t.Fatalf("the record lacks the example: %v", err)
	}
	evs, _ := filepath.Glob(filepath.Join(e.root, "goals", e.goal, "events", "*", "*.json"))
	if len(evs) < 3 { // the add, the place and the land
		t.Fatalf("the record holds %d events, want the add, the place and the land", len(evs))
	}
}

// A build that conflicts with the newer tip is refused: the land records the
// stop land refused, exit 1, and the owner may open the Goal again on the
// tip, which is H0 from then on with the budget new.
func TestLandRefusedByAConflictThenOpenAgain(t *testing.T) {
	e := newRunEnv(t)
	commit, _ := e.selected(t)
	tip := e.newerTip(t, map[string]string{"counter": "two\n"})
	e.checkout(t, commit)
	_, err := Land(e.landOpts("owner-1", "owner"))
	refusedBy(t, err, "Default tip")
	if fault.CodeOf(err) != fault.LandRefused || !testutil.Mentions(err, "counter") {
		t.Fatalf("err = %v, want the land refused naming the conflict on counter", err)
	}
	if len(e.lands(t)) != 0 {
		t.Fatal("a refused land recorded a land")
	}
	for _, p := range []string{"events", "line-1"} {
		if _, err := os.Stat(filepath.Join(e.root, "goals", e.goal, p)); !os.IsNotExist(err) {
			t.Fatalf("a refused land wrote the record's %s: %v", p, err)
		}
	}
	g := e.shown(t)
	if st := tables.Stand(g); st.Stop != tables.StopLandRefused || st.Waits != "owner" {
		t.Fatalf("standing = %+v, want land refused waiting for the owner", st)
	}
	var open bool
	for _, l := range AllowedFor(g) {
		open = open || (l.Role == "owner" && l.Act == ActOpen)
	}
	if !open {
		t.Fatalf("allowed = %+v, want the owner's open", AllowedFor(g))
	}
	_, err = Open(OpenOpts{Dir: e.root, Actor: "runner-1", Role: "runner", Goal: e.goal})
	refusedBy(t, err, "Owner opens")

	rep, err := Open(OpenOpts{Dir: e.root, Actor: "owner-1", Role: "owner", Goal: e.goal})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Base != tip {
		t.Fatalf("open = %+v, want H0 %s", rep, tip)
	}
	g = e.shown(t)
	if g.State != tables.StateOpen || g.Base != tip || g.Select != nil || tables.RunsUsed(g) != 0 {
		t.Fatalf("after open: state %s, H0 %s, select %+v, runs %d", g.State, g.Base, g.Select, tables.RunsUsed(g))
	}
	for _, r := range g.Results {
		if r.Refused != tables.RefusedOldH0 {
			t.Fatalf("a Result of the old H0 counts: %+v", r)
		}
	}
	_, err = Open(OpenOpts{Dir: e.root, Actor: "owner-1", Role: "owner", Goal: e.goal})
	refusedBy(t, err, "Stop")
}

// An example that does not give on the newer tip the verdict its line needs
// refuses the land, and the open again too: the tip already holds the gap's
// fix, so the Goal cannot open there.
func TestLandRefusedByAWrongVerdictOnTheTip(t *testing.T) {
	e := newRunEnv(t)
	commit, _ := e.selected(t)
	e.newerTip(t, map[string]string{"counter": "ok\n"}) // the same change: no conflict
	e.checkout(t, commit)
	_, err := Land(e.landOpts("owner-1", "owner"))
	refusedBy(t, err, "Default tip")
	if !testutil.Mentions(err, "line-1/a") {
		t.Fatalf("err = %v, want it to name line-1/a", err)
	}
	_, err = Open(OpenOpts{Dir: e.root, Actor: "owner-1", Role: "owner", Goal: e.goal})
	refusedBy(t, err, "Kind")
}

// A commit that holds default-branch work newer than H0 is refused before
// any Probe runs; so is a land from a worktree whose HEAD is not the commit.
func TestLandRefusesNewerWorkAndAnotherHead(t *testing.T) {
	e := newRunEnv(t)
	commit, _ := e.selected(t)
	e.checkout(t, e.base)
	_, err := Land(e.landOpts("owner-1", "owner"))
	refusedBy(t, err, "Head")
	tip := e.newerTip(t, map[string]string{"other.go": "package other\n"})
	e.checkout(t, commit)
	testutil.Git(t, e.root, "merge", "-q", "--no-ff", "-m", "take in main", tip)
	merged := strings.TrimSpace(testutil.Git(t, e.root, "rev-parse", "HEAD"))
	o := e.landOpts("owner-1", "owner")
	o.Commit = merged
	_, err = Land(o)
	refusedBy(t, err, "Default tip")
	if fault.CodeOf(err) != fault.LandHoldsNewer {
		t.Fatalf("err = %v, want the commit to hold newer default work", err)
	}
}
