package kernel

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/dat9uy/hyp/internal/example"
	"github.com/dat9uy/hyp/internal/files"
	"github.com/dat9uy/hyp/internal/model"
)

// The small world of the walk: two actors (owner and bot), two hyps, H0 and
// two builds, three examples at the add and one more a place brings, a
// withdraw, and a carry from a clone.

var (
	hyp1 = Hyp{Hash: files.Sum([]byte("hyp one")), Bytes: func() ([]byte, error) { return []byte("hyp one"), nil }}
	hyp2 = Hyp{Hash: files.Sum([]byte("hyp two")), Bytes: func() ([]byte, error) { return []byte("hyp two"), nil }}
)

const (
	gH0 = "hello\n"
	gB1 = "hi there\n"
	gB2 = "oh hi\n"
)

func exText(look, see string) string {
	return "-- words --\nw\n-- look --\n" + look + "\n-- see --\n" + see + "\n"
}

// fixture writes the builds and the example folders the tests name.
func fixture(t *testing.T) string {
	t.Helper()
	d := t.TempDir()
	w := func(p, s string) {
		p = filepath.Join(d, p)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	w("h0/greeting", gH0)
	w("b1/greeting", gB1)
	w("b2/greeting", gB2)
	w("ex1/line-1/a.txtar", exText("cat greeting", "hi"))
	w("ex1/line-1/t.txtar", exText("cat greeting", "there"))
	w("ex1/line-2/u.txtar", exText("unstable", "one"))
	w("ex2/line-1/b.txtar", exText("cat greeting", "oh"))
	w("exc/line-1/a.txtar", exText("cat greeting", "hi t"))
	w("exk/line-1/c.txtar", exText("cat greeting", "hello"))
	w("ext/line-1/t.txtar", exText("cat greeting", "there"))
	w("exg/line-1/g.txtar", exText("cat greeting", "h"))
	return d
}

// fakeRun runs the world's examples in memory. The example "unstable"
// prints one, except on b1 once a mark file of the world exists.
func fakeRun(world string) Runner {
	return func(set files.Set, ex *example.Example, setup func(string) error) ([]Step, error) {
		g := ""
		for _, f := range set {
			if f.Path == "greeting" {
				g = string(f.Data)
			}
		}
		out := g
		if strings.TrimSpace(ex.Look) == "unstable" {
			out = "one\n"
			if g == gB1 {
				m := filepath.Join(world, "mark")
				if _, err := os.Stat(m); err == nil {
					out = "two\n"
				} else if err := os.WriteFile(m, nil, 0o644); err != nil {
					return nil, err
				}
			}
		}
		return []Step{{Exit: 0, Output: out}}, nil
	}
}

type res struct {
	code     int
	out, err string
	req      string // the request row the reply starts with
}

// proquintRe matches a name that an add gives its Goal.
var proquintRe = regexp.MustCompile(`\b[bdfghjklmnprstvz][aiou][bdfghjklmnprstvz][aiou][bdfghjklmnprstvz]-[bdfghjklmnprstvz][aiou][bdfghjklmnprstvz][aiou][bdfghjklmnprstvz]\b`)

// nameOf is the name an add gave the Goal that the tests call alias in the
// world, or alias itself before that add.
func nameOf(world, alias string) string {
	if b, err := os.ReadFile(filepath.Join(world, "name-"+alias)); err == nil {
		return string(b)
	}
	return alias
}

// mapArgs gives the arguments of one command in the world: the folders of
// the fixture, and the Goal's name for its alias. An add takes no name, so
// the alias that follows add in a test is dropped and given back.
func mapArgs(fx, world string, args []string) ([]string, string) {
	args = append([]string{}, args...)
	alias := ""
	if len(args) > 1 && args[0] == "add" {
		alias = args[1]
		args = append(args[:1:1], args[2:]...)
	}
	for i, a := range args {
		switch {
		case a == "h0" || a == "b1" || a == "b2" || strings.HasPrefix(a, "ex"):
			args[i] = filepath.Join(fx, a)
		case a == "@clone":
			args[i] = filepath.Join(world, "clone")
		case i == 1 && args[0] != "add":
			args[i] = nameOf(world, a)
		}
	}
	return args, alias
}

// keepName keeps the name an add printed under its alias in the world.
func keepName(world, alias, out string) {
	m := regexp.MustCompile(`(?m)^event add [0-9a-f]+: added (\S+) with `).FindStringSubmatch(out)
	if alias == "" || m == nil {
		return
	}
	p := filepath.Join(world, "name-"+alias)
	os.Remove(p) // a world shares its files with the world it was linked from
	if err := os.WriteFile(p, []byte(m[1]), 0o644); err != nil {
		panic(err)
	}
}

// do runs one hyp command in the world, with the folders of the fixture.
// The world's store is made as hyp init makes one.
func do(fx, world, store, actor string, h Hyp, args ...string) res {
	if store == "store" {
		if err := os.MkdirAll(filepath.Join(world, store, dirEvents), 0o755); err != nil {
			panic(err)
		}
	}
	var o, e bytes.Buffer
	k := &K{Store: filepath.Join(world, store), StoreSet: true, Actor: actor, Out: &o, Err: &e, Self: h, Run: fakeRun(world), NoSync: true}
	args, alias := mapArgs(fx, world, args)
	code := k.Main(args)
	keepName(world, alias, o.String())
	r := res{code: code, out: o.String(), err: e.String()}
	// The reply starts with the request row: on stderr for a refused call.
	head := &r.out
	if code == 1 || code == 2 {
		head = &r.err
	}
	row, rest, _ := strings.Cut(*head, "\n")
	if want := requestRow(actor, args); row != want {
		panic(fmt.Sprintf("%v: the reply starts with %q, want %q", args, row, want))
	}
	r.req, *head = row, rest
	return r
}

type op struct {
	name  string
	act   string // the act of the move rows
	actor string
	h     Hyp
	args  []string
	build string // greeting of the build a run or land names
}

var ops = []op{
	{name: "add", act: "add", actor: "owner", h: hyp1, args: []string{"add", "greet", "--base", "h0", "--words", "Say hi.", "--line", "gap: hi", "--line", "keep: one", "--examples", "ex1"}},
	{name: "add-by-bot", act: "add", actor: "bot", h: hyp1, args: []string{"add", "greet", "--base", "h0", "--words", "Say hi.", "--line", "gap: hi", "--line", "keep: one", "--examples", "ex1"}},
	{name: "place-by-hyp2", act: "place", actor: "owner", h: hyp2, args: []string{"place", "greet", "--examples", "ex2"}},
	{name: "withdraw-t", act: "withdraw", actor: "owner", h: hyp1, args: []string{"withdraw", "greet", "line-1/t", "--why", "not needed"}},
	{name: "run-b1", act: "run", actor: "bot", h: hyp1, build: gB1, args: []string{"run", "greet", "b1"}},
	{name: "run-b2", act: "run", actor: "bot", h: hyp1, build: gB2, args: []string{"run", "greet", "b2"}},
	{name: "run-b1-by-hyp2", act: "run", actor: "bot", h: hyp2, build: gB1, args: []string{"run", "greet", "b1"}},
	{name: "carry", act: "carry", actor: "bot", h: hyp1, args: []string{"carry", "@clone"}},
	{name: "land-b1", act: "land", actor: "owner", h: hyp1, build: gB1, args: []string{"land", "greet", "b1"}},
	{name: "close", act: "close", actor: "owner", h: hyp1, args: []string{"close", "greet", "--why", "not needed"}},
}

func buildHash(greeting string) string {
	return files.Set{{Path: "greeting", Data: []byte(greeting)}}.Hash()
}

// snap is what the test reads of a store, computed apart from the kernel's
// Goal and guards: from the event files alone.
type snap struct {
	exists, clone bool
	ended         string
	held          map[string]string
	pair          map[string]string           // key -> do + look pair of the example held
	ex            map[string]*example.Example // key -> example held
	runs          []*Event
	files         map[string]bool
	cands         map[string]bool
	mark          bool
}

func (s *snap) state() string {
	switch {
	case !s.exists:
		return stAbsent
	case s.ended != "":
		return s.ended
	case len(s.cands) > 0:
		return stOpenHas
	}
	return stOpenNo
}

func read(t *testing.T, world string) *snap {
	t.Helper()
	st, err := loadStore(filepath.Join(world, "store"))
	if err != nil {
		t.Fatal(err)
	}
	s := &snap{held: map[string]string{}, pair: map[string]string{}, ex: map[string]*example.Example{}, files: map[string]bool{}, cands: map[string]bool{}, clone: st.Clone != ""}
	for p := range st.Files {
		s.files[p] = true
	}
	_, err = os.Stat(filepath.Join(world, "mark"))
	s.mark = err == nil
	withdrawn := map[string]bool{}
	for _, e := range st.Events {
		switch e.Kind {
		case "add":
			s.exists = true
			fallthrough
		case "place":
			for _, x := range e.Examples {
				s.held[x.Key] = x.Hash
				ex, err := example.Parse(x.Data)
				if err != nil {
					t.Fatal(err)
				}
				s.pair[x.Key] = ex.Pair()
				s.ex[x.Key] = ex
			}
		case "withdraw":
			withdrawn[e.Key] = true
		case "land":
			s.ended = stLanded
		case "close":
			s.ended = stClosed
		case "run":
			s.runs = append(s.runs, e)
		}
	}
	for k := range withdrawn {
		delete(s.held, k)
	}
	builds := map[string]bool{}
	for _, r := range s.runs {
		builds[r.Build] = true
	}
	h0 := buildHash(gH0)
	for b := range builds {
		if b == h0 {
			continue
		}
		ok := len(s.held) > 0
		for k := range s.held {
			// Each check needs a met state from a run of its pair on b,
			// and no failed one: the output of a run is its one step here.
			for _, c := range s.ex[k].Checks {
				met, failed := false, false
				for _, r := range s.runs {
					if r.Pair == s.pair[k] && r.Build == b {
						holds := c.Holds([]byte(r.Steps[0].Output + "exit 0\n"))
						met = met || holds
						failed = failed || !holds
					}
				}
				ok = ok && met && !failed
			}
		}
		if ok {
			s.cands[b] = true
		}
	}
	return s
}

// expectOut is the output that a run of the pair of a held key writes on a
// build, as the world's examples give it.
func expectOut(key, greeting string, mark bool) string {
	if key == "line-2/u" {
		if greeting == gB1 && mark {
			return "two\n"
		}
		return "one\n"
	}
	return greeting
}

// runFate reads, for one run that an act gives, the runs a store holds of
// its pair, build and hyp: had tells whether one has the same output, and
// other whether one has another output.
func runFate(runs []*Event, pair, build, out string) (had, other bool) {
	for _, r := range runs {
		if r.Pair == pair && r.Build == build {
			if r.Steps[0].Output == out {
				had = true
			} else {
				other = true
			}
		}
	}
	return
}

// refuses predicts, apart from the guard functions, whether the act is
// refused, and its exit code.
func refuses(o op, pre *snap, clonePre *snap) (bool, int) {
	if o.name == "add-by-bot" {
		return true, 2 // a runner's owner act is refused by every store
	}
	return refusesInStore(o, pre, clonePre), 1
}

// refusesInStore predicts whether an act is refused by what the store
// holds.
func refusesInStore(o op, pre *snap, clonePre *snap) bool {
	open := pre.exists && pre.ended == ""
	switch o.name {
	case "add":
		return pre.exists
	case "place-by-hyp2":
		// Nothing new: ex2 brings only line-1/b, once placed.
		return !open || pre.held["line-1/b"] != ""
	case "close":
		return !open
	case "withdraw-t":
		return !open || pre.held["line-1/t"] == ""
	case "run-b1", "run-b2", "run-b1-by-hyp2":
		if !open {
			return true
		}
		b := buildHash(o.build)
		news, stable := false, false
		for k := range pre.held {
			had, other := runFate(pre.runs, pre.pair[k], b, expectOut(k, o.build, pre.mark))
			news = news || !had
			stable = stable || other
		}
		return !news || stable // Nothing new, or Stable
	case "carry":
		heldPair := map[string]bool{}
		for k := range pre.held {
			heldPair[pre.pair[k]] = true
		}
		copies, stable := false, false
		for _, c := range clonePre.runs {
			if !open || !heldPair[c.Pair] {
				continue
			}
			had, other := runFate(pre.runs, c.Pair, c.Build, c.Steps[0].Output)
			copies = copies || !had
			stable = stable || other
		}
		return !copies || stable // Nothing new, or Stable
	case "land-b1":
		return !open || !pre.cands[buildHash(gB1)]
	}
	panic(o.name)
}

// leadsTo gives the states a move row of the act leads to from state ps,
// read from the rows alone: a From state of open holds both open states.
func leadsTo(act, ps string) map[string]bool {
	to := map[string]bool{}
	for _, m := range Moves {
		if m.Act == act && (m.From == ps || (m.From == stOpen && (ps == stOpenNo || ps == stOpenHas))) {
			to[m.To] = true
		}
	}
	return to
}

// linkTree copies a world with hard links: store files never change.
func linkTree(t *testing.T, src, dst string) {
	t.Helper()
	err := filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		q := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(q, 0o755)
		}
		return os.Link(p, q)
	})
	if err != nil {
		t.Fatal(err)
	}
}

