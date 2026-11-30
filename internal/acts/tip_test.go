package acts

import (
	"os/exec"
	"strings"
)

// setTip points the clone's default tip, origin/HEAD, at the commit rev
// names in the repository at dir, as a fetch of the default branch would:
// the add with a draft and the place that opens a written Goal read it as
// H0. A rev that names no commit leaves the tip as it is.
func setTip(dir, rev string) {
	out, err := exec.Command("git", "-C", dir, "rev-parse", "--verify", "-q", rev+"^{commit}").Output()
	if err != nil {
		return
	}
	c := strings.TrimSpace(string(out))
	for _, args := range [][]string{
		{"update-ref", "refs/remotes/origin/main", c},
		{"symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/origin/main"},
	} {
		if out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
			panic(string(out))
		}
	}
}
