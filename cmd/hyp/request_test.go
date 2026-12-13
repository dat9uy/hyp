package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestGoalRequest runs the hyp commands of the section of AGENTS.md that holds
// the /goal request, in the section's order, on a toy Goal of two examples, in
// a store of its own. The request and its steps cannot name a command that hyp
// refuses or that fails.
func TestGoalRequest(t *testing.T) {
	text, err := os.ReadFile("../../AGENTS.md")
	if err != nil {
		t.Fatal(err)
	}
	// The section runs from the heading of the line that starts with /goal to
	// the next heading of its level.
	var section []string
	var request bool
	for l := range strings.SplitSeq(string(text), "\n") {
		if strings.HasPrefix(l, "## ") {
			if request {
				break
			}
			section = nil
		}
		section = append(section, l)
		if strings.HasPrefix(l, "/goal ") {
			request = true
		}
	}
	if !request {
		t.Fatal("AGENTS.md has no line that starts with /goal ")
	}
	// Inline code never spans a line, and a line holds no code fence of three
	// backticks next to inline code, so each line pairs its own backticks.
	var codes []string
	for _, l := range section {
		if strings.HasPrefix(l, "```") {
			continue
		}
		for _, m := range regexp.MustCompile("`([^`]+)`").FindAllStringSubmatch(l, -1) {
			codes = append(codes, m[1])
		}
	}
	var cmds []string
	for _, c := range codes {
		if !(strings.HasPrefix(c, "hyp") || strings.HasPrefix(c, "./judge/hyp") || strings.HasPrefix(c, "HYP_STORE=") || strings.HasPrefix(c, "HYP_ACTOR=")) {
			continue
		}
		if !strings.Contains(c, " ") { // a binary named alone is no command
			continue
		}
		if c == "hyp run" { // names the act; the owner's ready line carries its arguments
			continue
		}
		cmds = append(cmds, c)
	}
	if len(cmds) == 0 {
		t.Fatal("the section of the /goal request holds no hyp command")
	}

	root := t.TempDir()
	bin := filepath.Join(root, "bin")
	home := filepath.Join(root, "home")
	store := filepath.Join(root, "store")
	fix := filepath.Join(root, "fixture")
	work := filepath.Join(root, "work")
	for _, d := range []string{bin, home, work} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	write := func(p, s string) {
		p = filepath.Join(fix, p)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("h0/greeting", "hello\n")
	write("b1/greeting", "hi there\n")
	write("ex/line-1/hi.txtar", "-- words --\nThe greeting says hi.\n-- calls --\ncat greeting\n-- see --\nhi\n")
	write("ex/line-1/there.txtar", "-- words --\nThe greeting greets there.\n-- calls --\ncat greeting\n-- see --\nthere\n")

	build := exec.Command("go", "build", "-trimpath", "-buildvcs=false", "-o", filepath.Join(bin, "hyp"), "./cmd/hyp")
	build.Dir = "../.."
	build.Env = append(os.Environ(), "CGO_ENABLED=0")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}

	// A command of the request runs with only what it names: the test sets no
	// HYP_ variable for it, so a command that leaves out its actor or its store fails.
	var env []string
	for _, e := range os.Environ() {
		if !strings.HasPrefix(e, "HYP_") {
			env = append(env, e)
		}
	}
	env = append(env, "HOME="+home, "PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	run := func(extra []string, line string) (string, error) {
		c := exec.Command("/bin/sh", "-c", line)
		c.Dir = work
		c.Env = append(append([]string{}, env...), extra...)
		out, err := c.CombinedOutput()
		return string(out), err
	}
	// sh sets up the toy Goal, which is no command of the request.
	sh := func(actor, line string) (string, error) {
		return run([]string{"HYP_STORE=" + store, "HYP_ACTOR=" + actor}, line)
	}

	if out, err := sh("owner", "hyp init "+store); err != nil {
		t.Fatalf("init the store: %v\n%s", err, out)
	}
	out, err := sh("owner", fmt.Sprintf("hyp add --base %s --words 'Say hi.' --line 'gap: the greeting says hi' --examples %s",
		filepath.Join(fix, "h0"), filepath.Join(fix, "ex")))
	if err != nil {
		t.Fatalf("add the toy Goal: %v\n%s", err, out)
	}
	added := regexp.MustCompile(`(?m)^event add [0-9a-f]+: added (\S+) with `).FindStringSubmatch(out)
	if added == nil {
		t.Fatalf("the add printed no name\n%s", out)
	}
	name := added[1]
	status, err := sh("builder", "hyp status "+name)
	if err != nil {
		t.Fatalf("status of the toy Goal: %v\n%s", err, status)
	}
	var ids []string
	for _, m := range regexp.MustCompile(`(?m)^  event example ([0-9a-f]{12}): `).FindAllStringSubmatch(status, -1) {
		ids = append(ids, m[1])
	}
	hash := regexp.MustCompile(`hyp=([0-9a-f]{12})`).FindStringSubmatch(status)
	h0 := regexp.MustCompile(`(?m)^event H0: build=([0-9a-f]{12})$`).FindStringSubmatch(status)
	if len(ids) != 2 || hash == nil || h0 == nil {
		t.Fatalf("status shows %d examples, hyp %v and H0 %v, want 2, one hash and one H0\n%s", len(ids), hash, h0, status)
	}

	// Each offer that the section names by its act is a row under allowed: in
	// the status of an open Goal, for a runner.
	_, allowed, _ := strings.Cut(status, "\noffer allowed:\n")
	for _, m := range regexp.MustCompile("`([a-z-]+)` offer").FindAllStringSubmatch(strings.Join(section, "\n"), -1) {
		if !regexp.MustCompile(`(?m)^  offer ` + m[1] + `: HYP_STORE=\S+ HYP_ACTOR=\S+ hyp ` + m[1] + `( |$)`).MatchString(allowed) {
			t.Errorf("the section names the %s offer, and status offers no %s to a runner\n%s", m[1], m[1], status)
		}
	}

	// hyp spec prints the word in its prose, so only a line that starts with it counts.
	refused := regexp.MustCompile(`(?m)^guard `)
	metDraft := regexp.MustCompile(`(?m)^state met draft `)
	failedDraft := regexp.MustCompile(`(?m)^state failed draft `)
	word := func(w string) *regexp.Regexp { return regexp.MustCompile(`\b` + w + `\b`) }
	for _, c := range cmds {
		c = strings.ReplaceAll(c, "~/.hyp", store)
		c = word("NAME").ReplaceAllString(c, name)
		c = word("H").ReplaceAllString(c, hash[1])
		c = word("B").ReplaceAllString(c, h0[1]) // the last land's build, or H0 when no land follows the add
		c = word("BUILD").ReplaceAllString(c, filepath.Join(fix, "b1"))
		lines := []string{c}
		if word("ID").MatchString(c) {
			lines = nil
			for _, id := range ids {
				lines = append(lines, word("ID").ReplaceAllString(c, id))
			}
		}
		for _, line := range lines {
			out, err := run(nil, line)
			if err != nil || refused.MatchString(out) {
				t.Fatalf("the request's command fails: %s\nerr: %v\n%s", line, err, out)
			}
			// A try exits 0 when a draft fails, so read the states of its checks: b1 meets both examples.
			if word("try").MatchString(line) && (!metDraft.MatchString(out) || failedDraft.MatchString(out)) {
				t.Fatalf("the request's try does not print met for every example: %s\n%s", line, out)
			}
		}
	}
}