func status(fx, world string) string {
	r := do(fx, world, "store", "bot", hyp1, "status", "greet")
	return r.out + r.err
}

func stateOf(fx, world string) string {
	for _, l := range strings.Split(status(fx, world), "\n") {
		if s, ok := strings.CutPrefix(l, "state state: "); ok {
			s, _, _ = strings.Cut(s, " hyp=")
			return s
		}
	}
	return stAbsent
}

// step runs one act on a world and checks the move rows and the invariants.
func step(t *testing.T, fx, world string, o op, hist []string) {
	t.Helper()
	fail := func(format string, a ...any) {
		t.Helper()
		t.Fatalf("after %v then %s: "+format, append([]any{hist, o.name}, a...)...)
	}
	var clonePre *snap
	if o.name == "carry" {
		if _, err := os.Stat(filepath.Join(world, "clone")); err != nil {
			do(fx, world, "store", "bot", hyp1, "clone", "@clone")
		}
		if _, err := os.Stat(filepath.Join(world, "clone")); err == nil {
			do(fx, world, "clone", "bot", hyp1, "run", "greet", "b1")
			cs, err := loadStore(filepath.Join(world, "clone"))
			if err != nil {
				t.Fatal(err)
			}
			clonePre = &snap{}
			for _, e := range cs.Events {
				if e.Kind == "run" {
					clonePre.runs = append(clonePre.runs, e)
				}
			}
		} else {
			clonePre = &snap{}
		}
	}
	pre := read(t, world)
	if got := stateOf(fx, world); got != pre.state() {
		fail("status says %q, the candidate rule says %q", got, pre.state())
	}
	want, code := refuses(o, pre, clonePre)
	r := do(fx, world, "store", o.actor, o.h, append([]string{}, o.args...)...)
	post := read(t, world)
	var added []string
	for p := range post.files {
		if !pre.files[p] {
			added = append(added, p)
		}
	}
	sort.Strings(added)
	if want {
		if r.code != code {
			fail("want a refusal with exit %d, got exit %d: %s%s", code, r.code, r.out, r.err)
		}
		if len(added) > 0 || post.state() != pre.state() {
			fail("a refused act wrote %v", added)
		}
		if r.out != "" {
			fail("a refused act printed %q", r.out)
		}
		return
	}
	if r.code != 0 {
		fail("want exit 0, got %d: %s%s", r.code, r.out, r.err)
	}
	st, _ := loadStore(filepath.Join(world, "store"))
	var newEvents []*Event
	var newLists []string
	for _, p := range added {
		d, id, _ := strings.Cut(p, "/")
		if d == dirLists {
			newLists = append(newLists, p)
		}
		if d != dirEvents {
			continue
		}
		e := st.Events[id]
		newEvents = append(newEvents, e)
		switch {
		case e.Kind == "run":
		case e.owner():
			// Invariant 9: only the owner's acts, and none in a clone.
			if o.actor != "owner" || pre.clone {
				fail("an owner act by %s", o.actor)
			}
		}
		if e.owner() && pre.ended != "" {
			fail("an act followed a land or a close") // Invariant 7.
		}
	}
	// Invariant 7 for runs and carries too.
	if pre.ended != "" && len(newEvents) > 0 {
		fail("an act wrote after a land or a close")
	}
	// The move rows: the state after is one that a move row of the act
	// leads to from the state before, and an act writes an event.
	if len(newEvents) == 0 {
		fail("an act wrote no event")
	}
	if !leadsTo(o.act, pre.state())[post.state()] {
		fail("%s leads from %q to %q, which no move row gives", o.act, pre.state(), post.state())
	}
	// Invariant 1: status shows the state the candidate rule gives.
	if got := stateOf(fx, world); got != post.state() {
		fail("status says %q, the candidate rule says %q", got, post.state())
	}
	// Invariant 3: one set of events gives one state, in any order.
	v := st.view(len(st.Lists)-1, false)
	g1 := goals(v)[nameOf(world, "greet")].State()
	for i, j := 0, len(v.Events)-1; i < j; i, j = i+1, j-1 {
		v.Events[i], v.Events[j] = v.Events[j], v.Events[i]
	}
	if g2 := goals(v)[nameOf(world, "greet")].State(); g1 != g2 {
		fail("one set of events gives %q and %q", g1, g2)
	}
	// Invariant 4: a read prints the same bytes twice.
	if a, b := status(fx, world), status(fx, world); a != b {
		fail("two status reads differ")
	}
	// The move rows: right after the request row, one for each Goal the act
	// moved, with the path of the move of its act from the state before to
	// the state after.
	wantMove := row("move", movePath(o.act, pre.state(), post.state()), nameOf(world, "greet"))
	if movePath(o.act, pre.state(), post.state()) == "" || !strings.HasPrefix(r.out, wantMove+"\n") {
		fail("the reply %q does not start with the move row %q", r.out, wantMove)
	}
	r.out = strings.TrimPrefix(r.out, wantMove+"\n")
	// Invariant 5: the act prints exactly the lines of the events it wrote.
	var want5 []string
	for _, e := range newEvents {
		want5 = append(want5, lineOf(e))
	}
	got5 := strings.Split(strings.TrimSuffix(r.out, "\n"), "\n")
	if r.out == "" {
		got5 = nil
	}
	sort.Strings(want5)
	sort.Strings(got5)
	if strings.Join(want5, "\n") != strings.Join(got5, "\n") {
		fail("printed %q, wrote %q", got5, want5)
	}
	// Invariant 6: a land names bytes that meet every example, and keeps them.
	if o.act == "land" {
		b := buildHash(o.build)
		if !pre.cands[b] || !post.files[dirBuilds+"/"+b] {
			fail("a land on bytes that are no candidate, or not kept")
		}
	}
	// Invariant 8: one pair on one build gives one set of steps, by any hyp.
	seen := map[string]string{}
	for _, r := range post.runs {
		k := r.Name + r.Pair + r.Build
		if v, ok := seen[k]; ok && v != r.Steps[0].Output {
			fail("two sets of steps for pair %s on one build", short(r.Pair))
		}
		seen[k] = r.Steps[0].Output
	}
	// Invariant 11: each list names every file present at its act.
	for _, lp := range newLists {
		b, _ := os.ReadFile(filepath.Join(world, "store", lp))
		l, ok := decodeList(b)
		if !ok {
			fail("list %s does not decode", lp)
		}
		var present []string
		for p := range post.files {
			if p != lp {
				present = append(present, p)
			}
		}
		sort.Strings(present)
		if strings.Join(l.Paths, ",") != strings.Join(present, ",") {
			fail("list %s names %v, the store holds %v", lp, l.Paths, present)
		}
	}
}

