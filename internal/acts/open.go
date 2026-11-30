package acts

import (
	"encoding/json"

	"github.com/dat9uy/hyp/internal/events"
	"github.com/dat9uy/hyp/internal/fault"
	"github.com/dat9uy/hyp/internal/tables"
)

// OpenOpts is the input of open.
type OpenOpts struct {
	Dir   string // where the command runs
	Actor string
	Role  string
	Why   string
	Goal  string // the Goal's id
}

// OpenReport is what open returns: the Goal, open again, and its new H0.
type OpenReport struct {
	Goal string
	Base string
}

// Open records the owner's open of a Goal again at the stop land refused,
// on the default tip that refused land read, or refuses with the first
// failing guard, in the order its entry in hyp spec names: Not ended, Owner
// opens, Goal's actor, Stop, then Kind: every placed example gives on the
// tip the verdict its line needs, as the refused land measured it. The tip
// is the Goal's H0 from then on, every earlier Result counts for nothing,
// and the budget starts again. Everything is checked under the lock.
func Open(o OpenOpts) (OpenReport, error) {
	w, err := begin(o.Dir, o.Actor, o.Role, o.Why)
	if err != nil {
		return OpenReport{}, err
	}
	var rep OpenReport
	_, err = w.append(calculatedView, func(t tables.Tables, _ []events.Event) (events.Event, error) {
		ev := events.Event{Type: events.TypeOpen, Why: o.Why, Actor: o.Actor}
		g, err := t.Find(o.Goal)
		if err != nil {
			return ev, err
		}
		if err := tables.GuardNotEnded(g); err != nil {
			return ev, err
		}
		if err := tables.GuardOwnerOpens(o.Role); err != nil {
			return ev, err
		}
		if err := tables.GuardGoalActor(g, o.Actor, o.Role); err != nil {
			return ev, err
		}
		if st := tables.Stand(g); st.Stop != tables.StopLandRefused {
			return ev, fault.Refuse(fault.GuardStop, fault.NoLandRefusal, g.ID, st.Stop)
		}
		r := g.Refusal
		p := events.Open{Role: o.Role, Base: r.Tip, BaseTree: r.TipTree, Examples: r.Examples}
		payload, err := json.Marshal(p)
		if err != nil {
			return ev, fault.EnvFault(fault.EncodeEvent, events.TypeOpen, err)
		}
		ev.Node, ev.Payload = g.EventID, payload
		if err := tables.GuardOpenAgain(t, ev, &p); err != nil {
			return ev, err
		}
		rep = OpenReport{Goal: g.ID, Base: r.Tip}
		return ev, nil
	})
	if err != nil {
		return OpenReport{}, err
	}
	return rep, nil
}
