package kernel

import (
	"encoding/hex"
	"fmt"
	"sort"
	"strings"

	"github.com/dat9uy/hyp/internal/example"
	"github.com/dat9uy/hyp/internal/files"
)

// actx is one act as it runs: its arguments, the store it read, and the
// states of the checks it gave.
type actx struct {
	k     *K
	cmd   *command
	name  string
	after []string

	words    string
	call     string // the build call of an add
	lines    []LineDef
	baseArg  string
	exDir    string
	why      string
	key      string
	buildArg string
	fromDir  string

	st   *Store
	v    *View
	gs   map[string]*Goal
	g    *Goal
	tail []string

	exs   []exFile // the examples folder of an add or a place
	fresh []exFile // the examples new to the Goal

	set      files.Set // the build the act runs on, or lands
	build    string
	buildSet bool
	from     *Store
	cache    map[string][]Step // steps by do + look pair, on a.build
	gave     []*Event          // the runs the act gives
	moves    []moveRow         // the move the act takes, by Goal
}

func (a *actx) owner() bool { return a.cmd.Who == "owner" }

// load reads the store. An act needs a store it can read whole.
func (a *actx) load() error {
	st, err := loadStore(a.k.Store)
	if err != nil {
		return err
	}
	if err := st.twoAdds(); err != nil {
		return err
	}
	if i, why := st.whole(); i >= 0 {
		return envFail("%s", why)
	}
	if p := st.unlistedBad(); p != "" {
		return envFail("%s does not decode", p)
	}
	a.st = st
	a.v = st.view(len(st.Lists)-1, false)
	a.gs = goals(a.v)
	a.g = a.gs[a.name]
	return nil
}

// check gives every block of the act to b. A guard runs when what it reads
// is there: the store, the examples folder, the build or the Goal. It gives
// back an error only when the environment failed.
func (a *actx) check(b *blocks) error {
	k, st, c := a.k, a.st, a.cmd.Name
	if a.owner() && k.Actor != "" && k.Actor != "owner" {
		b.add(blocked("Owner calls", "actors/3", "only the owner can %s", c))
	}
	if st != nil {
		if a.owner() && st.Clone != "" {
			b.add(blocked("Clone", "clones", "this store holds the clone event %s; it takes runs only", short(st.Clone)))
		}
		a.tail = nil
		var ids []string
		for id := range st.Events {
			ids = append(ids, id)
		}
		for _, t := range a.after {
			id, n := resolve(t, ids)
			switch {
			case n == 0:
				b.add(blocked("Ids", "tails/1", "%s names no event", t))
			case n > 1:
				b.add(blocked("Ids", "tails/1", "%s names more than one", t))
			default:
				a.tail = append(a.tail, id)
			}
		}
	}
	exsOK := false
	if c == "add" || c == "place" {
		goal := a.name // an add reads its examples before its Goal has a name
		if c == "add" {
			goal = ""
		}
		exs, err := readExamples(a.exDir, goal, true)
		ok, err := b.keep(err)
		if err != nil {
			return err
		}
		call := a.call
		if c == "place" && a.g != nil {
			call = a.g.BuildCall
		}
		for _, x := range exs {
			x.Ex.Build = call
		}
		a.exs, exsOK = exs, ok
	}
	buildOK := false
	if c == "add" || c == "run" || c == "land" {
		ok, err := b.keep(a.useBuild())
		if err != nil {
			return err
		}
		buildOK = ok
	}
	goalOK := false
	switch c {
	case "add":
		if buildOK && exsOK {
			a.name = goalName(a.addEvent(""))
			if st != nil {
				for _, e := range st.Events {
					if e.Kind == "add" && e.Name == a.name {
						b.add(blocked("Name", "names/3", "%s exists", a.name))
						break
					}
				}
			}
		}
		a.addLines(b, exsOK)
	case "carry":
	default:
		if st != nil {
			if a.g == nil {
				b.add(blocked("Name", "names/5", "no Goal named %s", a.name))
			} else {
				goalOK = true
			}
		}
	}
	if goalOK {
		g := a.g
		if g.Ended != "" {
			b.add(blocked("Not ended", "ends/2", "%s is %s", a.name, g.Ended))
		}
		switch c {
		case "withdraw":
			if _, ok := g.Held[a.key]; !ok {
				b.add(blocked("Key", "keys", "%s has no %s", a.name, a.key))
			} else if !a.lineKeeps() {
				b.add(blocked("Goal lines", "goals/2", "line-%d of %s would have no example", lineNum(a.key), a.name))
			}
		case "place":
			if exsOK {
				a.placeBlocks(b)
			}
		case "land":
			if buildOK {
				a.metBlock(b)
			}
		}
	}
	// The guards that read the states of the checks the act gives.
	produce := false
	switch c {
	case "add":
		produce = buildOK && exsOK
	case "place":
		produce = goalOK && exsOK
	case "run":
		produce = goalOK && buildOK
	case "carry":
		produce = st != nil && a.from != nil
	}
	if produce {
		ok, err := b.keep(a.produce())
		if err != nil {
			return err
		}
		if ok {
			a.kindBlocks(b)
			a.stableBlocks(b)
		}
		if !ok {
			return nil
		}
	}
	// The guards that read the events the act writes: they run when the
	// act can form them, on a store.
	if st == nil {
		return nil
	}
	switch c {
	case "add", "place", "run", "carry":
		if !produce {
			return nil
		}
	case "land":
		if !goalOK || !buildOK {
			return nil
		}
	default:
		if !goalOK {
			return nil
		}
	}
	evs := a.events()
	if len(evs) == 0 {
		b.add(a.nothingNew())
		return nil
	}
	a.moveBlocks(b, evs)
	return nil
}

