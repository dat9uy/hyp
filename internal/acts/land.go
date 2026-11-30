package acts

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/dat9uy/hyp/internal/events"
	"github.com/dat9uy/hyp/internal/example"
	"github.com/dat9uy/hyp/internal/fault"
	"github.com/dat9uy/hyp/internal/gitread"
	"github.com/dat9uy/hyp/internal/logstore"
	"github.com/dat9uy/hyp/internal/tables"
)

// LandOpts is the input of land.
type LandOpts struct {
	Dir          string // where the command runs
	Actor        string
	Role         string
	Why          string
	Goal         string // the Goal's id
	Commit       string // the commit to land; empty for the one the Goal is selected on, or none
	ProbeTimeout time.Duration
}

// LandReport is what land returns: the Goal, now landed, the stop it ended
// and the act that caused that stop; for a land on a commit, the commit, its
// tree and row tree, each example's verdict there, the examples land ran
// because this clone held no Result for them, and the record folder it
// wrote.
type LandReport struct {
	Goal     string
	Stop     string
	Cause    tables.Cause
	Commit   string
	Tree     string
	RowTree  string
	Verdicts []events.LandVerdict
	Ran      []string // the example keys land ran on the commit
	Record   string   // the record folder, goals/G, relative to the top level
}

// TipFacts is what a land the default tip refused shows: the Goal, the
// commit, the tip, each example that does not give its line's verdict
// there, and the paths that conflict when the build merges into it.
type TipFacts struct {
	Goal, Commit, Tip string
	Wrong             []tables.RestVerdict
	Conflict          []string
}

// ProbeFailed is the verdict a land records for an example whose Probe
// failed on the default tip: no verdict, so not the one its line needs.
const ProbeFailed = "no verdict: the Probe failed"

