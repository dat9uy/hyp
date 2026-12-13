package kernel

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dat9uy/hyp/internal/files"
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

// TestBuildCallGetsTheCallersSettings checks rule build-settings: the build
// call of variants and replay finds its program only on the PATH of hyp's
// caller, and gets the HOME and the TMPDIR of hyp's caller and no other
// setting, so a file that it writes there stays there.
func TestBuildCallGetsTheCallersSettings(t *testing.T) {
	home, tmp := t.TempDir(), t.TempDir()
	t.Setenv("PATH", "/usr/bin:/bin")
	t.Setenv("HOME", home)
	t.Setenv("TMPDIR", tmp)
	t.Setenv("GOFLAGS", "-mod=bogus")
	script := "printf '%s' \"$GOFLAGS\" > \"$HOME/built\"\nprintf built > \"$TMPDIR/built\"\nprintf '#!/bin/sh\\n' > hyp\nchmod 755 hyp\n"
	set := files.Set{{Path: "build.sh", Data: []byte(script)}}
	bin, done, err := hypOf(set, "b", "sh build.sh", "variants/1")
	if err != nil {
		t.Fatal(err)
	}
	done()
	if filepath.Base(bin) != "hyp" {
		t.Fatalf("hypOf = %q, want a hyp", bin)
	}
	if b, err := os.ReadFile(filepath.Join(home, "built")); err != nil || len(b) != 0 {
		t.Fatalf("HOME/built = %q, %v, want an empty file: no GOFLAGS", b, err)
	}
	if _, err := os.Stat(filepath.Join(tmp, "built")); err != nil {
		t.Fatalf("TMPDIR/built: %v", err)
	}
	if lookProg("go", "/usr/bin:/bin") != "" {
		return
	}
	if _, _, err := hypOf(set, "b", "go build -o hyp .", "variants/1"); err == nil {
		t.Fatal("hypOf found a go that is not on the PATH of its caller")
	}
}