// nothingNew gives the Nothing new block of an act that would write no
// event.
func (a *actx) nothingNew() error {
	switch a.cmd.Name {
	case "place":
		return blocked("Nothing new", "writes/2", "place %s places only examples the Goal holds", a.name)
	case "run":
		return blocked("Nothing new", "writes/2", "run %s on build=%s gives only runs the store holds", a.name, short(a.build))
	case "carry":
		return blocked("Nothing new", "writes/2", "carry %s copies no run that this store lacks", a.fromDir)
	}
	return blocked("Nothing new", "writes/2", "%s %s writes no event", a.cmd.Name, a.name)
}

// moveBlocks runs the fold: it adds the act's events to the view, and
// gives a Move block for each Goal whose state after is not in the To list
// of the act and its state before.
func (a *actx) moveBlocks(b *blocks, evs []*Event) {
	v := *a.v
	v.Events = append(append([]*Event{}, a.v.Events...), evs...)
	v.Acts = append([]*List{}, a.v.Acts...)
	if a.owner() {
		v.Acts = append(v.Acts, &List{Act: evs[0].ID})
	}
	after := goals(&v)
	seen := map[string]bool{}
	a.moves = nil
	for _, e := range evs {
		if seen[e.Name] {
			continue
		}
		seen[e.Name] = true
		from, to := a.gs[e.Name].State(), after[e.Name].State()
		ok := false
		for _, s := range toList(a.cmd.Name, from) {
			ok = ok || s == to
		}
		if p := movePath(a.cmd.Name, from, to); p != "" {
			a.moves = append(a.moves, moveRow{path: p, goal: e.Name})
		}
		if !ok {
			b.add(blocked("Move", "moves/2", "%s of %s leads from %s to %s, and the To list of %s from %s holds only %s",
				a.cmd.Name, e.Name, from, to, a.cmd.Name, from, strings.Join(toList(a.cmd.Name, from), ", ")))
		}
	}
}

