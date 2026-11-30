// Package acts holds each hyp act: its guards in spec order, the one event it
// appends, and the report it returns.
package acts

import (
	"encoding/json"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/dat9uy/hyp/internal/events"
	"github.com/dat9uy/hyp/internal/fault"
	"github.com/dat9uy/hyp/internal/gitread"
	"github.com/dat9uy/hyp/internal/logstore"
	"github.com/dat9uy/hyp/internal/tables"
)

// Roles are the four roles an actor may declare.
var Roles = []string{"owner", "grill", "probe-writer", "runner"}

// DefaultBudget is the number of trees a Goal may run; three for every Goal.
const DefaultBudget = 3

// LineInput is one line of a Goal as the owner gives it. hyp gives the key.
type LineInput struct {
	Kind string
	Text string
}

// AddGoalOpts is the input of add goal. Goal is empty for a new Goal and the
// Goal's id for a Draft replace.
type AddGoalOpts struct {
	Dir   string // where the command runs
	Actor string
	Role  string
	Why   string
	Goal  string
	From  string
	Words string
	Lines []LineInput

	// Findings are the findings the Goal names, each by its id (F-1A2B3C) or
	// its finding.add id: the findings of this clone's trace it is about.
	Findings []string

	// Draft is the name of the draft in the clone's trace that holds the
	// Goal's example set as a place reads it, <line>/<example>: the add
	// snapshots it once, runs each example on H0 and carries each with its
	// hash and its verdict there, and the Goal is open at once. Empty adds a
	// written Goal.
	Draft        string
	ProbeTimeout time.Duration
}

// Report is what add goal returns.
type Report struct {
	Goal     string // the Goal id
	Replaced bool
	Words    string
	Base     string // the full commit sha
	BaseTree string // H0's row tree
	Lines    []events.Line
	Findings []string    // the ids (F-…) of the findings it names
	Placed   []PlacedRow // the examples it carries, in key order
	Folder   string      // the Goal's folder the examples were copied to, or empty
	State    string      // the Goal's state after the add
}

// ValidRole reports whether role is one of the four.
func ValidRole(role string) bool { return slices.Contains(Roles, role) }

// CheckActor is the argument check of every act that writes: the actor
// matches ^[a-z0-9][a-z0-9-]{0,39}$ and the role is one of the four.
func CheckActor(actor, role string) error {
	switch {
	case actor == "":
		return fault.BadArg(fault.NoActor)
	case !logstore.ValidActor(actor):
		return fault.BadArg(fault.BadActor, actor)
	case role == "":
		return fault.BadArg(fault.NoRole, Roles)
	case !ValidRole(role):
		return fault.BadArg(fault.BadRole, role, Roles)
	}
	return nil
}

