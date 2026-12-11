package kernel

import (
	"sort"
	"strconv"
	"strings"

	"github.com/dat9uy/hyp/internal/example"
)

// Goal is one Goal as a view of the store computes it.
type Goal struct {
	Name      string
	Words     string
	H0        string
	LastLand  string // the newest land after the add, or H0
	Lines     []LineDef
	Held      map[string]string           // key -> example hash
	Data      map[string][]byte           // example hash -> bytes
	Ex        map[string]*example.Example // example hash -> parsed example
	Withdrawn map[string]bool             // example hashes
	Acts      []*Event
	Ended     string // "", "landed" or "closed"
	Results   []*Event
}

// addOrder names each Goal of gs at the place of its add in the view's
// acts, oldest first.
func addOrder(v *View, gs map[string]*Goal) []string {
	var names []string
	for _, l := range v.Acts {
		for _, g := range gs {
			if len(g.Acts) > 0 && g.Acts[0].ID == l.Act {
				names = append(names, g.Name)
			}
		}
	}
	return names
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
			g = &Goal{Name: e.Name, Words: e.Words, H0: e.H0, LastLand: e.H0, Lines: keepLines(e.Lines), Held: map[string]string{},
				Data: map[string][]byte{}, Ex: map[string]*example.Example{}, Withdrawn: map[string]bool{}}
			gs[e.Name] = g
		}
		if g == nil {
			continue
		}
		if e.Kind == "land" {
			// The last land of each Goal added before this land is its build.
			for _, o := range gs {
				o.LastLand = e.Build
			}
		}
		g.Acts = append(g.Acts, e)
		switch e.Kind {
		case "add", "place":
			for _, x := range e.Examples {
				g.Held[x.Key] = x.Hash
				g.Data[x.Hash] = x.Data
				if g.Ex[x.Hash] == nil {
					g.Ex[x.Hash], _ = example.Parse(x.Data)
				}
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

// holds tells whether a result is on a check of an example the Goal holds:
// its key, its do + look pair and its check.
func (g *Goal) holds(r *Event) bool {
	return r.Kind == "result" && checkIndex(g.Ex[g.Held[r.Key]], r) >= 0
}

// checkIndex gives the place of a result's check among the checks of ex,
// or -1 when ex has no such pair and check.
func checkIndex(ex *example.Example, r *Event) int {
	if ex == nil || r.old || ex.Pair() != r.Pair {
		return -1
	}
	for i, c := range ex.Checks {
		if c.Hash() == r.CheckID {
			return i
		}
	}
	return -1
}

// heldKeys gives the keys the Goal holds, by line number, then key.
func (g *Goal) heldKeys() []string {
	var ks []string
	for k := range g.Held {
		ks = append(ks, k)
	}
	sortKeys(ks)
	return ks
}

// exampleIDs gives the short id of each example the Goal holds, once, in
// the order of its keys.
func (g *Goal) exampleIDs() []string {
	seen := map[string]bool{}
	var ids []string
	for _, key := range g.heldKeys() {
		id := short(g.Held[key])
		if !seen[id] {
			seen[id] = true
			ids = append(ids, id)
		}
	}
	return ids
}

func sortKeys(ks []string) {
	sort.Slice(ks, func(i, j int) bool {
		if a, b := lineNum(ks[i]), lineNum(ks[j]); a != b {
			return a < b
		}
		return ks[i] < ks[j]
	})
}

// verdicts gives, for one key held, one of its checks and one build,
// whether any judge gave met and whether any gave failed.
func (g *Goal) verdicts(key string, c example.Check, build string) (met, failed bool) {
	ex := g.Ex[g.Held[key]]
	for _, r := range g.Results {
		if r.Key == key && r.Build == build && r.CheckID == c.Hash() && checkIndex(ex, r) >= 0 {
			if r.Verdict == "met" {
				met = true
			} else {
				failed = true
			}
		}
	}
	return
}

// gap gives the first key and check held with no met verdict, or a failed
// verdict, on a build; failed tells which. ok is true when there is none.
func (g *Goal) gap(build string) (key string, c example.Check, failed, ok bool) {
	for _, k := range g.heldKeys() {
		ex := g.Ex[g.Held[k]]
		if ex == nil {
			return k, example.Check{}, false, false
		}
		for _, c := range ex.Checks {
			met, f := g.verdicts(k, c, build)
			if f || !met {
				return k, c, f, false
			}
		}
	}
	return "", example.Check{}, false, true
}

// lastLandCounts gives the met and failed verdicts on the build of the
// last land, of the checks of the examples the Goal holds.
func (g *Goal) lastLandCounts() (met, failed int) {
	for _, r := range g.Results {
		if r.Build != g.LastLand || !g.holds(r) {
			continue
		}
		if r.Verdict == "met" {
			met++
		} else {
			failed++
		}
	}
	return
}

// Candidates gives each build other than H0 with a met verdict on every
// check of every example the Goal holds and no failed verdict on any, by
// build hash.
func (g *Goal) Candidates() []string {
	seen := map[string]bool{}
	var out []string
	for _, r := range g.Results {
		if r.Build == g.H0 || seen[r.Build] || !g.holds(r) {
			continue
		}
		seen[r.Build] = true
		if _, _, _, ok := g.gap(r.Build); ok {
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
	place := func(r *Event) int {
		if g := gs[r.Name]; g != nil {
			return checkIndex(g.Ex[g.Held[r.Key]], r)
		}
		return -1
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
		if x, y := place(a), place(b); x != y {
			return x < y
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
	actor := e.Actor
	if actor == "" {
		actor = "none"
	}
	n, key := keyRow(e.Key)
	switch e.Kind {
	case "add":
		return row("add", id, e.Name, short(e.H0), short(e.Hyp), actor)
	case "place":
		return row("place", id, strconv.Itoa(len(e.Examples)), e.Name, short(e.Hyp), actor)
	case "withdraw":
		return row("withdraw", id, n, key, e.Name, short(e.Hyp), actor)
	case "result":
		if e.old {
			return row("result-old", id, e.Verdict, e.Name, n, key, short(e.Example), short(e.Build), short(e.Judge), actor)
		}
		return row("result", id, e.Verdict, e.Name, n, key,
			short(e.Pair), short(e.CheckID), short(e.Build), short(e.Judge), actor, escapeCheck(e.Check))
	case "land":
		return row("land", id, e.Name, short(e.Build), short(e.Hyp), actor)
	case "close":
		return row("close", id, e.Name, short(e.Hyp), actor)
	}
	return ""
}

// keepLines gives the lines of an add with each line of the kind guard read
// as keep: an add before the kind keep stored its keep lines as guard.
func keepLines(ls []LineDef) []LineDef {
	out := make([]LineDef, len(ls))
	for i, l := range ls {
		if l.Kind == "guard" {
			l.Kind = "keep"
		}
		out[i] = l
	}
	return out
}
