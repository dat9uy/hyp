package kernel

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"syscall"

	"github.com/dat9uy/hyp/internal/example"
	"github.com/dat9uy/hyp/internal/files"
)

// The store's layout. Every file that a list names sits in one of the four
// kept folders, named by the sha256 of its bytes, or for a kept build by its
// build hash.
const (
	dirEvents = "events"
	dirLists  = "lists"
	dirBuilds = "builds"
	dirHyps   = "hyps"
	dirTmp    = "tmp"
	fileLock  = "lock"
)

var keptDirs = []string{dirEvents, dirLists, dirBuilds, dirHyps}

// LineDef is one line of a Goal.
type LineDef struct {
	Kind string `json:"kind"`
	Text string `json:"text"`
}

// ExampleRef is one example an add or a place holds, with its bytes.
type ExampleRef struct {
	Key  string `json:"key"`
	Hash string `json:"hash"`
	Data []byte `json:"data"`
}

// Event is one event file of the store.
type Event struct {
	Kind      string       `json:"kind"`
	Name      string       `json:"name"`
	Words     string       `json:"words,omitempty"`
	Lines     []LineDef    `json:"lines,omitempty"`
	H0        string       `json:"h0,omitempty"`
	Examples  []ExampleRef `json:"examples,omitempty"`
	Key       string       `json:"key,omitempty"`
	Example   string       `json:"example,omitempty"`
	Build     string       `json:"build,omitempty"`
	Judge     string       `json:"judge,omitempty"`
	Pair      string       `json:"pair,omitempty"`
	CheckID   string       `json:"checkid,omitempty"`
	Verdict   string       `json:"verdict,omitempty"`
	Check     string       `json:"check,omitempty"`
	Why       string       `json:"why,omitempty"`
	Tail      []string     `json:"tail,omitempty"`
	Hyp       string       `json:"hyp,omitempty"`
	Actor     string       `json:"actor,omitempty"`
	Steps     []Step       `json:"steps,omitempty"`
	BuildCall string       `json:"buildcall,omitempty"`
	At        string       `json:"at,omitempty"`

	ID  string `json:"-"`
	old bool   // a result in the form before one state per check
}

// Step is what one step of an example observed: its exit code and its
// output, ended by a newline when it has any.
type Step struct {
	Exit   int    `json:"exit"`
	Output string `json:"output,omitempty"`
}

// outputOf gives the output that the checks of an example read from the
// steps of its run: a do step, the build call too, that exits 0 adds
// nothing; a do step that exits other than 0 adds its rows and exit N; the
// look, the last step, adds its rows and exit N last. In an example of
// calls, each call adds its $ row, its rows and exit N, and each hash and
// Goal name of the output is put in place by its order, as FILE1, ID1 and
// NAME1.
func outputOf(steps []Step, ex *example.Example) []byte {
	if ex != nil && len(ex.Calls) > 0 {
		return example.Mask(callRows(steps, ex.Calls))
	}
	var out []byte
	for i, s := range steps {
		if i < len(steps)-1 && s.Exit == 0 {
			continue
		}
		out = append(out, s.Output...)
		out = append(out, fmt.Sprintf("exit %d\n", s.Exit)...)
	}
	return out
}

// callRows gives the rows of an example of calls before its places are put
// in place: the last len(calls) steps are its calls, each with its $ row,
// its rows and exit N; a step before them, the build call, adds its rows
// and exit N only when it exits other than 0.
func callRows(steps []Step, calls []string) []byte {
	var out []byte
	pre := len(steps) - len(calls)
	for i, s := range steps {
		if i >= pre {
			out = append(out, "$ "+calls[i-pre]+"\n"...)
		} else if s.Exit == 0 {
			continue
		}
		out = append(out, s.Output...)
		out = append(out, fmt.Sprintf("exit %d\n", s.Exit)...)
	}
	return out
}

func (e *Event) encode() []byte {
	b, err := json.Marshal(e)
	if err != nil {
		panic(err)
	}
	return append(b, '\n')
}

func (e *Event) path() string { return dirEvents + "/" + e.ID }

func (e *Event) owner() bool { return isOwnerKind(e.Kind) }

// listed tells whether an event has a list of its own: an owner call, or
// the clone event that a clone keeps first.
func (e *Event) listed() bool { return e.owner() || e.Kind == "clone" }

func isOwnerKind(k string) bool {
	return k == "add" || k == "place" || k == "withdraw" || k == "land" || k == "close"
}

