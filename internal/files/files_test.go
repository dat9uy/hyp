package files

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func git(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@t", "-C", dir}, args...)...)
	cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func TestReadCommitFromAnyFolderAsTheCommitHoldsIt(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is missing")
	}
	r := t.TempDir()
	write := func(p, s string, mode os.FileMode) {
		p = filepath.Join(r, p)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(s), mode); err != nil {
			t.Fatal(err)
		}
	}
	write(".gitattributes", "gone export-ignore\nver.txt export-subst\n", 0o644)
	write("gone", "gone is here\n", 0o644)
	write("ver.txt", "v=$Format:%h$\n", 0o644)
	write("a/run", "#!/bin/sh\n", 0o755)
	write(".gitignore", "ignored/\n", 0o644)
	write("ignored/note", "not in the commit\n", 0o644)
	git(t, r, "init", "-q")
	git(t, r, "add", "-A")
	git(t, r, "commit", "-qm", "r")

	var first string
	for _, dir := range []string{"", "a", "ignored"} {
		t.Chdir(filepath.Join(r, dir))
		s, err := ReadCommit("HEAD")
		if err != nil {
			t.Fatalf("from %q: %v", dir, err)
		}
		got := map[string]File{}
		for _, f := range s {
			got[f.Path] = f
		}
		if len(s) != 5 {
			t.Fatalf("from %q: %d files, want 5: %v", dir, len(s), s)
		}
		if string(got["gone"].Data) != "gone is here\n" {
			t.Errorf("from %q: gone = %q", dir, got["gone"].Data)
		}
		if string(got["ver.txt"].Data) != "v=$Format:%h$\n" {
			t.Errorf("from %q: ver.txt = %q", dir, got["ver.txt"].Data)
		}
		if !got["a/run"].Exec || got["gone"].Exec {
			t.Errorf("from %q: exec bits %v %v", dir, got["a/run"].Exec, got["gone"].Exec)
		}
		if first == "" {
			first = s.Hash()
		} else if s.Hash() != first {
			t.Errorf("from %q: build %s, want %s", dir, s.Hash(), first)
		}
	}
}
