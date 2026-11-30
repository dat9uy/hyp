package acts

import (
	"path/filepath"
	"slices"

	"github.com/dat9uy/hyp/internal/fault"
	"github.com/dat9uy/hyp/internal/gitread"
	"github.com/dat9uy/hyp/internal/logstore"
	"github.com/dat9uy/hyp/internal/tables"
)

// GoneGoal is a Goal that the trace of a clone that no longer exists holds
// and that prune keeps unless the owner names it: a Goal in work, or a
// landed Goal whose record the default tip lacks.
type GoneGoal struct {
	Clone string // the git common directory the trace names
	Goal  string
	State string // written, open, selected, or "landed, its record not on the default tip"
}

// NotOnTip is the state of a landed Goal whose record the default tip lacks.
const NotOnTip = "landed, and the default tip lacks its record"

// GoneGoals lists the Goals each trace in gone holds that prune keeps
// unless named, read from that trace alone. root is the clone hyp runs in,
// whose default tip says whether a landed Goal's record is on it; "" reads
// no tip.
func GoneGoals(root, base string, gone []logstore.Gone) ([]GoneGoal, error) {
	var out []GoneGoal
	for _, g := range gone {
		tr := logstore.Trace{Dir: filepath.Join(base, g.Key), Clone: g.Clone}
		evs, _, err := tr.Events()
		if err != nil {
			return nil, err
		}
		cells, err := tr.Cells()
		if err != nil {
			return nil, err
		}
		t := tablesOf(snapshot{evs: evs, cells: cells}, calculatedView)
		for _, goal := range tables.SortedGoals(t) {
			state := goal.State
			if state == tables.StateEnded {
				if goal.Land == nil || goal.Land.Commit == "" || root == "" || recordOnTip(root, goal.ID) {
					continue
				}
				state = NotOnTip
			}
			out = append(out, GoneGoal{Clone: g.Clone, Goal: goal.ID, State: state})
		}
	}
	return out, nil
}

// recordOnTip reports whether the default tip of the clone at root holds
// the record of Goal id, goals/id/events.
func recordOnTip(root, id string) bool {
	tip, err := gitread.DefaultTip(root)
	if err != nil {
		return false
	}
	code, _, err := gitread.GitExit(root, "cat-file", "-e", tip+":goals/"+id+"/events")
	return err == nil && code == 0
}

// GuardKeepsWork is the Keeps work guard of prune --remove: no trace it
// removes holds an open or a selected Goal, and one that holds a written
// Goal, or a landed Goal whose record the default tip lacks, is removed
// only when named names that Goal.
func GuardKeepsWork(goals []GoneGoal, named []string) error {
	for _, g := range goals {
		switch g.State {
		case tables.StateOpen, tables.StateSelected:
			return fault.Refuse(fault.GuardKeepsWork, fault.PruneInWork, g.Clone, g.Goal, g.State)
		}
	}
	for _, g := range goals {
		if !slices.Contains(named, g.Goal) {
			return fault.Refuse(fault.GuardKeepsWork, fault.PruneNotNamed, g.Clone, g.Goal, g.State)
		}
	}
	return nil
}
