package kernel

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

// replayReads gives the fixed list of reads that a replay runs on each
// side, each as the arguments of its hyp call, for Goal name. Spec words
// its act row from this list.
func replayReads(name string) [][]string {
	return [][]string{{"log"}, {"status", name}, {"status"}}
}

// replayRuns words the reads of replay for its act row: runs hyp A, hyp B
// and hyp C.
func replayRuns() string {
	var calls []string
	for _, r := range replayReads("NAME") {
		calls = append(calls, "hyp "+strings.Join(r, " "))
	}
	if len(calls) == 1 {
		return "calls " + calls[0]
	}
	return "calls " + strings.Join(calls[:len(calls)-1], ", ") + " and " + calls[len(calls)-1]
}

// cmdReplay runs a fixed list of reads with the hyp of BUILD and with the
// hyp of the last land of Goal NAME, each on a copy of the store right
// after its newest owner call, and replies each row that moves between the
// two, apart from the hashes and Goal names of that row.
func cmdReplay(k *K, args []string) error {
	var b blocks
	a, ok := parseUsage(&b, "replay", args, nil, 2, 2)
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
	var point *List
	for _, l := range st.Lists {
		if !l.Virtual {
			point = l
		}
	}
	setup, err := pointSetup(st, point)
	if err != nil {
		return err
	}
	land, err := st.keptBuild(g.LastLand)
	if err != nil {
		return err
	}
	bin, done, err := hypOf(set, bh, g.BuildCall, "replay/1")
	b.add(err)
	if done != nil {
		defer done()
	}
	landBin := bin
	if g.LastLand != bh {
		var landDone func()
		landBin, landDone, err = hypOf(land, g.LastLand, g.BuildCall, "replay/1")
		b.add(err)
		if landDone != nil {
			defer landDone()
		}
	}
	if err := b.err(); err != nil {
		return err
	}

	tmp, err := os.MkdirTemp("", "hyp-replay-")
	if err != nil {
		return envFail("a folder for a copy of the store cannot be made")
	}
	defer os.RemoveAll(tmp)
	reads := replayReads(g.Name)
	var calls []callChoice
	for _, r := range reads {
		var sides [2][]string
		for i, h := range []string{bin, landBin} {
			rows, err := k.replayRead(h, setup, filepath.Join(tmp, "s"+strconv.Itoa(i)), r)
			if err != nil {
				return err
			}
			sides[i] = rows
		}
		bm, lm := lcsMarks(sides[0], sides[1])
		var br, lr []string
		for j, row := range sides[0] {
			if !bm[j] {
				br = append(br, row)
			}
		}
		for j, row := range sides[1] {
			if !lm[j] {
				lr = append(lr, row)
			}
		}
		if len(br) > 0 || len(lr) > 0 {
			calls = append(calls, callChoice{call: "$ hyp " + strings.Join(r, " "), differ: []sideRows{{"build", br}, {"last-land", lr}}})
		}
	}

	k.moves = []moveRow{{path: Move{From: g.State(), To: g.State()}.path(), goal: g.Name}}
	k.println(k.whenLine(v))
	k.println(row("replay", short(bh), short(g.LastLand), short(point.Act)))
	if len(calls) == 0 {
		k.println(row("replay-none"))
	}
	for _, c := range calls {
		k.println(row("choice-call", c.call))
		for _, s := range c.differ {
			for _, r := range s.rows {
				k.println(row("choice-row", s.name, r))
			}
		}
	}
	return trail
}

// replayRead runs one read with a hyp on a new copy of the store at dir,
// and gives its rows, each with its hashes and Goal names put in place by
// their order in that row, then the row exit N. The path of the copy reads
// as HYP_STORE as given.
func (k *K) replayRead(bin string, setup func(string) error, dir string, args []string) ([]string, error) {
	if err := os.RemoveAll(dir); err != nil {
		return nil, envFail("a copy of the store cannot be made")
	}
	if err := setup(dir); err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	c := exec.Command(bin, args...)
	c.Dir = filepath.Dir(dir)
	c.Env = hypEnv("HYP_STORE="+dir, "HYP_ACTOR="+k.Actor)
	var out bytes.Buffer
	c.Stdout = &out
	c.Stderr = &out
	code := 0
	if err := c.Run(); err != nil {
		var ee *exec.ExitError
		if !errors.As(err, &ee) {
			return nil, envFail("a hyp cannot run")
		}
		code = ee.ExitCode()
	}
	text := strings.ReplaceAll(out.String(), dir, k.Store)
	var rows []string
	for _, r := range strings.Split(strings.TrimSuffix(text, "\n"), "\n") {
		if r == "" && text == "" {
			break
		}
		if n := normalRows([]byte(r)); len(n) > 0 {
			r = n[0]
		}
		rows = append(rows, r)
	}
	return append(rows, "exit "+strconv.Itoa(code)), nil
}
