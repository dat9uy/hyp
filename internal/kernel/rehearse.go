package kernel

import (
	"errors"
	"html"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/dat9uy/hyp/internal/example"
	"github.com/dat9uy/hyp/internal/files"
)

// cmdRehearse makes each call of a rehearsal in its own order: it tries each
// draft of --examples on --base, on BUILD and on each SWITCHED; cuts the
// checks into a new folder; gives each build its part; adds the Goal in a
// scratch store; and replies with each check, each part, the rows of the
// scratch, each stop and the add command. It keeps no event.
func cmdRehearse(k *K, args []string) error {
	var b blocks
	a, err := parseArgs(args, []string{"--base", "--words", "--build", "--program", "--line", "--examples"}, []string{"--page"})
	ok := err == nil
	if !ok {
		b.add(err)
	} else if len(a.pos) < 2 {
		b.add(usage("rehearse"))
		ok = false
	}
	if ok {
		ok, _ = b.keep(need(a, "rehearse", "--base", "--words", "--examples"))
	}
	if ok {
		ok, _ = b.keep(buildFlag(a))
	}
	var lines []LineDef
	if ok {
		for _, l := range a.vals["--line"] {
			kind, text, good := strings.Cut(l, ":")
			if !good || (kind != "gap" && kind != "keep") {
				b.add(badArg("--line takes gap: TEXT or keep: TEXT"))
				ok = false
				break
			}
			lines = append(lines, LineDef{Kind: kind, Text: strings.TrimLeft(text, " ")})
		}
	}
	if ok {
		gap := false
		for _, l := range lines {
			gap = gap || l.Kind == "gap"
		}
		if !gap {
			b.add(blocked("Lines", "goals/1", "the Goal has no gap line"))
		}
		newFolder(&b, a.pos[0])
	}
	k.actorBlocks(&b)
	if !ok {
		return b.err()
	}
	exs, err := readExamples(a.one("--examples"), "", false)
	if _, err := b.keep(err); err != nil {
		return err
	}
	withBuild(exs, a)
	getStore := k.storeGetter()
	buildArgs := append([]string{a.one("--base")}, a.pos[1:]...)
	sides, err := k.buildSides(&b, buildArgs, getStore)
	if err != nil {
		return err
	}
	if err := b.err(); err != nil {
		return err
	}

	// Try each draft on each build: --base, BUILD, then each SWITCHED.
	// A draft of a gap line runs on --base a second time, so that its never
	// see ends before the first word that the two runs write otherwise.
	outs := make([][][]byte, len(exs))
	again := make([][]byte, len(exs))
	for i, x := range exs {
		for _, s := range sides {
			steps, err := k.runOne(s.set, x.Ex, getStore)
			if err != nil {
				return err
			}
			outs[i] = append(outs[i], outputOf(steps, x.Ex))
		}
		if n := lineNum(x.Key); n >= 1 && n <= len(lines) && lines[n-1].Kind == "gap" {
			steps, err := k.runOne(sides[0].set, x.Ex, getStore)
			if err != nil {
				return err
			}
			again[i] = outputOf(steps, x.Ex)
		}
	}

	// The landed examples: each example of each landed Goal of HYP_STORE,
	// tried with no check on BUILD and on --base, as variants tries them.
	var landed []string
	if k.StoreSet {
		st, err := getStore()
		if err != nil {
			return err
		}
		v, _, err := k.readView(st, "")
		if err != nil {
			return err
		}
		if v != nil {
			landed, err = k.landedDiff(v, st, sides[1].set, sides[0].set, lines)
			if err != nil {
				return err
			}
		}
	}

	// Cut: a gap line from --base, a keep line from each SWITCHED whose rows
	// differ, keeping a check that holds on --base.
	type cut struct {
		key  string
		data []byte
	}
	var cuts []cut
	rows := append([]string(nil), landed...)
	checks := make([][]example.Check, len(exs))
	var baseRefuses []string
	for i, x := range exs {
		n := lineNum(x.Key)
		var cs []example.Check
		nn, key := keyRow(x.Key)
		if refused := refusedCalls(outs[i][0]); len(refused) > 0 {
			for _, c := range refused {
				baseRefuses = append(baseRefuses, row("stop-base-refuses", nn, key, c))
			}
		} else if n >= 1 && n <= len(lines) {
			words := textWords(lines[n-1].Text)
			if lines[n-1].Kind == "gap" {
				cs = gapChecks(outs[i][1], outs[i][0], again[i], words)
			} else {
				seen := map[string]bool{}
				for j := 2; j < len(sides); j++ {
					for _, c := range keepChecks(outs[i][1], outs[i][j], outs[i][0], words) {
						if !seen[c.Text] {
							seen[c.Text] = true
							cs = append(cs, c)
						}
					}
				}
			}
		}
		checks[i] = cs
		if len(cs) == 0 {
			rows = append(rows, row("cut-none", nn, key))
			continue
		}
		data := withoutChecks(x.Data)
		for _, c := range cs {
			data = append(data, "-- "+c.Kind.Section()+" --\n"+c.Text+"\n"...)
			rows = append(rows, row("cut-check", nn, key, short(c.Hash()), escapeCheck(c.String())))
		}
		if _, err := example.Parse(data); err != nil {
			return envFail("%s cannot be cut: %s", x.Key, err.Error())
		}
		cuts = append(cuts, cut{x.Key, data})
	}
	// The cut goes first into a temporary folder outside each build, so
	// that the scratch runs each build as given; DIR is written last.
	writeCuts := func(tmp string) error {
		for _, c := range cuts {
			if err := writeDraft(tmp, c.key, c.data); err != nil {
				return err
			}
		}
		return nil
	}
	cutTmp, err := os.MkdirTemp("", "hyp-cut")
	if err != nil {
		return envFail("a temporary folder cannot be made")
	}
	defer os.RemoveAll(cutTmp)
	cutDir := filepath.Join(cutTmp, "cut")
	if err := stage(cutDir, writeCuts); err != nil {
		return err
	}

	// Parts: each build breaks each line with a check that fails on it.
	breaks := make([][]int, len(sides))
	for j, s := range sides {
		for n := 1; n <= len(lines); n++ {
			broken := false
			for i, x := range exs {
				if lineNum(x.Key) != n {
					continue
				}
				for _, c := range checks[i] {
					if !c.Holds(outs[i][j]) {
						broken = true
					}
				}
			}
			if broken {
				breaks[j] = append(breaks[j], n)
				rows = append(rows, row("rehearse-break", short(s.hash), strconv.Itoa(n)))
			}
		}
		if len(breaks[j]) == 0 {
			rows = append(rows, row("rehearse-keep", short(s.hash)))
		}
	}

	// The scratch adds the Goal with the build call of --build.
	var build []string
	if _, has := a.vals["--build"]; has {
		build = []string{a.one("--build")}
	}
	// The scratch: a refused add gives a stop for each of its block rows.
	var refusedRows []string
	lands := map[string]bool{}
	goal := ""
	sc, err := k.scratch(a.one("--base"), a.one("--words"), build, a.vals["--line"], cutDir, a.pos[1:], sides[1:])
	var ee *exitError
	switch {
	case err == nil:
		rows = append(rows, sc.rows...)
		lands = sc.lands
		goal = sc.name
	case errors.As(err, &ee) && (ee.code == 1 || ee.code == 2):
		for _, r := range strings.Split(ee.msg, "\n") {
			if strings.HasPrefix(r, "guard ") {
				refusedRows = append(refusedRows, r)
			}
		}
	default:
		return err
	}
	if err := stage(a.pos[0], writeCuts); err != nil {
		return err
	}

	// The stops.
	for j := 2; j < len(sides); j++ {
		if len(breaks[j]) == 0 {
			rows = append(rows, row("stop-keep", short(sides[j].hash)))
		}
	}
	// A switched build of H0 breaks each gap line that --base breaks, as
	// --base does; those lines are no stop of its own.
	baseGap := map[int]bool{}
	for _, n := range breaks[0] {
		if lines[n-1].Kind == "gap" {
			baseGap[n] = true
		}
	}
	for j := 2; j < len(sides); j++ {
		met := 0
		for _, n := range breaks[j] {
			if baseGap[n] {
				met++
			}
		}
		ofBase := met == len(baseGap)
		var ls []string
		for _, n := range breaks[j] {
			if !(ofBase && baseGap[n]) {
				ls = append(ls, "line-"+strconv.Itoa(n))
			}
		}
		if len(ls) > 1 {
			rows = append(rows, row("stop-lines", short(sides[j].hash), strings.Join(ls, ", ")))
		}
	}
	for n := 1; n <= len(lines); n++ {
		has := false
		for i, x := range exs {
			has = has || (lineNum(x.Key) == n && len(checks[i]) > 0)
		}
		if !has {
			rows = append(rows, row("stop-no-check", strconv.Itoa(n)))
		}
	}
	rows = append(rows, baseRefuses...)
	for _, r := range refusedRows {
		rows = append(rows, row("stop-refused", r))
	}
	noCall, err := k.noCallStops(a, lines, exs, checks, sides[0].set)
	if err != nil {
		return err
	}
	rows = append(rows, noCall...)
	for j := 2; j < len(sides); j++ {
		if lands[sides[j].hash] {
			rows = append(rows, row("stop-lands", short(sides[j].hash)))
		}
	}

	add := []string{"add", "--base", a.one("--base"), "--words", a.one("--words")}
	for _, c := range build {
		add = append(add, "--build", c)
	}
	for _, l := range a.vals["--line"] {
		add = append(add, "--line", l)
	}
	add = append(add, "--examples", a.pos[0])
	var vals []string
	for _, v := range add {
		vals = append(vals, quoteValue(v))
	}
	rows = append(rows, row("rehearse-add", strings.Join(vals, " ")))
	if a.bools["--page"] {
		if goal == "" {
			goal = "the Goal"
		}
		page := checksPage(goal, lines, exs, checks, sides, outs, landed)
		// The picks page: BUILD, each SWITCHED that keeps every line, and --base.
		pick := []side{{"build", sides[1].set, sides[1].hash}}
		at := []int{1}
		for j := 2; j < len(sides); j++ {
			if len(breaks[j]) == 0 {
				pick = append(pick, sides[j])
				at = append(at, j)
			}
		}
		pick = append(pick, sides[0])
		at = append(at, 0)
		var drafts []draftChoice
		for i, x := range exs {
			var rs [][]string
			for _, j := range at {
				rs = append(rs, normalRows(outs[i][j]))
			}
			drafts = append(drafts, draftChoice{key: x.Key, calls: compareCalls(pick, rs)})
		}
		page = append(page, picksPage(goal, pick, drafts)...)
		for _, l := range page {
			rows = append(rows, row("page", l))
		}
	}
	for _, r := range rows {
		k.println(r)
	}
	return nil
}

