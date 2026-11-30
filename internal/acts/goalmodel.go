package acts

import (
	"bytes"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"

	"github.com/dat9uy/hyp/internal/events"
	"github.com/dat9uy/hyp/internal/fault"
	"github.com/dat9uy/hyp/internal/gitread"
	"github.com/dat9uy/hyp/internal/logstore"
	"github.com/dat9uy/hyp/internal/tables"
)

// A Goal's model belongs to the Goal from its add. The grill drafts it in
// the draft's specs/ folder, beside the examples; the add, or a place,
// reads it from the draft's one snapshot and keeps it in the clone's store,
// models/<event id>/, with each source tag G-XXXXXX naming the Goal's id.
// The Spec guard reads it there, not goals/G/specs/ in a commit, and the
// land writes it into the record, goals/G/specs/.

// draftSpecs is the folder of a draft's model in the snapshot snap.
func draftSpecs(snap string) string { return filepath.Join(snap, "specs") }

// draftModel reads the model in the specs/ folder of the draft snapshot
// snap: each rule its check configs check, in file order, with the source
// its .tla definition names, the rules its variant configs name, and its
// charts. It is nil when the draft holds no specs/ folder.
func draftModel(snap string) (*events.GoalModel, error) {
	dir := draftSpecs(snap)
	if fi, err := os.Stat(dir); err != nil || !fi.IsDir() {
		return nil, nil
	}
	m := &events.GoalModel{}
	sources := map[string]string{}
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		ext := path.Ext(rel)
		if ext != ".tla" && ext != ".cfg" && ext != ".mmd" {
			return nil
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		isVariant := inVariants(rel)
		switch {
		case ext == ".tla":
			for _, d := range definitions(string(data)) {
				if _, had := sources[d.Name]; !had && d.Source != "" {
					sources[d.Name] = d.Source
				}
			}
		case ext == ".mmd" && !isVariant:
			m.Charts = append(m.Charts, events.Chart{Path: rel, Text: string(data)})
		case ext == ".cfg" && isVariant:
			m.Named = appendNew(m.Named, CfgRules(string(data))...)
		case ext == ".cfg":
			part := path.Base(rel[:len(rel)-len(ext)])
			for _, r := range CfgRules(string(data)) {
				if !slices.ContainsFunc(m.Rules, func(x events.ModelRule) bool { return x.Name == r }) {
					m.Rules = append(m.Rules, events.ModelRule{Name: r, Part: part})
				}
			}
		}
		return nil
	})
	if err != nil {
		return nil, fault.EnvFault(fault.ReadFolder, dir, err)
	}
	for i := range m.Rules {
		m.Rules[i].Source = sources[m.Rules[i].Name]
	}
	return m, nil
}

// LoopCfg is the check config of the kept model's loop part: the rules of
// the loop every Goal's model checks.
const LoopCfg = KeptDir + "loop.cfg"

// guardLoopPart is the guard Loop part of an add or a place: in a
// repository whose H0, base, keeps a loop part, goals/model/loop.cfg, the
// draft's model checks each rule of it; a draft with no model checks none.
// The other parts of the kept model are not needed.
func guardLoopPart(root, base string, m *events.GoalModel) error {
	code, _, err := gitread.GitExit(root, "cat-file", "-e", base+":"+LoopCfg)
	if err != nil {
		return err
	}
	if code != 0 {
		return nil
	}
	data, err := gitread.Git(root, "cat-file", "blob", base+":"+LoopCfg)
	if err != nil {
		return err
	}
	var missing []string
	for _, r := range CfgRules(string(data)) {
		if m == nil || !slices.ContainsFunc(m.Rules, func(x events.ModelRule) bool { return x.Name == r }) {
			missing = append(missing, r)
		}
	}
	if len(missing) > 0 {
		return fault.Refuse(fault.GuardLoopPart, fault.LoopRuleMissing, missing, LoopCfg)
	}
	return nil
}

// keepModel copies the model folder src of a draft's snapshot into the
// clone's store, models/<id>/, for the add or the place with event id, with
// each source tag G-XXXXXX replaced by the Goal's id goal.
func keepModel(root, id, goal, src string) error {
	tr, err := logstore.TraceOf(root)
	if err != nil {
		return err
	}
	to := tr.ModelDir(id)
	tmp := to + ".tmp"
	os.RemoveAll(tmp)
	if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
		return fault.EnvFault(fault.CopyExamples, src, to, err)
	}
	if err := copyNaming(src, tmp, goal); err != nil {
		os.RemoveAll(tmp)
		return fault.EnvFault(fault.CopyExamples, src, to, err)
	}
	os.RemoveAll(to)
	if err := os.Rename(tmp, to); err != nil {
		return fault.EnvFault(fault.CopyExamples, src, to, err)
	}
	return nil
}

