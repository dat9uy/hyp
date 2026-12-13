// Package kernel is hyp: the store, the acts, the reads and the machine.
package kernel

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"syscall"

	"github.com/dat9uy/hyp/internal/example"
	"github.com/dat9uy/hyp/internal/files"
)

// Hyp is the running hyp: its hash, and a way to read its bytes.
type Hyp struct {
	Hash  string
	Bytes func() ([]byte, error)
}

// Runner runs one example on a build and gives what each of its steps
// observed: the build call, when there is one, then each call. setup, when
// not nil, puts the
// example's point under the given folder.
type Runner func(set files.Set, ex *example.Example, setup func(dir string) error) ([]Step, error)

// K is one run of hyp, with what it reads from its environment.
type K struct {
	Store    string
	StoreSet bool
	Actor    string
	Out, Err io.Writer
	Self     Hyp
	Run      Runner
	NoSync   bool // tests only: skip fsync
	Cut      int  // tests only: when > 0, stop before the Cut-th write

	out    bytes.Buffer
	writes int
	past   []string  // the past lines of the store a read views
	moves  []moveRow // the moves an accepted call took, by Goal
}

// moveRow is one move an accepted call took: the path of the move, and the
// Goal it moved, or none.
type moveRow struct {
	path string
	goal string
}

// FromOS makes a K from the process: its environment and its executable.
func FromOS() *K {
	k := &K{Out: os.Stdout, Err: os.Stderr, Run: RunSh}
	k.Store = os.Getenv("HYP_STORE")
	k.StoreSet = k.Store != ""
	k.Actor = os.Getenv("HYP_ACTOR")
	exe, err := os.Executable()
	var b []byte
	if err == nil {
		b, err = os.ReadFile(exe)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, row("fault", "the hyp executable cannot be read"))
		os.Exit(3)
	}
	k.Self = Hyp{Hash: files.Sum(b), Bytes: func() ([]byte, error) { return b, nil }}
	return k
}

type exitError struct {
	code   int
	msg    string
	stdout bool
}

func (e *exitError) Error() string { return e.msg }

func envFail(format string, a ...any) error {
	return &exitError{code: 3, msg: row("fault", fmt.Sprintf(format, a...))}
}

// Main runs one command and gives its exit code.
func (k *K) Main(args []string) int {
	k.out.Reset()
	k.writes = 0
	k.past = nil
	k.moves = nil
	var err error
	switch {
	case len(args) == 0:
		err = blocked("Arguments", "calls/1", "no command; see hyp help")
	case args[0] == "--help":
		err = cmdHelp(k, args[1:])
	default:
		c := findCommand(args[0])
		if c == nil {
			err = blocked("Arguments", "calls/1", "%s is not a command; see hyp help", args[0])
		} else {
			err = c.run(k, args[1:])
		}
	}
	code := 0
	var ee *exitError
	var rf *refusal
	if err != nil {
		switch {
		case errors.As(err, &rf):
			code = rf.code()
			ee = &exitError{code: code, msg: strings.Join(rf.rows(), "\n")}
		case errors.As(err, &ee):
			code = ee.code
		case errors.Is(err, errCut):
			return 9
		default:
			code = 3
			ee = &exitError{code: 3, msg: row("fault", err.Error())}
		}
	}
	// The reply starts with the request row, on the stream of the reply: a
	// refused call replies on stderr. An accepted call, and a read that
	// replies with its past rows, then holds the row of each move it took.
	accepted := code == 0 || (ee != nil && ee.stdout)
	if code == 1 || code == 2 {
		fmt.Fprintln(k.Err, requestRow(k.Actor, args))
	} else {
		fmt.Fprintln(k.Out, requestRow(k.Actor, args))
	}
	if accepted {
		for _, m := range k.moveRows() {
			fmt.Fprintln(k.Out, m)
		}
	}
	// Each line after the output starts a line of its own, even when the
	// output does not end in a newline.
	open := false
	if code == 0 || code == 3 {
		k.Out.Write(k.out.Bytes())
		open = k.out.Len() > 0 && !bytes.HasSuffix(k.out.Bytes(), []byte("\n"))
	}
	toOut := func(s string) {
		if open {
			fmt.Fprintln(k.Out)
			open = false
		}
		fmt.Fprintln(k.Out, s)
	}
	// A read prints the past line of each act it skips, whatever it ends with.
	for _, p := range k.past {
		toOut(p)
	}
	if ee != nil && ee.msg != "" {
		if ee.stdout {
			toOut(ee.msg)
		} else {
			fmt.Fprintln(k.Err, ee.msg)
		}
	}
	return code
}

func (k *K) println(s string) { k.out.WriteString(s + "\n") }

// requestRow is the first row of each reply: the act and each value of the
// call as hyp-cli took them, and its actor, or none when HYP_ACTOR is not
// set. A call with no command names the act none.
func requestRow(actor string, args []string) string {
	if actor == "" {
		actor = "none"
	}
	act := "none"
	if len(args) > 0 {
		act = args[0]
		if act == "--help" {
			act = "help"
		}
	}
	vals := make([]string, len(args))
	for i, a := range args {
		vals[i] = quoteValue(a)
	}
	return strings.TrimRight(row("request", act, actor, strings.Join(vals, " ")), " ")
}

var plainRe = regexp.MustCompile(`^[A-Za-z0-9_./:=,@%+-]+$`)

