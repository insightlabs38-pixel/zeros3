package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

type n5File2570 struct {
	SHA   string
	Bytes int64
}

func n5Put2570(t *testing.T, w *FileTree, src, dst string, files map[string]n5File2570) {
	t.Helper()
	for path, x := range files {
		data, e := os.ReadFile(filepath.Join(src, path))
		if e != nil || int64(len(data)) != x.Bytes || fmt.Sprintf("%x", sha256.Sum256(data)) != x.SHA {
			t.Fatal("source pin", path, e)
		}
		name := dst + "/" + path
		if e = w.MkdirAll(filepath.Dir(name), 0700); e != nil {
			t.Fatal(e)
		}
		f, e := w.OpenFile(name, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0600)
		if e != nil {
			t.Fatal(e)
		}
		n, e := f.WriteAt(data, 0)
		if e != nil || n != len(data) {
			t.Fatal("source write", n, e)
		}
		if e = f.Close(); e != nil {
			t.Fatal(e)
		}
	}
}
func TestBacklogNativeN5Write2586(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	type edit struct {
		Region, Path, SHA, LogicalSHA string
		Shape                         []int64
	}
	var rows []struct {
		Name, Path, Dtype, OriginalSHA string
		Shape                          []int64
		Files                          map[string]n5File2570
		Edits                          []edit
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/2585/fixtures.json")
	must(e)
	must(json.Unmarshal(b, &rows))
	dir := "/workspace/scratch/59970b1bf780/zs-n5-native2586"
	must(os.MkdirAll(dir, 0700))
	lane, e := os.MkdirTemp(dir, "lane-")
	must(e)
	type check struct{ Path, SHA string }
	var checks []check
	for _, row := range rows {
		t.Run(row.Name, func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			must(e)
			defer s.Close()
			r, e := s.FileTreeCreate()
			must(e)
			w, e := s.FileTreeOpen(r.Tree, r.Gen)
			must(e)
			n5Put2570(t, w, row.Path, "/dataset", row.Files)
			r, e = w.Commit()
			must(e)
			must(w.Close())
			original := r.Gen
			oldMeta, e := os.ReadFile(filepath.Join(row.Path, "attributes.json"))
			must(e)
			old, _, e := s.N5Read(context.Background(), r.Tree, original, "/dataset", "", false)
			must(e)
			if fmt.Sprintf("%x", sha256.Sum256(old)) != row.OriginalSHA {
				t.Fatal("original data")
			}
			cur := original
			for i, ed := range row.Edits {
				content, e := os.ReadFile(ed.Path)
				must(e)
				if fmt.Sprintf("%x", sha256.Sum256(content)) != ed.SHA {
					t.Fatal("edit payload pin")
				}
				var st N5Commit
				dt, e := parseArrayDType(json.RawMessage(fmt.Sprintf("%q", row.Dtype)))
				must(e)
				npy := append(arrayNpyHeader(dt, ed.Shape), content...)
				st, e = s.N5Write(context.Background(), r.Tree, cur, "/dataset", ed.Region, npy, true, false)
				must(e)
				if st.Previous != cur || st.Generation <= cur || st.Commitment == "" {
					t.Fatal("generation", st)
				}
				prev := cur
				cur = st.Generation
				if _, e = s.N5Write(context.Background(), r.Tree, prev, "/dataset", ed.Region, content, false, false); e == nil {
					t.Fatal("stale edit")
				}
				got, _, e := s.N5Read(context.Background(), r.Tree, cur, "/dataset", "", false)
				must(e)
				if fmt.Sprintf("%x", sha256.Sum256(got)) != ed.LogicalSHA {
					t.Fatal("edited exact bytes", st)
				}
				again, e := s.N5Write(context.Background(), r.Tree, cur, "/dataset", ed.Region, content, false, false)
				must(e)
				if again.Generation != cur || again.Written != 0 || again.Removed != 0 {
					t.Fatal("no-op publication", again)
				}
				rd, e := s.FileTreeOpenReader(r.Tree, cur)
				must(e)
				dest := filepath.Join(lane, fmt.Sprintf("%s-%d", row.Name, i))
				must(os.MkdirAll(dest, 0700))
				must(rd.Walk("/dataset", func(f FileTreeInfo) error {
					if f.Type != 0 {
						return nil
					}
					ff, e := rd.Open("/dataset/" + f.Path)
					if e != nil {
						return e
					}
					raw := make([]byte, f.Size)
					n, e := ff.ReadAt(raw, 0)
					if e != nil || n != len(raw) {
						return fmt.Errorf("export %s %d: %v", f.Path, n, e)
					}
					if f.Path == "attributes.json" && !bytes.Equal(raw, oldMeta) {
						return fmt.Errorf("metadata modified")
					}
					target := filepath.Join(dest, f.Path)
					if e = os.MkdirAll(filepath.Dir(target), 0700); e != nil {
						return e
					}
					return os.WriteFile(target, raw, 0600)
				}))
				must(rd.Check())
				must(rd.Close())
				checks = append(checks, check{dest, ed.LogicalSHA})
				t.Logf("actual %s edit=%d gen=%d written=%d removed=%d untouched/no-op=%d", row.Name, i, cur, st.Written, st.Removed, again.Unchanged)
			}
			retained, _, e := s.N5Read(context.Background(), r.Tree, original, "/dataset", "", false)
			must(e)
			if !bytes.Equal(old, retained) {
				t.Fatal("retained old bytes")
			}
			ctx, cancel := context.WithCancel(context.Background())
			cancel()
			if _, e = s.N5Write(ctx, r.Tree, cur, "/dataset", "0,0,0", []byte{0, 0}, false, false); e == nil {
				t.Fatal("cancelled mutation")
			}
			v, e := s.Verify(true)
			must(e)
			if !v.OK() {
				t.Fatal(v.Issues)
			}
		})
	}
	b, e = json.MarshalIndent(checks, "", "  ")
	must(e)
	must(os.WriteFile(filepath.Join(lane, "external.json"), b, 0600))
	t.Logf("actual native rewritten Java N5 export %s count=%d", lane, len(checks))
}
func TestBacklogN5JavaLarge2586(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var rows []struct {
		Name, Path, SHA, PlainSHA string
		Plain, Encoded            int64
	}
	raw, e := os.ReadFile("/tmp/zs-resume/studies/2584/fixtures.json")
	must(e)
	must(json.Unmarshal(raw, &rows))
	for _, r := range rows {
		if r.Encoded <= r.Plain*9/8 {
			continue
		}
		t.Run(r.Name, func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			must(e)
			defer s.Close()
			root, e := s.FileTreeCreate()
			must(e)
			w, e := s.FileTreeOpen(root.Tree, root.Gen)
			must(e)
			put := func(name string, b []byte) {
				must(w.MkdirAll(filepath.Dir(name), 0700))
				f, e := w.OpenFile(name, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0600)
				must(e)
				n, e := f.WriteAt(b, 0)
				must(e)
				if n != len(b) {
					t.Fatal("source write")
				}
				must(f.Close())
			}
			meta := []byte(fmt.Sprintf(`{"dimensions":[%d],"blockSize":[%d],"dataType":"uint8","compression":{"type":"lz4","blockSize":64}}`, r.Plain, r.Plain))
			put("/dataset/attributes.json", meta)
			encoded, e := os.ReadFile(r.Path)
			must(e)
			if fmt.Sprintf("%x", sha256.Sum256(encoded)) != r.SHA {
				t.Fatal("actual Java producer pin")
			}
			head := []byte{0, 0, 0, 1, 0, 0, 0, 0}
			binary.BigEndian.PutUint32(head[4:], uint32(r.Plain))
			put("/dataset/0", append(head, encoded...))
			root, e = w.Commit()
			must(e)
			must(w.Close())
			s.sealSegments()
			b, st, e := s.N5Read(context.Background(), root.Tree, root.Gen, "/dataset", "", false)
			must(e)
			if fmt.Sprintf("%x", sha256.Sum256(b)) != r.PlainSHA || st.SourceBytes != int64(len(meta))+8+r.Encoded {
				t.Fatal("actual high framing overhead N5 read", st)
			}
			t.Logf("actual %s N5 logical=%d encoded=%d native source=%d", r.Name, r.Plain, r.Encoded, st.SourceBytes)
		})
	}
}