// Land records the owner's land of a Goal, or refuses with the first failing
// guard, in the order its entry in hyp spec names: Not ended, Owner lands,
// Goal's actor, Evidence, Spec, Own path, Default tip, Head, then Stop. A
// land on a commit, the one named or the one this clone shows the Goal
// selected on, carries its evidence: the commit, H0, its tree, its row tree
// and each current example's verdict there. For an example this clone holds
// no Result of on that row, land runs it first.
//
// The land is the one act that reads the default branch's history: the
// commit must hold H0 and no default-branch commit newer than H0; on the
// default tip origin/HEAD, when it is newer than H0, every example runs and
// the build merges into it in a temporary object folder. A tip that refuses
// the build records a land.refuse, the stop land refused, and exits 1. A
// land that passes writes the Goal's record, goals/G/, into the worktree,
// whose HEAD must be the commit, and commits nothing.
func Land(o LandOpts) (LandReport, error) {
	w, err := begin(o.Dir, o.Actor, o.Role, o.Why)
	if err != nil {
		return LandReport{}, err
	}
	root := w.root

	// the first check finds the commit and runs what this clone lacks
	var first landPlan
	err = w.check(calculatedView, func(t tables.Tables) error {
		var err error
		first, err = planLand(root, o, t)
		return err
	})
	if err != nil {
		return LandReport{}, err
	}
	ran := map[string]string{}
	var ranKeys []string
	var tip tipCheck
	if first.commit != "" {
		for _, p := range first.goal.Placed() {
			if first.goal.Verdict(p.Key, first.rowTree) != tables.NotRun {
				continue
			}
			ex, _, err := readExample(root, p.Hash)
			if err != nil {
				return LandReport{}, err
			}
			out, err := probeRun(root, first.commit, p.Hash, o.ProbeTimeout)
			if err != nil {
				return LandReport{}, err
			}
			ran[p.Key+"@"+p.Hash] = string(example.Compare(out.Stdout, ex))
			ranKeys = append(ranKeys, p.Key)
		}
		if tip, err = checkTip(root, first, o.ProbeTimeout); err != nil {
			return LandReport{}, err
		}
	}

	var rep LandReport
	var refused error
	ev, err := w.append(calculatedView, func(t tables.Tables, _ []events.Event) (events.Event, error) {
		ev := events.Event{Type: events.TypeLand, Why: o.Why, Actor: o.Actor}
		again, err := planLand(root, o, t)
		if err != nil {
			return ev, err
		}
		g := again.goal
		p := events.Land{Role: o.Role, Seen: g.Seen(), Base: g.Base, BaseTree: g.BaseTree}
		rep = LandReport{Goal: g.ID}
		if again.commit == "" {
			st := tables.Stand(g)
			if st.Stop == tables.StopNone || st.Stop == tables.StopSelected || st.Stop == tables.StopLandRefused {
				return ev, fault.Refuse(fault.GuardStop, fault.NoStop, g.ID)
			}
			p.Stop, p.Cause = st.Stop, st.Cause.ID
			rep.Stop, rep.Cause = st.Stop, st.Cause
		} else {
			if again.commit != first.commit || again.goal.Base != first.goal.Base {
				return ev, fault.Refuse(fault.GuardEvidence, fault.EvidenceMissing, again.commit, "")
			}
			for _, x := range g.Placed() {
				v := g.Verdict(x.Key, again.rowTree)
				if v == tables.NotRun {
					v = ran[x.Key+"@"+x.Hash]
				}
				if v == "" {
					return ev, fault.Refuse(fault.GuardEvidence, fault.EvidenceMissing, again.commit, x.Key)
				}
				p.Verdicts = append(p.Verdicts, events.LandVerdict{Line: x.Line, Example: x.Example, Hash: x.Hash, Verdict: v})
			}
			p.Stop, p.Commit, p.Tree, p.RowTree = tables.StopSelected, again.commit, again.tree, again.rowTree
			if err := tables.GuardEvidence(g, p); err != nil {
				return ev, err
			}
			read, err := readSpec(root, g, again.commit)
			if err != nil {
				return ev, err
			}
			if err := tables.GuardSpec(g, again.commit, &read); err != nil {
				return ev, err
			}
			p.Read = &read
			changes, err := gitread.GoalChange(root, again.commit, g.Base)
			if err != nil {
				return ev, err
			}
			if err := tables.GuardOwnPath(g, changes, true); err != nil {
				return ev, err
			}
			if tip.refused(g) {
				// the default tip refuses the build: the land records the
				// stop land refused, and the Goal waits for the owner
				r := events.LandRefuse{Role: o.Role, Commit: again.commit, Tip: tip.tip, TipTree: tip.tipTree,
					Examples: tip.examples, Conflict: len(tip.conflict) > 0, Paths: tip.conflict}
				payload, err := json.Marshal(r)
				if err != nil {
					return ev, fault.EnvFault(fault.EncodeEvent, events.TypeLandRefuse, err)
				}
				ev = events.Event{Type: events.TypeLandRefuse, Why: o.Why, Actor: o.Actor, Node: g.EventID, Payload: payload}
				if err := tables.GuardLandRefuse(t, ev, &r); err != nil {
					return ev, err
				}
				refused = fault.Refuse(fault.GuardTip, fault.LandRefused, TipFacts{Goal: g.ID, Commit: again.commit, Tip: tip.tip,
					Wrong: (&tables.LandRefusal{Examples: tip.examples}).Wrong(g), Conflict: tip.conflict})
				return ev, nil
			}
			head, err := gitread.Head(root)
			if err != nil {
				return ev, err
			}
			if head != again.commit {
				return ev, fault.Refuse(fault.GuardHead, fault.HeadNotCommit, again.commit, head)
			}
			cause := tables.Cause{}
			if g.Select != nil && g.Select.RowTree == again.rowTree {
				cause = tables.Cause{Act: ActRun, ID: g.Select.ID, Time: g.Select.Time}
				if !g.Select.Calculated {
					cause.Act = ActSelect
				}
			} else if c := tables.LastRunOn(g, again.rowTree); c.ID != "" {
				cause = c
			}
			p.Cause = cause.ID
			rep.Stop, rep.Cause = tables.StopSelected, cause
			rep.Commit, rep.Tree, rep.RowTree, rep.Verdicts, rep.Ran = p.Commit, p.Tree, p.RowTree, p.Verdicts, ranKeys
		}
		payload, err := json.Marshal(p)
		if err != nil {
			return ev, fault.EnvFault(fault.EncodeEvent, events.TypeLand, err)
		}
		ev.Node, ev.Payload = g.EventID, payload
		if err := tables.GuardLand(t, ev, &p); err != nil {
			return ev, err
		}
		return ev, nil
	})
	if err != nil {
		return LandReport{}, err
	}
	if refused != nil {
		return LandReport{}, refused
	}
	if rep.Commit != "" {
		if err := writeRecord(root, first.goal, ev); err != nil {
			return LandReport{}, err
		}
		rep.Record = filepath.ToSlash(filepath.Join("goals", rep.Goal))
	}
	return rep, nil
}

// landPlan is what the guards of a land that need no Probe found: the Goal,
// and the commit it lands with its tree and row tree, or no commit.
type landPlan struct {
	goal                  *tables.Goal
	commit, tree, rowTree string
}

// planLand runs Not ended, Owner lands and Goal's actor, finds the commit
// the land names: the one given, else the one this clone shows the Goal
// selected on, else none, and checks the half of Default tip that reads
// history: the commit holds H0 and no default-branch commit newer than H0.
func planLand(root string, o LandOpts, t tables.Tables) (landPlan, error) {
	g, err := t.Find(o.Goal)
	if err != nil {
		return landPlan{}, err
	}
	if err := tables.GuardNotEnded(g); err != nil {
		return landPlan{}, err
	}
	if err := tables.GuardOwnerLands(o.Role); err != nil {
		return landPlan{}, err
	}
	if err := tables.GuardGoalActor(g, o.Actor, o.Role); err != nil {
		return landPlan{}, err
	}
	lp := landPlan{goal: g}
	name := o.Commit
	if name == "" && g.Select != nil {
		name = g.Select.Commit
	}
	if name == "" {
		return lp, nil
	}
	if lp.commit, lp.rowTree, err = commitAndRow(root, name); err != nil {
		return landPlan{}, err
	}
	out, err := gitread.Git(root, "rev-parse", "--verify", lp.commit+"^{tree}")
	if err != nil {
		return landPlan{}, err
	}
	lp.tree = strings.TrimSpace(string(out))
	if err := tables.GuardEvidenceRow(g, lp.commit, lp.rowTree); err != nil {
		return landPlan{}, err
	}
	if g.Base == "" {
		return lp, nil
	}
	holds, err := gitread.IsAncestor(root, g.Base, lp.commit)
	if err != nil {
		return landPlan{}, err
	}
	if !holds {
		return landPlan{}, fault.Refuse(fault.GuardTip, fault.LandLacksH0, lp.commit, g.Base)
	}
	tip, err := gitread.DefaultTip(root)
	if err != nil {
		return landPlan{}, err
	}
	newer, err := gitread.NewerDefault(root, lp.commit, tip, g.Base)
	if err != nil {
		return landPlan{}, err
	}
	if newer != "" {
		return landPlan{}, fault.Refuse(fault.GuardTip, fault.LandHoldsNewer, lp.commit, newer, g.Base)
	}
	return lp, nil
}

