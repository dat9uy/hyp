package kernel

import (
	"html"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/dat9uy/hyp/internal/files"
)

// side is one build that a choice tries each draft on: the build, a
// switched build, or the last land.
type side struct {
	name string
	set  files.Set
	hash string
}

// cmdChoice tries each draft of DIR on BUILD, on each SWITCHED and on the
// last land of Goal NAME, and replies each row that differs from the rows
// of BUILD, apart from hashes and Goal names. With --page it replies with
// the picks page of those rows.
func cmdChoice(k *K, args []string) error {
	var b blocks
	a, err := parseArgs(args, nil, []string{"--page"})
	if err != nil {
		b.add(err)
		return b.err()
	}
	if len(a.pos) < 3 {
		b.add(usage("choice"))
	}
	if !k.storeBlocks(&b, false) || len(a.pos) < 3 {
		return b.err()
	}
	exs, err := readExamples(a.pos[1], "", false)
	if _, err := b.keep(err); err != nil {
		return err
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
	var sides []side
	for i, arg := range a.pos[2:] {
		set, h, err := k.resolveBuild(arg, st, false)
		if _, err := b.keep(err); err != nil {
			return err
		}
		name := "build"
		if i > 0 {
			name = filepath.Base(arg)
		}
		sides = append(sides, side{name, set, h})
	}
	if err := b.err(); err != nil {
		return err
	}
	land, err := st.keptBuild(g.LastLand)
	if err != nil {
		return err
	}
	sides = append(sides, side{"last-land", land, g.LastLand})

	getStore := func() (*Store, error) { return st, nil }
	var drafts []draftChoice
	for _, x := range exs {
		outs := map[string][]string{} // normalized rows, by build hash
		d := draftChoice{key: x.Key}
		var rows [][]string
		for _, s := range sides {
			r, ok := outs[s.hash]
			if !ok {
				steps, err := k.runOne(s.set, x.Ex, getStore)
				if err != nil {
					return err
				}
				r = normalRows(outputOf(steps))
				outs[s.hash] = r
			}
			rows = append(rows, r)
		}
		d.calls = compareCalls(sides, rows)
		drafts = append(drafts, d)
	}

	k.moves = []moveRow{{path: Move{From: g.State(), To: g.State()}.path(), goal: g.Name}}
	var out []string
	if a.bools["--page"] {
		for _, l := range picksPage(g.Name, sides, drafts) {
			out = append(out, row("page", l))
		}
	} else {
		out = choiceRows(k.whenLine(v), sides, drafts)
	}
	for _, r := range out {
		k.println(r)
	}
	return trail
}

// draftChoice is what a choice found for one draft: each call whose rows
// differ, or that hyp did not run on some side.
type draftChoice struct {
	key   string
	calls []callChoice
}

// callChoice is one call of a draft's look: its $ row, the rows of each
// side that differ from the build's, and the sides where hyp did not run
// it, with their rows.
type callChoice struct {
	call   string
	notRun []sideRows
	differ []sideRows
}

type sideRows struct {
	name string
	rows []string
}

var (
	fileRe = regexp.MustCompile(`\b[0-9a-f]{64}\b`)
	idRe   = regexp.MustCompile(`\b[0-9a-f]{12}\b`)
	goalRe = regexp.MustCompile(`\b[a-z]{5}-[a-z]{5}\b`)
)

// normalRows gives the rows of an output with each hash and Goal name put
// in place by its order in that output: FILE1, ID1, NAME1 and so on.
func normalRows(b []byte) []string {
	s := string(b)
	for _, r := range []struct {
		re  *regexp.Regexp
		pre string
	}{{fileRe, "FILE"}, {idRe, "ID"}, {goalRe, "NAME"}} {
		seen := map[string]string{}
		s = r.re.ReplaceAllStringFunc(s, func(m string) string {
			if _, ok := seen[m]; !ok {
				seen[m] = r.pre + strconv.Itoa(len(seen)+1)
			}
			return seen[m]
		})
	}
	s = strings.TrimSuffix(s, "\n")
	if s == "" {
		return nil
	}
	return strings.Split(s, "\n")
}

// callBlock is the rows of one call: its $ row, and the rows up to the next
// $ row. The rows before the first $ row are a block with no $ row.
type callBlock struct {
	call string
	nth  int // the count of earlier blocks with the same $ row
	rows []string
}

func callBlocks(rows []string) []callBlock {
	var out []callBlock
	count := map[string]int{}
	cur := callBlock{}
	open := false
	for _, r := range rows {
		if strings.HasPrefix(r, "$ ") {
			if open || len(cur.rows) > 0 {
				out = append(out, cur)
			}
			cur = callBlock{call: r, nth: count[r]}
			count[r]++
			open = true
			continue
		}
		cur.rows = append(cur.rows, r)
	}
	if open || len(cur.rows) > 0 {
		out = append(out, cur)
	}
	return out
}

// ran tells whether hyp ran a call: its reply holds a call row.
func ran(rows []string) bool {
	for _, r := range rows {
		if strings.HasPrefix(r, "call ") {
			return true
		}
	}
	return false
}

// compareCalls compares, call by call, the rows of each side with the rows
// of the build, the first side. A call that some side holds no call row
// for, or lacks, is not compared: each such side shows as not run, with its
// rows.
func compareCalls(sides []side, rows [][]string) []callChoice {
	type id struct {
		call string
		nth  int
	}
	blocks := make([]map[id][]string, len(sides))
	var order []id
	seen := map[id]bool{}
	for i := range sides {
		blocks[i] = map[id][]string{}
		for _, c := range callBlocks(rows[i]) {
			k := id{c.call, c.nth}
			blocks[i][k] = c.rows
			if !seen[k] {
				seen[k] = true
				order = append(order, k)
			}
		}
	}
	var out []callChoice
	for _, c := range order {
		cc := callChoice{call: c.call}
		if c.call != "" {
			for i, s := range sides {
				r, ok := blocks[i][c]
				if !ok || !ran(r) {
					cc.notRun = append(cc.notRun, sideRows{s.name, r})
				}
			}
		}
		if len(cc.notRun) == 0 {
			base := blocks[0][c]
			mark := make([]bool, len(base))
			var others []sideRows
			for i := 1; i < len(sides); i++ {
				bm, om := lcsMarks(base, blocks[i][c])
				var rs []string
				for j, r := range blocks[i][c] {
					if !om[j] {
						rs = append(rs, r)
					}
				}
				differs := len(rs) > 0
				for j := range base {
					if !bm[j] {
						mark[j] = true
						differs = true
					}
				}
				if differs {
					others = append(others, sideRows{sides[i].name, rs})
				}
			}
			if len(others) > 0 {
				var rs []string
				for j, r := range base {
					if mark[j] {
						rs = append(rs, r)
					}
				}
				cc.differ = append([]sideRows{{sides[0].name, rs}}, others...)
			}
		}
		if len(cc.notRun) > 0 || len(cc.differ) > 0 {
			out = append(out, cc)
		}
	}
	return out
}

// lcsMarks marks the rows of a and of b that a longest common run of rows
// holds; each row it does not mark differs.
func lcsMarks(a, b []string) ([]bool, []bool) {
	n, m := len(a), len(b)
	t := make([][]int, n+1)
	for i := range t {
		t[i] = make([]int, m+1)
	}
	for i := n - 1; i >= 0; i-- {
		for j := m - 1; j >= 0; j-- {
			if a[i] == b[j] {
				t[i][j] = t[i+1][j+1] + 1
			} else {
				t[i][j] = max(t[i+1][j], t[i][j+1])
			}
		}
	}
	am, bm := make([]bool, n), make([]bool, m)
	for i, j := 0, 0; i < n && j < m; {
		switch {
		case a[i] == b[j]:
			am[i], bm[j] = true, true
			i++
			j++
		case t[i+1][j] >= t[i][j+1]:
			i++
		default:
			j++
		}
	}
	return am, bm
}

// choiceRows gives the rows of a choice: when, the builds, then each draft
// with each call whose rows differ, or none.
func choiceRows(when string, sides []side, drafts []draftChoice) []string {
	out := []string{when, row("choice", short(sides[0].hash), short(sides[len(sides)-1].hash))}
	for _, s := range sides[1 : len(sides)-1] {
		out = append(out, row("choice-switched", s.name, short(s.hash)))
	}
	for _, d := range drafts {
		n, key := keyRow(d.key)
		out = append(out, row("choice-draft", n, key))
		if len(d.calls) == 0 {
			out = append(out, row("choice-none"))
		}
		for _, c := range d.calls {
			for _, s := range c.notRun {
				out = append(out, row("choice-not-run", s.name, c.call))
				for _, r := range s.rows {
					out = append(out, row("choice-row", s.name, r))
				}
			}
			if len(c.differ) == 0 {
				continue
			}
			if c.call != "" {
				out = append(out, row("choice-call", c.call))
			}
			for _, s := range c.differ {
				for _, r := range s.rows {
					out = append(out, row("choice-row", s.name, r))
				}
			}
		}
	}
	return out
}

// picksPage gives the rows of the picks page: for each draft and each call
// whose rows differ, one option for each side, with its rows as a see that
// the owner can pick as the draft's check.
func picksPage(goal string, sides []side, drafts []draftChoice) []string {
	e := html.EscapeString
	out := []string{
		"<!DOCTYPE html>",
		`<html><head><meta charset="utf-8"><title>Picks of ` + e(goal) + `</title></head><body>`,
		"<h1>Picks of " + e(goal) + "</h1>",
	}
	var builds []string
	for _, s := range sides {
		builds = append(builds, e(s.name)+" build="+short(s.hash))
	}
	out = append(out, "<p>"+strings.Join(builds, ", ")+"</p>")
	for _, d := range drafts {
		out = append(out, "<h2>"+e(d.key)+"</h2>")
		if len(d.calls) == 0 {
			out = append(out, "<p>No row differs.</p>")
		}
		for ci, c := range d.calls {
			title := c.call
			if title == "" {
				title = "(rows before the first $ row)"
			}
			out = append(out, "<fieldset><legend>"+e(title)+"</legend>")
			for _, s := range c.notRun {
				out = append(out, "<p>hyp did not run this call on "+e(s.name)+":</p>")
				out = append(out, preRows(s.rows)...)
			}
			for _, s := range c.differ {
				id := e(d.key) + "-" + strconv.Itoa(ci+1)
				out = append(out, `<label><input type="radio" name="`+id+`" value="`+e(s.name)+`"> `+e(s.name)+"</label>")
				out = append(out, preRows(append([]string{"-- see --"}, s.rows...))...)
			}
			out = append(out, "</fieldset>")
		}
	}
	return append(out, "</body></html>")
}

// preRows gives the rows of a pre block, one page row for each row.
func preRows(rows []string) []string {
	if len(rows) == 0 {
		return []string{"<pre></pre>"}
	}
	out := make([]string, len(rows))
	for i, r := range rows {
		out[i] = html.EscapeString(r)
	}
	out[0] = "<pre>" + out[0]
	out[len(out)-1] += "</pre>"
	return out
}