// quoteValue gives a value as sh reads it back: a plain value as it is,
// and any other in single quotes.
func quoteValue(s string) string {
	if plainRe.MatchString(s) {
		return s
	}
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// moveRows gives the move rows of an accepted call: one for each Goal it
// moved, in the order of the move rows of spec, then of the Goals; a call
// that moved no Goal took the move absent-to-absent, by no Goal.
func (k *K) moveRows() []string {
	ms := k.moves
	if len(ms) == 0 {
		ms = []moveRow{{path: Move{From: stAbsent, To: stAbsent}.path(), goal: "none"}}
	}
	at := map[string]int{}
	for i, m := range paths() {
		at[m.path()] = i
	}
	sorted := append([]moveRow{}, ms...)
	sort.SliceStable(sorted, func(i, j int) bool { return at[sorted[i].path] < at[sorted[j].path] })
	var out []string
	for _, m := range sorted {
		out = append(out, row("move", m.path, m.goal))
	}
	return out
}

var nameRe = regexp.MustCompile(`^[a-z][a-z0-9-]{0,39}$`)

func goodName(s string) bool { return nameRe.MatchString(s) }

var keyRe = regexp.MustCompile(`^line-[1-9][0-9]*/[a-z0-9-]+$`)

// argv holds the arguments of one command.
type argv struct {
	pos   []string
	vals  map[string][]string
	bools map[string]bool
}

func (a *argv) one(f string) string {
	if v := a.vals[f]; len(v) > 0 {
		return v[len(v)-1]
	}
	return ""
}

func parseArgs(args []string, valued, flags []string) (*argv, error) {
	a := &argv{vals: map[string][]string{}, bools: map[string]bool{}}
	in := func(s string, l []string) bool {
		for _, x := range l {
			if x == s {
				return true
			}
		}
		return false
	}
	for i := 0; i < len(args); i++ {
		s := args[i]
		switch {
		case in(s, valued):
			if i+1 >= len(args) {
				return nil, badArg("%s needs a value", s)
			}
			a.vals[s] = append(a.vals[s], args[i+1])
			i++
		case in(s, flags):
			a.bools[s] = true
		case strings.HasPrefix(s, "--"):
			return nil, badArg("%s is not a flag of this command", s)
		default:
			a.pos = append(a.pos, s)
		}
	}
	return a, nil
}

func usage(name string) error {
	return badArg("usage: %s", findCommand(name).Usage)
}

// isStore tells whether a folder holds a store: hyp init makes its events
// folder.
func isStore(dir string) bool {
	fi, err := os.Stat(filepath.Join(dir, dirEvents))
	return err == nil && fi.IsDir()
}

// actorBlocks gives to b the block of a call with no HYP_ACTOR: each
// command is an act, a read too.
func (k *K) actorBlocks(b *blocks) {
	if k.Actor == "" {
		b.add(blocked("Actor set", "actors/1", "HYP_ACTOR is not set"))
	}
}

// storeBlocks gives to b the blocks of HYP_STORE, and of HYP_ACTOR when
// actor is true. It tells whether HYP_STORE names a store.
func (k *K) storeBlocks(b *blocks, actor bool) bool {
	ok := true
	if !k.StoreSet {
		b.add(blocked("Store set", "store/1", "HYP_STORE is not set"))
		ok = false
	}
	if actor {
		k.actorBlocks(b)
	}
	if k.StoreSet && !isStore(k.Store) {
		b.add(blocked("Store", "store/2", "%s holds no store", k.Store))
		ok = false
	}
	return ok
}

// parseUsage parses the arguments of a read, with from min to max of them.
// It tells whether they fit its usage line; each block goes to b.
func parseUsage(b *blocks, name string, args, valued []string, min, max int) (*argv, bool) {
	a, err := parseArgs(args, valued, nil)
	if err != nil {
		b.add(err)
		return nil, false
	}
	if len(a.pos) < min || len(a.pos) > max {
		b.add(usage(name))
		return a, false
	}
	return a, true
}

// RunSh runs one example as the spec states: a new folder with the build's
// files, then the build call of its Goal with no shell, then the inputs,
// then each call of its calls with no shell, with an empty stdin, one
// stream for stdout and stderr, and only the settings of rule settings and
// rule call-settings. Each call runs the one program of the example, by
// rule program. It gives the exit code and the output of each step; the
// output that the checks read comes from them by rule output.
func RunSh(set files.Set, ex *example.Example, setup func(dir string) error) ([]Step, error) {
	t, err := os.MkdirTemp("", "hyp-run")
	if err != nil {
		return nil, envFail("a temporary folder cannot be made")
	}
	defer os.RemoveAll(t)
	w := filepath.Join(t, "w")
	if err := os.Mkdir(w, 0o755); err != nil {
		return nil, envFail("a temporary folder cannot be made")
	}
	if err := set.WriteTo(w); err != nil {
		return nil, envFail("a build cannot be copied")
	}
	cenv, err := callEnv(t)
	if err != nil {
		return nil, err
	}
	prog := programOf(ex)
	var steps []Step
	made := false
	if ex.Build != "" {
		before := folderMarks(w)
		b, code, err := runCall(w, callerEnv(), ex.Build, nil, nil)
		if err != nil {
			return nil, err
		}
		steps = append(steps, Step{Exit: code, Output: string(b)})
		if p, ok := progPath(prog); ok {
			m, has := folderMarks(w)[p]
			made = has && before[p] != m
		}
	}
	isInput := false
	for _, in := range ex.Inputs {
		p := filepath.Join(w, filepath.FromSlash(in.Path))
		mode := fs.FileMode(0o644)
		if q, ok := progPath(prog); ok && q == in.Path {
			mode, isInput = 0o755, true
		}
		if os.MkdirAll(filepath.Dir(p), 0o755) != nil || os.WriteFile(p, in.Data, mode) != nil || os.Chmod(p, mode) != nil {
			return nil, envFail("an input cannot be written")
		}
	}
	if setup != nil {
		if err := setup(filepath.Join(w, filepath.FromSlash(ex.Point.Path))); err != nil {
			return nil, err
		}
	}
	pg := &program{word: prog, ok: made || isInput}
	for i, c := range ex.Calls {
		places := example.Places(callRows(steps, ex.Calls[:i]))
		before := outsideFiles(t, w)
		b, code, err := runCall(w, cenv, c, places, pg)
		if err != nil {
			return nil, err
		}
		b = append(b, outsideRows(before, outsideFiles(t, w))...)
		steps = append(steps, Step{Exit: code, Output: string(b)})
	}
	return steps, nil
}

// program is the one program of an example, by rule program: the word that
// its first call runs, and whether it is an input or a file that the build
// call made.
type program struct {
	word string
	ok   bool
}

// programOf gives the word that the first call of an example runs.
func programOf(ex *example.Example) string {
	if len(ex.Calls) == 0 {
		return ""
	}
	_, argv, err := example.SplitCall(ex.Calls[0])
	if err != nil {
		return ""
	}
	return argv[0]
}

// progPath gives the path in the example's folder that a program word
// names: ./PATH or a relative PATH with a slash. A word with no slash, or
// an absolute one, names no file of the folder.
func progPath(word string) (string, bool) {
	if !strings.Contains(word, "/") || strings.HasPrefix(word, "/") {
		return "", false
	}
	p := filepath.ToSlash(filepath.Clean(word))
	if p == "." || p == ".." || strings.HasPrefix(p, "../") {
		return "", false
	}
	return p, true
}

// folderMarks gives each file under w by its path, with its kind, size,
// time and bytes, so that a later mark tells what a call wrote.
func folderMarks(w string) map[string]string {
	seen := map[string]string{}
	filepath.WalkDir(w, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(w, p)
		if err != nil {
			return nil
		}
		info, err := os.Lstat(p)
		if err != nil {
			return nil
		}
		mark := fmt.Sprintf("%v %d %d", info.Mode(), info.Size(), info.ModTime().UnixNano())
		if info.Mode().IsRegular() {
			if b, err := os.ReadFile(p); err == nil {
				mark += " " + files.Sum(b)
			}
		}
		seen[filepath.ToSlash(rel)] = mark
		return nil
	})
	return seen
}

