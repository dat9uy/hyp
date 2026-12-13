package kernel

import (
	"bytes"
	"os"
	"strconv"
)

// envOf gives the settings of process pid, read from /proc, and whether hyp
// can read them.
func envOf(pid int) ([]string, bool) {
	b, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/environ")
	if err != nil {
		return nil, false
	}
	var env []string
	for _, f := range bytes.Split(b, []byte{0}) {
		if bytes.IndexByte(f, '=') > 0 {
			env = append(env, string(f))
		}
	}
	return env, len(env) > 0
}
