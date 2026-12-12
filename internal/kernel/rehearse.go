package kernel

import (
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/dat9uy/hyp/internal/example"
)

// cmdRehearse makes each call of a rehearsal in its own order: it tries each
// draft of --examples on --base, on BUILD and on each SWITCHED; cuts the
// checks into a new folder; gives each build its part; adds the Goal in a
// scratch store; and replies with each check, each part, the rows of the
// scratch, each stop and the add command. It keeps no event.
func cmdRehearse(k *K, args []string) error {
	var b blocks
	a, ok := parseUsage(&b, "rehearse", args, []string{"--base", "--words", "--build", "--line", "--examples"}, 2, 1<<30)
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
	outs := make([][][]byte, len(exs))
	for i, x := range exs {
		for _, s := range sides {
			steps, err := k.runOne(s.set, x.Ex, getStore)
			if err != nil {
				return err
			}
			outs[i] = append(outs[i], outputOf(steps, x.Ex))
		}
	}

	// Cut: a gap line from --base, a keep line from each SWITCHED whose rows
	// differ, keeping a check that holds on --base.
	type cut struct {
		key  string
		data []byte
	}
	var cuts []cut
	var rows []string
	checks := make([][]example.Check, len(exs))
	for i, x := range exs {
		n := lineNum(x.Key)
		var cs []example.Check
		if n >= 1 && n <= len(lines) {
			words := textWords(lines[n-1].Text)
			if lines[n-1].Kind == "gap" {
				cs = cutChecksBy(outs[i][1], outs[i][0], true, words)
			} else {
				seen := map[string]bool{}
				for j := 2; j < len(sides); j++ {
					for _, c := range cutChecksBy(outs[i][1], outs[i][j], true, words) {
						if !seen[c.Text] && c.Holds(outs[i][0]) {
							seen[c.Text] = true
							cs = append(cs, c)
						}
					}
				}
			}
		}
		checks[i] = cs
		nn, key := keyRow(x.Key)
		if len(cs) == 0 {
			rows = append(rows, row("cut-none", nn, key))
			continue
		}
		data := withoutChecks(x.Data)
		for _, c := range cs {
			data = append(data, "-- see --\n"+c.Text+"\n"...)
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
	sc, err := k.scratch(a.one("--base"), a.one("--words"), build, a.vals["--line"], cutDir, a.pos[1:], sides[1:])
	var ee *exitError
	switch {
	case err == nil:
		rows = append(rows, sc.rows...)
		lands = sc.lands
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
	for j := 2; j < len(sides); j++ {
		if len(breaks[j]) > 1 {
			var ls []string
			for _, n := range breaks[j] {
				ls = append(ls, "line-"+strconv.Itoa(n))
			}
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
	for _, r := range refusedRows {
		rows = append(rows, row("stop-refused", r))
	}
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
	for _, r := range rows {
		k.println(r)
	}
	return nil
}
