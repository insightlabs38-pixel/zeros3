package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

type b2File2539 struct {
	Bytes, Allocated int64
	SHA              string
}
type b2Stage2539 struct {
	Name, Mode, Path, Logical string
	Stage                     int
	Files                     map[string]b2File2539
	Changed, Deleted          []string
}

func TestBacklogNativeSparseFrameHints2546(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var fixture struct {
		Rows     []b2Stage2539
		Sequence []struct {
			Stage   int
			Path    string
			Files   map[string]b2File2539
			Logical []string
		}
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/2539/fixtures.json")
	must(e)
	must(json.Unmarshal(b, &fixture))
	groups := map[string][]b2Stage2539{}
	for _, r := range fixture.Rows {
		key := r.Name + "-" + r.Mode
		groups[key] = append(groups[key], r)
	}
	for _, r := range fixture.Sequence {
		groups["sequence"] = append(groups["sequence"], b2Stage2539{Name: "sequence", Mode: "sparse", Stage: r.Stage, Path: r.Path, Files: r.Files})
	}
	output := "/workspace/scratch/59970b1bf780/zs-sframe2539/native-hints"
	must(os.MkdirAll(output, 0700))
	for _, key := range slices.Sorted(maps.Keys(groups)) {
		t.Run(key, func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			must(e)
			defer s.Close()
			r, e := s.FileTreeCreate()
			must(e)
			seen := map[[32]byte]int64{}
			prior := map[string]b2File2539{}
			for _, q := range groups[key] {
				oldAlloc := s.allocatedBytes()
				w, e := s.FileTreeOpen(r.Tree, r.Gen)
				must(e)
				var changedBytes int64
				changed, deleted := 0, 0
				for k := range prior {
					if _, ok := q.Files[k]; !ok {
						must(w.Remove("/" + k))
						deleted++
					}
				}
				for _, name := range slices.Sorted(maps.Keys(q.Files)) {
					f := q.Files[name]
					path := q.Path
					if q.Mode == "sparse" {
						path = filepath.Join(path, name)
					}
					body, e := os.ReadFile(path)
					must(e)
					if int64(len(body)) != f.Bytes || fmt.Sprintf("%x", sha256.Sum256(body)) != f.SHA {
						t.Fatal("external producer pin")
					}
					if x, ok := prior[name]; ok && x.SHA == f.SHA {
						continue
					}
					dst, e := w.OpenFile("/"+name, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0600)
					must(e)
					n, e := dst.WriteAt(body, 0)
					must(e)
					if n != len(body) {
						t.Fatal("actual write")
					}
					must(dst.Close())
					changed++
					changedBytes += int64(n)
				}
				r, e = w.Commit()
				must(e)
				must(w.Close())
				s.sealSegments()
				inner := map[[32]byte]bool{}
				needs, e := s.ftNeedsOf(r, nil, inner)
				must(e)
				unique := map[[32]byte]bool{}
				var added, addedMap, addedData, total int64
				for _, d := range needs {
					if unique[d.sha] {
						continue
					}
					unique[d.sha] = true
					nn := int64(d.length)
					total += nn
					if prev, ok := seen[d.sha]; ok {
						if prev != nn {
							t.Fatal("record digest length conflict")
						}
						continue
					}
					seen[d.sha] = nn
					added += nn
					if inner[d.sha] {
						addedMap += nn
					} else {
						addedData += nn
					}
				}
				rd, e := s.FileTreeOpenReader(r.Tree, r.Gen)
				must(e)
				must(rd.Check())
				dest := filepath.Join(output, key, fmt.Sprint(q.Stage))
				must(os.MkdirAll(filepath.Dir(dest), 0700))
				_, e = rd.Export("", dest, false)
				must(e)
				must(rd.Close())
				entries, e := os.ReadDir(dest)
				must(e)
				if len(entries) != len(q.Files) {
					t.Fatal("actual restored file count", len(entries), len(q.Files))
				}
				for name, f := range q.Files {
					b, e := os.ReadFile(filepath.Join(dest, name))
					must(e)
					if int64(len(b)) != f.Bytes || fmt.Sprintf("%x", sha256.Sum256(b)) != f.SHA {
						t.Fatal("actual restored file hash", name)
					}
				}
				t.Logf("stage=%d gen=%d files=%d changed=%d changedBytes=%d deleted=%d nativeUnique=%d add=%d map=%d data=%d allocatedDelta=%d", q.Stage, r.Gen, len(q.Files), changed, changedBytes, deleted, total, added, addedMap, addedData, s.allocatedBytes()-oldAlloc)
				prior = q.Files
			}
			// Full current and retained generations remain independently readable.
			gens, e := s.rootGenerations(fileTreeKind, r.Tree)
			must(e)
			for _, g := range gens {
				rd, e := s.FileTreeOpenReader(r.Tree, g)
				must(e)
				must(rd.Check())
				must(rd.Close())
			}
			v, e := s.Verify(true)
			must(e)
			if !v.OK() {
				t.Fatal(v.Issues)
			}
		})
	}
}
