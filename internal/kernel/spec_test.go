package kernel

import (
	"regexp"
	"strings"
	"testing"
)

// TestExactMatchesRow fills each prints row with a value of the form of each
// slot, and the row matches the exact pattern of its own prints row, with
// each value in the group of its slot.
func TestExactMatchesRow(t *testing.T) {
	sample := map[string]string{"[0-9a-f]+": "0a1b2c", "[0-9]+": "42", ".*?": "some-text", "[a-z-]+": "open-to-closed"}
	for _, p := range prints {
		_, names := pieces(shape(p[0]))
		var vals []string
		for _, n := range names {
			vals = append(vals, sample[slots[n]])
		}
		got := "  " + row(p[0], vals...)
		re := regexp.MustCompile(exact(p[0]))
		m := re.FindStringSubmatch(got)
		if m == nil {
			t.Fatalf("prints %s: row %q does not match %s", p[0], got, re)
		}
		for i, v := range vals {
			if m[i+1] != v {
				t.Errorf("prints %s: group %s is %q, want %q", p[0], re.SubexpNames()[i+1], m[i+1], v)
			}
		}
	}
}

// TestExactRows gives one exact row for each prints row, in the same order.
func TestExactRows(t *testing.T) {
	rows := strings.Split(strings.TrimSuffix(Exact(), "\n"), "\n")
	if len(rows) != len(prints) {
		t.Fatalf("%d exact rows, want %d", len(rows), len(prints))
	}
	for i, p := range prints {
		if !strings.HasPrefix(rows[i], "rule exact-"+p[0]+": ^") {
			t.Errorf("exact row %d is %q, want the row of %s", i, rows[i], p[0])
		}
	}
}
