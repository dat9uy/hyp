package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/dat9uy/hyp/internal/example"
	"github.com/dat9uy/hyp/internal/kernel"
)

// An instruction holds no fact of hyp: it spells only entry calls, and names
// acts, rows, rules and guards as hyp spec states them. These are the calls
// that an instruction may spell with arguments or an environment.
var entryCalls = map[string]bool{"status": true, "init": true, "spec": true, "help": true, "version": true}

// specNames reads the reply of hyp spec: the names of each kind's rows, and
// the text of each kind row, its clauses joined by "; ".
func specNames() (map[string]map[string]bool, map[string]string) {
	names := map[string]map[string]bool{}
	kinds := map[string]string{}
	row := regexp.MustCompile(`^([a-z]+) (.+?)(?:/\d+)?: (.*)$`)
	for l := range strings.SplitSeq(kernel.Spec(), "\n") {
		m := row.FindStringSubmatch(l)
		if m == nil {
			continue
		}
		if names[m[1]] == nil {
			names[m[1]] = map[string]bool{}
		}
		names[m[1]][m[2]] = true
		if m[1] == "kind" {
			if kinds[m[2]] != "" {
				kinds[m[2]] += "; "
			}
			kinds[m[2]] += m[3]
		}
	}
	return names, kinds
}

// An instruction names no step of the rehearsal's program that hyp offers as
// a call. A step is offered when hyp spec holds act X, the form of that act takes each
// flag that the step names, and it needs no Goal NAME. --judge names the hyp
// that runs, so the call needs no such flag.
func TestDocsNameNoProgramStepThatHypOffers(t *testing.T) {
	usage := map[string]string{}
	row := regexp.MustCompile(`^act ([a-z-]+)/\d+: its form is (.*)$`)
	for l := range strings.SplitSeq(kernel.Spec(), "\n") {
		if m := row.FindStringSubmatch(l); m != nil {
			usage[m[1]] = m[2] + " "
		}
	}
	step := regexp.MustCompile("`rehearse\\.py ([a-z-]+)([^`]*)`")
	flag := regexp.MustCompile(`--[a-z-]+`)
	space := regexp.MustCompile(`\s+`)
	var docs []string
	for _, pat := range []string{"skills/*/SKILL.md", "skills/*/references/*.md", "README.md", "AGENTS.md"} {
		m, err := filepath.Glob("../../" + pat)
		if err != nil {
			t.Fatal(err)
		}
		docs = append(docs, m...)
	}
	for _, doc := range docs {
		b, err := os.ReadFile(doc)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range step.FindAllStringSubmatch(space.ReplaceAllString(string(b), " "), -1) {
			u, ok := usage[m[1]]
			if !ok || strings.Contains(u, " NAME ") {
				continue
			}
			offered := true
			for _, f := range flag.FindAllString(m[2], -1) {
				if f != "--judge" && !strings.Contains(u, f+" ") && !strings.Contains(u, f+"]") {
					offered = false
				}
			}
			if offered {
				t.Errorf("%s: `rehearse.py %s%s` is a step that hyp offers as call %s", strings.TrimPrefix(doc, "../../"), m[1], m[2], m[1])
			}
		}
	}
}

// codeOf gives each piece of code of a Markdown text: each inline code span
// outside a fence, and each line of a sh, bash or text fence.
func codeOf(text string) []string {
	var out []string
	fence := ""
	span := regexp.MustCompile("`([^`]+)`")
	for l := range strings.SplitSeq(text, "\n") {
		if info, ok := strings.CutPrefix(l, "```"); ok {
			if fence == "" {
				fence = info
				if fence == "" {
					fence = "none"
				}
			} else {
				fence = ""
			}
			continue
		}
		switch fence {
		case "":
			for _, m := range span.FindAllStringSubmatch(l, -1) {
				out = append(out, m[1])
			}
		case "sh", "bash", "text":
			out = append(out, l)
		}
	}
	return out
}