// walkDepth is N of the walk: every sequence of up to N acts.
const walkDepth = 4

// A walk goes on only from a world that its act changed: from a world with
// the bytes of its parent, each walk is one that the parent's walk holds.
func walk(t *testing.T, fx, world string, depth int, hist []string) {
	sum := treeSum(t, world)
	for _, o := range ops {
		child := world + "-" + o.name
		linkTree(t, world, child)
		step(t, fx, child, o, hist)
		if depth+1 < walkDepth && treeSum(t, child) != sum {
			walk(t, fx, child, depth+1, append(hist, o.name))
		}
		os.RemoveAll(child)
	}
}

func TestWalkEveryMove(t *testing.T) {
	fx := fixture(t)
	for _, o := range ops {
		t.Run(o.name, func(t *testing.T) {
			t.Parallel()
			root := filepath.Join(t.TempDir(), "w")
			if err := os.MkdirAll(root, 0o755); err != nil {
				t.Fatal(err)
			}
			empty := treeSum(t, root)
			step(t, fx, root, o, nil)
			if treeSum(t, root) == empty {
				return // Each other first act's branch holds this walk.
			}
			walk(t, fx, root, 1, []string{o.name})
		})
	}
}

// The guards the walk does not reach each have a refusal here, and its
// allowed twin.
func TestGuardRefusals(t *testing.T) {
	fx := fixture(t)
	add := []string{"add", "greet", "--base", "h0", "--words", "w", "--line", "gap: hi", "--line", "keep: one", "--examples", "ex1"}
	cases := []struct {
		name  string
		setup [][]string
		actor string
		h     Hyp
		args  []string
		want  string
		code  int
	}{
		{"no gap line", nil, "owner", hyp1, []string{"add", "greet", "--base", "h0", "--words", "w", "--line", "keep: h", "--examples", "exg"}, "guard Lines: greet has no gap line\nrule goals/1: ", 2},
		{"line with no example", nil, "owner", hyp1, []string{"add", "greet", "--base", "h0", "--words", "w", "--line", "gap: x", "--line", "gap: y", "--examples", "ext"}, "guard Lines: line-2 of greet has no example\nrule goals/2: ", 2},
		{"withdraw empties a line", [][]string{add}, "owner", hyp1, []string{"withdraw", "greet", "line-2/u", "--why", "x"}, "guard Goal lines: line-2 of greet would have no example\nrule goals/2: ", 1},
		{"gap met on H0", nil, "owner", hyp1, []string{"add", "greet", "--base", "h0", "--words", "w", "--line", "gap: x", "--examples", "exk"}, "guard Line type: greet line-1/c check=", 2},
		{"guard failed on H0", nil, "owner", hyp1, []string{"add", "greet", "--base", "b2", "--words", "w", "--line", "keep: x", "--line", "gap: y", "--examples", "exg"}, "guard Lines: line-2 of greet has no example", 2},
		{"place met on H0", [][]string{add}, "owner", hyp1, []string{"place", "greet", "--examples", "exk"}, "guard Goal line type: greet line-1/c check=", 1},
		{"changed example", [][]string{add}, "owner", hyp1, []string{"place", "greet", "--examples", "exc"}, "guard Adds only: greet line-1/a differs from its placed version\nrule adds: ", 1},
		{"withdrawn placed again", [][]string{add, {"withdraw", "greet", "line-1/t", "--why", "x"}}, "owner", hyp1, []string{"place", "greet", "--examples", "ext"}, "guard Adds only: greet line-1/t was withdrawn", 1},
		{"runner adds", nil, "bot", hyp1, add, "guard Owner calls: only the owner can add\nrule actors/3: ", 2},
		{"new hyp flag", [][]string{add}, "owner", hyp2, []string{"place", "greet", "--examples", "ex2", "--new-hyp"}, "guard Arguments: --new-hyp is not a flag of this command", 2},
		{"land with no state", [][]string{add}, "owner", hyp1, []string{"land", "greet", "b1"}, "guard Met: greet line-1/a check=", 1},
		{"act after close", [][]string{add, {"close", "greet", "--why", "x"}}, "owner", hyp1, []string{"place", "greet", "--examples", "ex2"}, "guard Not ended: greet is closed\nrule ends/2: ", 1},
		{"second run", [][]string{add, {"run", "greet", "b1"}}, "bot", hyp1, []string{"run", "greet", "b1"}, "guard Stable: greet pair=", 1},
		{"try build call that does not split", nil, "bot", hyp1, []string{"try", "ex1", "b1", "--build", "'x"}, "guard Arguments: --build takes a call that splits into words", 2},
		{"rehearse build call that does not split", nil, "bot", hyp1, []string{"rehearse", "./rr", "--base", "h0", "--words", "w", "--build", "'x", "--line", "gap: x", "--examples", "ex1", "b1"}, "guard Arguments: --build takes a call that splits into words", 2},
		{"runner closes no Goal", nil, "bot", hyp1, []string{"close", "nobody", "--why", "x"}, "guard Owner calls: only the owner can close\nrule actors/3: only the owner adds, places, withdraws, lands and closes\nguard Name: no Goal named nobody\nrule names/5: ", 2},
	}
	for _, c := range cases {
		world := t.TempDir()
		for _, s := range c.setup {
			actor := "owner"
			if s[0] == "run" {
				actor = "bot"
			}
			if r := do(fx, world, "store", actor, hyp1, append([]string{}, s...)...); r.code != 0 {
				t.Fatalf("%s: setup %v: %d %s", c.name, s, r.code, r.err)
			}
		}
		r := do(fx, world, "store", c.actor, c.h, append([]string{}, c.args...)...)
		r.err = proquintRe.ReplaceAllString(r.err, "greet")
		if r.code != c.code || !strings.HasPrefix(r.err, c.want) {
			t.Errorf("%s: got %d %q, want %d %q", c.name, r.code, r.err, c.code, c.want)
		}
	}
	// A gap example that is met on its base is refused under Kind.
	world := t.TempDir()
	r := do(fx, world, "store", "owner", hyp1, "add", "greet", "--base", "b2", "--words", "w", "--line", "gap: x", "--line", "keep: y", "--examples", "ex1")
	r.err = proquintRe.ReplaceAllString(r.err, "greet")
	if r.code != 2 || !strings.HasPrefix(r.err, "guard Line type: greet line-1/a") || !strings.Contains(r.err, "\nrule types/1: ") {
		t.Errorf("guard example failing on H0: %d %q", r.code, r.err)
	}
	// A clone refuses every owner act.
	world = t.TempDir()
	do(fx, world, "store", "owner", hyp1, add...)
	do(fx, world, "store", "owner", hyp1, "clone", "@clone")
	cs, err := loadStore(filepath.Join(world, "clone"))
	if err != nil || cs.Clone == "" {
		t.Fatalf("the clone holds no clone event: %v", err)
	}
	r = do(fx, world, "clone", "owner", hyp1, "place", "greet", "--examples", "ex2")
	if r.code != 1 || r.err != "guard Clone: this store holds the clone event "+short(cs.Clone)+"; it takes runs only\nrule clones: a clone takes runs only\n" {
		t.Errorf("place in a clone: %d %q", r.code, r.err)
	}
}