// runPair runs one example on a.set once for its do + look pair, and gives
// the run event of the pair: the steps it observed, and no state of a check.
func (a *actx) runPair(goal string, x exFile) (*Event, error) {
	if a.cache == nil {
		a.cache = map[string][]Step{}
	}
	pair := x.Ex.Pair()
	steps, ok := a.cache[pair]
	if !ok {
		var err error
		steps, err = a.k.runOne(a.set, x.Ex, func() (*Store, error) { return a.st, nil })
		if err != nil {
			return nil, err
		}
		a.cache[pair] = steps
	}
	return newEvent(&Event{Kind: "run", Name: goal, Pair: pair, Build: a.build, Hyp: a.k.Self.Hash, Actor: a.k.Actor, Steps: steps}), nil
}

// give adds a run to the runs the act gives, once for each pair.
func (a *actx) give(r *Event) {
	for _, g := range a.gave {
		if g.ID == r.ID {
			return
		}
	}
	a.gave = append(a.gave, r)
}

// useBuild reads the act's build once.
func (a *actx) useBuild() error {
	if a.buildSet {
		return nil
	}
	var err error
	switch a.cmd.Name {
	case "add":
		a.set, a.build, err = a.k.resolveBuild(a.baseArg, a.st, false)
	case "place":
		a.build = a.g.LastLand
		a.set, err = a.st.keptBuild(a.g.LastLand)
	case "run":
		a.set, a.build, err = a.k.resolveBuild(a.buildArg, a.st, false)
	case "land":
		a.set, a.build, err = a.k.resolveBuild(a.buildArg, nil, true)
	}
	if err != nil {
		return err
	}
	a.buildSet = true
	return nil
}

// produce gives the states of the act's checks: on H0 for an add, on the Goal's last
// land for a place, on BUILD
// for a run, and the results a carry copies.
func (a *actx) produce() error {
	a.gave = nil
	switch a.cmd.Name {
	case "add", "place":
		if a.cmd.Name == "add" {
			if err := a.useBuild(); err != nil {
				return err
			}
		}
		a.fresh = nil
		for _, x := range a.exs {
			if a.g == nil || a.g.Held[x.Key] != x.Hash {
				a.fresh = append(a.fresh, x)
			}
		}
		if len(a.fresh) == 0 {
			return nil
		}
		if err := a.useBuild(); err != nil {
			return err
		}
		for _, x := range a.fresh {
			r, err := a.runPair(a.name, x)
			if err != nil {
				return err
			}
			a.give(r)
		}
	case "run":
		if err := a.useBuild(); err != nil {
			return err
		}
		for _, key := range a.g.heldKeys() {
			h := a.g.Held[key]
			b := a.g.Data[h]
			ex, err := example.Parse(b)
			if err != nil {
				return envFail("an example of %s does not decode", a.name)
			}
			ex.Build = a.g.BuildCall
			r, err := a.runPair(a.name, exFile{Key: key, Hash: h, Data: b, Ex: ex})
			if err != nil {
				return err
			}
			a.give(r)
		}
	case "carry":
		var ids []string
		for id, e := range a.from.Events {
			if e.Kind == "run" {
				ids = append(ids, id)
			}
		}
		sort.Strings(ids)
		for _, id := range ids {
			r := a.from.Events[id]
			g := a.gs[r.Name]
			if g == nil || g.Ended != "" || !g.holds(r) {
				continue
			}
			// The copy names the actor of the carry, who wrote it here.
			c := *r
			c.Actor = a.k.Actor
			a.gave = append(a.gave, newEvent(&c))
		}
		// A carry copies runs in no order; the other acts give them in the
		// order of the keys.
		sortRuns(a.gave, a.gs)
	}
	return nil
}

// stored tells whether the store holds this run already: with the same
// steps, by any actor.
func (a *actx) stored(r *Event) bool {
	if a.st.Events[r.ID] != nil {
		return true
	}
	for _, s := range a.st.Events {
		if sameRun(s, r) && sameSteps(s, r) {
			return true
		}
	}
	return false
}

// sameRun tells whether two runs are of one pair of one Goal, on one build,
// by any hyp.
func sameRun(s, r *Event) bool {
	return s.Kind == "run" && r.Kind == "run" && s.Name == r.Name && s.Pair == r.Pair && s.Build == r.Build
}

