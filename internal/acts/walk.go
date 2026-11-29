package acts

import (
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/dat9uy/hyp/internal/events"
	"github.com/dat9uy/hyp/internal/fault"
	"github.com/dat9uy/hyp/internal/gitread"
)

// A walk is what the kept model says of an example's run section on a
// commit: each command of the run section, in order, with the step of the
// kept model it takes there. A step is a definition of the kept model tagged
// with the command it takes (\* command: X); a command takes the step whose
// command its words start with, the longest when two do. A command that
// runs a program by its path, such as bin/hyp spec, or that runs the
// commit's own build with go run, such as go run ./cmd/hyp spec, has the
// words of that program, hyp spec; so does go run . spec when the commit's
// go.mod names a module whose last element is hyp. A command that takes no step, such as
// echo, reads "no step". hyp calculates every walk from the example and the
// kept model at the commit; no one writes it.

// WalkStep is one command of a run section and the name of the step of the
// kept model it takes, or "" when it takes none.
type WalkStep struct {
	Command string
	Step    string
}

// Walk is the walk of one run section on one commit. Kept is false when the
// commit keeps no model in goals/model/: then the walk has no steps.
type Walk struct {
	Kept  bool
	Steps []WalkStep
}

// keptStep is a step of the kept model: its name and the words of its
// command.
type keptStep struct {
	name  string
	words []string
}

// keptSteps is every step of the kept model at commit, in module order, and
// whether the commit keeps a model: a .tla file in goals/model/ with a
// definition. A rule, which a check config checks, is no step.
func keptSteps(root, commit string) (bool, []keptStep, error) {
	rules, defs, order, err := keptRules(root, commit)
	if err != nil {
		return false, nil, err
	}
	var steps []keptStep
	for _, name := range order {
		d := defs[name]
		if d.Command == "" || slices.Contains(rules, name) {
			continue
		}
		steps = append(steps, keptStep{name: name, words: strings.Fields(d.Command)})
	}
	return len(order) > 0, steps, nil
}

// KeepsModel reports whether commit keeps a model in goals/model/.
func KeepsModel(root, commit string) (bool, error) {
	kept, _, err := keptSteps(root, commit)
	return kept, err
}

// WalkRun is the walk of the run section run on commit.
func WalkRun(root, commit, run string) (Walk, error) {
	kept, steps, err := keptSteps(root, commit)
	if err != nil || !kept {
		return Walk{}, err
	}
	module, err := goModule(root, commit)
	if err != nil {
		return Walk{}, err
	}
	return walkOn(steps, module, run), nil
}

// WalkRead is the walk of the run section of the example folder with tree
// hash hash on the kept model a run read of its commit (CommitRead).
func WalkRead(root string, read *events.CommitRead, hash string) (Walk, error) {
	if !read.Keeps {
		return Walk{}, nil
	}
	ex, _, err := readExample(root, hash)
	if err != nil {
		return Walk{}, err
	}
	var steps []keptStep
	for _, s := range read.Steps {
		steps = append(steps, keptStep{name: s.Name, words: strings.Fields(s.Command)})
	}
	return walkOn(steps, read.Module, ex.Run), nil
}

// walkOn is the walk of the run section run on a kept model with steps, in
// a commit whose go.mod names module ("" for none).
func walkOn(steps []keptStep, module, run string) Walk {
	w := Walk{Kept: true}
	for _, cmd := range RunCommands(run) {
		words := programWords(commandWords(cmd), module)
		best, n := "", 0
		for _, s := range steps {
			tag := programWords(s.words, module)
			if len(tag) > n && len(tag) <= len(words) && slices.Equal(words[:len(tag)], tag) {
				best, n = s.name, len(tag)
			}
		}
		w.Steps = append(w.Steps, WalkStep{Command: cmd, Step: best})
	}
	return w
}

// WalkExample is the walk of the run section of the example folder with
// tree hash hash, on commit.
func WalkExample(root, commit, hash string) (Walk, error) {
	ex, _, err := readExample(root, hash)
	if err != nil {
		return Walk{}, err
	}
	return WalkRun(root, commit, ex.Run)
}

