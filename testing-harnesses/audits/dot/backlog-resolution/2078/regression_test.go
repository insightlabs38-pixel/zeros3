package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"sort"
	"testing"
)

type hudiCap2078 struct {
	Requested string
	Files     map[string]struct {
		SHA256 string
		Bytes  int64
	}
}
type hudiPhase2078 struct {
	Name, Requested string
	RowCount        int    `json:"row_count"`
	RowSHA256       string `json:"row_sha256"`
}

func TestBacklogActualHudiNativeTrees2078(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	srcDir := "/tmp/zs-resume/studies/2076"
	raw, e := os.ReadFile(filepath.Join(srcDir, "RESULTS.json"))
	must(e)
	var result struct {
		Tables map[string]struct{ Phases []hudiPhase2078 }
	}
	must(json.Unmarshal(raw, &result))
	out := "/tmp/zs-resume/studies/2078/restored"
	must(os.RemoveAll(out))
	must(os.MkdirAll(out, 0700))
	for _, kind := range []string{"cow", "mor"} {
		t.Run(kind, func(t *testing.T) {
			archive, e := zip.OpenReader(filepath.Join(srcDir, "actual-hudi-captured-"+kind+".zip"))
			must(e)
			defer archive.Close()
			caps := map[string]hudiCap2078{}
			for _, f := range archive.File {
				if f.Name == "manifest.json" {
					r, e := f.Open()
					must(e)
					b, e := io.ReadAll(r)
					must(e)
					must(r.Close())
					must(json.Unmarshal(b, &caps))
					break
				}
			}
			phases := result.Tables[kind].Phases
			if len(phases) != len(caps) || len(phases) < 4 {
				t.Fatal("actual captured phase inventory")
			}
			s, e := OpenStore(t.TempDir())
			must(e)
			defer s.Close()
			root, e := s.FileTreeCreate()
			must(e)
			id := root.Tree
			roots := []*FileTreeRoot{}
			all := []map[string][]byte{}
			prior := map[string][]byte{}
			readTree := func(st *Store, wantRoot *FileTreeRoot, want map[string][]byte) map[string][]byte {
				rd, e := st.FileTreeOpenReader(wantRoot.Tree, wantRoot.Gen)
				must(e)
				defer rd.Close()
				if rd.Root().Commitment() != wantRoot.Commitment() {
					t.Fatal("native generation commitment")
				}
				got := map[string][]byte{}
				must(rd.Walk("", func(x FileTreeInfo) error {
					if x.Type == fs.ModeDir {
						return nil
					}
					if x.Type != 0 {
						return fmt.Errorf("nonregular file")
					}
					f, e := rd.Open(x.Path)
					if e != nil {
						return e
					}
					b := make([]byte, x.Size)
					if len(b) > 0 {
						n, e := f.ReadAt(b, 0)
						if n != len(b) || e != nil && e != io.EOF {
							return fmt.Errorf("native file read %s %d %v", x.Path, n, e)
						}
					}
					got[x.Path] = b
					return nil
				}))
				if !reflect.DeepEqual(got, want) {
					t.Fatalf("native physical closure got=%d want=%d", len(got), len(want))
				}
				return got
			}
			for _, phase := range phases {
				cap, ok := caps[phase.Name]
				if !ok || cap.Requested != phase.Requested {
					t.Fatal("actual captured instant")
				}
				base := filepath.Join(srcDir, "replayed", kind, phase.Name)
				want := map[string][]byte{}
				var rawBytes int64
				must(filepath.WalkDir(base, func(p string, d fs.DirEntry, e error) error {
					if e != nil {
						return e
					}
					if d.IsDir() {
						return nil
					}
					if !d.Type().IsRegular() {
						return fmt.Errorf("capture nonregular")
					}
					rel, e := filepath.Rel(base, p)
					if e != nil {
						return e
					}
					n := filepath.ToSlash(rel)
					v, ok := cap.Files[n]
					if !ok {
						return fmt.Errorf("unexpected captured file %s", n)
					}
					b, e := os.ReadFile(p)
					if e != nil {
						return e
					}
					if int64(len(b)) != v.Bytes || fmt.Sprintf("%x", sha256.Sum256(b)) != v.SHA256 {
						return fmt.Errorf("actual captured file digest %s", n)
					}
					want[n] = b
					rawBytes += int64(len(b))
					return nil
				}))
				if len(want) != len(cap.Files) {
					t.Fatal("incomplete actual cap")
				}
				w, e := s.FileTreeOpen(id, root.Gen)
				must(e)
				changed, removed := 0, 0
				for n := range prior {
					if _, ok := want[n]; !ok {
						must(w.Remove(n))
						removed++
					}
				}
				keys := make([]string, 0, len(want))
				for n := range want {
					keys = append(keys, n)
				}
				sort.Strings(keys)
				for _, n := range keys {
					b := want[n]
					if old, ok := prior[n]; ok && bytes.Equal(old, b) {
						continue
					}
					changed++
					if d := path.Dir(n); d != "." {
						must(w.MkdirAll(d, 0755))
					}
					f, e := w.OpenFile(n, os.O_CREATE|os.O_RDWR|os.O_TRUNC, 0644)
					must(e)
					if len(b) > 0 {
						nw, e := f.WriteAt(b, 0)
						must(e)
						if nw != len(b) {
							t.Fatal("native short write")
						}
					}
					must(f.Close())
				}
				root, e = w.Commit()
				must(e)
				must(w.Close())
				roots = append(roots, root)
				all = append(all, want)
				prior = want
				readTree(s, root, want)
				t.Logf("actual Hudi %s phase=%s native-gen=%d captured-files=%d bytes=%d changed=%d removed=%d root=%x", kind, phase.Name, root.Gen, len(want), rawBytes, changed, removed, root.Commitment())
			}
			v, e := s.Verify(true)
			must(e)
			if !v.OK() {
				t.Fatal(v.Issues)
			}
			target := roots[len(roots)-1]
			want := all[len(all)-1]
			var full bytes.Buffer
			f, e := s.FileTreeBundleExport(id, target.Gen, 0, &full)
			must(e)
			t.Logf("actual Hudi %s target full-bundle=%d chunks=%d payload=%d", kind, full.Len(), f.Chunks, f.ChunkBytes)
			for i, b := range roots[:len(roots)-1] {
				var seed, delta bytes.Buffer
				m, e := s.FileTreeBundleExport(id, b.Gen, 0, &seed)
				must(e)
				n, e := s.FileTreeBundleExport(id, target.Gen, b.Gen, &delta)
				must(e)
				dst, e := OpenStore(t.TempDir())
				must(e)
				imported, e := dst.FileTreeBundleImport(bytes.NewReader(seed.Bytes()), false)
				must(e)
				if imported.Root.Commitment() != b.Commitment() {
					t.Fatal("native imported base root")
				}
				readTree(dst, b, all[i])
				imported, e = dst.FileTreeBundleImport(bytes.NewReader(delta.Bytes()), false)
				must(e)
				if imported.Root.Commitment() != target.Commitment() {
					t.Fatal("native imported target root")
				}
				got := readTree(dst, target, want)
				v, e = dst.Verify(true)
				must(e)
				if !v.OK() {
					t.Fatal(v.Issues)
				}
				must(dst.Close())
				for p, data := range got {
					q := filepath.Join(out, kind, fmt.Sprintf("base-%d", i), filepath.FromSlash(p))
					must(os.MkdirAll(filepath.Dir(q), 0700))
					must(os.WriteFile(q, data, 0600))
				}
				t.Logf("actual Hudi %s base=%s target=%s seed=%d seed-chunks=%d delta=%d delta-chunks=%d delta-payload=%d", kind, phases[i].Name, phases[len(phases)-1].Name, seed.Len(), m.Chunks, delta.Len(), n.Chunks, n.ChunkBytes)
			}
		})
	}
}
