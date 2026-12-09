// Package files reads a build's bytes from a folder or a commit, names them
// by their hash, and writes them back.
package files

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// File is one regular file of a build.
type File struct {
	Path string
	Exec bool
	Data []byte
}

// Set is the files of one build, sorted by path byte by byte.
type Set []File

// NotRegularError names a path of a build that is not a regular file.
type NotRegularError struct{ Path string }

func (e *NotRegularError) Error() string { return e.Path + " is not a regular file" }

// ErrNoGit tells that git is not on PATH.
var ErrNoGit = errors.New("git is missing")

// ErrNotCommit tells that a name is not a commit of the repository.
var ErrNotCommit = errors.New("not a commit")

// Sum is the lowercase hex sha256 of b.
func Sum(b []byte) string {
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

func (s Set) sort() { sort.Slice(s, func(i, j int) bool { return s[i].Path < s[j].Path }) }

// Manifest is one line "M H P" per file, sorted by P.
func (s Set) Manifest() []byte {
	var b bytes.Buffer
	for _, f := range s {
		m := "-"
		if f.Exec {
			m = "x"
		}
		fmt.Fprintf(&b, "%s %s %s\n", m, Sum(f.Data), f.Path)
	}
	return b.Bytes()
}

// Hash is the build hash: the sha256 of the manifest.
func (s Set) Hash() string { return Sum(s.Manifest()) }

// ReadFolder reads every regular file under dir, leaving out a top-level .git.
func ReadFolder(dir string) (Set, error) {
	root, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return nil, err
	}
	var s Set
	err = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, p)
		rel = filepath.ToSlash(rel)
		if rel == "." {
			return nil
		}
		if rel == ".git" {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			return nil
		}
		if !d.Type().IsRegular() {
			return &NotRegularError{Path: rel}
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		s = append(s, File{Path: rel, Exec: info.Mode()&0o111 != 0, Data: b})
		return nil
	})
	if err != nil {
		return nil, err
	}
	s.sort()
	return s, nil
}

// ReadCommit reads the files of a commit of the git repository at the
// current folder, with git cat-file and git ls-tree only. It reads the whole
// tree of the commit from any folder of the repository, and each file as the
// commit holds it: no attribute of the repository changes a path or a byte.
// A submodule holds no file of the commit, so it gives none.
func ReadCommit(name string) (Set, error) {
	if _, err := exec.LookPath("git"); err != nil {
		return nil, ErrNoGit
	}
	if err := exec.Command("git", "cat-file", "-e", name+"^{commit}").Run(); err != nil {
		return nil, ErrNotCommit
	}
	out, err := exec.Command("git", "ls-tree", "-r", "-z", "--full-tree", name+"^{commit}").Output()
	if err != nil {
		return nil, ErrNotCommit
	}
	var s Set
	var ids bytes.Buffer
	for _, rec := range strings.Split(string(out), "\x00") {
		if rec == "" {
			continue
		}
		meta, path, ok := strings.Cut(rec, "\t")
		f := strings.Fields(meta)
		if !ok || len(f) != 3 {
			return nil, fmt.Errorf("git ls-tree gives %q", rec)
		}
		switch f[0] {
		case "160000":
			continue
		case "100644", "100755":
		default:
			return nil, &NotRegularError{Path: path}
		}
		s = append(s, File{Path: path, Exec: f[0] == "100755"})
		ids.WriteString(f[2])
		ids.WriteByte('\n')
	}
	if len(s) > 0 {
		cmd := exec.Command("git", "cat-file", "--batch")
		cmd.Stdin = &ids
		blobs, err := cmd.Output()
		if err != nil {
			return nil, err
		}
		for i := range s {
			j := bytes.IndexByte(blobs, '\n')
			if j < 0 {
				return nil, errors.New("git cat-file gives too few blobs")
			}
			h := strings.Fields(string(blobs[:j]))
			if len(h) != 3 || h[1] != "blob" {
				return nil, fmt.Errorf("git cat-file gives %q", blobs[:j])
			}
			n, err := strconv.Atoi(h[2])
			if err != nil || n < 0 || len(blobs) < j+1+n+1 {
				return nil, fmt.Errorf("git cat-file gives %q", blobs[:j])
			}
			s[i].Data = blobs[j+1 : j+1+n]
			blobs = blobs[j+1+n+1:]
		}
	}
	s.sort()
	return s, nil
}

// WriteTo writes the files under dir, with mode 0755 when Exec, else 0644.
func (s Set) WriteTo(dir string) error {
	for _, f := range s {
		p := filepath.Join(dir, filepath.FromSlash(f.Path))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return err
		}
		mode := os.FileMode(0o644)
		if f.Exec {
			mode = 0o755
		}
		if err := os.WriteFile(p, f.Data, mode); err != nil {
			return err
		}
		if err := os.Chmod(p, mode); err != nil {
			return err
		}
	}
	return nil
}

// Encode gives the one file that keeps a build in the store: a line
// "M H SIZE P" per file, an empty line, then the bytes of each file in order.
func (s Set) Encode() []byte {
	var b bytes.Buffer
	for _, f := range s {
		m := "-"
		if f.Exec {
			m = "x"
		}
		fmt.Fprintf(&b, "%s %s %d %s\n", m, Sum(f.Data), len(f.Data), f.Path)
	}
	b.WriteByte('\n')
	for _, f := range s {
		b.Write(f.Data)
	}
	return b.Bytes()
}

// Decode reads a kept build, and checks every hash it holds.
func Decode(b []byte) (Set, error) {
	bad := errors.New("does not decode")
	var s Set
	var sums []string
	var sizes []int
	for {
		i := bytes.IndexByte(b, '\n')
		if i < 0 {
			return nil, bad
		}
		line := string(b[:i])
		b = b[i+1:]
		if line == "" {
			break
		}
		parts := strings.SplitN(line, " ", 4)
		if len(parts) != 4 || (parts[0] != "x" && parts[0] != "-") || len(parts[1]) != 64 {
			return nil, bad
		}
		n, err := strconv.Atoi(parts[2])
		if err != nil || n < 0 {
			return nil, bad
		}
		s = append(s, File{Path: parts[3], Exec: parts[0] == "x"})
		sums = append(sums, parts[1])
		sizes = append(sizes, n)
	}
	for i := range s {
		if len(b) < sizes[i] {
			return nil, bad
		}
		s[i].Data = b[:sizes[i]]
		b = b[sizes[i]:]
		if Sum(s[i].Data) != sums[i] {
			return nil, bad
		}
		if i > 0 && s[i-1].Path >= s[i].Path {
			return nil, bad
		}
	}
	if len(b) != 0 {
		return nil, bad
	}
	return s, nil
}