// exampleRef is the form of an example a finding names: a Goal id, a line
// key and an example name, as G-XXXXXX/line-N/name.
var exampleRef = regexp.MustCompile(`^G-[0-9A-Z]+/line-[1-9][0-9]*/[a-z0-9][a-z0-9-]*$`)

// ExampleFolder is the folder of the example ref names, as git names it.
func ExampleFolder(ref string) string { return path.Join("goals", ref) }

// ExampleAt resolves the example ref and the commit rev a finding names: the
// commit's full sha and the tree hash of the example folder in it. A ref
// that is not of the form G-XXXXXX/line-N/name, or a rev that names no
// commit of this clone, is a bad argument; a commit that does not hold the
// example's example.txtar is a refusal.
func ExampleAt(root, ref, rev string) (commit, hash string, err error) {
	if !exampleRef.MatchString(ref) {
		return "", "", fault.BadArg(fault.BadExampleRef, ref)
	}
	if rev == "" || strings.HasPrefix(rev, "-") {
		return "", "", fault.BadArg(fault.ExampleCommitNotHere, rev)
	}
	ok, err := gitread.HasCommit(root, rev)
	if err != nil {
		return "", "", err
	}
	if !ok {
		return "", "", fault.BadArg(fault.ExampleCommitNotHere, rev)
	}
	commit, err = gitread.CommitOf(root, rev)
	if err != nil {
		return "", "", err
	}
	dir := ExampleFolder(ref)
	code, _, err := gitread.GitExit(root, "cat-file", "-e", commit+":"+dir+"/example.txtar")
	if err != nil {
		return "", "", err
	}
	if code != 0 {
		return "", "", fault.Refuse(fault.NoGuard, fault.NoExampleAtCommit, ref, commit, dir+"/example.txtar")
	}
	out, err := gitread.Git(root, "rev-parse", "--verify", commit+":"+dir)
	if err != nil {
		return "", "", err
	}
	return commit, strings.TrimSpace(string(out)), nil
}

// RunCommands is each command of a run section, in order, as its text reads
// with the spaces around it removed: the run section split at each newline
// and each ;, &, &&, || and | outside quotes. A line comment and an empty
// command are left out. A & right after < or > is part of a redirection.
func RunCommands(run string) []string {
	var cmds []string
	var cur strings.Builder
	flush := func() {
		if c := strings.TrimSpace(cur.String()); c != "" && !strings.HasPrefix(c, "#") {
			cmds = append(cmds, c)
		}
		cur.Reset()
	}
	var quote byte
	for i := 0; i < len(run); i++ {
		c := run[i]
		switch {
		case quote != 0:
			if c == '\\' && quote == '"' && i+1 < len(run) {
				cur.WriteByte(c)
				i++
				c = run[i]
			} else if c == quote {
				quote = 0
			}
			cur.WriteByte(c)
		case c == '\\' && i+1 < len(run):
			cur.WriteByte(c)
			i++
			cur.WriteByte(run[i])
		case c == '\'' || c == '"':
			quote = c
			cur.WriteByte(c)
		case c == '#' && strings.TrimSpace(cur.String()) == "":
			for i < len(run) && run[i] != '\n' {
				i++
			}
			flush()
		case c == '\n' || c == ';':
			flush()
		case c == '|':
			flush()
			if i+1 < len(run) && run[i+1] == '|' {
				i++
			}
		case c == '&':
			s := cur.String()
			if len(s) > 0 && (s[len(s)-1] == '>' || s[len(s)-1] == '<') {
				cur.WriteByte(c)
				continue
			}
			flush()
			if i+1 < len(run) && run[i+1] == '&' {
				i++
			}
		default:
			cur.WriteByte(c)
		}
	}
	flush()
	return cmds
}

