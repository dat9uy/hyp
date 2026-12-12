package kernel

import (
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// block is one reason a guard gives to refuse a call: the guard, the text of
// its row, and the rule row it breaks, as NAME or NAME/N.
type block struct {
	guard string
	label string // the GUARD slot of its row: the guard, or form
	text  string
	rule  string
	tail  []string // rows after its rule row
}

// refusal is the error of a refused call: every block that its guards gave.
type refusal struct{ blocks []block }

func (r *refusal) Error() string {
	var s []string
	for _, b := range r.blocks {
		s = append(s, b.label+": "+b.text)
	}
	return strings.Join(s, "; ")
}

// code is 2 when a block is by a guard of exit 2, and 1 otherwise.
func (r *refusal) code() int {
	for _, b := range r.blocks {
		if guardOf(b.guard).Exit == 2 {
			return 2
		}
	}
	return 1
}

// rows gives the rows of the reply: each block in the order of the guard
// rows of spec, each followed by its rule row and then its tail.
func (r *refusal) rows() []string {
	bs := append([]block{}, r.blocks...)
	sort.SliceStable(bs, func(i, j int) bool { return guardIndex(bs[i].guard) < guardIndex(bs[j].guard) })
	var out []string
	for _, b := range bs {
		out = append(out, row("block", b.label, b.text), row("spec", "rule", b.rule, ruleText(b.rule)))
		out = append(out, b.tail...)
	}
	return out
}

// blocked gives a refusal of one block, whose row names its guard.
func blocked(guard, rule, format string, a ...any) error {
	return &refusal{[]block{{guard: guard, label: guard, text: fmt.Sprintf(format, a...), rule: rule}}}
}

// formBlock gives a refusal of one Form block. Its row names form, as the
// examples folder's own words do.
func formBlock(rule, format string, a ...any) error {
	return &refusal{[]block{{guard: "Form", label: "form", text: fmt.Sprintf(format, a...), rule: rule}}}
}

// badArg gives an Arguments block: the call does not fit its usage line.
func badArg(format string, a ...any) error {
	return blocked("Arguments", "calls/2", format, a...)
}

// blocks gathers the blocks of one call.
type blocks struct{ list []block }

// keep takes the blocks of err. It tells whether err is nil, and gives err
// back when it is no refusal: the environment failed.
func (b *blocks) keep(err error) (bool, error) {
	if err == nil {
		return true, nil
	}
	var r *refusal
	if errors.As(err, &r) {
		b.list = append(b.list, r.blocks...)
		return false, nil
	}
	return false, err
}

// add takes the blocks of a refusal.
func (b *blocks) add(err error) {
	if _, e := b.keep(err); e != nil {
		panic(e)
	}
}

// err gives the refusal of the call, or nil when no guard blocks it.
func (b *blocks) err() error {
	if len(b.list) == 0 {
		return nil
	}
	return &refusal{append([]block{}, b.list...)}
}

// ruleText gives the text of a rule row of spec, named NAME or NAME/N.
func ruleText(name string) string {
	base, part, split := strings.Cut(name, "/")
	for _, r := range rules {
		if r[0] != base {
			continue
		}
		parts := strings.Split(r[1], "; ")
		if !split && len(parts) == 1 {
			return parts[0]
		}
		if i, err := strconv.Atoi(part); err == nil && split && i >= 1 && i <= len(parts) && len(parts) > 1 {
			return parts[i-1]
		}
	}
	panic("no rule row " + name)
}

func guardIndex(name string) int {
	for i, g := range guards {
		if g.Name == name {
			return i
		}
	}
	panic("no guard " + name)
}

func guardOf(name string) guard { return guards[guardIndex(name)] }
