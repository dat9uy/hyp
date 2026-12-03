package kernel

import (
	"fmt"
	"sort"
	"strings"
)

// Goal is one Goal as a view of the store computes it.
type Goal struct {
	Name      string
	Words     string
	H0        string
	Lines     []LineDef
	Held      map[string]string // key -> example hash
	Data      map[string][]byte // example hash -> bytes
	Withdrawn map[string]bool   // example hashes
	Acts      []*Event
	Ended     string // "", "landed" or "closed"
	Results   []*Event
}

// goals computes every Goal of a view, from its events, in the order of
// the acts.
func goals(v *View) map[string]*Goal {
	gs := map[string]*Goal{}
	byID := map[string]*Event{}
	for _, e := range v.Events {
		byID[e.ID] = e
	}
	var acts []*Event
	for _, l := range v.Acts {
		if e := byID[l.Act]; e != nil {
			acts = append(acts, e)
		}
	}
	for _, e := range acts {
		g := gs[e.Name]
		if e.Kind == "add" {
			if g != nil {
				continue
			}
			g = &Goal{Name: e.Name, Words: e.Words, H0: e.H0, Lines: e.Lines, Held: map[string]string{},
				Data: map[string][]byte{}, Withdrawn: map[string]bool{}}
			gs[e.Name] = g
		}
		if g == nil {
			continue
		}
		g.Acts = append(g.Acts, e)
		switch e.Kind {
		case "add", "place":
			for _, x := range e.Examples {
				g.Held[x.Key] = x.Hash
				g.Data[x.Hash] = x.Data
			}
		case "withdraw":
			if g.Held[e.Key] == e.Example {
				delete(g.Held, e.Key)
			}
			g.Withdrawn[e.Example] = true
		case "land":
			g.Ended = stLanded
		case "close":
			g.Ended = stClosed
		}
	}
	for _, e := range v.Events {
		if e.Kind == "result" && gs[e.Name] != nil {
			gs[e.Name].Results = append(gs[e.Name].Results, e)
		}
	}
	for _, g := range gs {
		sortResults(g.Results, gs)
	}
	return gs
}

// holds tells whether a result is on an example the Goal holds.
func (g *Goal) holds(r *Event) bool { return g.Held[r.Key] == r.Example }

// heldKeys gives the keys the Goal holds, by line number, then key.
func (g *Goal) heldKeys() []string {
	var ks []string
	for k := range g.Held {
		ks = append(ks, k)
	}
	sortKeys(ks)
	return ks
}

func sortKeys(ks []string) {
	sort.Slice(ks, func(i, j int) bool {
		if a, b := lineNum(ks[i]), lineNum(ks[j]); a != b {
			return a < b
		}
		return ks[i] < ks[j]
	})
}

// verdicts gives, for one key held and one build, whether any judge gave
// met and whether any gave failed.
func (g *Goal) verdicts(key, build string) (met, failed bool) {
	for _, r := range g.Results {
		if r.Key == key && r.Example == g.Held[key] && r.Build == build {
			if r.Verdict == "met" {
				met = true
			} else {
				failed = true
			}
		}
	}
	return
}

// Candidates gives each build other than H0 with a met verdict on every
// example the Goal holds and no failed verdict on any, by build hash.
func (g *Goal) Candidates() []string {
	seen := map[string]bool{}
	var out []string
	for _, r := range g.Results {
		if r.Build == g.H0 || seen[r.Build] || !g.holds(r) {
			continue
		}
		seen[r.Build] = true
		ok := true
		for _, k := range g.heldKeys() {
			met, failed := g.verdicts(k, r.Build)
			if !met || failed {
				ok = false
				break
			}
		}
		if ok {
			out = append(out, r.Build)
		}
	}
	sort.Strings(out)
	return out
}

// State is the Goal's state.
func (g *Goal) State() string {
	if g == nil {
		return stAbsent
	}
	if g.Ended != "" {
		return g.Ended
	}
	if len(g.Candidates()) > 0 {
		return stOpenHas
	}
	return stOpenNo
}

// sortResults puts results in the order of result lines: H0 first, then by
// build hash, line number, key and judge hash.
func sortResults(rs []*Event, gs map[string]*Goal) {
	h0 := func(r *Event) int {
		if g := gs[r.Name]; g != nil && g.H0 == r.Build {
			return 0
		}
		return 1
	}
	sort.SliceStable(rs, func(i, j int) bool {
		a, b := rs[i], rs[j]
		if x, y := h0(a), h0(b); x != y {
			return x < y
		}
		if a.Build != b.Build {
			return a.Build < b.Build
		}
		if x, y := lineNum(a.Key), lineNum(b.Key); x != y {
			return x < y
		}
		if a.Key != b.Key {
			return a.Key < b.Key
		}
		if a.Judge != b.Judge {
			return a.Judge < b.Judge
		}
		if a.Name != b.Name {
			return a.Name < b.Name
		}
		return a.ID < b.ID
	})
}

func short(h string) string {
	if len(h) > 12 {
		return h[:12]
	}
	return h
}

// escapeCheck prints a check text on one line.
func escapeCheck(s string) string { return strings.ReplaceAll(s, "\n", `\n`) }

// lineOf is the one line of an event, the same in every read and act.
func lineOf(e *Event) string {
	id := short(e.ID)
	switch e.Kind {
	case "add":
		return fmt.Sprintf("add %s: added %s with H0 build=%s hyp=%s", id, e.Name, short(e.H0), short(e.Hyp))
	case "place":
		return fmt.Sprintf("place %s: placed %d in %s hyp=%s", id, len(e.Examples), e.Name, short(e.Hyp))
	case "withdraw":
		return fmt.Sprintf("withdraw %s: withdrew %s from %s hyp=%s", id, e.Key, e.Name, short(e.Hyp))
	case "result":
		s := fmt.Sprintf("result %s: %s %s %s example=%s build=%s judge=%s", id, e.Verdict, e.Name, e.Key, short(e.Example), short(e.Build), short(e.Judge))
		if e.Verdict == "failed" {
			s += ": " + escapeCheck(e.Check)
		}
		return s
	case "land":
		return fmt.Sprintf("land %s: landed %s on build=%s hyp=%s", id, e.Name, short(e.Build), short(e.Hyp))
	case "close":
		return fmt.Sprintf("close %s: closed %s hyp=%s", id, e.Name, short(e.Hyp))
	}
	return ""
}