// programWords is the words of a command with the program it runs named as
// a tag names it: a program run by its path, such as bin/hyp or ./hyp, by the
// last element of the path, hyp; and go run of a package of the commit, such
// as go run ./cmd/hyp spec, by the name go gives its program and the words
// after it, hyp spec. A package of the commit is a relative path, or a path
// in module, the module path the commit's go.mod names; so with module
// example.com/hyp, go run . spec reads hyp spec too. Any other command keeps
// its words.
func programWords(words []string, module string) []string {
	if len(words) >= 2 && words[0] == "go" && words[1] == "run" {
		for i := 2; i < len(words); i++ {
			w := words[i]
			if strings.HasPrefix(w, "-") {
				continue
			}
			if name := ownPackage(w, module); name != "" {
				return append([]string{name}, words[i+1:]...)
			}
			return words
		}
		return words
	}
	if len(words) > 0 && strings.Contains(words[0], "/") {
		if name := path.Base(strings.TrimRight(words[0], "/")); name != "." && name != ".." && name != "/" {
			return append([]string{name}, words[1:]...)
		}
	}
	return words
}

// ownPackage is the name go gives the program of the package pkg of go run
// when pkg is a package of the commit, or "" when it is not one or has no
// name: the last element of its import path, the one before a major version
// suffix such as v2. With no module, a relative path is named by its own
// last element.
func ownPackage(pkg, module string) string {
	var imp string
	switch {
	case strings.HasPrefix(pkg, "."):
		rel := path.Clean(pkg)
		if module != "" && rel != ".." && !strings.HasPrefix(rel, "../") {
			imp = path.Join(module, rel)
		} else {
			imp = rel
		}
	case module != "" && (pkg == module || strings.HasPrefix(pkg, module+"/")):
		imp = path.Clean(pkg)
	default:
		return ""
	}
	name := path.Base(imp)
	if majorSuffix.MatchString(name) && path.Dir(imp) != "." {
		name = path.Base(path.Dir(imp))
	}
	if name == "." || name == ".." || name == "/" {
		return ""
	}
	return name
}

// majorSuffix is the last element of a module path that names a major
// version, such as v2.
var majorSuffix = regexp.MustCompile(`^v[2-9][0-9]*$|^v[1-9][0-9]+$`)

// goModule is the module path that the go.mod at the root of commit names,
// or "" when the commit holds no go.mod there or it names none.
func goModule(root, commit string) (string, error) {
	out, err := gitread.Git(root, "ls-tree", commit, "go.mod")
	if err != nil {
		return "", err
	}
	f := strings.Fields(string(out))
	if len(f) < 4 || f[1] != "blob" {
		return "", nil
	}
	data, err := gitread.Git(root, "cat-file", "blob", f[2])
	if err != nil {
		return "", err
	}
	return modulePath(string(data)), nil
}

// modulePath is the path of the module directive of a go.mod, or "".
func modulePath(gomod string) string {
	for _, line := range strings.Split(gomod, "\n") {
		if c := strings.Index(line, "//"); c >= 0 {
			line = line[:c]
		}
		f := strings.Fields(line)
		if len(f) == 2 && f[0] == "module" {
			return strings.Trim(f[1], "\"`")
		}
	}
	return ""
}

// assignment is a shell word that sets a variable for the command after it.
var assignment = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*=`)

// commandWords is the words of one command with their quotes removed, after
// the variable assignments that lead it.
func commandWords(cmd string) []string {
	var words []string
	var cur strings.Builder
	in := false
	var quote byte
	for i := 0; i < len(cmd); i++ {
		c := cmd[i]
		switch {
		case quote != 0:
			if c == quote {
				quote = 0
			} else {
				cur.WriteByte(c)
			}
		case c == '\'' || c == '"':
			quote, in = c, true
		case c == ' ' || c == '\t':
			if in {
				words = append(words, cur.String())
				cur.Reset()
				in = false
			}
		default:
			cur.WriteByte(c)
			in = true
		}
	}
	if in {
		words = append(words, cur.String())
	}
	for len(words) > 0 && assignment.MatchString(words[0]) {
		words = words[1:]
	}
	return words
}