// hasRun tells whether rs holds a run of the pair and build of r with
// the same steps.
func hasRun(rs []*Event, r *Event) bool {
	for _, s := range rs {
		if sameRun(s, r) && sameSteps(s, r) {
			return true
		}
	}
	return false
}

// sameSteps tells whether two runs observed the same steps.
func sameSteps(s, r *Event) bool {
	if len(s.Steps) != len(r.Steps) {
		return false
	}
	for i := range s.Steps {
		if s.Steps[i] != r.Steps[i] {
			return false
		}
	}
	return true
}

// events gives the events the act writes, its own event first.
func (a *actx) events() []*Event {
	var out []*Event
	ev := &Event{Kind: a.cmd.Name, Name: a.name, Tail: a.tail, Hyp: a.k.Self.Hash, Actor: a.k.Actor}
	switch a.cmd.Name {
	case "add":
		out = append(out, newEvent(a.addEvent(a.name)))
	case "place":
		if len(a.fresh) == 0 {
			return nil
		}
		for _, x := range a.fresh {
			ev.Examples = append(ev.Examples, ExampleRef{Key: x.Key, Hash: x.Hash, Data: x.Data})
		}
		out = append(out, newEvent(ev))
	case "withdraw":
		ev.Key, ev.Example, ev.Why = a.key, a.g.Held[a.key], a.why
		out = append(out, newEvent(ev))
	case "land":
		ev.Build = a.build
		out = append(out, newEvent(ev))
	case "close":
		ev.Why = a.why
		out = append(out, newEvent(ev))
	}
	var runs []*Event
	for _, r := range a.gave {
		if !a.stored(r) && !hasRun(runs, r) {
			runs = append(runs, r)
		}
	}
	return append(out, runs...)
}

// writeKept writes the act's kept files: H0 or the landed build, and the
// hyp of an owner act.
func (a *actx) writeKept() error {
	k := a.k
	if a.cmd.Name == "add" || a.cmd.Name == "land" {
		if err := k.writeFile(k.Store, dirBuilds+"/"+a.build, a.set.Encode()); err != nil {
			return err
		}
	}
	if a.owner() {
		b, err := k.Self.Bytes()
		if err != nil {
			return envFail("the hyp executable cannot be read")
		}
		if err := k.writeFile(k.Store, dirHyps+"/"+k.Self.Hash, b); err != nil {
			return err
		}
	}
	return nil
}

// repairCut writes the list of a cut act, under the exclusive lock.
func (k *K) repairCut() error {
	st, err := loadStore(k.Store)
	if err != nil {
		return err
	}
	for _, l := range st.Lists {
		if l.Virtual {
			if err := k.writeList(k.Store, l.Act, l.Hyp); err != nil {
				return err
			}
		}
	}
	return nil
}

// runAct runs an act: a first look and its examples with no lock, its kept
// files, then the exclusive lock, every check again, its events, and its
// list last. b holds the blocks of its arguments; argsOK tells whether they
// fit the usage line.
func (k *K) runAct(a *actx, b *blocks, argsOK bool) error {
	storeOK := k.storeBlocks(b, true)
	if !argsOK {
		return b.err()
	}
	if a.cmd.Name == "carry" {
		if !isStore(a.fromDir) {
			b.add(blocked("Store", "store/2", "%s holds no store", a.fromDir))
		} else {
			unlock, err := lockStore(a.fromDir, false)
			if err != nil {
				return err
			}
			from, err := loadStore(a.fromDir)
			unlock()
			if err != nil {
				return err
			}
			if err := from.twoAdds(); err != nil {
				return err
			}
			a.from = from
		}
	}
	if storeOK {
		unlock, err := lockStore(k.Store, false)
		if err != nil {
			return err
		}
		err = a.load()
		unlock()
		if err != nil {
			return err
		}
	}
	if err := a.check(b); err != nil {
		return err
	}
	if err := b.err(); err != nil {
		return err
	}
	if len(a.events()) == 0 {
		return nil
	}
	if err := a.writeKept(); err != nil {
		return err
	}
	unlock, err := lockStore(k.Store, true)
	if err != nil {
		return err
	}
	defer unlock()
	if err := k.repairCut(); err != nil {
		return err
	}
	if err := a.load(); err != nil {
		return err
	}
	var again blocks
	if err := a.check(&again); err != nil {
		return err
	}
	if err := again.err(); err != nil {
		return err
	}
	evs := a.events()
	for _, e := range evs {
		if err := k.writeFile(k.Store, e.path(), e.encode()); err != nil {
			return err
		}
	}
	if len(evs) > 0 && a.owner() {
		if err := k.writeList(k.Store, evs[0].ID, k.Self.Hash); err != nil {
			return err
		}
	}
	k.syncDirs(k.Store)
	k.moves = a.moves
	for _, e := range evs {
		k.println(lineOf(e))
	}
	return nil
}