// outsideFiles gives each file under t but outside the example's folder
// w, by its name in a row outside: HOME/PATH, TMPDIR/PATH or ../PATH, with
// its kind, size, time and bytes, so that a later look tells a write.
func outsideFiles(t, w string) map[string]string {
	seen := map[string]string{}
	filepath.WalkDir(t, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if p == w && d.IsDir() {
			return filepath.SkipDir
		}
		if d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(t, p)
		if err != nil {
			return nil
		}
		rel = filepath.ToSlash(rel)
		name := "../" + rel
		if r, ok := strings.CutPrefix(rel, "home/"); ok {
			name = "HOME/" + r
		} else if r, ok := strings.CutPrefix(rel, "tmp/"); ok {
			name = "TMPDIR/" + r
		}
		info, err := os.Lstat(p)
		if err != nil {
			return nil
		}
		mark := fmt.Sprintf("%v %d %d", info.Mode(), info.Size(), info.ModTime().UnixNano())
		if info.Mode().IsRegular() {
			if b, err := os.ReadFile(p); err == nil {
				mark += " " + files.Sum(b)
			}
		} else if l, err := os.Readlink(p); err == nil {
			mark += " " + l
		}
		seen[name] = mark
		return nil
	})
	return seen
}

// outsideRows gives a row event outside: NAME, in byte order, for each file
// of after that before lacks or that differs from it: each file that a
// call wrote under HOME, under TMPDIR or next to the example's folder, by
// rule outside.
func outsideRows(before, after map[string]string) []byte {
	var names []string
	for n, m := range after {
		if before[n] != m {
			names = append(names, n)
		}
	}
	sort.Strings(names)
	var out []byte
	for _, n := range names {
		out = append(out, "event outside: "+n+"\n"...)
	}
	return out
}

// callerSettings names the only settings of hyp's caller that a build call
// of an example gets, by rule settings, and that a hyp that variants or
// replay runs gets, by rule build-settings.
var callerSettings = []string{"PATH", "HOME", "TMPDIR"}

// callerEnv gives each of callerSettings that hyp's caller sets, and no
// other setting.
func callerEnv() []string {
	env := []string{}
	for _, n := range callerSettings {
		if v, ok := os.LookupEnv(n); ok {
			env = append(env, n+"="+v)
		}
	}
	return env
}

// callPath is the PATH that hyp sets for a call of an example, by rule
// call-settings. It holds no folder that hyp finds on its caller's PATH.
const callPath = "/usr/bin:/bin"

// callEnv gives the environment of each call of an example, by rule
// call-settings: callPath, a HOME and a TMPDIR that are new empty folders
// in t, and HYP_GO, the go that hyp finds, when hyp finds one; no setting
// of hyp's caller.
func callEnv(t string) ([]string, error) {
	home := filepath.Join(t, "home")
	tmp := filepath.Join(t, "tmp")
	if os.Mkdir(home, 0o755) != nil || os.Mkdir(tmp, 0o755) != nil {
		return nil, envFail("a temporary folder cannot be made")
	}
	env := []string{"PATH=" + callPath, "HOME=" + home, "TMPDIR=" + tmp}
	if g := goPath(); g != "" {
		env = append(env, "HYP_GO="+g)
	}
	return env, nil
}

// runCall runs one call with no shell in dir: its words as
// example.SplitCall splits them, each NAME=VALUE word before the first other
// word added to env. With places, a call row of an example of calls, each
// word that is a place, such as NAME1, ID1 or FILE1, is the value of that
// place in places, by rule by-place; a word of a place that places lacks
// gives a Places block row in place of the call's output, and the exit of
// that guard. With pg, a call row whose program is not the one program of
// the example, or whose program is no input and no file that the build call
// made, gives a Program block row in place of its output, by rule program.
// A program that cannot start exits 127, or 126 when it is no program it
// may run, as sh gives.
func runCall(dir string, env []string, call string, places map[string]string, pg *program) ([]byte, int, error) {
	vars, argv, err := example.SplitCall(call)
	if err != nil {
		return []byte(call + ": " + err.Error() + "\n"), 2, nil
	}
	var miss []byte
	code := 0
	if places != nil {
		seen := map[string]bool{}
		for i, w := range argv {
			if !example.IsPlace(w) {
				continue
			}
			if v, ok := places[w]; ok {
				argv[i] = v
			} else if !seen[w] {
				seen[w] = true
				miss = append(miss, "guard Places: "+w+" is in no earlier reply\n"...)
				code = guardOf("Places").Exit
			}
		}
	}
	if pg != nil {
		switch {
		case argv[0] != pg.word:
			miss = append(miss, "guard Program: "+argv[0]+" is not "+pg.word+", the one program of the example\n"...)
			code = guardOf("Program").Exit
		case !pg.ok:
			miss = append(miss, "guard Program: "+argv[0]+" is no input and no file that the build call made\n"...)
			code = guardOf("Program").Exit
		}
	}
	if miss != nil {
		return miss, code, nil
	}
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Path = argv[0]
	if !strings.Contains(argv[0], "/") {
		p, err := exec.LookPath(argv[0])
		if err != nil {
			return []byte(argv[0] + ": not found\n"), 127, nil
		}
		cmd.Path = p
	}
	cmd.Err = nil
	b, code, err := runCmd(cmd, dir, append(append([]string{}, env...), vars...))
	if err != nil {
		if errors.Is(err, fs.ErrPermission) {
			return []byte(argv[0] + ": cannot run\n"), 126, nil
		}
		return []byte(argv[0] + ": not found\n"), 127, nil
	}
	return b, code, nil
}

