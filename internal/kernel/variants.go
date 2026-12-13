package kernel

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/dat9uy/hyp/internal/example"
	"github.com/dat9uy/hyp/internal/files"
)

// cmdVariants replies with each row of hyp spec that differs between a
// build and the last land of a Goal, as the hyp of each side replies it.
func cmdVariants(k *K, args []string) error {
	var b blocks
	a, ok := parseUsage(&b, "variants", args, nil, 2, 2)
	if !k.storeBlocks(&b, true) || !ok {
		return b.err()
	}
	st, err := k.readStore()
	if err != nil {
		return err
	}
	v, trail, err := k.readView(st, "")
	if _, err := b.keep(err); err != nil {
		return err
	}
	if v == nil {
		return b.err()
	}
	g := goals(v)[a.pos[0]]
	if g == nil {
		b.add(blocked("Name", "names/5", "no Goal named %s", a.pos[0]))
	}
	set, bh, err := k.resolveBuild(a.pos[1], st, false)
	if _, err := b.keep(err); err != nil {
		return err
	}
	if err := b.err(); err != nil {
		return err
	}
	land, err := st.keptBuild(g.LastLand)
	if err != nil {
		return err
	}
	buildSpec, err := k.specOf(set, bh, g.BuildCall)
	b.add(err)
	landSpec, err := k.specOf(land, g.LastLand, g.BuildCall)
	b.add(err)
	if err := b.err(); err != nil {
		return err
	}
	k.moves = []moveRow{{path: Move{From: g.State(), To: g.State()}.path(), goal: g.Name}}
	k.println(k.whenLine(v))
	k.println(row("variants", short(bh), short(g.LastLand)))
	diff := specDiff(buildSpec, landSpec, g.Lines)
	if bh != g.LastLand {
		rows, err := k.landedDiff(v, st, set, land, g.Lines)
		if err != nil {
			return err
		}
		diff = append(diff, rows...)
	}
	if len(diff) == 0 {
		k.println(row("variants-none"))
	}
	for _, r := range diff {
		k.println(r)
	}
	return trail
}

