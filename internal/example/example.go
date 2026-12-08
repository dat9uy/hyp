// Package example reads one example file and gives the verdict of each of
// its checks on an output.
package example

import (
	"bytes"
	"errors"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/dat9uy/hyp/internal/files"
)

// Kind is the kind of one check of an example.
type Kind int

// The kinds of check, in the words of the example form.
const (
	See Kind = iota
	NeverSee
	SeeOnly
)

// Section is the section name of a kind of check.
func (k Kind) Section() string {
	switch k {
	case NeverSee:
		return "never see"
	case SeeOnly:
		return "see only"
	}
	return "see"
}

// Check is one check. Text has its one final newline dropped.
type Check struct {
	Kind Kind
	Text string
}

// Input is one input file that the example writes into the build's copy.
type Input struct {
	Path string
	Data []byte
}

// Point names an owner act whose store the run finds at Path.
type Point struct {
	Path string
	Text string
}

// Example is one parsed example file.
type Example struct {
	Words  string
	Inputs []Input
	Point  *Point
	Do     []string // the steps, one line each
	Look   string   // one line
	Checks []Check
}

// Parse reads the bytes of one example file. Its error is the words that
// follow "line-N/KEY" in a form refusal. An example with no check parses;
// an add or a place refuses it.
func Parse(data []byte) (*Example, error) {
	if len(data) > 0 && data[len(data)-1] != '\n' {
		data = append(append([]byte{}, data...), '\n')
	}
	ex := &Example{}
	var (
		cur    *bytes.Buffer
		finish func(string)
		words  int
		dos    int
		looks  int
		inputs = map[string]bool{}
		checks = map[string]bool{}
		errOut error
	)
	fail := func(msg string) {
		if errOut == nil {
			errOut = errors.New(msg)
		}
	}
	flush := func() {
		if finish != nil {
			finish(cur.String())
		}
		finish = nil
	}
	for _, ln := range strings.SplitAfter(string(data), "\n") {
		if ln == "" {
			continue
		}
		body := strings.TrimSuffix(ln, "\n")
		if len(body) >= 6 && strings.HasPrefix(body, "-- ") && strings.HasSuffix(body, " --") {
			flush()
			name := body[3 : len(body)-3]
			cur = &bytes.Buffer{}
			switch {
			case name == "words":
				words++
				if words > 1 {
					fail("has two words sections")
				}
				finish = func(t string) {
					if t == "" {
						fail("has empty words")
					}
					ex.Words = t
				}
			case name == "do":
				dos++
				if dos > 1 {
					fail("has two do sections")
				}
				finish = func(t string) {
					for _, s := range strings.Split(t, "\n") {
						if strings.TrimSpace(s) != "" {
							ex.Do = append(ex.Do, s)
						}
					}
					if len(ex.Do) == 0 {
						fail("has an empty do")
					}
				}
			case name == "look":
				looks++
				if looks > 1 {
					fail("has two look sections")
				}
				finish = func(t string) {
					t = strings.TrimSuffix(t, "\n")
					if strings.TrimSpace(t) == "" || strings.Contains(t, "\n") {
						fail("has a look that is not one line")
					}
					ex.Look = t
				}
			case name == "see" || name == "never see" || name == "see only":
				c := Check{Kind: See}
				if name == "never see" {
					c.Kind = NeverSee
				}
				if name == "see only" {
					c.Kind = SeeOnly
				}
				finish = func(t string) {
					c.Text = strings.TrimSuffix(t, "\n")
					if c.Text == "" {
						fail("has an empty " + c.Kind.Section())
					}
					if checks[c.String()] {
						fail("has the check " + escape(c.String()) + " twice")
					}
					checks[c.String()] = true
					ex.Checks = append(ex.Checks, c)
				}
			case strings.HasPrefix(name, "input/"):
				p := name[len("input/"):]
				if !goodPath(p) {
					fail("has a bad input path " + p)
				}
				if inputs[p] {
					fail("has two inputs " + p)
				}
				inputs[p] = true
				finish = func(t string) { ex.Inputs = append(ex.Inputs, Input{Path: p, Data: []byte(t)}) }
			case strings.HasPrefix(name, "point: "):
				p := name[len("point: "):]
				if ex.Point != nil {
					fail("has two points")
				}
				if !goodPath(p) {
					fail("has a bad point path " + p)
				}
				ex.Point = &Point{Path: p}
				pt := ex.Point
				finish = func(t string) {
					t = strings.TrimSuffix(t, "\n")
					if t == "" || strings.Contains(t, "\n") {
						fail("has a point that is not one line")
					}
					pt.Text = t
				}
			default:
				fail("has an unknown section " + name)
			}
			continue
		}
		if finish == nil {
			if body != "" {
				fail("has text before its first section")
			}
			continue
		}
		cur.WriteString(ln)
	}
	flush()
	switch {
	case errOut != nil:
	case words == 0:
		fail("has no words")
	case looks == 0:
		fail("has no look")
	}
	if errOut == nil && ex.Point != nil && inputs[ex.Point.Path] {
		fail("has an input at its point path " + ex.Point.Path)
	}
	if errOut == nil {
		errOut = meetable(ex)
	}
	if errOut != nil {
		return nil, errOut
	}
	return ex, nil
}

