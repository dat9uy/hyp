package kernel

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/dat9uy/hyp/internal/example"
	"github.com/dat9uy/hyp/internal/files"
)

// The reads of a rehearsal: switch, probe, cut and scratch. try is in
// kernel.go. Each writes no event in HYP_STORE.

// storeGetter reads HYP_STORE once, on the first call.
func (k *K) storeGetter() func() (*Store, error) {
	var st *Store
	return func() (*Store, error) {
		if st != nil {
			return st, nil
		}
		s, err := k.readStore()
		st = s
		return s, err
	}
}

// buildSides resolves each BUILD of a read: a BUILD of the kept form names
// a kept build of HYP_STORE. Each block goes to b.
func (k *K) buildSides(b *blocks, args []string, getStore func() (*Store, error)) ([]side, error) {
	var kept *Store
	for _, arg := range args {
		if strings.HasPrefix(arg, keptForm) && k.StoreSet && kept == nil {
			if !k.storeBlocks(b, false) {
				return nil, nil
			}
			s, err := getStore()
			if err != nil {
				return nil, err
			}
			kept = s
		}
	}
	var out []side
	for _, arg := range args {
		set, h, err := k.resolveBuild(arg, kept, false)
		if _, err := b.keep(err); err != nil {
			return nil, err
		}
		out = append(out, side{filepath.Base(arg), set, h})
	}
	return out, nil
}

// cmdSwitch copies a build into a new folder with one source change: the
// one place of --old in --file becomes --new.
func cmdSwitch(k *K, args []string) error {
	var b blocks
	if a, err := parseArgs(args, []string{"--file", "--old", "--new", "--list"}, nil); err == nil && len(a.vals["--list"]) > 0 {
		if len(a.pos) > 0 || len(a.vals["--file"])+len(a.vals["--old"])+len(a.vals["--new"]) > 0 {
			b.add(badArg("switch takes --list FILE alone"))
		}
		k.actorBlocks(&b)
		if err := b.err(); err != nil {
			return err
		}
		return k.switchList(a.one("--list"))
	}
	a, ok := parseUsage(&b, "switch", args, []string{"--file", "--old", "--new"}, 2, 2)
	if ok {
		ok, _ = b.keep(need(a, "switch", "--file", "--old", "--new"))
	}
	if ok {
		newFolder(&b, a.pos[1])
	}
	k.actorBlocks(&b)
	if !ok {
		return b.err()
	}
	sides, err := k.buildSides(&b, a.pos[:1], k.storeGetter())
	if err != nil {
		return err
	}
	if err := b.err(); err != nil {
		return err
	}
	src := sides[0]
	file, old, nw := a.one("--file"), a.one("--old"), a.one("--new")
	at := -1
	for i, f := range src.set {
		if f.Path == file {
			at = i
		}
	}
	switch {
	case old == "" || old == nw:
		b.add(blocked("Switch", "switch/2", "--old must hold text and differ from --new"))
	case at < 0:
		b.add(blocked("Switch", "switch/2", "%s is not a file of %s", file, a.pos[0]))
	default:
		if n := bytes.Count(src.set[at].Data, []byte(old)); n != 1 {
			b.add(blocked("Switch", "switch/2", "%s holds --old in %d places", file, n))
		}
	}
	if err := b.err(); err != nil {
		return err
	}
	set := append(files.Set{}, src.set...)
	f := set[at]
	f.Data = bytes.Replace(f.Data, []byte(old), []byte(nw), 1)
	set[at] = f
	if err := stage(a.pos[1], func(tmp string) error { return set.WriteTo(tmp) }); err != nil {
		return err
	}
	k.println(row("switch", short(set.Hash()), short(src.hash)))
	return nil
}

// listEntry is one entry of the list file of switch --list.
type listEntry struct {
	Name string  `json:"name"`
	Line string  `json:"line"`
	File *string `json:"file"`
	Old  *string `json:"old"`
	New  *string `json:"new"`
}