// landedDiff tries the calls of each example that each landed Goal holds,
// with no check, on the build and on the last land, in the order of the
// lands and of the keys. For each example whose rows differ it gives its
// landed row, then each call whose rows differ, as choice gives it, with
// each id in place by its order in that row, and then an unnamed row for
// each row that differs and that no line of lines names, by rule
// rehearse/5.
func (k *K) landedDiff(v *View, st *Store, build, land files.Set, lines []LineDef) ([]string, error) {
	gs := goals(v)
	sides := []files.Set{build, land}
	getStore := func() (*Store, error) { return st, nil }
	var out []string
	for _, lg := range landOrder(v, gs) {
		keys := make([]string, 0, len(lg.Held))
		for key := range lg.Held {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		for _, key := range keys {
			x := lg.Ex[lg.Held[key]]
			if x == nil {
				continue
			}
			var rows [][]string
			for _, s := range sides {
				steps, err := k.runOne(s, x, getStore)
				if err != nil {
					return nil, err
				}
				rows = append(rows, rowMasks(callRows(steps, x.Calls)))
			}
			calls := diffCalls(rows[0], rows[1])
			if len(calls) == 0 {
				continue
			}
			n, kk := keyRow(key)
			out = append(out, row("variants-landed", lg.Name, n, kk))
			var marks []string
			seen := map[string]bool{}
			for _, r := range calls {
				out = append(out, r.out)
				if r.mark == "" || seen[r.mark] || named(lines, r.mark) {
					continue
				}
				seen[r.mark] = true
				kind, rest, _ := strings.Cut(r.mark, " ")
				marks = append(marks, row("unnamed", kind, rest))
			}
			out = append(out, marks...)
		}
	}
	return out, nil
}

// diffRow is one reply row of a landed example, and the KIND NAME of the
// row of the example that it gives when that row differs, or "".
type diffRow struct{ out, mark string }

// diffCalls compares, call by call, the rows of a landed example on the
// build with its rows on the last land, as choice compares them, and gives
// a call row for each call whose rows differ, then each row of the build
// that differs, then each row of the last land that differs.
func diffCalls(build, land []string) []diffRow {
	type id struct {
		call string
		nth  int
	}
	lb := map[id][]string{}
	for _, c := range callBlocks(land) {
		lb[id{c.call, c.nth}] = c.rows
	}
	var out []diffRow
	side := func(name string, rows []string, marks []bool) {
		for j, r := range rows {
			if !marks[j] {
				key, _, _ := strings.Cut(r, ": ")
				out = append(out, diffRow{row("choice-row", name, r), key})
			}
		}
	}
	done := map[id]bool{}
	for _, c := range callBlocks(build) {
		k := id{c.call, c.nth}
		done[k] = true
		bm, lm := lcsMarks(c.rows, lb[k])
		if !slices.Contains(bm, false) && !slices.Contains(lm, false) {
			continue
		}
		if c.call != "" {
			out = append(out, diffRow{row("choice-call", c.call), ""})
		}
		side("build", c.rows, bm)
		side("last-land", lb[k], lm)
	}
	for _, c := range callBlocks(land) {
		if k := (id{c.call, c.nth}); !done[k] {
			if c.call != "" {
				out = append(out, diffRow{row("choice-call", c.call), ""})
			}
			side("last-land", c.rows, make([]bool, len(c.rows)))
		}
	}
	return out
}

// landOrder gives each landed Goal of gs in the order of its land.
func landOrder(v *View, gs map[string]*Goal) []*Goal {
	var out []*Goal
	for _, l := range v.Acts {
		for _, g := range gs {
			if g.Ended == stLanded && len(g.Acts) > 0 && g.Acts[len(g.Acts)-1].ID == l.Act {
				out = append(out, g)
			}
		}
	}
	return out
}

// rowMasks gives the rows of an output with each hash, id and Goal name of
// each row put in place by its order in that row.
func rowMasks(b []byte) []string {
	s := strings.TrimSuffix(string(b), "\n")
	if s == "" {
		return nil
	}
	rows := strings.Split(s, "\n")
	for i, r := range rows {
		rows[i] = string(example.Mask([]byte(r)))
	}
	return rows
}

// named tells whether a line of lines names the row of KIND NAME key, by
// rule rehearse/5.
func named(lines []LineDef, key string) bool {
	for _, l := range lines {
		if textWords(l.Text)[rowWord(key)] {
			return true
		}
	}
	return false
}

// hypOf makes the hyp of a build, in a new folder that holds the build's
// files, and gives the path of that hyp and a function that removes the
// folder. It runs the Goal's build call in that folder, with no shell, and
// takes the file hyp that the call leaves there, as every other act makes
// the program of a build. A Goal with no build call runs nothing, and its
// hyp is the file hyp of the build's files, as an example of such a Goal
// runs the build's files as they are. A build that makes no hyp gives a
// block of guard Spec, by the rule of the act.
func hypOf(set files.Set, h, call, rule string) (string, func(), error) {
	tmp, err := os.MkdirTemp("", "hyp-build-")
	if err != nil {
		return "", nil, envFail("a folder for a build cannot be made")
	}
	done := func() { os.RemoveAll(tmp) }
	src := filepath.Join(tmp, "src")
	if err := set.WriteTo(src); err != nil {
		done()
		return "", nil, envFail("build=%s cannot be written", short(h))
	}
	env, err := buildEnv(tmp)
	if err != nil {
		done()
		return "", nil, err
	}
	none := blocked("Spec", rule, "build=%s builds no hyp", short(h))
	bin := filepath.Join(src, "hyp")
	if call != "" {
		vars, argv, err := example.SplitCall(call)
		if err != nil || len(argv) == 0 {
			done()
			return "", nil, none
		}
		prog := argv[0]
		if !strings.Contains(prog, "/") {
			prog = findProg(prog)
		}
		if prog == "" {
			done()
			return "", nil, none
		}
		gb := exec.Command(prog, argv[1:]...)
		gb.Dir = src
		gb.Env = append(env, vars...)
		if gb.Run() != nil {
			done()
			return "", nil, none
		}
	}
	if fi, err := os.Stat(bin); err != nil || !fi.Mode().IsRegular() || fi.Mode().Perm()&0o111 == 0 {
		done()
		return "", nil, none
	}
	return bin, done, nil
}

// findProg gives the program of a build call that hyp finds, by rule
// build-settings: the program on the PATH of hyp's caller, or else the
// program on the PATH of the process that started hyp, when hyp can read
// the settings of that process, as an absolute path. A call of an example
// runs with PATH=/usr/bin:/bin, so a hyp in that call finds the go on the
// PATH of the hyp that runs the example. It gives "" when hyp finds none.
func findProg(name string) string {
	if g := lookProg(name, os.Getenv("PATH")); g != "" {
		return g
	}
	if p, ok := parentPath(); ok {
		return lookProg(name, p)
	}
	return ""
}

// lookProg gives the absolute path of the first file name in the folders
// of path that may be run, or "" when there is none.
func lookProg(name, path string) string {
	for _, d := range filepath.SplitList(path) {
		if d == "" || !filepath.IsAbs(d) {
			continue
		}
		g := filepath.Join(d, name)
		if fi, err := os.Stat(g); err == nil && fi.Mode().IsRegular() && fi.Mode().Perm()&0o111 != 0 {
			return g
		}
	}
	return ""
}

// parentPath gives the PATH of the process that started hyp, read from
// envOf, and whether that process sets one that hyp can read.
func parentPath() (string, bool) {
	env, ok := envOf(os.Getppid())
	if !ok {
		return "", false
	}
	for _, kv := range env {
		if v, found := strings.CutPrefix(kv, "PATH="); found {
			return v, true
		}
	}
	return "", false
}

// buildEnv gives the environment of the build of variants and replay,
// by rule build-settings: the PATH of hyp's caller when it sets one, a HOME
// and a TMPDIR that are new folders in tmp, the folder of the build that
// hyp removes after it, CGO_ENABLED=0 and GOFLAGS=-modcacherw. So the go
// build leaves no file under the HOME or the TMPDIR of hyp's caller. The
// HOME holds only go's telemetry mode file, set to off: a go that fails
// otherwise starts a telemetry process that outlives it and writes files
// into the HOME after hyp removes it, so two runs of one example would
// give other rows.
func buildEnv(tmp string) ([]string, error) {
	home := filepath.Join(tmp, "home")
	td := filepath.Join(tmp, "tmp")
	if os.Mkdir(home, 0o755) != nil || os.Mkdir(td, 0o755) != nil {
		return nil, envFail("a folder for a build cannot be made")
	}
	mode := filepath.Join(home, goConfigDir(), "go", "telemetry", "mode")
	if os.MkdirAll(filepath.Dir(mode), 0o755) != nil || os.WriteFile(mode, []byte("off"), 0o644) != nil {
		return nil, envFail("a folder for a build cannot be made")
	}
	env := []string{}
	if v, ok := os.LookupEnv("PATH"); ok {
		env = append(env, "PATH="+v)
	}
	return append(env, "HOME="+home, "TMPDIR="+td, "CGO_ENABLED=0", "GOFLAGS=-modcacherw"), nil
}

// goConfigDir gives the folder under a HOME where go reads its settings,
// as os.UserConfigDir gives it with no XDG_CONFIG_HOME and no AppData set.
func goConfigDir() string {
	switch runtime.GOOS {
	case "darwin", "ios":
		return filepath.Join("Library", "Application Support")
	case "plan9":
		return "lib"
	}
	return ".config"
}

// hypEnv gives the environment of a hyp that hyp runs, by rule
// build-settings: each of callerSettings that hyp's caller sets, then the
// HYP_ variables given, and no other setting.
func hypEnv(vars ...string) []string {
	return append(callerEnv(), vars...)
}

// specOf builds the hyp of a build and gives the reply of its hyp spec. A
// build that builds no hyp, or whose hyp spec exits other than 0, gives a
// block of guard Spec.
func (k *K) specOf(set files.Set, h, call string) ([]byte, error) {
	bin, done, err := hypOf(set, h, call, "variants/1")
	if err != nil {
		return nil, err
	}
	defer done()
	sp := exec.Command(bin, "spec")
	sp.Dir = filepath.Dir(bin)
	sp.Env = hypEnv("HYP_ACTOR=" + k.Actor)
	var out bytes.Buffer
	sp.Stdout = &out
	if err := sp.Run(); err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			return nil, blocked("Spec", "variants/1", "build=%s: its hyp spec exits %s", short(h), strconv.Itoa(ee.ExitCode()))
		}
		return nil, blocked("Spec", "variants/1", "build=%s builds no hyp", short(h))
	}
	return out.Bytes(), nil
}