// TestCut cuts each act after each prefix of its writes, and checks that one
// ordinary act after it finishes, and that the store then reads whole.
func TestCut(t *testing.T) {
	fx := fixture(t)
	seq := [][]string{
		{"owner", "add", "greet", "--base", "h0", "--words", "w", "--line", "gap: hi", "--line", "keep: one", "--examples", "ex1"},
		{"owner", "place", "greet", "--examples", "ex2"},
		{"bot", "run", "greet", "b2"},
		{"owner", "withdraw", "greet", "line-1/t", "--why", "x"},
		{"bot", "run", "greet", "b1"},
		{"owner", "land", "greet", "b2"},
	}
	base := filepath.Join(t.TempDir(), "w")
	os.MkdirAll(base, 0o755)
	for i, s := range seq {
		for cut := 1; ; cut++ {
			world := base + "-cut"
			os.RemoveAll(world)
			linkTree(t, base, world)
			var o, e bytes.Buffer
			k := &K{Store: filepath.Join(world, "store"), StoreSet: true, Actor: s[0], Out: &o, Err: &e, Self: hyp1, Run: fakeRun(world), NoSync: true, Cut: cut}
			args, _ := mapArgs(fx, world, s[1:])
			code := k.Main(args)
			if code != 9 {
				break
			}
			next := do(fx, world, "store", "bot", hyp1, "run", "greet", "b2")
			if next.code != 0 && next.code != 1 {
				t.Fatalf("act %d cut before write %d: the next act exits %d: %s", i, cut, next.code, next.err)
			}
			if st := do(fx, world, "store", "bot", hyp1, "status"); st.code != 0 {
				t.Fatalf("act %d cut before write %d: status exits %d: %s%s", i, cut, st.code, st.out, st.err)
			}
		}
		if r := do(fx, base, "store", s[0], hyp1, append([]string{}, s[1:]...)...); r.code != 0 {
			t.Fatalf("act %d: %d %s", i, r.code, r.err)
		}
	}
}