// checksPage gives the rows of the checks page: under each line, each
// draft of that line with each check that the rehearsal cut, and each
// build that the call names that fails it; then the rows of each landed
// example whose rows differ, when there is one.
func checksPage(goal string, lines []LineDef, exs []exFile, checks [][]example.Check, sides []side, outs [][][]byte, landed []string) []string {
	e := html.EscapeString
	out := []string{
		"<!DOCTYPE html>",
		`<html><head><meta charset="utf-8"><title>Checks of ` + e(goal) + `</title></head><body>`,
		"<h1>Checks of " + e(goal) + "</h1>",
	}
	named := func(s side) string { return e(s.name) + " build=" + short(s.hash) }
	var builds []string
	for _, s := range sides {
		builds = append(builds, named(s))
	}
	out = append(out, "<p>"+strings.Join(builds, ", ")+"</p>")
	for n, l := range lines {
		out = append(out, "<h2>line-"+strconv.Itoa(n+1)+" "+e(l.Kind)+": "+e(l.Text)+"</h2>")
		for i, x := range exs {
			if lineNum(x.Key) != n+1 {
				continue
			}
			out = append(out, "<h3>"+e(x.Key)+"</h3>")
			if len(checks[i]) == 0 {
				out = append(out, "<p>No check.</p>")
			}
			for _, c := range checks[i] {
				out = append(out, preRows(append([]string{"-- " + c.Kind.Section() + " --"}, strings.Split(c.Text, "\n")...))...)
				var fails []string
				for j, s := range sides {
					if !c.Holds(outs[i][j]) {
						fails = append(fails, named(s))
					}
				}
				if len(fails) == 0 {
					fails = []string{"none"}
				}
				out = append(out, "<p>Fails on: "+strings.Join(fails, ", ")+"</p>")
			}
		}
	}
	if len(landed) > 0 {
		out = append(out, "<h2>Landed examples whose rows differ</h2>")
		out = append(out, preRows(landed)...)
	}
	return append(out, "</body></html>")
}