// addEvent is the add event of the act, with the name given.
func (a *actx) addEvent(name string) *Event {
	ev := &Event{Kind: "add", Name: name, Words: a.words, BuildCall: a.call, Lines: a.lines, H0: a.build, Tail: a.tail, Hyp: a.k.Self.Hash, Actor: a.k.Actor}
	for _, x := range a.exs {
		ev.Examples = append(ev.Examples, ExampleRef{Key: x.Key, Hash: x.Hash, Data: x.Data})
	}
	return ev
}

// goalName is the name an add gives its Goal: the proquint of the first 4
// bytes of the sha256 of its add event, with the name empty.
func goalName(ev *Event) string {
	b, _ := hex.DecodeString(files.Sum(ev.encode())[:8])
	const cons, vows = "bdfghjklmnprstvz", "aiou"
	var parts []string
	for i := 0; i < len(b); i += 2 {
		n := int(b[i])<<8 | int(b[i+1])
		parts = append(parts, string([]byte{cons[n>>12&15], vows[n>>10&3], cons[n>>6&15], vows[n>>4&3], cons[n&15]}))
	}
	return strings.Join(parts, "-")
}

// addLines gives the Lines blocks of an add. Its examples are read when
// exsOK.
func (a *actx) addLines(b *blocks, exsOK bool) {
	name := a.name
	if name == "" {
		name = "the Goal"
	}
	gap := false
	for _, l := range a.lines {
		gap = gap || l.Kind == "gap"
	}
	if !gap {
		b.add(blocked("Lines", "goals/1", "%s has no gap line", name))
	}
	if !exsOK {
		return
	}
	has := map[int]bool{}
	for _, x := range a.exs {
		n := lineNum(x.Key)
		if n > len(a.lines) && !has[n] {
			b.add(blocked("Lines", "goals/2", "%s has no line-%d", name, n))
		}
		has[n] = true
	}
	for i := range a.lines {
		if !has[i+1] {
			b.add(blocked("Lines", "goals/2", "line-%d of %s has no example", i+1, name))
		}
	}
}

// lineKeeps tells whether the line of a withdraw keeps another example.
func (a *actx) lineKeeps() bool {
	n := lineNum(a.key)
	for _, key := range a.g.heldKeys() {
		if key != a.key && lineNum(key) == n {
			return true
		}
	}
	return false
}

// placeBlocks gives the Goal lines and Adds only blocks of a place.
func (a *actx) placeBlocks(b *blocks) {
	lacks := map[int]bool{}
	for _, x := range a.exs {
		if n := lineNum(x.Key); n > len(a.g.Lines) && !lacks[n] {
			lacks[n] = true
			b.add(blocked("Goal lines", "goals/2", "%s has no line-%d", a.name, n))
		}
	}
	for _, x := range a.exs {
		h, ok := a.g.Held[x.Key]
		if ok && h != x.Hash {
			b.add(blocked("Adds only", "adds", "%s %s differs from its placed version", a.name, x.Key))
		}
		if !ok && a.g.Withdrawn[x.Hash] {
			b.add(blocked("Adds only", "adds", "%s %s was withdrawn", a.name, x.Key))
		}
	}
}