func goodPath(p string) bool {
	if p == "" || strings.HasPrefix(p, "/") {
		return false
	}
	for _, r := range p {
		ok := r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '.' || r == '_' || r == '/' || r == '-'
		if !ok {
			return false
		}
	}
	for _, part := range strings.Split(p, "/") {
		if part == "" || part == "." || part == ".." {
			return false
		}
	}
	return true
}

func escape(s string) string { return strings.ReplaceAll(s, "\n", `\n`) }

// String is the check text: its section name, a space, then its text.
func (c Check) String() string { return c.Kind.Section() + " " + c.Text }

// Hash names the check by its kind and text alone. The kind has a line of
// its own, so a see of "only hi" and a see only of "hi" get two hashes.
func (c Check) Hash() string {
	return files.Sum([]byte("hyp check\n" + c.Kind.Section() + "\n" + c.Text + "\n"))
}

// Pair names the do + look pair by hash: the inputs and the point it runs
// on, its do steps and its look. The words and the checks stay out.
func (ex *Example) Pair() string {
	var b strings.Builder
	b.WriteString("hyp pair\n")
	ins := append([]Input{}, ex.Inputs...)
	sort.Slice(ins, func(i, j int) bool { return ins[i].Path < ins[j].Path })
	for _, in := range ins {
		b.WriteString("input " + in.Path + " " + files.Sum(in.Data) + "\n")
	}
	if ex.Point != nil {
		b.WriteString("point " + ex.Point.Path + " " + ex.Point.Text + "\n")
	}
	for _, s := range ex.Do {
		b.WriteString("do " + s + "\n")
	}
	b.WriteString("look " + ex.Look + "\n")
	return files.Sum([]byte(b.String()))
}

// isWord tells whether r belongs to a word: a letter, a digit, _ or -.
func isWord(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' || r == '-' }

// wholeWords tells whether text occurs in s with no word running on past
// either end: the rune before it and the rune after it are no word runes,
// unless the text itself ends there in a rune that is no word rune.
func wholeWords(s, text string) bool {
	first, _ := utf8.DecodeRuneInString(text)
	last, _ := utf8.DecodeLastRuneInString(text)
	for i := 0; i+len(text) <= len(s); {
		j := strings.Index(s[i:], text)
		if j < 0 {
			return false
		}
		at := i + j
		end := at + len(text)
		before, _ := utf8.DecodeLastRuneInString(s[:at])
		after, _ := utf8.DecodeRuneInString(s[end:])
		okBefore := at == 0 || !isWord(before) || !isWord(first)
		okAfter := end == len(s) || !isWord(after) || !isWord(last)
		if okBefore && okAfter {
			return true
		}
		_, n := utf8.DecodeRuneInString(s[at:])
		i = at + n
	}
	return false
}

// Holds tells whether one check holds on an output. see holds when its text
// is in the output as whole words, never see when it is not, and see only
// when the output is its text and one newline.
func (c Check) Holds(output []byte) bool {
	switch c.Kind {
	case See:
		return wholeWords(string(output), c.Text)
	case NeverSee:
		return !wholeWords(string(output), c.Text)
	}
	return string(output) == c.Text+"\n"
}

// UnmeetableError is the error of an example that no output could meet.
type UnmeetableError struct{ msg string }

func (e *UnmeetableError) Error() string { return e.msg }

// meetable refuses an example that no output could meet.
func meetable(ex *Example) error {
	var only *Check
	for i := range ex.Checks {
		c := &ex.Checks[i]
		if c.Kind != SeeOnly {
			continue
		}
		if only != nil {
			return &UnmeetableError{"has two see only checks that differ"}
		}
		only = c
	}
	for _, c := range ex.Checks {
		if only != nil && c.Kind != SeeOnly && !c.Holds([]byte(only.Text+"\n")) {
			return &UnmeetableError{"has a see only that " + c.Kind.Section() + " " + escape(c.Text) + " does not hold on"}
		}
		if c.Kind != See {
			continue
		}
		for _, n := range ex.Checks {
			if n.Kind == NeverSee && wholeWords(c.Text, n.Text) {
				return &UnmeetableError{"has " + escape(c.String()) + " that holds " + escape(n.String())}
			}
		}
	}
	return nil
}

// Mark is one check and whether it holds on an output.
type Mark struct {
	Check Check
	Holds bool
}

// Marks gives each check of the example, in file order, and whether it
// holds on the output.
func Marks(output []byte, ex *Example) []Mark {
	var out []Mark
	for _, c := range ex.Checks {
		out = append(out, Mark{Check: c, Holds: c.Holds(output)})
	}
	return out
}