// AddGoal records a Goal, or replaces a written one, or refuses with the first
// failing guard: Draft, Whole lines, then for each finding it
// names Not refuted, Not declined and One in work; a finding this clone's
// trace does not hold is a refusal. It creates .tree/ at the git top level
// when it is absent, and only after the guards pass.
func AddGoal(o AddGoalOpts) (Report, error) {
	if err := CheckActor(o.Actor, o.Role); err != nil {
		return Report{}, err
	}
	if err := checkWhy(o.Why); err != nil {
		return Report{}, err
	}
	if strings.TrimSpace(o.Words) == "" {
		return Report{}, fault.BadArg(fault.EmptyWords)
	}
	lines := make([]events.Line, len(o.Lines))
	for i, l := range o.Lines {
		if strings.TrimSpace(l.Text) == "" {
			return Report{}, fault.BadArg(fault.LineNoText, i+1)
		}
		lines[i] = events.Line{Key: "line-" + strconv.Itoa(i+1), Text: l.Text, Kind: l.Kind}
	}
	w, err := writerAt(o.Dir, o.Actor)
	if err != nil {
		return Report{}, err
	}
	root := w.root
	if o.Goal != "" {
		if err := tables.GuardReplaceExamples(o.Goal, o.Draft != ""); err != nil {
			return Report{}, err
		}
	}
	var placed []events.PlacedExample
	var outs [][]byte
	var cells []logstore.Cell
	var kept []change
	var model *events.GoalModel
	snap, base, baseTree := "", "", ""
	if o.Draft != "" {
		// the add that carries examples opens the Goal: its H0 is the
		// default tip the clone last fetched
		if base, baseTree, err = defaultTip(root); err != nil {
			return Report{}, err
		}
		// One snapshot of the draft: the bytes hashed and run on H0 are the
		// bytes the Goal's folder gets.
		var done func()
		if snap, done, err = snapshotDraft(root, o.Draft); err != nil {
			return Report{}, err
		}
		defer done()
		if placed, outs, cells, kept, model, err = addedExamples(root, o, snap, base, baseTree, lines); err != nil {
			return Report{}, err
		}
	}

	var rep Report
	build := func(t tables.Tables, _ []events.Event) (events.Event, error) {
		ev := events.Event{Type: events.TypeGoalAdd}
		goal := &tables.Goal{}
		if o.Goal != "" {
			g, err := t.Find(o.Goal)
			if err != nil {
				return ev, err
			}
			ev.Node, goal = g.EventID, g
		}
		from := ""
		if o.From != "" {
			g, err := t.Find(o.From)
			if err != nil {
				return ev, err
			}
			// the Goal it starts from is ended: no rule reads a Goal in work
			from = g.EventID
		}
		named, ids, err := nameFindings(t, o.Findings)
		if err != nil {
			return ev, err
		}
		p := events.GoalAdd{
			Role: o.Role, Words: o.Words, Base: base, BaseTree: baseTree,
			Budget: DefaultBudget, From: from, Lines: lines, Findings: named, Examples: placed, Model: model,
		}
		payload, err := json.Marshal(p)
		if err != nil {
			return ev, fault.EnvFault(fault.EncodeEvent, events.TypeGoalAdd, err)
		}
		ev.Payload, ev.Why = payload, o.Why
		if err := tables.GuardGoalAdd(t, ev, &p); err != nil {
			return ev, err
		}
		rep = Report{Replaced: o.Goal != "", Words: o.Words, Base: base, BaseTree: baseTree, Lines: lines, Findings: ids}
		for _, x := range placed {
			rep.Placed = append(rep.Placed, PlacedRow{Key: x.Line + "/" + x.Example, Version: 1, Hash: x.Hash, Verdict: x.H0.Verdict, Exit: x.H0.Exit})
		}
		if rep.Replaced {
			rep.Goal = goal.ID
		}
		return ev, nil
	}

	// The examples the add carries are kept in the clone's store, before
	// the event, so a Goal the store records always has their bytes. hyp
	// writes no file of the checkout and no git state.
	ev, err := w.appendBefore(eventsView, build, func(ev events.Event, _ []byte) error {
		for _, c := range kept {
			if err := keepExample(root, c.hash, c.dir); err != nil {
				return err
			}
		}
		// the Goal's model is kept beside its examples, with the Goal's
		// id, which the event's id gives, in each source tag
		if model != nil {
			if err := keepModel(root, ev.ID, tables.GoalID(ev.ID), draftSpecs(snap)); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return Report{}, err
	}
	// H0's outputs and cells of the examples it carries go to the clone's
	// trace, a cache a reader fills again with try
	if err := putOutputs(root, outs...); err != nil {
		return Report{}, err
	}
	if err := putCells(root, cells...); err != nil {
		return Report{}, err
	}
	if !rep.Replaced {
		rep.Goal = tables.GoalID(ev.ID)
	}
	rep.State = tables.StateWritten
	if after, _, err := load(root, calculatedView); err == nil {
		if g := after.Goals[ev.Node]; g != nil {
			rep.State = g.State
		}
	}
	return rep, nil
}

// addedExamples reads the example set of the snapshot snap of draft o.Draft for a new Goal with
// lines, as a place reads a Goal's set: Whole set, Committed, Meetable, the
// names of each findings section and Covered, then Loop part, which reads
// the draft's model in specs/, then Kind, which runs each example on H0. It
// returns the examples the add carries, H0's outputs and cells for the
// clone's trace, and the draft's model, nil when the draft holds none. A
// set with a cause is refused whole, and no Goal is recorded.
func addedExamples(root string, o AddGoalOpts, snap, base, baseTree string, lines []events.Line) ([]events.PlacedExample, [][]byte, []logstore.Cell, []change, *events.GoalModel, error) {
	t, _, err := load(root, eventsView)
	if err != nil {
		return nil, nil, nil, nil, nil, err
	}
	named, _, err := nameFindings(t, o.Findings)
	if err != nil {
		return nil, nil, nil, nil, nil, err
	}
	g := &tables.Goal{ID: "the new Goal", Base: base, BaseTree: baseTree, Lines: lines, Named: named}
	s, err := scanFolder(root, path.Join("drafts", o.Draft), snap, g, t)
	if err != nil {
		return nil, nil, nil, nil, nil, err
	}
	if err := s.refusal(false); err != nil {
		return nil, nil, nil, nil, nil, err
	}
	model, err := draftModel(snap)
	if err != nil {
		return nil, nil, nil, nil, nil, err
	}
	if err := guardLoopPart(root, base, model); err != nil {
		return nil, nil, nil, nil, nil, err
	}
	runs, err := measureOnH0(root, base, s.changes, o.ProbeTimeout)
	if err != nil {
		return nil, nil, nil, nil, nil, err
	}
	if causes := kindCauses(s.changes, runs); len(causes) > 0 {
		return nil, nil, nil, nil, nil, setRefusal(g.ID, causes)
	}
	placed, outs, cells := placedExamples(base, baseTree, s.changes, runs)
	return placed, outs, cells, s.changes, model, nil
}

// nameFindings resolves each finding a Goal names in this clone's trace and
// checks the name: Not refuted and Not declined. It returns their finding.add ids
// and their finding ids, each once, in the order given.
func nameFindings(t tables.Tables, names []string) (eventIDs, ids []string, err error) {
	for _, name := range names {
		f, err := t.FindFinding(name)
		if err != nil {
			return nil, nil, err
		}
		if err := tables.GuardNameable(f); err != nil {
			return nil, nil, err
		}
		if !slices.Contains(eventIDs, f.EventID) {
			eventIDs = append(eventIDs, f.EventID)
			ids = append(ids, f.ID)
		}
	}
	return eventIDs, ids, nil
}

// defaultTip is the default tip origin/HEAD of the clone at root, which an
// open reads as H0, and its row tree.
func defaultTip(root string) (commit, rowTree string, err error) {
	if commit, err = gitread.DefaultTip(root); err != nil {
		return "", "", err
	}
	if rowTree, err = gitread.RowTree(root, commit); err != nil {
		return "", "", err
	}
	return commit, rowTree, nil
}

// copyExamples copies each line folder from/<line> of the Goal's lines to
// to/<line>, file by file with each file's mode, so both folders hold the
// same tree hashes. A path that is already there is an environment problem:
// the copy overwrites nothing.
func copyExamples(from, to string, lines []events.Line) error {
	for _, l := range lines {
		src := filepath.Join(from, l.Key)
		if _, err := os.Stat(src); os.IsNotExist(err) {
			continue
		}
		if err := copyFolder(src, filepath.Join(to, l.Key)); err != nil {
			return fault.EnvFault(fault.CopyExamples, from, to, err)
		}
	}
	return nil
}

// copyFolder copies the folder src to dst, file by file with each file's
// mode; a file that is already there is an error.
func copyFolder(src, dst string) error {
	return filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		out := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(out, 0o755)
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		f, err := os.OpenFile(out, os.O_WRONLY|os.O_CREATE|os.O_EXCL, info.Mode().Perm())
		if err != nil {
			return err
		}
		if _, err := f.Write(data); err != nil {
			f.Close()
			return err
		}
		return f.Close()
	})
}