// specRow is one row of spec: its KIND NAME and its TEXT.
type specRow struct{ key, text string }

// specRows gives the rows of a reply of hyp spec, past its request row and
// the move rows that follow it.
func specRows(b []byte) []specRow {
	var out []specRow
	head := true
	for i, l := range strings.Split(strings.TrimSuffix(string(b), "\n"), "\n") {
		if head && ((i == 0 && strings.HasPrefix(l, "call ")) || (i > 0 && strings.HasPrefix(l, "move "))) {
			continue
		}
		head = false
		if l == "" {
			continue
		}
		key, text, _ := strings.Cut(l, ": ")
		out = append(out, specRow{key, text})
	}
	return out
}

// specDiff gives the variants rows of two specs. It walks the build's
// rows in order: a row that the last land lacks or words otherwise gives
// its build row, and then the last land's row of the same KIND NAME, and
// then an unnamed row when no line of lines names it, by rule rehearse/5,
// whether or not a check pins it. A row that only the last land has comes
// before the next row that both sides have and that follows it in the last
// land's order, or last.
func specDiff(build, land []byte, lines []LineDef) []string {
	bs, ls := specRows(build), specRows(land)
	inB := map[string]bool{}
	for _, r := range bs {
		inB[r.key] = true
	}
	at := map[string]int{}
	for i, r := range ls {
		at[r.key] = i
	}
	side := func(name string, r specRow) string {
		kind, n, _ := strings.Cut(r.key, " ")
		return row(name, kind, n, r.text)
	}
	var out []string
	unnamed := func(r specRow) {
		if named(lines, r.key) {
			return
		}
		kind, n, _ := strings.Cut(r.key, " ")
		out = append(out, row("unnamed", kind, n))
	}
	j := 0
	flush := func(to int) {
		for ; j < to; j++ {
			if !inB[ls[j].key] {
				out = append(out, side("spec-last-land", ls[j]))
			}
		}
	}
	for _, r := range bs {
		i, ok := at[r.key]
		if !ok {
			out = append(out, side("spec-build", r))
			unnamed(r)
			continue
		}
		flush(i)
		if ls[i].text != r.text {
			out = append(out, side("spec-build", r), side("spec-last-land", ls[i]))
			unnamed(r)
		}
		if j < i+1 {
			j = i + 1
		}
	}
	flush(len(ls))
	return out
}
