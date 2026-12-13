package kernel

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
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

// TestOutsideRowsNameEachWrite checks row outside: a write under HOME,
// under TMPDIR or next to the example's folder gives one row each, in byte
// order, and a write inside the folder, or a file that stays the same,
// gives none.
func TestOutsideRowsNameEachWrite(t *testing.T) {
	dir := t.TempDir()
	if _, err := callEnv(dir); err != nil {
		t.Fatal(err)
	}
	w := filepath.Join(dir, "w")
	if err := os.Mkdir(w, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "home", "kept"), []byte("a"), 0o644); err != nil {
		t.Fatal(err)
	}
	before := outsideFiles(dir, w)
	for _, p := range []string{"tmp/x", "home/.cache/app/note", "note", "w/in"} {
		f := filepath.Join(dir, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(f), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(f, []byte("note"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	got := string(outsideRows(before, outsideFiles(dir, w)))
	want := "event outside: ../note\nevent outside: HOME/.cache/app/note\nevent outside: TMPDIR/x\n"
	if got != want {
		t.Fatalf("outsideRows = %q, want %q", got, want)
	}
}

// TestGoPathFindsGoOnPath checks rule build-settings: hyp runs the go on
// the PATH of hyp's caller, as an absolute path, and skips a folder that is
// not absolute and a go that may not be run.
func TestGoPathFindsGoOnPath(t *testing.T) {
	bin, cold := t.TempDir(), t.TempDir()
	if err := os.WriteFile(filepath.Join(cold, "go"), []byte("#!/bin/sh\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bin, "go"), []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if got := lookProg("go", "rel:"+cold+":"+bin); got != filepath.Join(bin, "go") {
		t.Fatalf("lookProg = %q, want %s", got, filepath.Join(bin, "go"))
	}
	if got := lookProg("go", cold); got != "" {
		t.Fatalf("lookProg = %q, want no go", got)
	}
}

// goPathStep names the setting by which TestGoPathReadsTheStarter runs
// this test program as a starter and as the hyp that it starts.
const goPathStep = "HYP_TEST_GO_PATH_STEP"

// TestGoPathReadsTheStarter checks rule build-settings: a hyp whose caller
// sets PATH=/usr/bin:/bin finds the go on the PATH of the process that
// started it, as a call of an example finds the go of the hyp that runs it.
func TestGoPathReadsTheStarter(t *testing.T) {
	switch os.Getenv(goPathStep) {
	case "starter":
		c := exec.Command(os.Args[0], "-test.run=^TestGoPathReadsTheStarter$")
		c.Env = []string{"PATH=" + callPath, goPathStep + "=hyp"}
		c.Stdout, c.Stderr = os.Stdout, os.Stderr
		if err := c.Run(); err != nil {
			os.Exit(1)
		}
		return
	case "hyp":
		fmt.Print("go=" + findProg("go") + "\n")
		return
	}
	if runtime.GOOS != "darwin" && runtime.GOOS != "linux" {
		t.Skip("hyp reads the settings of another process only on macOS and Linux")
	}
	bin := t.TempDir()
	goBin := filepath.Join(bin, "go")
	if err := os.WriteFile(goBin, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	c := exec.Command(os.Args[0], "-test.run=^TestGoPathReadsTheStarter$")
	c.Env = []string{"PATH=" + bin, goPathStep + "=starter"}
	out, err := c.CombinedOutput()
	if err != nil {
		t.Fatalf("starter: %v\n%s", err, out)
	}
	if !strings.Contains(string(out), "go="+goBin+"\n") {
		t.Fatalf("the started hyp found %q, want go=%s", out, goBin)
	}
}

// TestBuildEnvKeepsNoHomeOfCaller checks rule build-settings: the go build
// gets the PATH of hyp's caller, a HOME and a TMPDIR of its own in the
// build's folder, CGO_ENABLED=0 and GOFLAGS=-modcacherw, and no other
// setting; the HOME sets go's telemetry off.
func TestBuildEnvKeepsNoHomeOfCaller(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("PATH", "/p")
	t.Setenv("HOME", "/h")
	t.Setenv("TMPDIR", "/t")
	t.Setenv("GOFLAGS", "-mod=bogus")
	env, err := buildEnv(tmp)
	if err != nil {
		t.Fatal(err)
	}
	got := strings.Join(env, " ")
	want := "PATH=/p HOME=" + tmp + "/home TMPDIR=" + tmp + "/tmp CGO_ENABLED=0 GOFLAGS=-modcacherw"
	if got != want {
		t.Fatalf("buildEnv = %q, want %q", got, want)
	}
	mode, err := os.ReadFile(filepath.Join(tmp, "home", goConfigDir(), "go", "telemetry", "mode"))
	if err != nil || string(mode) != "off" {
		t.Fatalf("go telemetry mode = %q, %v, want off", mode, err)
	}
}