// copyNaming copies the folder src to dst, file by file with each file's
// mode, with each G-XXXXXX in a file replaced by goal.
func copyNaming(src, dst, goal string) error {
	return filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		out := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(out, 0o755)
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		data = bytes.ReplaceAll(data, []byte(tables.ModelPlaceholder), []byte(goal))
		return os.WriteFile(out, data, info.Mode().Perm())
	})
}

// StoredModel is the folder of the clone's store that keeps the model of g,
// or "" when g has none or this clone's store does not keep it.
func StoredModel(root string, g *tables.Goal) string {
	if g.Model == nil {
		return ""
	}
	tr, err := logstore.TraceOf(root)
	if err != nil {
		return ""
	}
	dir := tr.ModelDir(g.ModelEvent)
	if fi, err := os.Stat(dir); err != nil || !fi.IsDir() {
		return ""
	}
	return dir
}

// ModelOpts is the input of the read hyp model.
type ModelOpts struct {
	Dir  string // where the command runs
	Goal string // the Goal's id
	Out  string // the folder to write the model's files into
}

// ReadModelFiles writes the files of the Goal's model, as the clone's store
// keeps it, into the folder o.Out, and returns that folder. It writes no
// event and no git state.
func ReadModelFiles(o ModelOpts) (string, error) {
	root, err := logstore.TopLevel(o.Dir)
	if err != nil {
		return "", err
	}
	t, _, err := ReadTables(root)
	if err != nil {
		return "", err
	}
	g, err := t.Find(o.Goal)
	if err != nil {
		return "", err
	}
	if g.Model == nil {
		return "", fault.Refuse(fault.NoGuard, fault.NoModel, g.ID)
	}
	src := StoredModel(root, g)
	if src == "" {
		return "", fault.EnvFault(fault.ModelNotStored, g.ID)
	}
	out := o.Out
	if !filepath.IsAbs(out) {
		out = filepath.Join(o.Dir, out)
	}
	if err := gitread.CopyDir(src, out); err != nil {
		return "", err
	}
	return out, nil
}

// writeModel writes the model of g from the clone's store into the record
// folder dir, as dir/specs/, in place of what is there. A Goal with no
// model, or whose model this store does not keep, writes none.
func writeModel(root string, g *tables.Goal, dir string) error {
	src := StoredModel(root, g)
	if src == "" {
		return nil
	}
	to := filepath.Join(dir, "specs")
	if err := os.RemoveAll(to); err != nil {
		return fault.EnvFault(fault.CopyExamples, src, to, err)
	}
	if err := copyFolder(src, to); err != nil {
		return fault.EnvFault(fault.CopyExamples, src, to, err)
	}
	return nil
}

// modelDiffers reports whether the model folder src of a draft's snapshot,
// with each source tag G-XXXXXX naming g's id, differs from the model the
// clone's store keeps for g, file by file. A Goal with no model, or whose
// model this store does not keep, differs from any draft model.
func modelDiffers(root string, g *tables.Goal, src string) (bool, error) {
	kept := StoredModel(root, g)
	if kept == "" {
		return true, nil
	}
	a, err := folderFiles(src, g.ID)
	if err != nil {
		return false, fault.EnvFault(fault.ReadFolder, src, err)
	}
	b, err := folderFiles(kept, "")
	if err != nil {
		return false, fault.EnvFault(fault.ReadFolder, kept, err)
	}
	if len(a) != len(b) {
		return true, nil
	}
	for rel, data := range a {
		if other, ok := b[rel]; !ok || !bytes.Equal(data, other) {
			return true, nil
		}
	}
	return false, nil
}

// folderFiles is each file of the folder dir by its slash path, with each
// G-XXXXXX replaced by goal when goal is not empty.
func folderFiles(dir, goal string) (map[string][]byte, error) {
	files := map[string][]byte{}
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return err
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		if goal != "" {
			data = bytes.ReplaceAll(data, []byte(tables.ModelPlaceholder), []byte(goal))
		}
		files[filepath.ToSlash(rel)] = data
		return nil
	})
	return files, err
}
