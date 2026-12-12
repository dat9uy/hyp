package kernel

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestCallEnvHoldsNoCallerSetting checks rule call-settings: a call of an
// example gets a PATH, HOME and TMPDIR that hyp sets, and no setting of its
// caller.
func TestCallEnvHoldsNoCallerSetting(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", "/caller/bin:/usr/bin:/bin")
	t.Setenv("HOME", "/caller/home")
	t.Setenv("TMPDIR", "/caller/tmp")
	t.Setenv("GOFLAGS", "-mod=bogus")
	env, err := callEnv(dir)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"PATH=" + callPath, "HOME=" + dir + "/home", "TMPDIR=" + dir + "/tmp"}
	if strings.Join(env, "\n") != strings.Join(want, "\n") {
		t.Fatalf("callEnv = %q, want %q", env, want)
	}
}

// TestHypEnvHoldsOnlyStatedSettings checks rule build-settings: a hyp that
// variants or replay runs gets only PATH, HOME and TMPDIR of the caller and
// the HYP_ variables given.
func TestHypEnvHoldsOnlyStatedSettings(t *testing.T) {
	t.Setenv("PATH", "/p")
	t.Setenv("HOME", "/h")
	t.Setenv("TMPDIR", "/t")
	t.Setenv("GOFLAGS", "-mod=bogus")
	t.Setenv("HYP_STORE", "/s")
	got := strings.Join(hypEnv("HYP_ACTOR=a"), " ")
	if got != "PATH=/p HOME=/h TMPDIR=/t HYP_ACTOR=a" {
		t.Fatalf("hypEnv = %q", got)
	}
}

// TestCallPathHoldsNoGoOfCaller checks rule call-settings: the PATH of a call
// holds no folder of hyp's caller's PATH, even the folder of a go on it.
func TestCallPathHoldsNoGoOfCaller(t *testing.T) {
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "go"), []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+":/usr/bin:/bin")
	env, err := callEnv(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if env[0] != "PATH="+callPath {
		t.Fatalf("PATH = %q, want %q", env[0], "PATH="+callPath)
	}
}
