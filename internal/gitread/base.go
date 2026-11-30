package gitread

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/dat9uy/hyp/internal/fault"
)

// Parents returns the parents of commit, in order.
func Parents(dir, commit string) ([]string, error) { return parentsOf(dir, commit) }

// DefaultTip is the commit origin/HEAD names in the clone at dir: the
// default tip the clone last fetched. A clone with no origin/HEAD is an
// environment problem.
func DefaultTip(dir string) (string, error) {
	code, out, err := GitExit(dir, "rev-parse", "--verify", "origin/HEAD^{commit}")
	if err != nil {
		return "", err
	}
	if code != 0 {
		return "", fault.EnvFault(fault.NoDefaultTip, dir)
	}
	return strings.TrimSpace(string(out)), nil
}

// Head is the commit the checkout at dir has as HEAD, or "" when HEAD names
// no commit.
func Head(dir string) (string, error) {
	code, out, err := GitExit(dir, "rev-parse", "--verify", "HEAD^{commit}")
	if err != nil || code != 0 {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

// NewerDefault is the first commit that both commit and tip stand on and h0
// does not: default-branch code newer than h0 that commit holds. It is ""
// when commit holds none.
func NewerDefault(dir, commit, tip, h0 string) (string, error) {
	mine, err := revList(dir, commit, "^"+h0)
	if err != nil {
		return "", err
	}
	theirs, err := revList(dir, tip, "^"+h0)
	if err != nil {
		return "", err
	}
	for _, c := range theirs.order {
		if _, ok := mine.parents[c]; ok {
			return c, nil
		}
	}
	return "", nil
}

// MergeConflicts merges commit into tip as git merge-tree does and returns
// the paths that conflict, none for a clean merge. The objects the merge
// writes go to a temporary object folder that it removes, so the
// repository's object store, refs, index and config stay as they were.
func MergeConflicts(dir, commit, tip string) ([]string, error) {
	out, err := Git(dir, "rev-parse", "--path-format=absolute", "--git-common-dir")
	if err != nil {
		return nil, err
	}
	objects := filepath.Join(strings.TrimSpace(string(out)), "objects")
	tmp, err := os.MkdirTemp("", "hyp-merge-")
	if err != nil {
		return nil, fault.EnvFault(fault.MergeTree, err)
	}
	defer os.RemoveAll(tmp)
	alternates := objects
	if old := os.Getenv("GIT_ALTERNATE_OBJECT_DIRECTORIES"); old != "" {
		alternates += string(os.PathListSeparator) + old
	}
	env := []string{"GIT_OBJECT_DIRECTORY=" + tmp, "GIT_ALTERNATE_OBJECT_DIRECTORIES=" + alternates}
	code, stdout, stderr, err := runEnv(dir, nil, env, append([]string{"merge-tree"}, append(mergeTreeForm, commit, tip)...))
	if err != nil {
		return nil, err
	}
	switch code {
	case 0:
		return nil, nil
	case 1:
		lines := strings.Split(strings.TrimRight(string(stdout), "\n"), "\n")
		var paths []string
		for _, l := range lines[1:] {
			if l != "" {
				paths = append(paths, l)
			}
		}
		if len(paths) == 0 {
			paths = []string{"(unnamed)"}
		}
		return paths, nil
	}
	return nil, fault.EnvFault(fault.MergeTree, strings.TrimSpace(stderr))
}

// commits are the commits of a rev-list, each with its parents, and their
// order as git printed them.
type commits struct {
	parents map[string][]string
	order   []string
}

// revList is the commits the revisions revs name, each with its parents,
// as git rev-list --parents prints them.
func revList(dir string, revs ...string) (commits, error) {
	out, err := GitStdin(dir, []byte(strings.Join(revs, "\n")+"\n"), append([]string{"rev-list"}, revListForm...)...)
	if err != nil {
		return commits{}, err
	}
	m := commits{parents: map[string][]string{}}
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		f := strings.Fields(line)
		if len(f) == 0 {
			continue
		}
		m.parents[f[0]] = f[1:]
		m.order = append(m.order, f[0])
	}
	return m, nil
}
