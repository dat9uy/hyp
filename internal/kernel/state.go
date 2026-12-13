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
	BuildCall string // the call that makes the program of each build, or ""
	LastLand  string // the newest land after the add, or H0
	Lines     []LineDef
	Held      map[string]string           // key -> example hash
	Data      map[string][]byte           // example hash -> bytes
	Ex        map[string]*example.Example // example hash -> parsed example
	Withdrawn map[string]bool             // example hashes
	Acts      []*Event
	Ended     string // "", "landed" or "closed"
	Runs      []*Event

	states []checkState // computed once, from the runs and the examples held
	done   bool
}

// checkState is one state of a check that the hyp that reads computes: of one check of
// the example of a key, on one build, from the steps of a run of its pair.
type checkState struct {
	Key   string
	Pair  string
	Check example.Check
	Build string
	Met   bool
}

func (v checkState) word() string {
	if v.Met {
		return "met"
	}
	return "failed"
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
			g = &Goal{Name: e.Name, Words: e.Words, H0: e.H0, BuildCall: e.BuildCall, LastLand: e.H0, Lines: keepLines(e.Lines), Held: map[string]string{},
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
					if g.Ex[x.Hash] != nil {
						g.Ex[x.Hash].Build = g.BuildCall
					}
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
		if e.Kind == "run" && gs[e.Name] != nil {
			gs[e.Name].Runs = append(gs[e.Name].Runs, e)
		}
	}
	for _, g := range gs {
		sortRuns(g.Runs, gs)
	}
	return gs
}

// heldPairs gives the do + look pair of each example the Goal holds.
func (g *Goal) heldPairs() map[string]bool {
	m := map[string]bool{}
	for _, h := range g.Held {
		if ex := g.Ex[h]; ex != nil {
			m[ex.Pair()] = true
		}
	}
	return m
}

// holds tells whether a run is of the pair of an example the Goal holds.
func (g *Goal) holds(r *Event) bool {
	return r.Kind == "run" && g.heldPairs()[r.Pair]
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

// statesOf computes the states of the checks of the example of one key from
// the runs of its pair, once for each check, build and state: H0 first, then by
// build hash, then in the order of the checks.
func statesOf(key string, ex *example.Example, runs []*Event, h0 string) []checkState {
	if ex == nil {
		return nil
	}
	pair := ex.Pair()
	seen := map[checkState]bool{}
	var out []checkState
	for _, r := range runs {
		if r.Kind != "run" || r.Pair != pair {
			continue
		}
		for _, m := range example.Marks(outputOf(r.Steps, ex), ex) {
			v := checkState{Key: key, Pair: pair, Check: m.Check, Build: r.Build, Met: m.Holds}
			if !seen[v] {
				seen[v] = true
				out = append(out, v)
			}
		}
	}
	place := func(c example.Check) int {
		for i, x := range ex.Checks {
			if x == c {
				return i
			}
		}
		return -1
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if (a.Build == h0) != (b.Build == h0) {
			return a.Build == h0
		}
		if a.Build != b.Build {
			return a.Build < b.Build
		}
		if x, y := place(a.Check), place(b.Check); x != y {
			return x < y
		}
		return !a.Met && b.Met
	})
	return out
}

// States gives the states of the checks that the hyp that reads computes from the
// Goal's runs, of each check of each example it holds: H0 first, then by
// build hash, line number, key and the order of the checks.
func (g *Goal) States() []checkState {
	if g.done {
		return g.states
	}
	g.done = true
	var all []checkState
	for _, key := range g.heldKeys() {
		all = append(all, statesOf(key, g.Ex[g.Held[key]], g.Runs, g.H0)...)
	}
	rank := map[string]int{}
	for i, k := range g.heldKeys() {
		rank[k] = i
	}
	sort.SliceStable(all, func(i, j int) bool {
		a, b := all[i], all[j]
		if (a.Build == g.H0) != (b.Build == g.H0) {
			return a.Build == g.H0
		}
		if a.Build != b.Build {
			return a.Build < b.Build
		}
		return rank[a.Key] < rank[b.Key]
	})
	g.states = all
	return all
}

// stateOn gives, for one key held, one of its checks and one build,
// whether the hyp that reads computes met from a run and whether it
// computes failed from one.
func (g *Goal) stateOn(key string, c example.Check, build string) (met, failed bool) {
	for _, v := range g.States() {
		if v.Key == key && v.Check == c && v.Build == build {
			if v.Met {
				met = true
			} else {
				failed = true
			}
		}
	}
	return
}

// gap gives the first key and check held that is not met, or is failed, on
// a build; failed tells which. ok is true when there is none.
func (g *Goal) gap(build string) (key string, c example.Check, failed, ok bool) {
	for _, k := range g.heldKeys() {
		ex := g.Ex[g.Held[k]]
		if ex == nil {
			return k, example.Check{}, false, false
		}
		for _, c := range ex.Checks {
			met, f := g.stateOn(k, c, build)
			if f || !met {
				return k, c, f, false
			}
		}
	}
	return "", example.Check{}, false, true
}

// lastLandCounts gives the met and failed states on the build of the
// last land, of the checks of the examples the Goal holds.
func (g *Goal) lastLandCounts() (met, failed int) {
	for _, v := range g.States() {
		if v.Build != g.LastLand {
			continue
		}
		if v.Met {
			met++
		} else {
			failed++
		}
	}
	return
}

// Candidates gives each build other than H0 on which every check of every
// example the Goal holds is met and none is failed, by
// build hash.
func (g *Goal) Candidates() []string {
	seen := map[string]bool{}
	var out []string
	for _, r := range g.Runs {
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

// sortRuns puts runs in the order of run rows: H0 first, then by build
// hash, the first key that holds its pair, hyp hash and id.
func sortRuns(rs []*Event, gs map[string]*Goal) {
	h0 := func(r *Event) int {
		if g := gs[r.Name]; g != nil && g.H0 == r.Build {
			return 0
		}
		return 1
	}
	place := func(r *Event) int {
		if g := gs[r.Name]; g != nil {
			for i, k := range g.heldKeys() {
				if ex := g.Ex[g.Held[k]]; ex != nil && ex.Pair() == r.Pair {
					return i
				}
			}
		}
		return 1 << 30
	}
	sort.SliceStable(rs, func(i, j int) bool {
		a, b := rs[i], rs[j]
		if x, y := h0(a), h0(b); x != y {
			return x < y
		}
		if a.Build != b.Build {
			return a.Build < b.Build
		}
		if a.Name != b.Name {
			return a.Name < b.Name
		}
		if x, y := place(a), place(b); x != y {
			return x < y
		}
		if a.Pair != b.Pair {
			return a.Pair < b.Pair
		}
		if a.Hyp != b.Hyp {
			return a.Hyp < b.Hyp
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
	case "run":
		return row("run", id, e.Name, short(e.Pair), short(e.Build), short(e.Hyp), actor)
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
	case "clone":
		at := "none"
		if e.At != "" {
			at = short(e.At)
		}
		return row("clone", id, at, short(e.Hyp), actor)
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