// runCmd runs one command in dir with env, and gives its output, ended by a
// newline when it has any, and its exit code. A command that cannot start
// gives its error.
func runCmd(cmd *exec.Cmd, dir string, env []string) ([]byte, int, error) {
	cmd.Dir = dir
	cmd.Env = env
	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf
	code := 0
	if err := cmd.Run(); err != nil {
		var xe *exec.ExitError
		if !errors.As(err, &xe) {
			return nil, 0, err
		}
		code = xe.ExitCode()
		if ws, ok := xe.Sys().(syscall.WaitStatus); ok && ws.Signaled() {
			code = 128 + int(ws.Signal())
		}
	}
	out := buf.Bytes()
	if len(out) > 0 && out[len(out)-1] != '\n' {
		out = append(out, '\n')
	}
	return out, code, nil
}

// exFile is one example file of an examples folder.
type exFile struct {
	Key  string
	Hash string
	Data []byte
	Ex   *example.Example
}

// readExamples reads an examples folder: only files line-N/KEY.txtar.
// An act needs a check in each example; a try does not. An add reads them
// before its Goal has a name.
func readExamples(dir, goal string, act bool) ([]exFile, error) {
	if fi, err := os.Stat(dir); err != nil || !fi.IsDir() {
		return nil, formBlock("form/1", "%s is not a folder", dir)
	}
	pre := ""
	if goal != "" {
		pre = goal + " "
	}
	var out []exFile
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return envFail("%s cannot be read", dir)
		}
		if d.IsDir() {
			return nil
		}
		rel, _ := filepath.Rel(dir, p)
		rel = filepath.ToSlash(rel)
		key := strings.TrimSuffix(rel, ".txtar")
		if !d.Type().IsRegular() || !strings.HasSuffix(rel, ".txtar") || !keyRe.MatchString(key) {
			return formBlock("form/1", "%s%s is not an example file", pre, rel)
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return envFail("%s cannot be read", rel)
		}
		ex, perr := example.Parse(b)
		if perr != nil {
			return formBlock("form/2", "%s%s %s", pre, key, perr.Error())
		}
		if act && len(ex.Checks) == 0 {
			return formBlock("form/4", "%s%s has no check", pre, key)
		}
		out = append(out, exFile{Key: key, Hash: files.Sum(b), Data: b, Ex: ex})
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Slice(out, func(i, j int) bool {
		if a, b := lineNum(out[i].Key), lineNum(out[j].Key); a != b {
			return a < b
		}
		return out[i].Key < out[j].Key
	})
	return out, nil
}

// keptForm starts a BUILD that names a kept build. Only this form names a
// kept build, so a folder or a commit is never taken for one.
const keptForm = "build="

// resolveBuild reads BUILD once: a kept build of the store st when BUILD
// has the kept form and kept builds may be named, else a folder or a commit
// of the git repository at the current folder. A folder and a commit of one
// name must hold the same files.
func (k *K) resolveBuild(arg string, st *Store, land bool) (files.Set, string, error) {
	none := func() error {
		return blocked("Builds", "builds/1", "%s is neither a folder nor a commit", arg)
	}
	if h, ok := strings.CutPrefix(arg, keptForm); ok {
		if land {
			return nil, "", none()
		}
		var hs []string
		if st != nil {
			for b := range st.Builds {
				hs = append(hs, b)
			}
		}
		switch h, n := resolve(h, hs); n {
		case 1:
			set, err := st.keptBuild(h)
			return set, h, err
		case 0:
			return nil, "", blocked("Ids", "ids/2", "%s names no kept build", arg)
		default:
			return nil, "", blocked("Ids", "ids/2", "%s names more than one", arg)
		}
	}
	read := func(s files.Set, err error) (files.Set, string, error) {
		var nr *files.NotRegularError
		switch {
		case errors.As(err, &nr):
			return nil, "", blocked("Builds", "builds/2", "%s is not a regular file", nr.Path)
		case errors.Is(err, files.ErrNoGit):
			return nil, "", envFail("git is missing")
		case errors.Is(err, files.ErrNotCommit):
			return nil, "", none()
		case err != nil:
			return nil, "", envFail("%s cannot be read", arg)
		}
		return s, s.Hash(), nil
	}
	if fi, err := os.Stat(arg); err == nil && fi.IsDir() {
		set, h, err := read(files.ReadFolder(arg))
		if err != nil {
			return nil, "", err
		}
		if len(set) == 0 {
			return nil, "", blocked("Builds", "builds/2", "%s holds no file", arg)
		}
		if c, cerr := files.ReadCommit(arg); cerr == nil && c.Hash() != h {
			return nil, "", blocked("Builds", "builds/3", "%s names a folder and a commit with other files", arg)
		}
		return set, h, nil
	}
	return read(files.ReadCommit(arg))
}

func (s *Store) keptBuild(h string) (files.Set, error) {
	b, err := os.ReadFile(filepath.Join(s.Dir, dirBuilds, h))
	if err != nil {
		return nil, envFail("%s/%s cannot be read", dirBuilds, h)
	}
	set, err := files.Decode(b)
	if err != nil {
		return nil, envFail("%s/%s does not decode", dirBuilds, h)
	}
	return set, nil
}