// kindBlocks gives a block for each state of a check that breaks the kind of its
// line: Kind in an add, on H0; Goal kind in a place, on the Goal's last
// land, which is H0 with no land after the add. The hyp of the act
// computes the state of each check from the steps of its run.
func (a *actx) kindBlocks(b *blocks) {
	if a.cmd.Name != "add" && a.cmd.Name != "place" {
		return
	}
	guard, lines := "Line type", a.lines
	gapRule, keepRule, on := "types/1", "types/2", "H0"
	if a.cmd.Name == "place" {
		guard, lines = "Goal line type", a.g.Lines
		if a.g.LastLand != a.g.H0 {
			gapRule, keepRule, on = "types/3", "types/3", "the last land build="+short(a.g.LastLand)
		}
	}
	for _, x := range a.fresh {
		n := lineNum(x.Key)
		steps, ok := a.cache[x.Ex.Pair()]
		if n < 1 || n > len(lines) || !ok {
			continue
		}
		for _, m := range example.Marks(outputOf(steps, x.Ex), x.Ex) {
			switch {
			case lines[n-1].Kind == "gap" && m.Holds:
				b.add(blocked(guard, gapRule, "%s %s check=%s is met on %s: %s", a.name, x.Key, short(m.Check.Hash()), on, escapeCheck(m.Check.String())))
			case lines[n-1].Kind == "keep" && !m.Holds:
				b.add(blocked(guard, keepRule, "%s %s check=%s fails on %s: %s", a.name, x.Key, short(m.Check.Hash()), on, escapeCheck(m.Check.String())))
			}
		}
	}
}

// stableBlocks gives a Stable block for each run of a run or a carry whose
// pair and build have a run with other steps, in the store or earlier in
// the act. The block holds the run with the other steps and then the run
// that the act gives, each with its steps.
func (a *actx) stableBlocks(b *blocks) {
	if a.cmd.Name != "run" && a.cmd.Name != "carry" {
		return
	}
	for i, r := range a.gave {
		if kept := a.otherSteps(r, a.gave[:i]); kept != nil {
			b.list = append(b.list, block{
				guard: "Stable", label: "Stable", rule: "stable",
				text: fmt.Sprintf("%s pair=%s build=%s has a run with other steps", r.Name, short(r.Pair), short(r.Build)),
				tail: append(runRows(kept), runRows(r)...),
			})
		}
	}
}

// otherSteps gives the run of the pair and build of r with other steps
// that the store, or one of the runs before, holds, or nil. Of the store's
// runs it gives the one of the least id.
func (a *actx) otherSteps(r *Event, before []*Event) *Event {
	var kept *Event
	for _, s := range a.st.Events {
		if sameRun(s, r) && !sameSteps(s, r) && (kept == nil || s.ID < kept.ID) {
			kept = s
		}
	}
	if kept != nil {
		return kept
	}
	for _, s := range before {
		if sameRun(s, r) && !sameSteps(s, r) {
			return s
		}
	}
	return nil
}

// metBlock gives the Met block of a land on a build that is no candidate
// by the states of the checks that the hyp of the land computes.
func (a *actx) metBlock(b *blocks) {
	key, c, failed, ok := a.g.gap(a.build)
	switch {
	case ok:
	case failed:
		b.add(blocked("Met", "candidates/2", "%s %s check=%s is failed on build=%s by hyp=%s", a.name, key, short(c.Hash()), short(a.build), short(a.k.Self.Hash)))
	default:
		b.add(blocked("Met", "candidates/2", "%s %s check=%s has no state on build=%s by hyp=%s", a.name, key, short(c.Hash()), short(a.build), short(a.k.Self.Hash)))
	}
}