// newEvent sets the id of an event from its bytes.
func newEvent(e *Event) *Event {
	e.ID = files.Sum(e.encode())
	return e
}

func isHex64(s string) bool {
	if len(s) != 64 {
		return false
	}
	for _, r := range s {
		if !(r >= '0' && r <= '9' || r >= 'a' && r <= 'f') {
			return false
		}
	}
	return true
}

func decodeEvent(b []byte) (*Event, bool) {
	var e Event
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	if d.Decode(&e) != nil {
		return nil, false
	}
	if !bytes.Equal(e.encode(), b) {
		return nil, false
	}
	switch e.Kind {
	case "add", "place", "withdraw", "land", "close":
		if !isHex64(e.Hyp) {
			return nil, false
		}
		for _, t := range e.Tail {
			if !isHex64(t) {
				return nil, false
			}
		}
	case "clone":
		if !isHex64(e.Hyp) || (e.At != "" && !isHex64(e.At)) || e.Name != "" {
			return nil, false
		}
		return &e, true
	case "run":
		if !isHex64(e.Build) || !isHex64(e.Pair) || !isHex64(e.Hyp) || len(e.Steps) == 0 {
			return nil, false
		}
	case "result":
		if !isHex64(e.Build) || !isHex64(e.Judge) || (e.Verdict != "met" && e.Verdict != "failed") {
			return nil, false
		}
		switch {
		case isHex64(e.Pair) && isHex64(e.CheckID) && e.Example == "" && e.Check != "":
		case isHex64(e.Example) && e.Pair == "" && e.CheckID == "":
			e.old = true
		default:
			return nil, false
		}
	default:
		return nil, false
	}
	if !goodName(e.Name) {
		return nil, false
	}
	for _, x := range e.Examples {
		if files.Sum(x.Data) != x.Hash {
			return nil, false
		}
	}
	return &e, true
}

// List is the list of one owner act: the files present right after it.
type List struct {
	ID      string // the list file's id; empty for the list of a cut act
	Act     string
	Hyp     string
	Paths   []string
	set     map[string]bool
	nLists  int
	Virtual bool
}

func (l *List) path() string { return dirLists + "/" + l.ID }

func encodeList(act, hyp string, paths []string) []byte {
	var b bytes.Buffer
	b.WriteString("hyp list\nact " + act + "\nhyp " + hyp + "\n")
	for _, p := range paths {
		b.WriteString(p + "\n")
	}
	return b.Bytes()
}

func decodeList(b []byte) (*List, bool) {
	if len(b) == 0 || b[len(b)-1] != '\n' {
		return nil, false
	}
	ls := strings.Split(string(b[:len(b)-1]), "\n")
	if len(ls) < 3 || ls[0] != "hyp list" || !strings.HasPrefix(ls[1], "act ") || !strings.HasPrefix(ls[2], "hyp ") {
		return nil, false
	}
	l := &List{Act: ls[1][4:], Hyp: ls[2][4:], Paths: ls[3:]}
	if !isHex64(l.Act) || !isHex64(l.Hyp) {
		return nil, false
	}
	for i, p := range l.Paths {
		if !goodStorePath(p) || (i > 0 && l.Paths[i-1] >= p) {
			return nil, false
		}
	}
	l.index()
	return l, true
}

func (l *List) index() {
	l.set = map[string]bool{}
	l.nLists = 0
	for _, p := range l.Paths {
		l.set[p] = true
		if strings.HasPrefix(p, dirLists+"/") {
			l.nLists++
		}
	}
}

func goodStorePath(p string) bool {
	d, name, ok := strings.Cut(p, "/")
	if !ok || !isHex64(name) {
		return false
	}
	for _, k := range keptDirs {
		if d == k {
			return true
		}
	}
	return false
}

// Store is a store as one read of it found it.
type Store struct {
	Dir    string
	Exists bool
	Clone  string // the id of the first clone event in the store's order, or ""
	Files  map[string]bool // every file in a kept folder
	Bad    map[string]bool // files that do not decode
	Events map[string]*Event
	Lists  []*List // in the order of the acts
	ListOf map[string]*List
	Builds map[string]bool
	Hyps   map[string]bool
	Past   []string // one past line for each owner act the read skips
}