// runOne runs one example on a build, and gives its steps. A point is read
// from st.
func (k *K) runOne(set files.Set, x *example.Example, st func() (*Store, error)) ([]Step, error) {
	var setup func(string) error
	if x.Point != nil {
		var b blocks
		if !k.storeBlocks(&b, false) {
			return nil, b.err()
		}
		s, err := st()
		if err != nil {
			return nil, err
		}
		var acts []string
		for _, l := range s.Lists {
			if !l.Virtual {
				acts = append(acts, l.Act)
			}
		}
		id, n := resolve(x.Point.Text, acts)
		if n == 0 {
			return nil, blocked("Ids", "points/1", "point %s names no owner call", x.Point.Text)
		}
		if n > 1 {
			return nil, blocked("Ids", "points/1", "point %s names more than one owner call", x.Point.Text)
		}
		l := s.ListOf[id]
		setup, err = pointSetup(s, l)
		if err != nil {
			return nil, err
		}
	}
	return k.Run(set, x, setup)
}

// pointSetup gives the copy of the store right after the owner call of
// list l, as a function that writes it into a folder. A file of the list
// that the store lacks gives a block of guard Point.
func pointSetup(s *Store, l *List) (func(string) error, error) {
	files := append(append([]string{}, l.Paths...), l.path())
	var lacks blocks
	for _, p := range files {
		if _, err := os.Stat(filepath.Join(s.Dir, filepath.FromSlash(p))); err != nil {
			lacks.add(blocked("Point", "points/2", "point %s lacks %s", short(l.Act), p))
		}
	}
	if err := lacks.err(); err != nil {
		return nil, err
	}
	return func(dst string) error {
		for _, p := range files {
			b, err := os.ReadFile(filepath.Join(s.Dir, filepath.FromSlash(p)))
			if err != nil {
				return envFail("%s cannot be read", p)
			}
			q := filepath.Join(dst, filepath.FromSlash(p))
			if os.MkdirAll(filepath.Dir(q), 0o755) != nil || os.WriteFile(q, b, 0o644) != nil {
				return envFail("a point cannot be copied")
			}
		}
		return nil
	}, nil
}

// readStore loads the store for a read, under its shared lock. The caller
// has found that HYP_STORE names a store.
func (k *K) readStore() (*Store, error) {
	unlock, err := lockStore(k.Store, false)
	if err != nil {
		return nil, err
	}
	defer unlock()
	st, err := loadStore(k.Store)
	if err != nil {
		return nil, err
	}
	if err := st.twoAdds(); err != nil {
		return nil, err
	}
	return st, nil
}

// readView picks the events of a read. It gives, besides the view, the
// error the read ends with after it prints: a past line or a file that does
// not decode.
func (k *K) readView(st *Store, when string) (*View, error, error) {
	k.past = st.Past
	if when != "" {
		var acts []string
		for _, l := range st.Lists {
			acts = append(acts, l.Act)
		}
		id, n := resolve(when, acts)
		if n == 0 {
			return nil, nil, blocked("Ids", "when/2", "%s names no owner call", when)
		}
		if n > 1 {
			return nil, nil, blocked("Ids", "when/2", "%s names more than one", when)
		}
		return st.view(st.indexOf(id), true), nil, nil
	}
	if i, why := st.whole(); i >= 0 {
		var past []string
		for _, l := range st.Lists[i:] {
			if w := st.broken(l); w.file != "" {
				why = w
			}
			past = append(past, row(why.shape, short(l.Act), short(l.Hyp), why.file))
		}
		var trail error = &exitError{code: 3, stdout: true, msg: strings.Join(past, "\n")}
		return st.view(i-1, true), trail, nil
	}
	v := st.view(len(st.Lists)-1, false)
	if p := st.unlistedBad(); p != "" {
		return v, envFail("%s does not decode", p), nil
	}
	return v, nil, nil
}

func (k *K) whenLine(v *View) string {
	h := short(k.Self.Hash)
	switch {
	case v.Head == nil:
		return row("when-none", h)
	case v.Fixed:
		return row("when-at", short(v.Head.Act), h)
	}
	return row("when", short(v.Head.Act), strconv.Itoa(v.Extra), h)
}

// checkStateRow is the row of one state of a check that the hyp that reads computes.
func (k *K) checkStateRow(name string, v checkState) string {
	n, key := keyRow(v.Key)
	return row("check-state", v.word(), name, n, key, short(v.Pair), short(v.Check.Hash()), short(v.Build), short(k.Self.Hash), escapeCheck(v.Check.String()))
}

func (k *K) printTail(st *Store, e *Event) {
	for _, id := range e.Tail {
		if t := st.Events[id]; t != nil {
			k.println("  " + row("tail", lineOf(t)))
		}
	}
}

func cmdStatus(k *K, args []string) error {
	var b blocks
	a, ok := parseUsage(&b, "status", args, []string{"--when"}, 0, 1)
	if !k.storeBlocks(&b, true) || !ok {
		return b.err()
	}
	st, err := k.readStore()
	if err != nil {
		return err
	}
	v, trail, err := k.readView(st, a.one("--when"))
	if _, err := b.keep(err); err != nil {
		return err
	}
	if v == nil {
		return b.err()
	}
	gs := goals(v)
	if len(a.pos) == 1 && gs[a.pos[0]] == nil {
		b.add(blocked("Name", "names/5", "no Goal named %s", a.pos[0]))
	}
	if err := b.err(); err != nil {
		return err
	}
	if len(a.pos) == 1 {
		g := gs[a.pos[0]]
		k.moves = []moveRow{{path: Move{From: g.State(), To: g.State()}.path(), goal: g.Name}}
		k.println(k.whenLine(v))
		k.printGoal(st, v, g)
		return trail
	}
	k.println(k.whenLine(v))
	if len(gs) == 0 {
		k.println(row("no-goals", short(k.Self.Hash)))
	}
	var all []*Goal
	for _, n := range addOrder(v, gs) {
		k.println(row("overview", n, gs[n].State(), short(k.Self.Hash), gs[n].Words))
		all = append(all, gs[n])
	}
	if !v.Fixed {
		k.printOffers(st, all, "")
	}
	return trail
}