var namedCallRe = regexp.MustCompile("`([^`]+)`")

// noCallStops gives a stop row for each call of the program that a line
// names, in a span of backticks, whose reply no check of that line reads:
// no check holds its call row. The program is hyp unless --program names
// another; a call names a command of the program's help.
func (k *K) noCallStops(a *argv, lines []LineDef, exs []exFile, checks [][]example.Check, base files.Set) ([]string, error) {
	cmds, err := k.programCommands(a, base)
	if err != nil {
		return nil, err
	}
	prog := "hyp"
	if p := a.one("--program"); p != "" {
		prog = filepath.Base(p)
	}
	var out []string
	for n, l := range lines {
		seen := map[string]bool{}
		for _, m := range namedCallRe.FindAllStringSubmatch(l.Text, -1) {
			f := strings.Fields(m[1])
			if len(f) < 2 || f[0] != prog || !cmds[f[1]] || seen[f[1]] {
				continue
			}
			seen[f[1]] = true
			read := false
			for i, x := range exs {
				if lineNum(x.Key) != n+1 {
					continue
				}
				for _, c := range checks[i] {
					for _, r := range strings.Split(c.Text, "\n") {
						read = read || strings.HasPrefix(r, "call "+f[1]+":")
					}
				}
			}
			if !read {
				out = append(out, row("stop-no-call", strconv.Itoa(n+1), prog+" "+f[1]))
			}
		}
	}
	return out, nil
}

