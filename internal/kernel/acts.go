package kernel

import (
	"encoding/hex"
	"os"
	"sort"
	"strings"

	"github.com/dat9uy/hyp/internal/example"
	"github.com/dat9uy/hyp/internal/files"
)

// actx is one act as it runs: its arguments, the store it read, and the
// verdicts it gave.
type actx struct {
	k      *K
	cmd    *command
	name   string
	newHyp bool
	after  []string

	words    string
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
	cache    map[string][]byte // output by do + look pair, on a.build
	gave     []*Event          // the results the act gives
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
	a.tail = nil
	var ids []string
	for id := range st.Events {
		ids = append(ids, id)
	}
	for _, t := range a.after {
		id, n := resolve(t, ids)
		if n == 0 {
			return badArg("tails/1", "%s names no event", t)
		}
		if n > 1 {
			return badArg("ids/2", "%s names more than one", t)
		}
		a.tail = append(a.tail, id)
	}
	return nil
}

// check runs the command's checks in order. Before the first check that
// reads verdicts, the act gives them.
func (a *actx) check() error {
	for _, c := range a.cmd.Checks {
		if needsVerdicts[c] {
			if err := a.produce(); err != nil {
				return err
			}
		}
		if err := checkFn(c)(a); err != nil {
			return err
		}
	}
	if a.cmd.Name == "add" || a.cmd.Name == "land" {
		return a.useBuild()
	}
	return nil
}

// verdicts runs one example on a.set once for its do + look pair, and
// gives one result for each of its checks, for a key.
func (a *actx) verdicts(goal string, x exFile) ([]*Event, error) {
	if a.cache == nil {
		a.cache = map[string][]byte{}
	}
	pair := x.Ex.Pair()
	out, ok := a.cache[pair]
	if !ok {
		var err error
		out, err = a.k.runOne(a.set, x.Ex, func() (*Store, error) { return a.st, nil })
		if err != nil {
			return nil, err
		}
		a.cache[pair] = out
	}
	var rs []*Event
	for _, m := range example.Marks(out, x.Ex) {
		v := "met"
		if !m.Holds {
			v = "failed"
		}
		rs = append(rs, newEvent(&Event{Kind: "result", Name: goal, Key: x.Key, Pair: pair, CheckID: m.Check.Hash(),
			Build: a.build, Judge: a.k.Self.Hash, Verdict: v, Check: m.Check.String()}))
	}
	return rs, nil
}

// useBuild reads the act's build once.
func (a *actx) useBuild() error {
	if a.buildSet {
		return nil
	}
	var err error
	switch a.cmd.Name {
	case "add":
		a.set, a.build, err = a.k.resolveBuild(a.baseArg, func() (*Store, error) { return a.st, nil }, false)
	case "place":
		a.build = a.g.H0
		a.set, err = a.st.keptBuild(a.g.H0)
	case "run":
		a.set, a.build, err = a.k.resolveBuild(a.buildArg, func() (*Store, error) { return a.st, nil }, false)
	case "land":
		a.set, a.build, err = a.k.resolveBuild(a.buildArg, nil, true)
	}
	if err != nil {
		return err
	}
	a.buildSet = true
	return nil
}

// produce gives the act's verdicts: on H0 for an add or a place, on BUILD
// for a run, and the results a take copies.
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
			rs, err := a.verdicts(a.name, x)
			if err != nil {
				return err
			}
			a.gave = append(a.gave, rs...)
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
			rs, err := a.verdicts(a.name, exFile{Key: key, Hash: h, Data: b, Ex: ex})
			if err != nil {
				return err
			}
			a.gave = append(a.gave, rs...)
		}
	case "take":
		var ids []string
		for id, e := range a.from.Events {
			if e.Kind == "result" {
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
			a.gave = append(a.gave, r)
		}
		// A take copies results in no order; the other acts give them in
		// key order, then in the order of the checks.
		sortResults(a.gave, a.gs)
	}
	return nil
}

// stored tells whether the store holds this verdict already.
func (a *actx) stored(r *Event) bool {
	if a.st.Events[r.ID] != nil {
		return true
	}
	for _, s := range a.st.Events {
		if sameVerdict(s, r) && s.Verdict == r.Verdict {
			return true
		}
	}
	return false
}

// sameVerdict tells whether two results give a verdict on one check of one
// key, on one build, by one judge.
func sameVerdict(s, r *Event) bool {
	return s.Kind == "result" && !s.old && s.Name == r.Name && s.Key == r.Key && s.Pair == r.Pair &&
		s.CheckID == r.CheckID && s.Build == r.Build && s.Judge == r.Judge
}