func (k *K) printGoal(st *Store, v *View, g *Goal) {
	h := short(k.Self.Hash)
	k.println(row("goal", g.Name, h))
	k.println(row("state", g.State(), h))
	k.println(row("words", g.Words))
	k.println(row("h0", short(g.H0)))
	if g.BuildCall != "" {
		k.println(row("build-call", g.BuildCall))
	}
	met, failed := g.lastLandCounts()
	k.println(row("last-land", short(g.LastLand), strconv.Itoa(met), strconv.Itoa(failed), h))
	for i, l := range g.Lines {
		k.println(row("line", strconv.Itoa(i+1), l.Kind, l.Text))
	}
	k.println(row("examples"))
	for _, key := range g.heldKeys() {
		n, kk := keyRow(key)
		k.println("  " + row("example", short(g.Held[key]), g.Name, n, kk))
	}
	k.println(row("events"))
	for _, e := range g.Acts {
		k.println("  " + lineOf(e))
	}
	for _, r := range g.Runs {
		if g.holds(r) {
			k.println("  " + lineOf(r))
		}
	}
	k.println(row("checks", h))
	for _, vd := range g.States() {
		k.println("  " + k.checkStateRow(g.Name, vd))
	}
	if v.Fixed {
		return
	}
	k.printOffers(st, []*Goal{g}, g.Name)
}

// offerArgs gives the arguments of an act's usage line with no optional
// part, and NAME as the Goal's name. An optional [NAME] is kept as the
// Goal's name when the offer names a Goal.
func offerArgs(c *command, name string) string {
	var out []string
	first, _, _ := strings.Cut(c.Usage, " | ")
	for _, w := range strings.Fields(first) {
		if w == "[NAME]" && name != "" {
			w = "NAME"
		}
		if strings.HasPrefix(w, "[") || strings.HasSuffix(w, "]") || strings.HasSuffix(w, "]...") {
			continue
		}
		if w == "NAME" {
			w = name
		}
		out = append(out, w)
	}
	return strings.Join(out, " ")
}

// printOffers prints the allowed acts. Each block of offers comes from the
// moves: an act is offered when its To list from a state is not empty. For
// one Goal, name is its name, and an offer names it; the overview offers
// only the acts that name no Goal, from absent and from the state of each
// Goal.
// A clone offers only the acts of a runner. A read is offered too, with
// the actor of the status call; in the view of one Goal, show and get come
// once for each example of the Goal, with its id.
func (k *K) printOffers(st *Store, gs []*Goal, name string) {
	var rows []string
	for _, c := range commands {
		if c.Who == "owner" && st.Clone != "" {
			continue
		}
		if name == "" && strings.Contains(c.Usage, " NAME ") {
			continue
		}
		from := []string{}
		if name == "" {
			from = append(from, stAbsent)
		}
		for _, g := range gs {
			from = append(from, g.State())
		}
		to := map[string]bool{}
		for _, f := range from {
			for _, s := range toList(c.Name, f) {
				to[s] = true
			}
		}
		var tos []string
		for _, s := range states {
			if to[s[0]] {
				tos = append(tos, s[0])
			}
		}
		if len(tos) == 0 {
			continue
		}
		actor := "RUNNER"
		if c.Who == "owner" {
			actor = "owner"
		}
		if c.Who == "a read" {
			actor = k.Actor
		}
		args := strings.TrimPrefix(offerArgs(c, name), "hyp ")
		if name != "" && (c.Name == "show" || c.Name == "get") {
			for _, id := range gs[0].exampleIDs() {
				a := strings.Replace(args, "ID", id, 1)
				if c.Name == "get" {
					a = "get " + id + " ./ex-" + id
				}
				rows = append(rows, "  "+row("ready", c.Name, k.Store, actor, a, strings.Join(tos, ", ")))
			}
			continue
		}
		if c.Name == "try" && name != "" && gs[0].BuildCall != "" {
			args += " --build " + quoteValue(gs[0].BuildCall)
		}
		if c.Name == "land" {
			for _, b := range gs[0].Candidates() {
				rows = append(rows, "  "+row("ready-land", c.Name, k.Store, actor, args, short(b), strings.Join(tos, ", ")))
			}
			continue
		}
		rows = append(rows, "  "+row("ready", c.Name, k.Store, actor, args, strings.Join(tos, ", ")))
	}
	if len(rows) == 0 {
		k.println(row("allowed-none"))
		return
	}
	k.println(row("allowed"))
	for _, r := range rows {
		k.println(r)
	}
}

func cmdLog(k *K, args []string) error {
	var b blocks
	a, ok := parseUsage(&b, "log", args, []string{"--when"}, 0, 0)
	if !k.storeBlocks(&b, true) || !ok {
		return b.err()
	}
	st, err := k.readStore()
	if err != nil {
		return err
	}
	v, trail, err := k.readView(st, a.one("--when"))
	if _, err := b.keep(err); err != nil {
		return err
	}
	if err := b.err(); err != nil {
		return err
	}
	k.println(k.whenLine(v))
	in := map[string]bool{}
	for _, e := range v.Events {
		in[e.ID] = true
	}
	for _, l := range v.Acts {
		if e := st.Events[l.Act]; e != nil && in[e.ID] {
			k.println(lineOf(e))
			k.printTail(st, e)
		}
	}
	return trail
}

// exampleBytes gives every example hash the store holds, with its bytes and
// the keys that placed it, by Goal.
func (s *Store) exampleBytes() map[string][]byte {
	m := map[string][]byte{}
	for _, e := range s.Events {
		for _, x := range e.Examples {
			m[x.Hash] = x.Data
		}
	}
	return m
}

