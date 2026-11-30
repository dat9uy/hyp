package acts

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/dat9uy/hyp/internal/events"
	"github.com/dat9uy/hyp/internal/logstore"
	"github.com/dat9uy/hyp/internal/tables"
	"github.com/dat9uy/hyp/internal/testutil"
)

const (
	loopTLA = "---- MODULE loop ----\nVARIABLE x\nInit == x = 0\n\\* source: G-AAAAAA:line-1\nLoopRule == x = 0\n====\n"
	loopCfg = "INIT Init\nINVARIANTS\n    LoopRule\n"
	ownTLA  = "---- MODULE rules ----\nVARIABLE x\n\\* source: G-XXXXXX:line-1\nOwnRule == x = 0\n====\n"
)

// draftSpecsOf writes files into the specs/ folder of draft x.
func draftSpecsOf(t *testing.T, r *testutil.Repo, files map[string]string) {
	t.Helper()
	tr, err := logstore.TraceOf(r.Dir)
	if err != nil {
		t.Fatal(err)
	}
	for p, text := range files {
		f := filepath.Join(tr.DraftDir("x"), "specs", p)
		if err := os.MkdirAll(filepath.Dir(f), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(f, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// fullModel is a draft model with the loop copy and the Goal's own rule,
// a variant config that names both, and a chart.
var fullModel = map[string]string{
	"loop.tla": loopTLA, "loop.cfg": loopCfg,
	"rules.tla": ownTLA, "rules.cfg": "INIT Init\nINVARIANTS\n    OwnRule\n",
	"variants/V.cfg": "INVARIANTS\n    LoopRule\n    OwnRule\n",
	"chart.mmd":      "stateDiagram-v2\n",
}

// The add keeps the draft's model in the clone's store with the examples:
// the Goal's rules name its id, and the stored files name it in each source
// tag, never G-XXXXXX.
func TestAddGoalKeepsTheDraftModel(t *testing.T) {
	r := testutil.NewRepo(t)
	r.Commit(t, map[string]string{"main.go": "package main\n", "goals/model/loop.tla": loopTLA, "goals/model/loop.cfg": loopCfg})
	base := draft(t, r, map[string]string{"line-1/a": failingOnH0})
	draftSpecsOf(t, r, fullModel)
	o := opts(r.Dir, base, gapLine)
	o.Draft = "x"
	rep, err := AddGoal(o)
	if err != nil {
		t.Fatal(err)
	}
	tb, _, err := ReadTables(r.Dir)
	if err != nil {
		t.Fatal(err)
	}
	g := tb.ByID(rep.Goal)
	if g == nil || g.Model == nil || len(g.Model.Rules) != 2 {
		t.Fatalf("model = %+v", g)
	}
	own := g.Model.Rules[1]
	if own.Name != "OwnRule" || own.Source != rep.Goal+":line-1" || g.Model.Rules[0].Part != "loop" {
		t.Fatalf("rules = %+v, want OwnRule sourced %s:line-1 after the loop rule", g.Model.Rules, rep.Goal)
	}
	dir := StoredModel(r.Dir, g)
	if dir == "" {
		t.Fatal("the store keeps no model")
	}
	data, err := os.ReadFile(filepath.Join(dir, "rules.tla"))
	if err != nil || !strings.Contains(string(data), rep.Goal+":line-1") || strings.Contains(string(data), tables.ModelPlaceholder) {
		t.Fatalf("stored rules.tla = %q, %v", data, err)
	}
	out := t.TempDir()
	if _, err := ReadModelFiles(ModelOpts{Dir: r.Dir, Goal: rep.Goal, Out: out}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(out, "variants", "V.cfg")); err != nil {
		t.Fatalf("hyp model wrote no variant config: %v", err)
	}
}

// In a repository that keeps a loop part, the add refuses a draft whose
// model does not check each loop rule, and a draft with no model, and
// names the missing rules; no Goal is recorded.
func TestAddGoalRefusesAModelWithoutTheLoopPart(t *testing.T) {
	r := testutil.NewRepo(t)
	r.Commit(t, map[string]string{"main.go": "package main\n", "goals/model/loop.tla": loopTLA, "goals/model/loop.cfg": loopCfg})
	base := draft(t, r, map[string]string{"line-1/a": failingOnH0})
	o := opts(r.Dir, base, gapLine)
	o.Draft = "x"
	_, err := AddGoal(o)
	refusedBy(t, err, "Loop part")
	if !testutil.Mentions(err, "LoopRule") {
		t.Fatalf("err = %v, want it to name LoopRule", err)
	}
	draftSpecsOf(t, r, map[string]string{"rules.tla": ownTLA, "rules.cfg": "INVARIANTS\n    OwnRule\n"})
	_, err = AddGoal(o)
	refusedBy(t, err, "Loop part")
	if evs, _, _ := logstore.Load(r.Dir); len(evs) != 0 {
		t.Fatalf("a refused add recorded %d events", len(evs))
	}
}

// The Spec guard reads the Goal's model: a kept rule the commit adds needs
// a variant config of the model, and a commit needs no spec folder.
func TestGuardSpecReadsTheGoalModel(t *testing.T) {
	m := &events.GoalModel{Rules: []events.ModelRule{{Name: "OwnRule"}}, Named: []string{"OwnRule"},
		Charts: []events.Chart{{Path: "chart.mmd", Text: "stateDiagram-v2\n"}}}
	g := &tables.Goal{ID: "G-TEST01", Model: m}
	read := &events.CommitRead{}
	if err := tables.GuardSpec(g, "c1", read); err != nil {
		t.Fatalf("a commit with no spec folder: %v", err)
	}
	read.Kept = []events.KeptItem{{Rule: true, Name: "KeptNew"}}
	err := tables.GuardSpec(g, "c1", read)
	refusedBy(t, err, "Spec")
	if !testutil.Mentions(err, "KeptNew") {
		t.Fatalf("err = %v, want it to name KeptNew", err)
	}
	m.Named = append(m.Named, "KeptNew")
	if err := tables.GuardSpec(g, "c1", read); err != nil {
		t.Fatalf("a kept rule the model names: %v", err)
	}
	// a Goal with no model passes when the commit leaves the kept model
	if err := tables.GuardSpec(&tables.Goal{ID: "G-TEST02"}, "c1", &events.CommitRead{}); err != nil {
		t.Fatalf("a Goal with no model: %v", err)
	}
}

// A place whose example set is unchanged but whose draft brings a new model
// keeps that model, with each source tag of a tag list naming the Goal's id;
// a place of the same set and the same model again places nothing.
func TestPlaceKeepsANewModelAlone(t *testing.T) {
	r := testutil.NewRepo(t)
	r.Commit(t, map[string]string{"main.go": "package main\n", "goals/model/loop.tla": loopTLA, "goals/model/loop.cfg": loopCfg})
	base := draft(t, r, map[string]string{"line-1/a": failingOnH0})
	draftSpecsOf(t, r, fullModel)
	o := opts(r.Dir, base, gapLine)
	o.Draft = "x"
	rep, err := AddGoal(o)
	if err != nil {
		t.Fatal(err)
	}
	draftSpecsOf(t, r, map[string]string{
		"rules.tla":      "---- MODULE rules ----\nVARIABLE x\n\\* source: G-XXXXXX:line-1, G-XXXXXX:line-1\nNewRule == x = 0\n====\n",
		"rules.cfg":      "INIT Init\nINVARIANTS\n    NewRule\n",
		"variants/V.cfg": "INVARIANTS\n    LoopRule\n    NewRule\n",
	})
	p := PlaceOpts{Dir: r.Dir, Actor: "owner-1", Role: "owner", Goal: rep.Goal, Draft: "x", ProbeTimeout: 20 * time.Second}
	if _, err := Place(p); err != nil {
		t.Fatal(err)
	}
	tb, _, err := ReadTables(r.Dir)
	if err != nil {
		t.Fatal(err)
	}
	g := tb.ByID(rep.Goal)
	if g == nil || g.Model == nil || len(g.Model.Rules) != 2 || g.Model.Rules[1].Name != "NewRule" {
		t.Fatalf("model = %+v, want the loop rule and NewRule", g)
	}
	if want := rep.Goal + ":line-1, " + rep.Goal + ":line-1"; g.Model.Rules[1].Source != want {
		t.Fatalf("source = %q, want %q", g.Model.Rules[1].Source, want)
	}
	_, err = Place(p)
	refusedBy(t, err, "Adds only")
}
