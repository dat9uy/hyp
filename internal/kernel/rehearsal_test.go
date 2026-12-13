package kernel

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A cut keeps one see for each call whose rows differ on H0: its $ row,
// then its rows up to its last row that H0's rows of that call lack.
func TestCutChecks(t *testing.T) {
	trial := []byte("$ cat same\ns\n$ cat mark\nb\nend\nexit 0\n")
	h0 := []byte("$ cat same\ns\n$ cat mark\na\nend\nexit 0\n")
	got := cutChecks(trial, h0)
	if len(got) != 1 || got[0].Text != "$ cat mark\nb" {
		t.Fatalf("cut %q, want one see of $ cat mark\\nb", got)
	}
	if got := cutChecks(h0, h0); len(got) != 0 {
		t.Fatalf("cut %q on two alike outputs, want none", got)
	}
	// A call that H0 lacks keeps each of its rows.
	if got := cutChecks([]byte("$ new\nx\nexit 0\n"), []byte("exit 0\n")); len(got) != 1 || got[0].Text != "$ new\nx\nexit 0" {
		t.Fatalf("cut %q of a call that H0 lacks", got)
	}
}

// A call that H0 refuses keeps its rows up to the first row that H0 lacks,
// and each later row that H0 lacks and that the line names. Only a refused
// call before the last call of a draft is a refused call of the draft.
func TestRefusedCalls(t *testing.T) {
	refuse := "call x: t x\nguard Arguments: x is not a command\nrule calls/1: a call names a command that help shows\nexit 2\n"
	h0 := []byte("$ ./t x\n" + refuse)
	trial := []byte("$ ./t x\ncall x: t x\nstate x: 1\nstate y: 2\nstate z: 3\nexit 0\n")
	got := gapChecks(trial, h0, textWords("x says z"))
	if len(got) != 2 || got[0].Text != "$ ./t x\ncall x: t x\nstate x: 1" || got[1].Text != "state z: 3" {
		t.Fatalf("cut %q of a refused call", got)
	}
	if got := refusedCalls(h0); len(got) != 0 {
		t.Fatalf("refused %q, want none for the last call", got)
	}
	if got := refusedCalls([]byte("$ ./t x\n" + refuse + "$ ./t y\ncall y: t y\n")); len(got) != 1 || got[0] != "$ ./t x" {
		t.Fatalf("refused %q, want $ ./t x", got)
	}
}

func TestWithoutChecks(t *testing.T) {
	in := "-- words --\nw\n-- calls --\ncat x\n-- see --\na\n-- never see --\nb\n"
	if got := string(withoutChecks([]byte(in))); got != "-- words --\nw\n-- calls --\ncat x\n" {
		t.Fatalf("got %q", got)
	}
}

// A switch refuses an --old that is not in --file exactly once, and writes
// no folder.
func TestSwitchRefusesTwoPlaces(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "a")
	os.MkdirAll(src, 0o755)
	os.WriteFile(filepath.Join(src, "mark"), []byte("a a\n"), 0o644)
	var o, e bytes.Buffer
	k := &K{Actor: "r", Out: &o, Err: &e, Self: hyp1}
	dst := filepath.Join(dir, "c")
	code := k.Main([]string{"switch", src, dst, "--file", "mark", "--old", "a", "--new", "c"})
	if code != 2 || !strings.Contains(e.String(), "guard Switch: mark holds --old in 2 places\nrule switch/2: ") {
		t.Fatalf("switch: %d %q", code, e.String())
	}
	if _, err := os.Stat(dst); err == nil {
		t.Fatal("a refused switch wrote its folder")
	}
}