// loadStore reads every file of the store. A folder that does not exist
// reads as an empty store.
func loadStore(dir string) (*Store, error) {
	s := &Store{Dir: dir, Files: map[string]bool{}, Bad: map[string]bool{}, Events: map[string]*Event{},
		ListOf: map[string]*List{}, Builds: map[string]bool{}, Hyps: map[string]bool{}}
	if _, err := os.Stat(dir); errors.Is(err, fs.ErrNotExist) {
		return s, nil
	} else if err != nil {
		return nil, envFail("%s cannot be read", "HYP_STORE")
	}
	s.Exists = true
	var lists []*List
	for _, d := range keptDirs {
		ents, err := os.ReadDir(filepath.Join(dir, d))
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, envFail("%s cannot be read", d)
		}
		for _, e := range ents {
			p := d + "/" + e.Name()
			s.Files[p] = true
			if !e.Type().IsRegular() || !isHex64(e.Name()) {
				s.Bad[p] = true
				continue
			}
			b, err := os.ReadFile(filepath.Join(dir, d, e.Name()))
			if err != nil {
				return nil, envFail("%s cannot be read", p)
			}
			ok := false
			switch d {
			case dirEvents:
				var ev *Event
				if ev, ok = decodeEvent(b); ok && files.Sum(b) == e.Name() {
					ev.ID = e.Name()
					s.Events[ev.ID] = ev
				} else {
					ok = false
				}
			case dirLists:
				var l *List
				if l, ok = decodeList(b); ok && files.Sum(b) == e.Name() {
					l.ID = e.Name()
					lists = append(lists, l)
				} else {
					ok = false
				}
			case dirBuilds:
				set, err := files.Decode(b)
				ok = err == nil && set.Hash() == e.Name()
				if ok {
					s.Builds[e.Name()] = true
				}
			case dirHyps:
				ok = files.Sum(b) == e.Name()
				if ok {
					s.Hyps[e.Name()] = true
				}
			}
			if !ok {
				s.Bad[p] = true
			}
		}
	}
	sort.Slice(lists, func(i, j int) bool {
		if lists[i].nLists != lists[j].nLists {
			return lists[i].nLists < lists[j].nLists
		}
		return lists[i].Act < lists[j].Act
	})
	for _, l := range lists {
		if s.ListOf[l.Act] != nil {
			continue
		}
		s.ListOf[l.Act] = l
		s.Lists = append(s.Lists, l)
	}
	// An owner act with no list is a cut act: a crash came before its list.
	// Reads see it as the newest act, with a list of every file present.
	var cut []string
	for id, e := range s.Events {
		if e.listed() && s.ListOf[id] == nil {
			cut = append(cut, id)
		}
	}
	sort.Strings(cut)
	for _, id := range cut {
		l := &List{Act: id, Hyp: s.Events[id].Hyp, Paths: s.sortedFiles(), Virtual: true}
		l.index()
		s.ListOf[id] = l
		// Each act repairs a cut act before its own list, so a list that
		// names a cut act's event comes after it only when hyp skips the cut
		// act. The cut act then takes its place before that list, in the
		// Goal it was part of.
		at := len(s.Lists)
		for i, r := range s.Lists {
			if !r.Virtual && r.set[dirEvents+"/"+id] {
				at = i
				break
			}
		}
		s.Lists = append(s.Lists[:at], append([]*List{l}, s.Lists[at:]...)...)
	}
	s.skip()
	for _, l := range s.Lists {
		if e := s.Events[l.Act]; e != nil && e.Kind == "clone" {
			s.Clone = e.ID
			break
		}
	}
	return s, nil
}

// readable tells whether hyp can read an owner act: each example an add or
// a place holds parses in the example form.
func readable(e *Event) bool {
	for _, x := range e.Examples {
		if _, err := example.Parse(x.Data); err != nil {
			return false
		}
	}
	return true
}

