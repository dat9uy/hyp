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
	t.Setenv("HYP_GO", "")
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

// TestCallEnvGivesTheGoThatHypFinds checks rule call-settings: a call of an
// example gets HYP_GO, the path of the go on hyp's caller's PATH, and no
// folder of that PATH.
func TestCallEnvGivesTheGoThatHypFinds(t *testing.T) {
	bin := t.TempDir()
	goBin := filepath.Join(bin, "go")
	if err := os.WriteFile(goBin, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+":/usr/bin:/bin")
	t.Setenv("HYP_GO", "")
	env, err := callEnv(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if env[0] != "PATH="+callPath || env[len(env)-1] != "HYP_GO="+goBin {
		t.Fatalf("callEnv = %q, want PATH=%s first and HYP_GO=%s last", env, callPath, goBin)
	}
}

// TestGoPathTakesHypGoFirst checks rule build-settings: hyp runs the HYP_GO
// that its caller sets before a go on its caller's PATH, and finds no go
// when neither names one.
func TestGoPathTakesHypGoFirst(t *testing.T) {
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "go"), []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
	t.Setenv("HYP_GO", "/set/by/caller/go")
	if got := goPath(); got != "/set/by/caller/go" {
		t.Fatalf("goPath = %q, want the HYP_GO of the caller", got)
	}
	t.Setenv("HYP_GO", "")
	t.Setenv("PATH", t.TempDir())
	if got := goPath(); got != "" {
		t.Fatalf("goPath = %q, want no go", got)
	}
}

// TestBuildEnvKeepsNoHomeOfCaller checks rule build-settings: the go build
// gets the PATH of hyp's caller, a HOME and a TMPDIR of its own in the
// build's folder, CGO_ENABLED=0 and GOFLAGS=-modcacherw, and no other
// setting.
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
}
