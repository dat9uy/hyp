//go:build !darwin && !linux

package kernel

// envOf gives no settings: hyp reads the settings of another process only
// on macOS and Linux.
func envOf(pid int) ([]string, bool) { return nil, false }