func TestDocsNameWhatHypStates(t *testing.T) {
	names, _ := specNames()
	call := regexp.MustCompile(`(?:^|[\s;&(])((?:[A-Z_]+=\S+\s+)*)(?:\./judge/|\./)?hyp\s+([a-z][a-z-]*)([^#;|&)]*)`)
	offer := regexp.MustCompile("`([a-z-]+)` offer")
	calls := regexp.MustCompile("call `([a-z-]+)`")
	rules := regexp.MustCompile("[Rr]ules? ((?:`[a-z-]+`(?:, | and )?)+)")
	guards := regexp.MustCompile("[Gg]uards? `([^`]+)`")
	rows := regexp.MustCompile("`([a-z]+)` rows\\b")
	quoted := regexp.MustCompile("`([a-z-]+)`")
	replyRow := regexp.MustCompile("reply rows? `([a-z-]+)`")
	docs := []string{"README.md", "AGENTS.md"}
	for _, pat := range []string{"skills/*/SKILL.md", "skills/*/references/*.md"} {
		m, err := filepath.Glob("../../" + pat)
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range m {
			docs = append(docs, strings.TrimPrefix(f, "../../"))
		}
	}
	for _, doc := range docs {
		b, err := os.ReadFile("../../" + doc)
		if err != nil {
			t.Fatal(err)
		}
		text := string(b)
		for _, c := range codeOf(text) {
			for _, m := range call.FindAllStringSubmatch(c, -1) {
				word, args := m[2], strings.TrimSpace(m[3])
				if !names["act"][word] {
					t.Errorf("%s: %q names %s, which no act row of hyp spec names", doc, c, word)
					continue
				}
				if (m[1] != "" || args != "") && !entryCalls[word] {
					t.Errorf("%s: %q spells a call of %s; an instruction names that act's offer instead", doc, c, word)
				}
			}
		}
		check := func(kind, name, where string) {
			if !names[kind][name] {
				t.Errorf("%s: %s names %s %q, which hyp spec does not state", doc, where, kind, name)
			}
		}
		for _, m := range offer.FindAllStringSubmatch(text, -1) {
			check("act", m[1], m[0])
		}
		for _, m := range calls.FindAllStringSubmatch(text, -1) {
			check("act", m[1], m[0])
		}
		for _, m := range rules.FindAllStringSubmatch(text, -1) {
			for _, q := range quoted.FindAllStringSubmatch(m[1], -1) {
				check("rule", q[1], m[0])
			}
		}
		for _, m := range guards.FindAllStringSubmatch(text, -1) {
			check("guard", m[1], m[0])
		}
		for _, m := range rows.FindAllStringSubmatch(text, -1) {
			if !names["rule"]["row-"+m[1]] { // a row of a reply, such as past
				check("kind", m[1], m[0])
			}
		}
		for _, m := range replyRow.FindAllStringSubmatch(text, -1) {
			check("rule", "row-"+m[1], m[0])
		}
	}
}

// The kinds table of README.md is the model's list of kinds. hyp-cli states
// the same list in the kind rows of hyp spec, so the two must hold the same
// kinds in the same words.
func TestReadmeKindsAreSpecKinds(t *testing.T) {
	_, kinds := specNames()
	b, err := os.ReadFile("../../README.md")
	if err != nil {
		t.Fatal(err)
	}
	text := string(b)
	_, section, ok := strings.Cut(text, "### The kinds")
	if !ok {
		t.Fatal("README.md has no section The kinds")
	}
	section, _, _ = strings.Cut(section, "\n### ")
	row := regexp.MustCompile(`(?m)^\| ([a-z]+) \| (.+) \|$`)
	seen := map[string]bool{}
	for _, m := range row.FindAllStringSubmatch(section, -1) {
		seen[m[1]] = true
		if kinds[m[1]] != m[2] {
			t.Errorf("README.md kind %s says %q; hyp spec says %q", m[1], m[2], kinds[m[1]])
		}
	}
	for k := range kinds {
		if !seen[k] {
			t.Errorf("README.md lacks the kind %s that hyp spec states", k)
		}
	}
}

// The example in README.md must be one that hyp's own reader takes.
func TestReadmeExampleParses(t *testing.T) {
	b, err := os.ReadFile("../../README.md")
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile("(?s)```text\n(-- words --\n.*?)```").FindStringSubmatch(string(b))
	if m == nil {
		t.Fatal("README.md has no example in a text fence")
	}
	if _, err := example.Parse([]byte(m[1])); err != nil {
		t.Fatalf("README.md's example does not parse: %v", err)
	}
}