// TestCarryOrder carries from two clones in both orders, and gets one state.
func TestCarryOrder(t *testing.T) {
	fx := fixture(t)
	base := filepath.Join(t.TempDir(), "w")
	os.MkdirAll(base, 0o755)
	do(fx, base, "store", "owner", hyp1, "add", "greet", "--base", "h0", "--words", "w", "--line", "gap: hi", "--line", "keep: one", "--examples", "ex1")
	do(fx, base, "store", "owner", hyp1, "withdraw", "greet", "line-1/t", "--why", "x")
	do(fx, base, "store", "bot", hyp1, "clone", filepath.Join(base, "c1"))
	do(fx, base, "store", "bot", hyp1, "clone", filepath.Join(base, "c2"))
	do(fx, base, "c1", "bot", hyp1, "run", "greet", "b1")
	do(fx, base, "c2", "bot", hyp1, "run", "greet", "b2")
	var outs []string
	for _, order := range [][]string{{"c1", "c2"}, {"c2", "c1"}} {
		world := base + "-" + order[0]
		linkTree(t, base, world)
		for _, c := range order {
			if r := do(fx, world, "store", "bot", hyp1, "carry", filepath.Join(world, c)); r.code != 0 {
				t.Fatalf("carry %s: %d %s", c, r.code, r.err)
			}
		}
		st, _ := loadStore(filepath.Join(world, "store"))
		outs = append(outs, strings.ReplaceAll(status(fx, world), world, "W")+strings.Join(st.sortedFiles(), ","))
	}
	if outs[0] != outs[1] {
		t.Fatalf("two orders of carry differ:\n%s\n%s", outs[0], outs[1])
	}
	if !strings.Contains(outs[0], "state state: open has a candidate") {
		t.Fatalf("the carries made no candidate:\n%s", outs[0])
	}
}