// events gives the events the act writes, its own event first.
func (a *actx) events() []*Event {
	var out []*Event
	ev := &Event{Kind: a.cmd.Name, Name: a.name, Tail: a.tail, Hyp: a.k.Self.Hash}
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
	for _, r := range a.gave {
		if !a.stored(r) {
			out = append(out, r)
		}
	}
	return out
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
// list last.
func (k *K) runAct(a *actx) error {
	unlock, err := lockStore(k.Store, false)
	if err != nil {
		return err
	}
	err = a.load()
	unlock()
	if err != nil {
		return err
	}
	if err := a.check(); err != nil {
		return err
	}
	if len(a.events()) == 0 {
		return nil
	}
	if err := a.writeKept(); err != nil {
		return err
	}
	unlock, err = lockStore(k.Store, true)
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
	if err := a.check(); err != nil {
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
	for _, e := range evs {
		k.println(lineOf(e))
	}
	return nil
}

func guardOwnerActs(a *actx) error {
	if a.st.Clone {
		return refused("Owner acts: this store is a clone; it takes runs only")
	}
	if a.k.Actor != "owner" {
		return refused("Owner acts: only the owner can %s", a.cmd.Name)
	}
	return nil
}

func guardKnownHyp(a *actx) error {
	if a.st.ownerActs() == 0 || (a.owner() && a.newHyp) {
		return nil
	}
	for _, e := range a.st.Events {
		if e.owner() && e.Hyp == a.k.Self.Hash {
			return nil
		}
	}
	return refused("Known hyp: hyp=%s is named by no owner act of this store", short(a.k.Self.Hash))
}

// addEvent is the add event of the act, with the name given.
func (a *actx) addEvent(name string) *Event {
	ev := &Event{Kind: "add", Name: name, Words: a.words, Lines: a.lines, H0: a.build, Tail: a.tail, Hyp: a.k.Self.Hash}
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

func checkName(a *actx) error {
	if a.cmd.Name == "add" {
		if err := a.useBuild(); err != nil {
			return err
		}
		a.name = goalName(a.addEvent(""))
		for _, e := range a.st.Events {
			if e.Kind == "add" && e.Name == a.name {
				return refused("%s exists", a.name)
			}
		}
		return nil
	}
	if a.g == nil {
		return refusedBy("names/5", "no Goal named %s", a.name)
	}
	return nil
}

func checkKey(a *actx) error {
	if _, ok := a.g.Held[a.key]; !ok {
		return refused("%s has no %s", a.name, a.key)
	}
	return nil
}

func guardLines(a *actx) error {
	switch a.cmd.Name {
	case "add":
		if len(a.lines) > 10 {
			return refused("Lines: %s has %d lines; the most is 10", a.name, len(a.lines))
		}
		gap := false
		for _, l := range a.lines {
			gap = gap || l.Kind == "gap"
		}
		if !gap {
			return refused("Lines: %s has no gap line", a.name)
		}
		has := map[int]bool{}
		for _, x := range a.exs {
			n := lineNum(x.Key)
			if n > len(a.lines) {
				return refused("Lines: %s has no line-%d", a.name, n)
			}
			has[n] = true
		}
		for i := range a.lines {
			if !has[i+1] {
				return refused("Lines: line-%d of %s has no example", i+1, a.name)
			}
		}
	case "place":
		for _, x := range a.exs {
			if n := lineNum(x.Key); n > len(a.g.Lines) {
				return refused("Lines: %s has no line-%d", a.name, n)
			}
		}
	case "withdraw":
		n := lineNum(a.key)
		for _, key := range a.g.heldKeys() {
			if key != a.key && lineNum(key) == n {
				return nil
			}
		}
		return refused("Lines: line-%d of %s would have no example", n, a.name)
	}
	return nil
}

func guardKind(a *actx) error {
	lines := a.lines
	if a.g != nil {
		lines = a.g.Lines
	}
	for _, r := range a.gave {
		n := lineNum(r.Key)
		if n < 1 || n > len(lines) {
			continue
		}
		switch {
		case lines[n-1].Kind == "gap" && r.Verdict == "met":
			return refused("Kind: %s %s check=%s is met on H0: %s", a.name, r.Key, short(r.CheckID), escapeCheck(r.Check))
		case lines[n-1].Kind == "guard" && r.Verdict == "failed":
			return refused("Kind: %s %s check=%s fails on H0: %s", a.name, r.Key, short(r.CheckID), escapeCheck(r.Check))
		}
	}
	return nil
}

func guardAddsOnly(a *actx) error {
	for _, x := range a.exs {
		h, ok := a.g.Held[x.Key]
		if ok && h != x.Hash {
			return refused("Adds only: %s %s differs from its placed version", a.name, x.Key)
		}
		if !ok && a.g.Withdrawn[x.Hash] {
			return refused("Adds only: %s %s was withdrawn", a.name, x.Key)
		}
	}
	return nil
}

func guardStable(a *actx) error {
	for _, r := range a.gave {
		for _, s := range a.st.Events {
			if sameVerdict(s, r) && s.Verdict != r.Verdict {
				return refused("Stable: %s %s check=%s was %s and is now %s on build=%s", r.Name, r.Key, short(r.CheckID), s.Verdict, r.Verdict, short(r.Build))
			}
		}
	}
	return nil
}

func guardMet(a *actx) error {
	if err := a.useBuild(); err != nil {
		return err
	}
	key, c, failed, ok := a.g.gap(a.build)
	switch {
	case ok:
		return nil
	case failed:
		return refused("Met: %s %s check=%s is failed on build=%s", a.name, key, short(c.Hash()), short(a.build))
	}
	return refused("Met: %s %s check=%s has no verdict on build=%s", a.name, key, short(c.Hash()), short(a.build))
}

func guardNotEnded(a *actx) error {
	if a.g.Ended != "" {
		return refused("Not ended: %s is %s", a.name, a.g.Ended)
	}
	return nil
}

// readFolders reads, at the command line and before any check, the
// examples folder and a BUILD that names a folder.
func (a *actx) readFolders(build string) error {
	if a.exDir != "" {
		exs, err := readExamples(a.exDir, a.name, true)
		if err != nil {
			return err
		}
		a.exs = exs
	}
	if fi, err := os.Stat(build); build != "" && err == nil && fi.IsDir() {
		set, h, err := a.k.resolveBuild(build, nil, false)
		if err != nil {
			return err
		}
		a.set, a.build, a.buildSet = set, h, true
	}
	return nil
}

// newAct parses the arguments every act shares, after HYP_STORE and
// HYP_ACTOR.
func (k *K) newAct(name string, args []string, valued []string, npos int) (*actx, *argv, error) {
	if err := k.needActor(); err != nil {
		return nil, nil, err
	}
	c := findCommand(name)
	var flags []string
	if c.Who == "owner" {
		valued = append(valued, "--after")
		flags = []string{"--new-hyp"}
	}
	av, err := parseArgs(args, valued, flags)
	if err != nil {
		return nil, nil, err
	}
	if len(av.pos) != npos {
		return nil, nil, usage(name)
	}
	if err := k.haveStore(); err != nil {
		return nil, nil, err
	}
	a := &actx{k: k, cmd: c, after: av.vals["--after"], newHyp: av.bools["--new-hyp"]}
	if name != "take" && name != "add" {
		a.name = av.pos[0]
		if !goodName(a.name) {
			return nil, nil, badArg("names/5", "%s is not a Goal name", a.name)
		}
	}
	return a, av, nil
}

func need(av *argv, cmd string, flags ...string) error {
	for _, f := range flags {
		if len(av.vals[f]) == 0 {
			return badArg("calls/2", "%s needs %s", cmd, f)
		}
	}
	return nil
}

func cmdAdd(k *K, args []string) error {
	a, av, err := k.newAct("add", args, []string{"--base", "--words", "--line", "--examples"}, 0)
	if err != nil {
		return err
	}
	if err := need(av, "add", "--base", "--words", "--examples"); err != nil {
		return err
	}
	a.baseArg, a.words, a.exDir = av.one("--base"), av.one("--words"), av.one("--examples")
	for _, l := range av.vals["--line"] {
		kind, text, ok := strings.Cut(l, ":")
		if !ok || (kind != "gap" && kind != "guard") {
			return badArg("calls/2", "--line takes gap: TEXT or guard: TEXT")
		}
		a.lines = append(a.lines, LineDef{Kind: kind, Text: strings.TrimLeft(text, " ")})
	}
	if err := a.readFolders(a.baseArg); err != nil {
		return err
	}
	return k.runAct(a)
}

func cmdPlace(k *K, args []string) error {
	a, av, err := k.newAct("place", args, []string{"--examples"}, 1)
	if err != nil {
		return err
	}
	if err := need(av, "place", "--examples"); err != nil {
		return err
	}
	a.exDir = av.one("--examples")
	if err := a.readFolders(""); err != nil {
		return err
	}
	return k.runAct(a)
}

func cmdWithdraw(k *K, args []string) error {
	a, av, err := k.newAct("withdraw", args, []string{"--why"}, 2)
	if err != nil {
		return err
	}
	if err := need(av, "withdraw", "--why"); err != nil {
		return err
	}
	a.key, a.why = av.pos[1], av.one("--why")
	if !keyRe.MatchString(a.key) {
		return badArg("calls/2", "%s is not line-N/KEY", a.key)
	}
	return k.runAct(a)
}

func cmdRun(k *K, args []string) error {
	a, av, err := k.newAct("run", args, nil, 2)
	if err != nil {
		return err
	}
	a.buildArg = av.pos[1]
	if err := a.readFolders(a.buildArg); err != nil {
		return err
	}
	return k.runAct(a)
}

func cmdTake(k *K, args []string) error {
	a, av, err := k.newAct("take", args, nil, 1)
	if err != nil {
		return err
	}
	a.fromDir = av.pos[0]
	if !isStore(a.fromDir) {
		return badArg("store/3", "%s holds no store", a.fromDir)
	}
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
	return k.runAct(a)
}

func cmdLand(k *K, args []string) error {
	a, av, err := k.newAct("land", args, nil, 2)
	if err != nil {
		return err
	}
	a.buildArg = av.pos[1]
	if err := a.readFolders(a.buildArg); err != nil {
		return err
	}
	return k.runAct(a)
}

func cmdClose(k *K, args []string) error {
	a, av, err := k.newAct("close", args, []string{"--why"}, 1)
	if err != nil {
		return err
	}
	if err := need(av, "close", "--why"); err != nil {
		return err
	}
	a.why = av.one("--why")
	return k.runAct(a)
}