// programCommands gives the commands of the program: those of this hyp's
// help, or, with --program, the call rows of PROGRAM help on --base, after
// the build call of --build.
func (k *K) programCommands(a *argv, base files.Set) (map[string]bool, error) {
	cmds := map[string]bool{}
	p := a.one("--program")
	if p == "" {
		for _, c := range commands {
			cmds[c.Name] = true
		}
		return cmds, nil
	}
	ex, err := example.Parse([]byte("-- words --\nhelp\n-- calls --\n" + shellQuote("./"+p) + " help\n"))
	if err != nil {
		return nil, err
	}
	if _, has := a.vals["--build"]; has {
		ex.Build = a.one("--build")
	} else {
		// With no build call, PATH of --base is the program as an input,
		// by rule program.
		for _, f := range base {
			if f.Path == filepath.ToSlash(filepath.Clean(p)) {
				ex.Inputs = append(ex.Inputs, example.Input{Path: f.Path, Data: f.Data})
			}
		}
	}
	steps, err := k.runOne(base, ex, k.storeGetter())
	if err != nil {
		return nil, err
	}
	for _, r := range rawRows(outputOf(steps, ex)) {
		if rest, ok := strings.CutPrefix(r, "call "); ok {
			if name, _, ok := strings.Cut(rest, ":"); ok {
				cmds[name] = true
			}
		}
	}
	return cmds, nil
}

// shellQuote quotes a word as example.SplitCall reads it.
func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}