// TestPair puts a second add of one name into a store: every read exits 3.
// An add names its Goal by the hash of its event, so the second add is
// written by hand, as a copy from another store would bring it.
func TestPair(t *testing.T) {
	fx := fixture(t)
	world := t.TempDir()
	do(fx, world, "store", "owner", hyp1, "add", "greet", "--base", "h0", "--words", "one", "--line", "gap: hi", "--line", "keep: one", "--examples", "ex1")
	name := nameOf(world, "greet")
	st, err := loadStore(filepath.Join(world, "store"))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range st.Events {
		if e.Kind == "add" {
			two := *e
			two.Words = "two"
			newEvent(&two)
			if err := os.WriteFile(filepath.Join(world, "store", two.path()), two.encode(), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	for _, args := range [][]string{{"status"}, {"status", "greet"}, {"log"}, {"show", "0"}, {"get", "0", filepath.Join(world, "g")}, {"clone", filepath.Join(world, "c")}, {"run", "greet", "b1"}} {
		r := do(fx, world, "store", "bot", hyp1, args...)
		if r.code != 3 || r.out != "" || !strings.HasPrefix(r.err, "event fault: two adds of "+name+": events/") {
			t.Errorf("%v: %d %q %q", args, r.code, r.out, r.err)
		}
	}
}

// TestSpecRowsHoldOneClause checks that each row of spec starts with a kind
// of the model and holds one clause, and that a row split by clause names its
// parts NAME/1, NAME/2 and so on.
func TestSpecRowsHoldOneClause(t *testing.T) {
	n := map[string]int{}
	for _, row := range strings.Split(strings.TrimSuffix(Spec(), "\n"), "\n") {
		head, text, ok := strings.Cut(row, ": ")
		if !ok || strings.Contains(text, "; ") {
			t.Fatalf("row %q holds more than one clause", row)
		}
		if kind, _, _ := strings.Cut(head, " "); !model.Has(kind) {
			t.Fatalf("row %q starts with %s, no kind of the model", row, kind)
		}
		if base, part, split := strings.Cut(head, "/"); split {
			n[base]++
			if part != fmt.Sprint(n[base]) {
				t.Fatalf("row %q is part %s, want %d", row, part, n[base])
			}
		}
	}
	if !strings.Contains(Spec(), "act add/2: guards: Owner calls, Clone, Form, Builds, Name, Lines, Line type\n") {
		t.Fatal("spec lacks the checks of add as its own row")
	}
}

// addName is the name an add by hyp1 on h0, with words w, one gap line hi
// and the examples of ext, gives its Goal.
func addName(t *testing.T, fx string) string {
	exs, err := readExamples(filepath.Join(fx, "ext"), "", true)
	if err != nil {
		t.Fatal(err)
	}
	a := &actx{k: &K{Self: hyp1, Actor: "owner"}, words: "w", lines: []LineDef{{Kind: "gap", Text: "hi"}}, build: buildHash(gH0), exs: exs}
	return goalName(a.addEvent(""))
}

// TestSkipUnreadableActs puts an add whose example is in a form hyp cannot
// read into a store: reads skip it, with a past line, and exit 0; an add
// may then take its name.
func TestSkipUnreadableActs(t *testing.T) {
	fx := fixture(t)
	world := t.TempDir()
	if r := do(fx, world, "store", "owner", hyp1, "add", "greet", "--base", "h0", "--words", "w", "--line", "gap: hi", "--line", "keep: one", "--examples", "ex1"); r.code != 0 {
		t.Fatal(r.err)
	}
	store := filepath.Join(world, "store")
	old := []byte("-- words --\nw\n-- run --\ncat greeting\n-- floor: contains --\nhi\n")
	kernel := addName(t, fx)
	ev := newEvent(&Event{Kind: "add", Name: kernel, Words: "w", Lines: []LineDef{{Kind: "gap", Text: "x"}}, H0: buildHash(gH0),
		Examples: []ExampleRef{{Key: "line-1/a", Hash: files.Sum(old), Data: old}}, Hyp: hyp2.Hash})
	k := &K{Store: store, NoSync: true}
	if err := k.writeFile(store, ev.path(), ev.encode()); err != nil {
		t.Fatal(err)
	}
	if err := k.writeFile(store, dirHyps+"/"+hyp2.Hash, []byte("hyp two")); err != nil {
		t.Fatal(err)
	}
	if err := k.writeList(store, ev.ID, hyp2.Hash); err != nil {
		t.Fatal(err)
	}
	r := do(fx, world, "store", "bot", hyp1, "status")
	want := "state past " + short(ev.ID) + ": hyp=" + short(hyp2.Hash) + ": events/" + ev.ID + " does not decode\n"
	if r.code != 0 || !strings.Contains(r.out, nameOf(world, "greet")+": open no candidate hyp="+short(hyp1.Hash)+"\n") || strings.Contains(r.out, kernel+":") || !strings.HasSuffix(r.out, want) {
		t.Fatalf("status: %d %q %q, want it to end %q", r.code, r.out, r.err, want)
	}
	if g := do(fx, world, "store", "bot", hyp1, "get", hyp2.Hash, filepath.Join(world, "g")); g.code != 1 {
		t.Fatalf("get of a hyp only a skipped act names: %d %q", g.code, g.err)
	}
	if a := do(fx, world, "store", "owner", hyp1, "add", "kernel", "--base", "h0", "--words", "w", "--line", "gap: hi", "--examples", "ext"); a.code != 0 {
		t.Fatalf("add of a skipped name: %d %q", a.code, a.err)
	}
	r = do(fx, world, "store", "bot", hyp1, "status")
	if r.code != 0 || !strings.Contains(r.out, kernel+": open no candidate hyp="+short(hyp1.Hash)+"\n") || !strings.HasSuffix(r.out, want) {
		t.Fatalf("status after the add: %d %q %q", r.code, r.out, r.err)
	}
}

// TestSkippedReadsKeepPastLines: a read that is refused, or whose output
// ends with no newline, still prints each past line on a line of its own.
// A cut act of a skipped Goal stays skipped after a new add of its name.
func TestSkippedReadsKeepPastLines(t *testing.T) {
	fx := fixture(t)
	world := t.TempDir()
	store := filepath.Join(world, "store")
	old := []byte("-- words --\nw\n-- run --\ncat greeting\n-- floor: contains --\nhi\n")
	kernel := addName(t, fx)
	add := newEvent(&Event{Kind: "add", Name: kernel, Words: "w", Lines: []LineDef{{Kind: "gap", Text: "x"}}, H0: buildHash(gH0),
		Examples: []ExampleRef{{Key: "line-1/a", Hash: files.Sum(old), Data: old}}, Hyp: hyp2.Hash})
	k := &K{Store: store, NoSync: true}
	if err := k.writeFile(store, add.path(), add.encode()); err != nil {
		t.Fatal(err)
	}
	if err := k.writeList(store, add.ID, hyp2.Hash); err != nil {
		t.Fatal(err)
	}
	// A land of kernel with no list: a cut act.
	land := newEvent(&Event{Kind: "land", Name: kernel, Build: buildHash(gH0), Hyp: hyp2.Hash})
	if err := k.writeFile(store, land.path(), land.encode()); err != nil {
		t.Fatal(err)
	}
	r := do(fx, world, "store", "bot", hyp1, "status", kernel)
	if r.code != 1 || strings.Count("\n"+r.out, "\nstate past ") != 2 || !strings.Contains(r.err, "guard Name: no Goal named "+kernel) {
		t.Fatalf("refused status: %d %q %q, want two past lines", r.code, r.out, r.err)
	}
	for _, args := range [][]string{{"status", "--when", "abc"}, {"show", "abc"}} {
		r = do(fx, world, "store", "bot", hyp1, args...)
		if r.code != 1 || strings.Count("\n"+r.out, "\nstate past ") != 2 {
			t.Fatalf("%v: %d %q %q, want two past lines", args, r.code, r.out, r.err)
		}
	}
	if a := do(fx, world, "store", "owner", hyp1, "add", "kernel", "--base", "h0", "--words", "w", "--line", "gap: hi", "--examples", "ext"); a.code != 0 {
		t.Fatalf("add of a skipped name: %d %q", a.code, a.err)
	}
	r = do(fx, world, "store", "bot", hyp1, "status", kernel)
	if r.code != 0 || !strings.Contains(r.out, "state: open no candidate hyp="+short(hyp1.Hash)+"\n") || strings.Contains(r.out, "land ") {
		t.Fatalf("status of the new kernel: %d %q %q", r.code, r.out, r.err)
	}
	nonl := []byte("-- words --\nw\n-- look --\ncat greeting\n-- see --\nhi")
	ex := filepath.Join(world, "nonl", "line-1", "hi.txtar")
	os.MkdirAll(filepath.Dir(ex), 0o755)
	os.WriteFile(ex, nonl, 0o644)
	if a := do(fx, world, "store", "owner", hyp1, "add", "greet", "--base", "h0", "--words", "w", "--line", "gap: hi", "--examples", filepath.Join(world, "nonl")); a.code != 0 {
		t.Fatalf("add greet: %d %q", a.code, a.err)
	}
	r = do(fx, world, "store", "bot", hyp1, "show", files.Sum(nonl)[:12])
	if r.code != 0 || !strings.Contains(r.out, "\nevent text: -- see --\nevent text: hi\nstate past ") || strings.Count(r.out, "\nstate past ") != 2 {
		t.Fatalf("show of an example with no final newline: %d %q %q", r.code, r.out, r.err)
	}
}

// TestActPrintsChecksInOrder adds an example of several checks: status
// prints the states of the checks that its hyp computes in their order.
func TestActPrintsChecksInOrder(t *testing.T) {
	fx := fixture(t)
	world := t.TempDir()
	ex := filepath.Join(world, "ex", "line-1", "many.txtar")
	os.MkdirAll(filepath.Dir(ex), 0o755)
	os.WriteFile(ex, []byte("-- words --\nw\n-- look --\ncat greeting\n-- see --\nhi\n-- see --\nthere\n-- see --\nhi there\n-- see --\noh\n-- see --\nyes\n"), 0o644)
	r := do(fx, world, "store", "owner", hyp1, "add", "greet", "--base", "h0", "--words", "w", "--line", "gap: hi", "--examples", filepath.Join(world, "ex"))
	if r.code != 0 {
		t.Fatal(r.err)
	}
	var got []string
	for _, l := range strings.Split(status(fx, world), "\n") {
		if _, c, ok := strings.Cut(l, "hyp="+short(hyp1.Hash)+": "); ok && strings.HasPrefix(l, "  state failed ") {
			got = append(got, c)
		}
	}
	if strings.Join(got, "|") != "see hi|see there|see hi there|see oh|see yes" {
		t.Fatalf("status printed the states of the checks in the order %q", got)
	}
}

// An act whose state after no move row of its act gives is refused by
// Move, and writes nothing: here a machine with no row from run to open
// has a candidate.
func TestMoveRefusesStateOutsideToList(t *testing.T) {
	fx := fixture(t)
	world := t.TempDir()
	add := []string{"add", "greet", "--base", "h0", "--words", "w", "--line", "gap: hi", "--line", "keep: one", "--examples", "ex1"}
	if r := do(fx, world, "store", "owner", hyp1, add...); r.code != 0 {
		t.Fatalf("add: %d %s", r.code, r.err)
	}
	saved := Moves
	defer func() { Moves = saved }()
	Moves = nil
	for _, m := range saved {
		if m.Act != "run" || m.To != stOpenHas {
			Moves = append(Moves, m)
		}
	}
	pre := read(t, world)
	r := do(fx, world, "store", "bot", hyp1, "run", "greet", "b1")
	r.err = proquintRe.ReplaceAllString(r.err, "greet")
	want := "guard Move: run of greet leads from open no candidate to open has a candidate, and the To list of run from open no candidate holds only open no candidate\nrule moves/2: the state after is in the To list of its act and its From state\n"
	if r.code != 1 || r.err != want || r.out != "" {
		t.Errorf("run to a state outside the To list: %d %q %q", r.code, r.out, r.err)
	}
	if post := read(t, world); len(post.files) != len(pre.files) {
		t.Errorf("a refused act wrote %d files", len(post.files)-len(pre.files))
	}
}

// TestEventRowNamesActor: an event row ends its hashes with the actor of its
// call, and an event that names no actor shows none.
func TestEventRowNamesActor(t *testing.T) {
	h := strings.Repeat("a", 64)
	for _, c := range []struct{ actor, want string }{{"owner", " actor=owner"}, {"", " actor=none"}} {
		e := newEvent(&Event{Kind: "close", Name: "babab-babab", Why: "w", Hyp: h, Actor: c.actor})
		if got := lineOf(e); !strings.HasSuffix(got, "hyp="+short(h)+c.want) {
			t.Fatalf("close row %q, want it to end %q", got, c.want)
		}
		if d, ok := decodeEvent(e.encode()); !ok || d.Actor != c.actor {
			t.Fatalf("event with actor %q does not decode back", c.actor)
		}
	}
}

// treeSum is the hash of the path and the bytes of each file under root.
func treeSum(t *testing.T, root string) string {
	t.Helper()
	h := sha256.New()
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := os.ReadFile(p)
		rel, _ := filepath.Rel(root, p)
		fmt.Fprintf(h, "%s %d\n", rel, len(b))
		h.Write(b)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return fmt.Sprintf("%x", h.Sum(nil))
}