// newAct parses the arguments every act shares. It tells whether they fit
// the usage line; each block goes to b.
func (k *K) newAct(b *blocks, name string, args []string, valued []string, npos int) (*actx, *argv, bool) {
	c := findCommand(name)
	a := &actx{k: k, cmd: c}
	if c.Who == "owner" {
		valued = append(valued, "--after")
	}
	av, err := parseArgs(args, valued, nil)
	if err != nil {
		b.add(err)
		return a, nil, false
	}
	if len(av.pos) != npos {
		b.add(usage(name))
		return a, av, false
	}
	a.after = av.vals["--after"]
	if name != "carry" && name != "add" {
		a.name = av.pos[0]
		if !goodName(a.name) {
			b.add(badArg("%s is not a Goal name", a.name))
			return a, av, false
		}
	}
	return a, av, true
}

func need(av *argv, cmd string, flags ...string) error {
	for _, f := range flags {
		if len(av.vals[f]) == 0 {
			return badArg("%s needs %s", cmd, f)
		}
	}
	return nil
}

func cmdAdd(k *K, args []string) error {
	var b blocks
	a, av, ok := k.newAct(&b, "add", args, []string{"--base", "--words", "--build", "--line", "--examples"}, 0)
	if ok {
		ok, _ = b.keep(need(av, "add", "--base", "--words", "--examples"))
	}
	if ok {
		a.baseArg, a.words, a.exDir = av.one("--base"), av.one("--words"), av.one("--examples")
		if _, has := av.vals["--build"]; has {
			a.call = av.one("--build")
			if _, _, err := example.SplitCall(a.call); err != nil {
				b.add(badArg("--build takes a call that splits into words: %s", err.Error()))
				ok = false
			}
		}
		for _, l := range av.vals["--line"] {
			kind, text, good := strings.Cut(l, ":")
			if !good || (kind != "gap" && kind != "keep") {
				b.add(badArg("--line takes gap: TEXT or keep: TEXT"))
				ok = false
				break
			}
			a.lines = append(a.lines, LineDef{Kind: kind, Text: strings.TrimLeft(text, " ")})
		}
	}
	return k.runAct(a, &b, ok)
}

func cmdPlace(k *K, args []string) error {
	var b blocks
	a, av, ok := k.newAct(&b, "place", args, []string{"--examples"}, 1)
	if ok {
		ok, _ = b.keep(need(av, "place", "--examples"))
	}
	if ok {
		a.exDir = av.one("--examples")
	}
	return k.runAct(a, &b, ok)
}

func cmdWithdraw(k *K, args []string) error {
	var b blocks
	a, av, ok := k.newAct(&b, "withdraw", args, []string{"--why"}, 2)
	if ok {
		ok, _ = b.keep(need(av, "withdraw", "--why"))
	}
	if ok {
		a.key, a.why = av.pos[1], av.one("--why")
		if !keyRe.MatchString(a.key) {
			b.add(badArg("%s is not line-N/KEY", a.key))
			ok = false
		}
	}
	return k.runAct(a, &b, ok)
}

func cmdRun(k *K, args []string) error {
	var b blocks
	a, av, ok := k.newAct(&b, "run", args, nil, 2)
	if ok {
		a.buildArg = av.pos[1]
	}
	return k.runAct(a, &b, ok)
}

func cmdCarry(k *K, args []string) error {
	var b blocks
	a, av, ok := k.newAct(&b, "carry", args, nil, 1)
	if ok {
		a.fromDir = av.pos[0]
	}
	return k.runAct(a, &b, ok)
}

func cmdLand(k *K, args []string) error {
	var b blocks
	a, av, ok := k.newAct(&b, "land", args, nil, 2)
	if ok {
		a.buildArg = av.pos[1]
	}
	return k.runAct(a, &b, ok)
}

func cmdClose(k *K, args []string) error {
	var b blocks
	a, av, ok := k.newAct(&b, "close", args, []string{"--why"}, 1)
	if ok {
		ok, _ = b.keep(need(av, "close", "--why"))
	}
	if ok {
		a.why = av.one("--why")
	}
	return k.runAct(a, &b, ok)
}
