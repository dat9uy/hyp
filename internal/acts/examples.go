package acts

import (
	"os"
	"path/filepath"
	"time"

	"github.com/dat9uy/hyp/internal/example"
	"github.com/dat9uy/hyp/internal/fault"
	"github.com/dat9uy/hyp/internal/gitread"
	"github.com/dat9uy/hyp/internal/logstore"
	"github.com/dat9uy/hyp/internal/probe"
	"github.com/dat9uy/hyp/internal/tables"
)

// An example a Goal in work places is kept in the clone's store, off git:
// the trace's examples/<hash>/ holds the bytes the add or the place hashed.
// A landed Goal's record holds them in goals/G/, in git, which readExample
// reads when the trace lacks them.

// storedExample is the folder of the clone's trace that holds the example
// with tree hash hash, or "" when the trace holds none.
func storedExample(root, hash string) string {
	tr, err := logstore.TraceOf(root)
	if err != nil {
		return ""
	}
	dir := tr.ExampleDir(hash)
	if fi, err := os.Stat(filepath.Join(dir, "example.txtar")); err != nil || fi.IsDir() {
		return ""
	}
	return dir
}

// keepExample copies the example folder at dir, whose tree hash is hash,
// into the clone's trace, once.
func keepExample(root, hash, dir string) error {
	if storedExample(root, hash) != "" {
		return nil
	}
	tr, err := logstore.TraceOf(root)
	if err != nil {
		return err
	}
	to := tr.ExampleDir(hash)
	tmp := to + ".tmp"
	os.RemoveAll(tmp)
	if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
		return fault.EnvFault(fault.CopyExamples, dir, to, err)
	}
	if err := copyFolder(dir, tmp); err != nil {
		os.RemoveAll(tmp)
		return fault.EnvFault(fault.CopyExamples, dir, to, err)
	}
	os.RemoveAll(to)
	if err := os.Rename(tmp, to); err != nil {
		return fault.EnvFault(fault.CopyExamples, dir, to, err)
	}
	return nil
}

// probeRun runs the Probe of the example with hash on commit: from the
// clone's trace when it keeps the example, else from git.
func probeRun(root, commit, hash string, timeout time.Duration) (probe.Out, error) {
	o := probe.Opts{Repo: root, Commit: commit, ExampleHash: hash, Timeout: timeout}
	if dir := storedExample(root, hash); dir != "" {
		o.ExampleDir = dir
	}
	return probe.Run(o)
}

// readExample reads and parses the example.txtar of the example folder with
// tree hash hash, and returns the tree hash of its probe/ folder: from the
// clone's trace when it keeps the example, else from git.
func readExample(root, hash string) (example.Example, string, error) {
	if dir := storedExample(root, hash); dir != "" {
		return readExampleDir(dir)
	}
	if code, _, err := gitread.GitExit(root, "cat-file", "-e", hash); err != nil {
		return example.Example{}, "", err
	} else if code != 0 {
		return example.Example{}, "", fault.EnvFault(fault.ObjectMissing, hash)
	}
	spec := hash + ":example.txtar"
	if code, _, err := gitread.GitExit(root, "cat-file", "-e", spec); err != nil {
		return example.Example{}, "", err
	} else if code != 0 {
		return example.Example{}, "", fault.Refuse(fault.NoGuard, fault.NoExampleTxtar, hash)
	}
	data, err := gitread.Git(root, "cat-file", "blob", spec)
	if err != nil {
		return example.Example{}, "", err
	}
	ex, err := example.Parse(data)
	if err != nil {
		return example.Example{}, "", err
	}
	probeHash, err := gitread.SubtreeHash(root, hash, "probe")
	if err != nil {
		return example.Example{}, "", err
	}
	return ex, probeHash, nil
}

// exampleBytes is the example.txtar of the example with hash, byte for
// byte: from the clone's trace when it keeps the example, else from git.
func exampleBytes(root, hash string) ([]byte, error) {
	if dir := storedExample(root, hash); dir != "" {
		return os.ReadFile(filepath.Join(dir, "example.txtar"))
	}
	if _, _, err := readExample(root, hash); err != nil {
		return nil, err
	}
	return gitread.Git(root, "cat-file", "blob", hash+":example.txtar")
}

// traceOutput is the verdict and the stdout of the cell the clone's trace
// keeps for the example with hash on the row with rowTree, if it keeps one
// whose output it can read.
func traceOutput(root string, g *tables.Goal, hash, rowTree string) (string, []byte, bool) {
	tc, ok := g.TraceCell(hash, rowTree)
	if !ok || !logstore.HasOutput(root, tc.Output) {
		return "", nil, false
	}
	data, _, err := logstore.ReadOutput(root, tc.Output, 0)
	if err != nil {
		return "", nil, false
	}
	return tc.Verdict, data, true
}