var listNameRe = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]*$`)

// switchList makes each switched build of a list file: each keep and break
// entry from its trial, then each h0_break entry from its h0, into the
// folder dir/NAME of each entry. Its paths are relative to the list file's
// own folder. It makes no build when an entry is stale.
func (k *K) switchList(path string) error {
	var b blocks
	data, err := os.ReadFile(path)
	if err != nil {
		return badArg("--list %s is not a file", path)
	}
	var raw struct {
		Trial   string      `json:"trial"`
		H0      string      `json:"h0"`
		Dir     string      `json:"dir"`
		Keep    []listEntry `json:"keep"`
		Break   []listEntry `json:"break"`
		H0Break []listEntry `json:"h0_break"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return badArg("--list %s is not a list: %s", path, err.Error())
	}
	for _, f := range []struct{ key, val string }{{"trial", raw.Trial}, {"h0", raw.H0}, {"dir", raw.Dir}} {
		if f.val == "" {
			b.add(badArg("--list %s: %s must name a folder", path, f.key))
		}
	}
	at := func(p string) string {
		if strings.HasPrefix(p, keptForm) {
			return p
		}
		return filepath.Join(filepath.Dir(path), p)
	}
	type entry struct {
		kind, src string
		e         listEntry
	}
	var entries []entry
	names := map[string]bool{}
	for _, g := range []struct {
		kind, src string
		list      []listEntry
	}{{"keep", raw.Trial, raw.Keep}, {"break", raw.Trial, raw.Break}, {"h0_break", raw.H0, raw.H0Break}} {
		for _, e := range g.list {
			switch {
			case !listNameRe.MatchString(e.Name) || names[e.Name]:
				b.add(badArg("--list %s: %s entry %q needs a name of its own, of a-z, 0-9, '.', '_' and '-'", path, g.kind, e.Name))
			case g.kind != "keep" && !regexp.MustCompile(`^line-[1-9][0-9]*$`).MatchString(e.Line):
				b.add(badArg("--list %s: %s entry %s needs \"line\": \"line-N\"", path, g.kind, e.Name))
			case e.File == nil || e.Old == nil || e.New == nil:
				b.add(badArg("--list %s: %s entry %s needs file, old and new", path, g.kind, e.Name))
			default:
				entries = append(entries, entry{g.kind, g.src, e})
			}
			names[e.Name] = true
		}
	}
	if err := b.err(); err != nil {
		return err
	}
	dir := at(raw.Dir)
	newFolder(&b, dir)
	getStore := k.storeGetter()
	srcs := map[string]side{}
	for _, src := range []string{raw.Trial, raw.H0} {
		if _, done := srcs[src]; done {
			continue
		}
		sides, err := k.buildSides(&b, []string{at(src)}, getStore)
		if err != nil {
			return err
		}
		if len(sides) == 1 {
			srcs[src] = sides[0]
		}
	}
	if err := b.err(); err != nil {
		return err
	}
	type made struct {
		name string
		set  files.Set
		from string
	}
	var builds []made
	for _, en := range entries {
		src := srcs[en.src]
		file, old, nw := *en.e.File, *en.e.Old, *en.e.New
		at := -1
		for i, f := range src.set {
			if f.Path == file {
				at = i
			}
		}
		switch {
		case old == "" || old == nw:
			b.add(blocked("Switch", "switch/2", "%s entry %s: old must hold text and differ from new", en.kind, en.e.Name))
		case at < 0:
			b.add(blocked("Switch", "switch/2", "%s entry %s is stale: %s is not a file of %s", en.kind, en.e.Name, file, en.src))
		case bytes.Count(src.set[at].Data, []byte(old)) != 1:
			b.add(blocked("Switch", "switch/2", "%s entry %s is stale: %s of %s lacks its old text in one place", en.kind, en.e.Name, file, en.src))
		default:
			set := append(files.Set{}, src.set...)
			f := set[at]
			f.Data = bytes.Replace(f.Data, []byte(old), []byte(nw), 1)
			set[at] = f
			builds = append(builds, made{en.e.Name, set, src.hash})
		}
	}
	if err := b.err(); err != nil {
		return err
	}
	if err := stage(dir, func(tmp string) error {
		for _, m := range builds {
			d := filepath.Join(tmp, m.name)
			if os.Mkdir(d, 0o755) != nil {
				return envFail("%s cannot be written", m.name)
			}
			if err := m.set.WriteTo(d); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		return err
	}
	for _, m := range builds {
		k.println(row("switch-list", m.name, short(m.set.Hash()), short(m.from)))
	}
	return nil
}

// cmdProbe writes a draft of the list form with no check into a new
// folder, one row of its calls for each --call, so that a try replies with
// its whole output.
func cmdProbe(k *K, args []string) error {
	var b blocks
	a, ok := parseUsage(&b, "probe", args, []string{"--call", "--input", "--words", "--key"}, 1, 1)
	if ok {
		ok, _ = b.keep(need(a, "probe", "--call"))
	}
	key := "line-1/probe"
	if ok && a.one("--key") != "" {
		key = a.one("--key")
		if !keyRe.MatchString(key) {
			b.add(badArg("%s is not line-N/KEY", key))
			ok = false
		}
	}
	if ok {
		newFolder(&b, a.pos[0])
	}
	k.actorBlocks(&b)
	if !ok {
		return b.err()
	}
	words := a.one("--words")
	if words == "" {
		words = "probe"
	}
	text := "-- words --\n" + words + "\n"
	for _, in := range a.vals["--input"] {
		path, src, good := strings.Cut(in, "=")
		if !good || path == "" || src == "" {
			b.add(badArg("--input takes PATH=FILE: %s", in))
			continue
		}
		data, err := os.ReadFile(src)
		if err != nil {
			b.add(formBlock("form/1", "%s is not a file", src))
			continue
		}
		if len(data) > 0 && !bytes.HasSuffix(data, []byte("\n")) {
			data = append(data, '\n') // a section ends at a newline
		}
		if sectionRow(data) {
			b.add(formBlock("form/2", "%s holds a section row", src))
			continue
		}
		text += "-- input/" + path + " --\n" + string(data)
	}
	text += "-- calls --\n" + strings.Join(a.vals["--call"], "\n") + "\n"
	ex, err := example.Parse([]byte(text))
	if err != nil {
		b.add(formBlock("form/2", "%s %s", key, err.Error()))
	}
	if err := b.err(); err != nil {
		return err
	}
	if err := stage(a.pos[0], func(tmp string) error {
		return writeDraft(tmp, key, []byte(text))
	}); err != nil {
		return err
	}
	n, kk := keyRow(key)
	k.println(row("probe", n, kk, short(ex.Pair())))
	return nil
}

// sectionRow tells whether data holds a row of the form -- NAME --, which
// would start a section of a draft.
func sectionRow(data []byte) bool {
	for _, ln := range strings.Split(string(data), "\n") {
		if len(ln) >= 6 && strings.HasPrefix(ln, "-- ") && strings.HasSuffix(ln, " --") {
			return true
		}
	}
	return false
}

// writeDraft writes the draft KEY into folder dir.
func writeDraft(dir, key string, data []byte) error {
	p := filepath.Join(dir, filepath.FromSlash(key)+".txtar")
	if os.MkdirAll(filepath.Dir(p), 0o755) != nil || os.WriteFile(p, data, 0o644) != nil {
		return envFail("%s cannot be written", key)
	}
	return nil
}

// withoutChecks gives the bytes of a draft with each check section taken out.
func withoutChecks(data []byte) []byte {
	var out bytes.Buffer
	drop := false
	for _, ln := range strings.SplitAfter(string(data), "\n") {
		body := strings.TrimSuffix(ln, "\n")
		if len(body) >= 6 && strings.HasPrefix(body, "-- ") && strings.HasSuffix(body, " --") {
			switch body[3 : len(body)-3] {
			case "see", "never see", "see only":
				drop = true
			default:
				drop = false
			}
		}
		if !drop {
			out.WriteString(ln)
		}
	}
	if out.Len() > 0 && !bytes.HasSuffix(out.Bytes(), []byte("\n")) {
		out.WriteByte('\n')
	}
	return out.Bytes()
}

// rawRows gives the rows of an output as it is, one for each row that
// normalRows gives.
func rawRows(b []byte) []string {
	s := strings.TrimSuffix(string(b), "\n")
	if s == "" {
		return nil
	}
	return strings.Split(s, "\n")
}

// cutChecks gives the checks of one draft from the output of the trial
// build and of H0: one see for each call whose rows differ on H0, with its
// $ row, then its rows up to its last row that the rows of H0 for that call
// lack. Calls pair by their $ row and its count, apart from hashes and Goal
// names. A check that holds on the output of H0 is dropped. A call whose
// rows of H0 the trial does not all write also gets a never see of them.
// A second output of H0, again, ends each never see before the first word
// that the two outputs of H0 write otherwise.
func cutChecks(trial, h0, again []byte) []example.Check {
	return cutChecksOn(trial, h0, again, nil, nil)
}

// gapChecks cuts as cutChecks does. A call that H0 refuses as a whole
// command, by rule calls/1, gets a check of its $ row and its rows up to the
// first row that H0 lacks, and a check of its own for each later row that
// H0 lacks and that words names.
func gapChecks(trial, h0, again []byte, words map[string]bool) []example.Check {
	return cutChecksOn(trial, h0, again, nil, words)
}

// keepChecks cuts as cutChecks does, from the trial and a switched build,
// and keeps a check that holds on the base. When the check of a call fails
// on the base, it takes in its place a check of the rows of that call that
// the switched build changes alone, from the first to the last, when that
// check holds on the base.
func keepChecks(trial, switched, base []byte, words map[string]bool) []example.Check {
	return cutChecksOn(trial, switched, nil, base, words)
}

// cutChecksOn cuts the checks of the trial against other. With words, a
// call that other refuses as a whole command takes the refused form of
// gapChecks. With no base, other is H0, and each call whose rows of H0 the
// trial does not all write also gets a never see after its see: the $ row
// of H0 for that call, then its rows up to its last row that the trial does
// not write. A call that only H0 writes comes after the calls of the trial.
// With again, a second output of H0, that never see ends before the first
// word that the two outputs of H0 write otherwise.
func cutChecksOn(trial, other, again, base []byte, words map[string]bool) []example.Check {
	type id struct {
		call string
		nth  int
	}
	type block struct {
		rows        []string
		start, body int
	}
	// blocksOf gives each call block of an output by its id, in order, with
	// the index of its first row and of its first row after the $ row.
	blocksOf := func(out []byte) ([]id, map[id]block) {
		var ids []id
		m := map[id]block{}
		at := 0
		for _, c := range callBlocks(normalRows(out)) {
			start := at
			at += len(c.rows)
			body := start
			if c.call != "" {
				at++
				body++
			}
			ids = append(ids, id{c.call, c.nth})
			m[id{c.call, c.nth}] = block{c.rows, start, body}
		}
		return ids, m
	}
	setOf := func(rows []string) map[string]bool {
		set := map[string]bool{}
		for _, r := range rows {
			set[r] = true
		}
		return set
	}
	otherIDs, otherBlocks := blocksOf(other)
	trialIDs, trialBlocks := blocksOf(trial)
	_, againBlocks := blocksOf(again)
	raw, otherRaw, againRaw := rawRows(trial), rawRows(other), rawRows(again)
	var out []example.Check
	seen := map[string]bool{}
	add := func(ch example.Check) {
		if seen[ch.Hash()] || !strings.ContainsFunc(ch.Text, isWordRune) {
			return
		}
		seen[ch.Hash()] = true
		out = append(out, ch)
	}
	// never gives the never see of the rows of other for the call x.
	never := func(x id, writes map[string]bool) {
		if base != nil {
			return
		}
		ob, ok := otherBlocks[x]
		if !ok {
			return
		}
		last := -1
		for i, r := range ob.rows {
			if !writes[r] {
				last = i
			}
		}
		if last < 0 {
			return
		}
		text := strings.Join(otherRaw[ob.start:ob.body+last+1], "\n")
		if again != nil {
			ab := againBlocks[x]
			text = sameWords(text, strings.Join(againRaw[ab.start:ab.body+len(ab.rows)], "\n"))
		}
		ch := example.Check{Kind: example.NeverSee, Text: text}
		if ch.Holds(trial) && !ch.Holds(other) && (again == nil || !ch.Holds(again)) {
			add(ch)
		}
	}
	// see gives the see of the rows of the trial for the call x.
	see := func(x id, c block) {
		lacks := setOf(otherBlocks[x].rows)
		start, body := c.start, c.body
		keep := func(text string) {
			ch := example.Check{Kind: example.See, Text: text}
			if ch.Holds(other) || (base != nil && !ch.Holds(base)) {
				return
			}
			add(ch)
		}
		refused := false
		for _, r := range otherBlocks[x].rows {
			refused = refused || strings.HasPrefix(r, "rule calls/1:")
		}
		if words != nil && refused {
			first := -1
			for i, r := range c.rows {
				if !lacks[r] {
					first = i
					break
				}
			}
			if first < 0 {
				return
			}
			keep(strings.Join(raw[start:body+first+1], "\n"))
			for i := first + 1; i < len(c.rows); i++ {
				if !lacks[c.rows[i]] && words[rowWord(c.rows[i])] {
					keep(raw[body+i])
				}
			}
			return
		}
		first, last := -1, -1
		for i, r := range c.rows {
			if !lacks[r] {
				if first < 0 {
					first = i
				}
				last = i
			}
		}
		if last < 0 {
			return
		}
		ch := example.Check{Kind: example.See, Text: strings.Join(raw[start:body+last+1], "\n")}
		if base != nil && !ch.Holds(base) {
			ch = example.Check{Kind: example.See, Text: strings.Join(raw[body+first:body+last+1], "\n")}
			if !ch.Holds(base) {
				return
			}
		}
		if !ch.Holds(other) {
			add(ch)
		}
	}
	for _, x := range trialIDs {
		c := trialBlocks[x]
		see(x, c)
		never(x, setOf(c.rows))
	}
	for _, x := range otherIDs {
		if _, ok := trialBlocks[x]; !ok {
			never(x, nil)
		}
	}
	return out
}

// sameWords gives text up to the first word that other writes otherwise,
// with no space or newline at its end. A word is a run of word runes, by
// rule words.
func sameWords(text, other string) string {
	p := 0
	for p < len(text) && p < len(other) && text[p] == other[p] {
		p++
	}
	if p == len(text) {
		return text
	}
	for p > 0 && isWordRune(rune(text[p-1])) {
		p--
	}
	return strings.TrimRight(text[:p], " \n")
}

// rowWord gives the word after the kind of a row: the run of word runes
// after its first space.
func rowWord(r string) string {
	_, rest, ok := strings.Cut(r, " ")
	if !ok {
		return ""
	}
	end := strings.IndexFunc(rest, func(c rune) bool { return !isWordRune(c) })
	if end < 0 {
		end = len(rest)
	}
	return rest[:end]
}

// textWords gives the set of words of a text, by rule words.
func textWords(s string) map[string]bool {
	out := map[string]bool{}
	for _, w := range strings.FieldsFunc(s, func(c rune) bool { return !isWordRune(c) }) {
		out[w] = true
	}
	return out
}

func isWordRune(r rune) bool {
	return r == '_' || r == '-' || ('0' <= r && r <= '9') || ('a' <= r && r <= 'z') || ('A' <= r && r <= 'Z') || r > 127
}

// refusedCalls gives the $ row of each call of an output, before its last
// call, that the build refuses as a whole command, by rule calls/1. The
// last call is the one that a check reads, so a refusal of it is a gap.
func refusedCalls(out []byte) []string {
	var calls []string
	blocks := callBlocks(rawRows(out))
	if len(blocks) > 0 {
		blocks = blocks[:len(blocks)-1]
	}
	for _, c := range blocks {
		for _, r := range c.rows {
			if strings.HasPrefix(r, "rule calls/1:") && c.call != "" {
				calls = append(calls, c.call)
				break
			}
		}
	}
	return calls
}

// cmdCut runs each draft of DIR on BUILD and twice on H0, as try does, and writes
// into a new folder each draft that gets a check, with the checks it cuts.
func cmdCut(k *K, args []string) error {
	var b blocks
	a, ok := parseUsage(&b, "cut", args, []string{"--build"}, 4, 4)
	if ok {
		ok, _ = b.keep(buildFlag(a))
	}
	if ok {
		newFolder(&b, a.pos[3])
	}
	k.actorBlocks(&b)
	if !ok {
		return b.err()
	}
	exs, err := readExamples(a.pos[0], "", false)
	if _, err := b.keep(err); err != nil {
		return err
	}
	withBuild(exs, a)
	getStore := k.storeGetter()
	sides, err := k.buildSides(&b, a.pos[1:3], getStore)
	if err != nil {
		return err
	}
	if err := b.err(); err != nil {
		return err
	}
	type cut struct {
		key  string
		data []byte
	}
	var cuts []cut
	var rows []string
	for _, x := range exs {
		var outs [][]byte
		for _, s := range append(sides, sides[1]) {
			steps, err := k.runOne(s.set, x.Ex, getStore)
			if err != nil {
				return err
			}
			outs = append(outs, outputOf(steps, x.Ex))
		}
		n, key := keyRow(x.Key)
		checks := cutChecks(outs[0], outs[1], outs[2])
		if len(checks) == 0 {
			rows = append(rows, row("cut-none", n, key))
			continue
		}
		data := withoutChecks(x.Data)
		for _, c := range checks {
			data = append(data, "-- "+c.Kind.Section()+" --\n"+c.Text+"\n"...)
			rows = append(rows, row("cut-check", n, key, short(c.Hash()), escapeCheck(c.String())))
		}
		if _, err := example.Parse(data); err != nil {
			return envFail("%s cannot be cut: %s", x.Key, err.Error())
		}
		cuts = append(cuts, cut{x.Key, data})
	}
	if err := stage(a.pos[3], func(tmp string) error {
		for _, c := range cuts {
			if err := writeDraft(tmp, c.key, c.data); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		return err
	}
	for _, r := range rows {
		k.println(r)
	}
	return nil
}

// cmdScratch adds the Goal in a new store in a temporary folder, runs each
// BUILD there, and replies with the Goal's name, then each BUILD that a land
// would take, or each key of it that a BUILD does not meet. It removes the
// store.
func cmdScratch(k *K, args []string) error {
	var b blocks
	a, err := parseArgs(args, []string{"--base", "--words", "--build", "--line", "--examples"}, nil)
	if err != nil {
		b.add(err)
	} else if len(a.pos) < 1 {
		b.add(usage("scratch"))
	} else {
		b.add(need(a, "scratch", "--base", "--words", "--examples"))
	}
	k.actorBlocks(&b)
	if err := b.err(); err != nil {
		return err
	}
	sides, err := k.buildSides(&b, a.pos, k.storeGetter())
	if err != nil {
		return err
	}
	if err := b.err(); err != nil {
		return err
	}
	sc, err := k.scratch(a.one("--base"), a.one("--words"), a.vals["--build"], a.vals["--line"], a.one("--examples"), a.pos, sides)
	if err != nil {
		return err
	}
	for _, r := range sc.rows {
		k.println(r)
	}
	return nil
}

// scratchResult is what a scratch observed: its reply rows, and each
// BUILD that a land would take.
type scratchResult struct {
	name  string
	rows  []string
	lands map[string]bool
}

// scratch adds the Goal of these flags in a new store in a temporary
// folder, runs each BUILD of args there, and removes the store. A refused
// add gives its refusal as an exitError.
func (k *K) scratch(base, words string, build, lines []string, exDir string, args []string, sides []side) (*scratchResult, error) {
	tmp, err := os.MkdirTemp("", "hyp-scratch")
	if err != nil {
		return nil, envFail("a temporary folder cannot be made")
	}
	defer os.RemoveAll(tmp)
	store := filepath.Join(tmp, "store")
	if os.MkdirAll(filepath.Join(store, dirEvents), 0o755) != nil {
		return nil, envFail("a temporary folder cannot be made")
	}
	var sout, serr bytes.Buffer
	sub := &K{Store: store, StoreSet: true, Actor: "owner", Out: &sout, Err: &serr, Self: k.Self, Run: k.Run, NoSync: true}
	call := func(args ...string) (int, error) {
		sout.Reset()
		serr.Reset()
		code := sub.Main(args)
		if code == 0 {
			return 0, nil
		}
		msg := strings.TrimSuffix(serr.String(), "\n")
		if code == 1 || code == 2 {
			_, msg, _ = strings.Cut(msg, "\n")
		}
		return code, &exitError{code: code, msg: msg}
	}
	add := []string{"add", "--base", base, "--words", words, "--examples", exDir}
	for _, c := range build {
		add = append(add, "--build", c)
	}
	for _, l := range lines {
		add = append(add, "--line", l)
	}
	if _, err := call(add...); err != nil {
		return nil, err
	}
	st, err := loadStore(store)
	if err != nil {
		return nil, err
	}
	var g *Goal
	for _, x := range goals(st.view(len(st.Lists)-1, false)) {
		g = x
	}
	if g == nil {
		return nil, envFail("the scratch store holds no Goal")
	}
	for i, s := range sides {
		if s.hash == g.H0 {
			continue // the add ran H0
		}
		if code, err := call("run", g.Name, args[i]); err != nil && !(code == 1 && strings.Contains(serr.String(), "guard Nothing new:")) {
			return nil, err
		}
	}
	if st, err = loadStore(store); err != nil {
		return nil, err
	}
	g = goals(st.view(len(st.Lists)-1, false))[g.Name]
	out := &scratchResult{name: g.Name, rows: []string{row("scratch", g.Name)}, lands: map[string]bool{}}
	cands := map[string]bool{}
	for _, c := range g.Candidates() {
		cands[c] = true
	}
	for _, s := range sides {
		if cands[s.hash] {
			out.lands[s.hash] = true
			out.rows = append(out.rows, row("scratch-land", short(s.hash)))
			continue
		}
		for _, key := range g.heldKeys() {
			ex := g.Ex[g.Held[key]]
			bad := ex == nil
			for _, c := range exChecks(ex) {
				if met, failed := g.stateOn(key, c, s.hash); failed || !met {
					bad = true
				}
			}
			if bad {
				n, kk := keyRow(key)
				out.rows = append(out.rows, row("scratch-failed", short(s.hash), n, kk))
			}
		}
	}
	return out, nil
}

func exChecks(ex *example.Example) []example.Check {
	if ex == nil {
		return nil
	}
	return ex.Checks
}