// skip takes out each owner act that hyp cannot read, with every act of
// that act's Goal: from the add of its name to the next add of that name.
// It takes out the results in the form before one state per check of
// each name it skips, and the kept builds and hyps that only skipped acts
// name. Each skipped act gives one past line.
func (s *Store) skip() {
	type goal struct {
		acts []*List
		bad  string // the first event of the Goal that hyp cannot read
	}
	var all []*goal
	cur := map[string]*goal{}
	for _, l := range s.Lists {
		e := s.Events[l.Act]
		if e == nil || !e.owner() {
			continue
		}
		g := cur[e.Name]
		if e.Kind == "add" || g == nil {
			g = &goal{}
			cur[e.Name] = g
			all = append(all, g)
		}
		g.acts = append(g.acts, l)
		if g.bad == "" && !readable(e) {
			g.bad = e.ID
		}
	}
	gone := map[string]bool{}
	names := map[string]bool{}
	for _, g := range all {
		if g.bad == "" {
			continue
		}
		for _, l := range g.acts {
			gone[l.Act] = true
			names[s.Events[l.Act].Name] = true
			s.Past = append(s.Past, row("past-bad", short(l.Act), short(l.Hyp), dirEvents+"/"+g.bad))
		}
	}
	if len(gone) == 0 {
		return
	}
	named := func(keep bool) map[string]bool {
		m := map[string]bool{}
		for id, e := range s.Events {
			if !e.owner() || gone[id] == keep {
				continue
			}
			m[dirHyps+"/"+e.Hyp] = true
			if e.Kind == "add" {
				m[dirBuilds+"/"+e.H0] = true
			}
			if e.Kind == "land" {
				m[dirBuilds+"/"+e.Build] = true
			}
		}
		return m
	}
	live, dead := named(true), named(false)
	for p := range dead {
		if live[p] {
			continue
		}
		d, h, _ := strings.Cut(p, "/")
		if d == dirBuilds {
			delete(s.Builds, h)
		} else {
			delete(s.Hyps, h)
		}
	}
	for id, e := range s.Events {
		if gone[id] || (e.Kind == "result" && e.old && names[e.Name]) {
			delete(s.Events, id)
		}
	}
	var lists []*List
	for _, l := range s.Lists {
		if gone[l.Act] {
			delete(s.ListOf, l.Act)
			continue
		}
		lists = append(lists, l)
	}
	s.Lists = lists
}

func (s *Store) sortedFiles() []string {
	var ps []string
	for p := range s.Files {
		ps = append(ps, p)
	}
	sort.Strings(ps)
	return ps
}

// twoAdds is the error of a store that holds two adds of one name.
func (s *Store) twoAdds() error {
	by := map[string][]string{}
	for id, e := range s.Events {
		if e.Kind == "add" {
			by[e.Name] = append(by[e.Name], dirEvents+"/"+id)
		}
	}
	var names []string
	for n, ps := range by {
		if len(ps) > 1 {
			names = append(names, n)
		}
	}
	if len(names) == 0 {
		return nil
	}
	sort.Strings(names)
	ps := by[names[0]]
	sort.Strings(ps)
	return &exitError{code: 3, msg: row("fault", "two adds of "+names[0]+": "+ps[0]+" and "+ps[1])}
}

// whole finds the first act whose list names a file that is absent or does
// not decode. It gives -1 when every list is whole.
func (s *Store) whole() (int, brokenFile) {
	for i, l := range s.Lists {
		if why := s.broken(l); why.file != "" {
			return i, why
		}
	}
	return -1, brokenFile{}
}

// brokenFile is a file a list names that is absent or does not decode, with
// the prints row of the past line that names it.
type brokenFile struct {
	file  string
	shape string // past-absent or past-bad
}

// String gives the fault text of the file: FILE is absent, or FILE does
// not decode.
func (b brokenFile) String() string {
	if b.shape == "past-absent" {
		return b.file + " is absent"
	}
	return b.file + " does not decode"
}

// broken gives the first file a list names that is absent or does not
// decode, or no file when the list is whole.
func (s *Store) broken(l *List) brokenFile {
	for _, p := range l.Paths {
		if !s.Files[p] {
			return brokenFile{p, "past-absent"}
		}
		if s.Bad[p] {
			return brokenFile{p, "past-bad"}
		}
	}
	return brokenFile{}
}

// unlistedBad is the first file that no list names and that does not decode.
func (s *Store) unlistedBad() string {
	for _, p := range s.sortedFiles() {
		if !s.Bad[p] {
			continue
		}
		named := false
		for _, l := range s.Lists {
			if l.set[p] {
				named = true
				break
			}
		}
		if !named {
			return p
		}
	}
	return ""
}

// View is the set of events one read or one act sees.
type View struct {
	St     *Store
	Acts   []*List // the owner acts in view, in order
	Events []*Event
	Head   *List
	Extra  int  // runs the head's list does not name
	Fixed  bool // --when, or the last whole act of a store not whole
}

// view gives the events named by the list of act head (and, unless fixed,
// every run and result that list does not name). A nil head is the newest act.
func (s *Store) view(upto int, fixed bool) *View {
	v := &View{St: s, Fixed: fixed}
	if upto >= 0 && upto < len(s.Lists) {
		v.Head = s.Lists[upto]
		v.Acts = s.Lists[:upto+1]
	}
	for id, e := range s.Events {
		p := dirEvents + "/" + id
		switch {
		case v.Head != nil && v.Head.set[p]:
			v.Events = append(v.Events, e)
		case v.Head != nil && e.listed() && s.ListOf[id] != nil && s.indexOf(id) <= upto:
			v.Events = append(v.Events, e)
		case !fixed && !e.listed():
			named := false
			for _, l := range s.Lists {
				if l.set[p] {
					named = true
					break
				}
			}
			if v.Head == nil || !named {
				v.Events = append(v.Events, e)
				if e.Kind == "run" {
					v.Extra++
				}
			}
		}
	}
	sort.Slice(v.Events, func(i, j int) bool { return v.Events[i].ID < v.Events[j].ID })
	return v
}