// tipCheck is what the land found on the default tip: each placed example's
// verdict there and the paths that conflict when the build merges into it.
// It is empty when the tip is H0.
type tipCheck struct {
	tip, tipTree string
	examples     []events.PlacedExample
	conflict     []string
}

// refused reports whether the tip refuses the build of g: an example does
// not give there the verdict its line needs, or the merge conflicts.
func (c tipCheck) refused(g *tables.Goal) bool {
	if c.tip == "" {
		return false
	}
	return len(c.conflict) > 0 || len((&tables.LandRefusal{Examples: c.examples}).Wrong(g)) > 0
}

// checkTip runs every placed example on the default tip and merges the
// commit into it, when the tip is newer than H0. A Probe that fails there
// gives no verdict, which is not the one its line needs.
func checkTip(root string, lp landPlan, timeout time.Duration) (tipCheck, error) {
	g := lp.goal
	if g.Base == "" {
		return tipCheck{}, nil
	}
	tip, err := gitread.DefaultTip(root)
	if err != nil {
		return tipCheck{}, err
	}
	if tip == g.Base {
		return tipCheck{}, nil
	}
	tree, err := gitread.RowTree(root, tip)
	if err != nil {
		return tipCheck{}, err
	}
	c := tipCheck{tip: tip, tipTree: tree}
	for _, p := range g.Placed() {
		ex, probeHash, err := readExample(root, p.Hash)
		if err != nil {
			return tipCheck{}, err
		}
		cell := events.Cell{Commit: tip, RowTree: tree, Probe: probeHash}
		out, err := probeRun(root, tip, p.Hash, timeout)
		if err != nil {
			if fault.KindOf(err) != fault.Environment {
				return tipCheck{}, err
			}
			cell.Verdict, cell.Exit = ProbeFailed, 3
		} else {
			cell.Verdict, cell.Exit = string(example.Compare(out.Stdout, ex)), out.Exit
			cell.Output, cell.Stderr = logstore.Hash(out.Stdout), logstore.Hash(out.Stderr)
			if err := putOutputs(root, out.Stdout, out.Stderr); err != nil {
				return tipCheck{}, err
			}
		}
		c.examples = append(c.examples, events.PlacedExample{Line: p.Line, Example: p.Example, Hash: p.Hash, H0: cell})
	}
	if c.conflict, err = gitread.MergeConflicts(root, lp.commit, tip); err != nil {
		return tipCheck{}, err
	}
	return c, nil
}

// writeRecord writes the record of the landed Goal g into the worktree at
// root, uncommitted: goals/G/ with each current example folder and the
// Goal's model as specs/, from the clone's store, and events/<actor>/<id>.json for each event of the Goal
// that changes its state, the land included, each the line the trace holds.
func writeRecord(root string, g *tables.Goal, land events.Event) error {
	dir := logstore.RecordDir(root, g.ID)
	for _, p := range g.Placed() {
		src := storedExample(root, p.Hash)
		if src == "" {
			continue // a Goal placed from git keeps its folder there
		}
		to := filepath.Join(dir, p.Line, p.Example)
		if h, err := gitread.DirTreeHash(to); err == nil && h == p.Hash {
			continue
		}
		if err := os.RemoveAll(to); err != nil {
			return fault.EnvFault(fault.CopyExamples, src, to, err)
		}
		if err := copyFolder(src, to); err != nil {
			return fault.EnvFault(fault.CopyExamples, src, to, err)
		}
	}
	if err := writeModel(root, g, dir); err != nil {
		return err
	}
	tr, err := logstore.TraceOf(root)
	if err != nil {
		return err
	}
	evs, _, err := tr.Events()
	if err != nil {
		return err
	}
	for _, ev := range evs {
		k, ok := events.KindOf(ev.Type)
		if !ok || !k.Changes {
			continue
		}
		if ev.ID != g.EventID && ev.Node != g.EventID {
			continue
		}
		line, err := logstore.LineOf(ev)
		if err != nil {
			return err
		}
		if err := logstore.PutRecord(dir, ev, line); err != nil {
			return err
		}
	}
	return nil
}