func cmdShow(k *K, args []string) error {
	var b blocks
	a, ok := parseUsage(&b, "show", args, []string{"--when"}, 1, 1)
	if !k.storeBlocks(&b, true) || !ok {
		return b.err()
	}
	st, err := k.readStore()
	if err != nil {
		return err
	}
	k.past = st.Past // a show that names nothing still prints its past lines
	exs := st.exampleBytes()
	var cands []string
	for id := range st.Events {
		cands = append(cands, id)
	}
	for h := range exs {
		cands = append(cands, h)
	}
	id, n := resolve(a.pos[0], cands)
	if n == 0 {
		b.add(blocked("Ids", "ids/2", "%s names no event or example", a.pos[0]))
	}
	if n > 1 {
		b.add(blocked("Ids", "ids/2", "%s names more than one", a.pos[0]))
	}
	v, trail, err := k.readView(st, a.one("--when"))
	if _, err := b.keep(err); err != nil {
		return err
	}
	if err := b.err(); err != nil {
		return err
	}
	k.println(k.whenLine(v))
	gs := goals(v)
	exampleLines := func(hash string, onlyKey string, name string) {
		var names []string
		for n := range gs {
			names = append(names, n)
		}
		sort.Strings(names)
		for _, gn := range names {
			if name != "" && gn != name {
				continue
			}
			for _, key := range gs[gn].heldKeys() {
				if gs[gn].Held[key] == hash && (onlyKey == "" || key == onlyKey) {
					n, kk := keyRow(key)
					k.println(row("example", short(hash), gn, n, kk))
				}
			}
		}
	}
	if e := st.Events[id]; e != nil {
		k.println(lineOf(e))
		if e.owner() {
			k.printTail(st, e)
		}
		if e.Kind == "withdraw" {
			n, kk := keyRow(e.Key)
			k.println(row("example", short(e.Example), e.Name, n, kk))
			if g := gs[e.Name]; g != nil {
				for _, vd := range statesOf(e.Key, g.Ex[e.Example], g.Runs, g.H0) {
					k.println(k.checkStateRow(e.Name, vd))
				}
			}
			k.println(row("why", e.Why))
		}
		if e.Kind == "run" {
			for _, ln := range runRows(e)[1:] {
				k.println(ln)
			}
		}
		return trail
	}
	exampleLines(id, "", "")
	for _, ln := range strings.SplitAfter(string(exs[id]), "\n") {
		if ln != "" {
			k.println(row("text", strings.TrimSuffix(ln, "\n")))
		}
	}
	return trail
}

func cmdGet(k *K, args []string) error {
	var b blocks
	a, ok := parseUsage(&b, "get", args, nil, 2, 2)
	if ok {
		newFolder(&b, a.pos[1])
	}
	if !k.storeBlocks(&b, true) || !ok {
		return b.err()
	}
	st, err := k.readStore()
	if err != nil {
		return err
	}
	exs := st.exampleBytes()
	var cands []string
	for h := range st.Builds {
		cands = append(cands, h)
	}
	for h := range st.Hyps {
		cands = append(cands, h)
	}
	for h := range exs {
		cands = append(cands, h)
	}
	h, n := resolve(a.pos[0], cands)
	if n == 0 {
		b.add(blocked("Ids", "kept", "%s names no kept build, kept hyp or example", a.pos[0]))
	}
	if n > 1 {
		b.add(blocked("Ids", "kept", "%s names more than one", a.pos[0]))
	}
	if err := b.err(); err != nil {
		return err
	}
	dir := a.pos[1]
	return stage(dir, func(tmp string) error {
		switch {
		case st.Builds[h]:
			set, err := st.keptBuild(h)
			if err != nil {
				return err
			}
			return set.WriteTo(tmp)
		case st.Hyps[h]:
			b, err := os.ReadFile(filepath.Join(st.Dir, dirHyps, h))
			if err != nil {
				return envFail("%s/%s cannot be read", dirHyps, h)
			}
			return os.WriteFile(filepath.Join(tmp, "hyp"), b, 0o755)
		}
		keys := map[string]bool{}
		for _, e := range st.Events {
			for _, x := range e.Examples {
				if x.Hash == h {
					keys[x.Key] = true
				}
			}
		}
		for key := range keys {
			p := filepath.Join(tmp, filepath.FromSlash(key)+".txtar")
			if os.MkdirAll(filepath.Dir(p), 0o755) != nil || os.WriteFile(p, exs[h], 0o644) != nil {
				return envFail("%s cannot be written", key)
			}
		}
		return nil
	})
}

// newFolder gives to b the New folder block of a dir that exists.
func newFolder(b *blocks, dir string) {
	if _, err := os.Lstat(dir); err == nil {
		b.add(blocked("New folder", "folders", "%s exists", dir))
	}
}

// stage writes into a new temporary folder beside dir, then renames it to
// dir once. It refuses a dir that exists.
func stage(dir string, fill func(tmp string) error) error {
	var b blocks
	if newFolder(&b, dir); b.err() != nil {
		return b.err()
	}
	parent := filepath.Dir(filepath.Clean(dir))
	tmp, err := os.MkdirTemp(parent, "."+filepath.Base(filepath.Clean(dir))+".hyp-")
	if err != nil {
		return envFail("a folder cannot be made beside %s", dir)
	}
	if err := fill(tmp); err != nil {
		os.RemoveAll(tmp)
		var ee *exitError
		var rf *refusal
		if errors.As(err, &ee) || errors.As(err, &rf) {
			return err
		}
		return envFail("%s cannot be written", dir)
	}
	if err := os.Chmod(tmp, 0o755); err != nil {
		os.RemoveAll(tmp)
		return envFail("%s cannot be written", dir)
	}
	if err := os.Rename(tmp, dir); err != nil {
		os.RemoveAll(tmp)
		if _, e := os.Lstat(dir); e == nil {
			return blocked("New folder", "folders", "%s exists", dir)
		}
		return envFail("%s cannot be written", dir)
	}
	return nil
}