func (s *Store) indexOf(act string) int {
	for i, l := range s.Lists {
		if l.Act == act {
			return i
		}
	}
	return -1
}

// resolve finds the one candidate that starts with prefix.
func resolve(prefix string, cands []string) (string, int) {
	if prefix == "" {
		return "", 0
	}
	found := map[string]bool{}
	for _, c := range cands {
		if strings.HasPrefix(c, prefix) {
			found[c] = true
		}
	}
	for c := range found {
		if len(found) == 1 {
			return c, 1
		}
	}
	return "", len(found)
}

// lock takes the store's lock: exclusive for an act, shared for a read.
// A read of a store with no lock file takes no lock.
func lockStore(dir string, exclusive bool) (func(), error) {
	p := filepath.Join(dir, fileLock)
	var f *os.File
	var err error
	if exclusive {
		if err = os.MkdirAll(dir, 0o755); err != nil {
			return nil, envFail("%s cannot be written", "HYP_STORE")
		}
		f, err = os.OpenFile(p, os.O_CREATE|os.O_RDWR, 0o644)
	} else {
		f, err = os.Open(p)
		if errors.Is(err, fs.ErrNotExist) {
			return func() {}, nil
		}
	}
	if err != nil {
		return nil, envFail("%s cannot be opened", fileLock)
	}
	how := syscall.LOCK_SH
	if exclusive {
		how = syscall.LOCK_EX
	}
	if err := syscall.Flock(int(f.Fd()), how); err != nil {
		f.Close()
		return nil, envFail("%s cannot be locked", fileLock)
	}
	return func() {
		syscall.Flock(int(f.Fd()), syscall.LOCK_UN)
		f.Close()
	}, nil
}

// errCut stops an act in the cut test, as a crash would.
var errCut = errors.New("cut")

// writeFile writes one content-named file of the store through a temporary
// file and a rename, so a crash leaves no partial file under its name.
func (k *K) writeFile(dir, rel string, data []byte) error {
	k.writes++
	if k.Cut > 0 && k.writes >= k.Cut {
		return errCut
	}
	p := filepath.Join(dir, filepath.FromSlash(rel))
	if _, err := os.Stat(p); err == nil {
		return nil
	}
	fail := func() error { return envFail("%s cannot be written", rel) }
	if os.MkdirAll(filepath.Dir(p), 0o755) != nil || os.MkdirAll(filepath.Join(dir, dirTmp), 0o755) != nil {
		return fail()
	}
	f, err := os.CreateTemp(filepath.Join(dir, dirTmp), "w")
	if err != nil {
		return fail()
	}
	tmp := f.Name()
	_, err = f.Write(data)
	if err == nil && !k.NoSync {
		err = f.Sync()
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Rename(tmp, p)
	}
	if err != nil {
		os.Remove(tmp)
		return fail()
	}
	return nil
}

// syncDirs syncs the store's folders, so the renames survive a power loss.
func (k *K) syncDirs(dir string) {
	if k.NoSync {
		return
	}
	for _, d := range append([]string{"."}, keptDirs...) {
		if f, err := os.Open(filepath.Join(dir, d)); err == nil {
			f.Sync()
			f.Close()
		}
	}
}

// presentFiles lists every file in the kept folders, sorted.
func presentFiles(dir string) []string {
	var ps []string
	for _, d := range keptDirs {
		ents, _ := os.ReadDir(filepath.Join(dir, d))
		for _, e := range ents {
			ps = append(ps, d+"/"+e.Name())
		}
	}
	sort.Strings(ps)
	return ps
}

// writeList writes the list of an owner act, last of its writes.
func (k *K) writeList(dir, act, hyp string) error {
	b := encodeList(act, hyp, presentFiles(dir))
	return k.writeFile(dir, dirLists+"/"+files.Sum(b), b)
}

func lineNum(key string) int {
	s := strings.TrimPrefix(key, "line-")
	s, _, _ = strings.Cut(s, "/")
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0
	}
	return n
}
