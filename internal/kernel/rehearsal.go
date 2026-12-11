package kernel

import (
	"bytes"
	"os"
	"path/filepath"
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

// cmdProbe writes a draft with no check into a new folder, so that a try
// replies with its whole output.
func cmdProbe(k *K, args []string) error {
	var b blocks
	a, ok := parseUsage(&b, "probe", args, []string{"--look", "--do", "--words", "--key"}, 1, 1)
	if ok {
		ok, _ = b.keep(need(a, "probe", "--look"))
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
	if len(a.vals["--do"]) > 0 {
		text += "-- do --\n" + strings.Join(a.vals["--do"], "\n") + "\n"
	}
	text += "-- look --\n" + a.one("--look") + "\n"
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
// names. A check that holds on the output of H0 is dropped.
func cutChecks(trial, h0 []byte) []example.Check {
	type id struct {
		call string
		nth  int
	}
	h0rows := map[id]map[string]bool{}
	for _, c := range callBlocks(normalRows(h0)) {
		set := map[string]bool{}
		for _, r := range c.rows {
			set[r] = true
		}
		h0rows[id{c.call, c.nth}] = set
	}
	norm, raw := normalRows(trial), rawRows(trial)
	var out []example.Check
	seen := map[string]bool{}
	at := 0
	for _, c := range callBlocks(norm) {
		start := at // the index of the block's first row, its $ row when it has one
		at += len(c.rows)
		if c.call != "" {
			at++
		}
		body := start
		if c.call != "" {
			body++
		}
		other := h0rows[id{c.call, c.nth}]
		last := -1
		for i, r := range c.rows {
			if !other[r] {
				last = i
			}
		}
		if last < 0 {
			continue
		}
		text := strings.Join(raw[start:body+last+1], "\n")
		ch := example.Check{Kind: example.See, Text: text}
		if seen[text] || !strings.ContainsFunc(text, func(r rune) bool { return isWordRune(r) }) || ch.Holds(h0) {
			continue
		}
		seen[text] = true
		out = append(out, ch)
	}
	return out
}

func isWordRune(r rune) bool {
	return r == '_' || r == '-' || ('0' <= r && r <= '9') || ('a' <= r && r <= 'z') || ('A' <= r && r <= 'Z') || r > 127
}

// cmdCut runs each draft of DIR on BUILD and on H0, as try does, and writes
// into a new folder each draft that gets a check, with the checks it cuts.
func cmdCut(k *K, args []string) error {
	var b blocks
	a, ok := parseUsage(&b, "cut", args, nil, 4, 4)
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
		for _, s := range sides {
			steps, err := k.runOne(s.set, x.Ex, getStore)
			if err != nil {
				return err
			}
			outs = append(outs, outputOf(steps))
		}
		n, key := keyRow(x.Key)
		checks := cutChecks(outs[0], outs[1])
		if len(checks) == 0 {
			rows = append(rows, row("cut-none", n, key))
			continue
		}
		data := withoutChecks(x.Data)
		for _, c := range checks {
			data = append(data, "-- see --\n"+c.Text+"\n"...)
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
	a, err := parseArgs(args, []string{"--base", "--words", "--line", "--examples"}, nil)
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
	tmp, err := os.MkdirTemp("", "hyp-scratch")
	if err != nil {
		return envFail("a temporary folder cannot be made")
	}
	defer os.RemoveAll(tmp)
	store := filepath.Join(tmp, "store")
	if os.MkdirAll(filepath.Join(store, dirEvents), 0o755) != nil {
		return envFail("a temporary folder cannot be made")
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
	add := []string{"add", "--base", a.one("--base"), "--words", a.one("--words"), "--examples", a.one("--examples")}
	for _, l := range a.vals["--line"] {
		add = append(add, "--line", l)
	}
	if _, err := call(add...); err != nil {
		return err
	}
	st, err := loadStore(store)
	if err != nil {
		return err
	}
	var g *Goal
	for _, x := range goals(st.view(len(st.Lists)-1, false)) {
		g = x
	}
	if g == nil {
		return envFail("the scratch store holds no Goal")
	}
	for i, s := range sides {
		if s.hash == g.H0 {
			continue // the add ran H0
		}
		if code, err := call("run", g.Name, a.pos[i]); err != nil && !(code == 1 && strings.Contains(serr.String(), "guard Nothing new:")) {
			return err
		}
	}
	if st, err = loadStore(store); err != nil {
		return err
	}
	g = goals(st.view(len(st.Lists)-1, false))[g.Name]
	k.println(row("scratch", g.Name))
	cands := map[string]bool{}
	for _, c := range g.Candidates() {
		cands[c] = true
	}
	for _, s := range sides {
		if cands[s.hash] {
			k.println(row("scratch-land", short(s.hash)))
			continue
		}
		for _, key := range g.heldKeys() {
			ex := g.Ex[g.Held[key]]
			bad := ex == nil
			for _, c := range exChecks(ex) {
				if met, failed := g.verdictsOn(key, c, s.hash); failed || !met {
					bad = true
				}
			}
			if bad {
				n, kk := keyRow(key)
				k.println(row("scratch-failed", short(s.hash), n, kk))
			}
		}
	}
	return nil
}

func exChecks(ex *example.Example) []example.Check {
	if ex == nil {
		return nil
	}
	return ex.Checks
}