func cmdClone(k *K, args []string) error {
	var b blocks
	a, ok := parseUsage(&b, "clone", args, nil, 1, 1)
	if ok {
		newFolder(&b, a.pos[0])
	}
	if !k.storeBlocks(&b, true) || !ok {
		return b.err()
	}
	if err := b.err(); err != nil {
		return err
	}
	st, err := k.readStore()
	if err != nil {
		return err
	}
	if i, why := st.whole(); i >= 0 {
		return envFail("%s", why)
	}
	at := ""
	for _, l := range st.Lists {
		if !l.Virtual {
			at = l.Act
		}
	}
	var ev *Event
	err = stage(a.pos[0], func(tmp string) error {
		if err := os.Mkdir(filepath.Join(tmp, dirEvents), 0o755); err != nil {
			return envFail("%s cannot be written", a.pos[0])
		}
		done := map[string]bool{}
		cp := func(p string) error {
			if done[p] {
				return nil
			}
			done[p] = true
			b, err := os.ReadFile(filepath.Join(st.Dir, filepath.FromSlash(p)))
			if err != nil {
				return envFail("%s cannot be read", p)
			}
			q := filepath.Join(tmp, filepath.FromSlash(p))
			if os.MkdirAll(filepath.Dir(q), 0o755) != nil || os.WriteFile(q, b, 0o644) != nil {
				return envFail("%s cannot be written", p)
			}
			return nil
		}
		for _, l := range st.Lists {
			if l.Virtual {
				continue
			}
			for _, p := range l.Paths {
				if err := cp(p); err != nil {
					return err
				}
			}
			if err := cp(l.path()); err != nil {
				return err
			}
		}
		var ids []string
		for id, e := range st.Events {
			if !e.listed() {
				ids = append(ids, id)
			}
		}
		sort.Strings(ids)
		for _, id := range ids {
			if err := cp(dirEvents + "/" + id); err != nil {
				return err
			}
		}
		// The clone keeps its first event, with a list of its own: it names
		// the newest call of the store it copies, so a later clone of the
		// same store by the same hyp and actor writes the same files.
		ev = newEvent(&Event{Kind: "clone", At: at, Hyp: k.Self.Hash, Actor: k.Actor})
		if err := k.writeFile(tmp, ev.path(), ev.encode()); err != nil {
			return err
		}
		return k.writeList(tmp, ev.ID, k.Self.Hash)
	})
	if err != nil {
		return err
	}
	k.println(lineOf(ev))
	return nil
}

// cmdInit makes a new store: a new folder with an empty events folder.
func cmdInit(k *K, args []string) error {
	var b blocks
	a, ok := parseUsage(&b, "init", args, nil, 1, 1)
	if ok {
		newFolder(&b, a.pos[0])
	}
	k.actorBlocks(&b)
	if err := b.err(); err != nil {
		return err
	}
	return stage(a.pos[0], func(tmp string) error {
		return os.Mkdir(filepath.Join(tmp, dirEvents), 0o755)
	})
}

func cmdSpec(k *K, args []string) error {
	var b blocks
	exact := len(args) == 1 && args[0] == "--exact"
	if !exact && len(args) != 0 {
		b.add(usage("spec"))
	}
	k.actorBlocks(&b)
	if err := b.err(); err != nil {
		return err
	}
	if exact {
		k.out.WriteString(Exact())
		return nil
	}
	k.out.WriteString(Spec())
	return nil
}

func cmdHelp(k *K, args []string) error {
	var b blocks
	k.actorBlocks(&b)
	if err := b.err(); err != nil {
		return err
	}
	for _, c := range commands {
		k.println(row("usage", c.Name, strings.TrimPrefix(c.Usage, "hyp ")))
	}
	return nil
}

func cmdVersion(k *K, args []string) error {
	var b blocks
	if len(args) != 0 {
		b.add(usage("version"))
	}
	k.actorBlocks(&b)
	if err := b.err(); err != nil {
		return err
	}
	k.println(row("version", short(k.Self.Hash)))
	return nil
}

func cmdTry(k *K, args []string) error {
	var b blocks
	a, ok := parseUsage(&b, "try", args, []string{"--build"}, 2, 1<<30)
	if ok {
		ok, _ = b.keep(buildFlag(a))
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
	sides, err := k.buildSides(&b, a.pos[1:], getStore)
	if err != nil {
		return err
	}
	if err := b.err(); err != nil {
		return err
	}
	for _, s := range sides {
		if err := k.tryOn(exs, s.set, s.hash, getStore); err != nil {
			return err
		}
	}
	return nil
}

// buildFlag blocks a --build that does not split into the words of a call.
func buildFlag(a *argv) error {
	if _, has := a.vals["--build"]; !has {
		return nil
	}
	if _, _, err := example.SplitCall(a.one("--build")); err != nil {
		return badArg("--build takes a call that splits into words: %s", err.Error())
	}
	return nil
}

// withBuild gives each draft the --build of a, when a gives one, as the
// build call that makes the program of each build before its calls.
func withBuild(exs []exFile, a *argv) {
	if _, has := a.vals["--build"]; !has {
		return
	}
	for _, x := range exs {
		x.Ex.Build = a.one("--build")
	}
}

// tryOn runs each draft on one build, and prints its rows.
func (k *K) tryOn(exs []exFile, set files.Set, bh string, getStore func() (*Store, error)) error {
	outs := map[string][]byte{} // by pair
	for _, x := range exs {
		pair := x.Ex.Pair()
		b, ok := outs[pair]
		if !ok {
			steps, err := k.runOne(set, x.Ex, getStore)
			if err != nil {
				return err
			}
			b = outputOf(steps, x.Ex)
			outs[pair] = b
		}
		output := func() {
			for _, ln := range strings.SplitAfter(string(b), "\n") {
				if ln != "" {
					k.println("  " + row("output", strings.TrimSuffix(ln, "\n")))
				}
			}
		}
		n, key := keyRow(x.Key)
		if len(x.Ex.Checks) == 0 {
			k.println(row("unchecked", n, key, short(pair), short(bh), short(k.Self.Hash)))
			output()
			continue
		}
		for _, m := range example.Marks(b, x.Ex) {
			state := "met"
			if !m.Holds {
				state = "failed"
			}
			k.println(row("draft", state, n, key, short(pair),
				short(m.Check.Hash()), short(bh), short(k.Self.Hash), escapeCheck(m.Check.String())))
			if !m.Holds {
				output()
			}
		}
	}
	return nil
}

// runRows gives the row of a run event and then the rows of its steps:
// each step with its exit code, and each row that the step wrote.
func runRows(e *Event) []string {
	out := []string{lineOf(e)}
	for i, sp := range e.Steps {
		out = append(out, row("step", strconv.Itoa(i+1), strconv.Itoa(sp.Exit)))
		for _, ln := range strings.SplitAfter(sp.Output, "\n") {
			if ln != "" {
				out = append(out, "  "+row("output", strings.TrimSuffix(ln, "\n")))
			}
		}
	}
	return out
}
