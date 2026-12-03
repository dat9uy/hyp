// Package example reads one example file and compares an output with its
// floors and ceilings.
package example

import (
	"bytes"
	"errors"
	"strconv"
	"strings"
)

// Kind is the kind of one check of an example.
type Kind int

// The kinds of check, in the words of the example form.
const (
	Contains Kind = iota
	Equals
	Ceiling
)

// Check is one floor or ceiling. N counts floors among floors and ceilings
// among ceilings, from 1. Text has its one final newline dropped.
type Check struct {
	Kind Kind
	N    int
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
	Run    string
	Checks []Check
}

// Parse reads the bytes of one example file. Its error is the words that
// follow "line-N/KEY" in a form refusal.
func Parse(data []byte) (*Example, error) {
	if len(data) > 0 && data[len(data)-1] != '\n' {
		data = append(append([]byte{}, data...), '\n')
	}
	ex := &Example{}
	var (
		cur      *bytes.Buffer
		finish   func(string)
		sections int
		runs     int
		words    int
		floors   int
		ceilings int
		inputs   = map[string]bool{}
		errOut   error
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
	lines := strings.SplitAfter(string(data), "\n")
	for _, ln := range lines {
		if ln == "" {
			continue
		}
		body := strings.TrimSuffix(ln, "\n")
		if len(body) >= 6 && strings.HasPrefix(body, "-- ") && strings.HasSuffix(body, " --") {
			flush()
			name := body[3 : len(body)-3]
			sections++
			cur = &bytes.Buffer{}
			switch {
			case name == "words":
				words++
				finish = func(t string) {
					if t == "" {
						fail("has empty words")
					}
					ex.Words = t
				}
			case name == "run":
				runs++
				finish = func(t string) { ex.Run = t }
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
			case name == "floor: contains" || name == "floor: equals" || name == "ceiling":
				c := Check{Kind: Contains}
				if name == "floor: equals" {
					c.Kind = Equals
				}
				if name == "ceiling" {
					ceilings++
					c.Kind = Ceiling
					c.N = ceilings
				} else {
					floors++
					c.N = floors
				}
				finish = func(t string) {
					c.Text = strings.TrimSuffix(t, "\n")
					if c.Text == "" {
						fail("has an empty " + c.Name())
					}
					ex.Checks = append(ex.Checks, c)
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
	_ = sections
	switch {
	case errOut != nil:
	case words == 0:
		fail("has no words")
	case words > 1:
		fail("has two words sections")
	case runs == 0:
		fail("has no run")
	case runs > 1:
		fail("has two run sections")
	case floors == 0:
		fail("has no floor")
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

// Name is how a check text names the check: "floor N" or "ceiling N".
func (c Check) Name() string {
	if c.Kind == Ceiling {
		return "ceiling " + strconv.Itoa(c.N)
	}
	return "floor " + strconv.Itoa(c.N)
}

// Text of the check as a failed verdict names it, before any newline is
// escaped: "floor N: contains TEXT", "floor N: equals TEXT" or "ceiling N: TEXT".
func (c Check) CheckText() string {
	switch c.Kind {
	case Contains:
		return c.Name() + ": contains " + c.Text
	case Equals:
		return c.Name() + ": equals " + c.Text
	}
	return c.Name() + ": " + c.Text
}

// meetable refuses an example that no output could meet.
func meetable(ex *Example) error {
	var equals *Check
	for i := range ex.Checks {
		c := &ex.Checks[i]
		if c.Kind != Equals {
			continue
		}
		if equals != nil && equals.Text != c.Text {
			return errors.New("has two equals floors that differ")
		}
		equals = c
	}
	for _, f := range ex.Checks {
		if f.Kind == Ceiling {
			continue
		}
		out := f.Text
		if f.Kind == Equals {
			out += "\n"
		}
		if equals != nil && f.Kind == Contains && !strings.Contains(equals.Text+"\n", f.Text) {
			return errors.New("has an equals floor that lacks " + f.Name())
		}
		for _, c := range ex.Checks {
			if c.Kind == Ceiling && strings.Contains(out, c.Text) {
				return errors.New("has " + f.Name() + " that holds " + c.Name())
			}
		}
	}
	return nil
}

// Mark tells whether one check holds on an output.
type Mark struct {
	Check Check
	Holds bool
}

// Marks gives each check of the example, in file order, and whether it
// holds on the output. A contains floor holds when the output holds its
// text; an equals floor holds when the output is its text and one newline;
// a ceiling holds when the output does not hold its text.
func Marks(output []byte, ex *Example) []Mark {
	var out []Mark
	for _, c := range ex.Checks {
		holds := false
		switch c.Kind {
		case Contains:
			holds = bytes.Contains(output, []byte(c.Text))
		case Equals:
			holds = bytes.Equal(output, []byte(c.Text+"\n"))
		case Ceiling:
			holds = !bytes.Contains(output, []byte(c.Text))
		}
		out = append(out, Mark{Check: c, Holds: holds})
	}
	return out
}

// Compare gives the verdict of the example on the output: met, or failed
// with the check text of the first check that does not hold.
func Compare(output []byte, ex *Example) (met bool, check string) {
	for _, m := range Marks(output, ex) {
		if !m.Holds {
			return false, m.Check.CheckText()
		}
	}
	return true, ""
}
