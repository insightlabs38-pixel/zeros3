package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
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
func TestBacklogNativeN5Write2583(t *testing.T) {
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
	if raw := os.Getenv("ZS_N5_WRITE_CLI_2583"); raw != "" {
		var args []string
		must(json.Unmarshal([]byte(raw), &args))
		runArray(args)
		return
	}
	var rows []struct {
		Name, Path, Dtype, OriginalSHA string
		Shape                          []int64
		Files                          map[string]n5File2570
		Edits                          []edit
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/2582/fixtures.json")
	must(e)
	must(json.Unmarshal(b, &rows))
	dir := "/workspace/scratch/59970b1bf780/zs-n5-native2583"
	must(os.MkdirAll(dir, 0700))
	lane, e := os.MkdirTemp(dir, "lane-")
	must(e)
	type check struct{ Path, SHA string }
	var checks []check
	for _, row := range rows {
		t.Run(row.Name, func(t *testing.T) {
			home := t.TempDir()
			s, e := OpenStore(home)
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
				if i == 0 && row.Name == "large-raw-trimmed" {
					must(s.Close())
					args := []string{"n5-write", "-store", home, "-expect", fmt.Sprint(cur), "-box", ed.Region, r.Tree, "/dataset", ed.Path}
					raw, e := json.Marshal(args)
					must(e)
					cmd := exec.Command(os.Args[0], "-test.run=^TestBacklogNativeN5Write2583$")
					cmd.Env = append(os.Environ(), "ZS_N5_WRITE_CLI_2583="+string(raw))
					reply, e := cmd.CombinedOutput()
					if e != nil {
						t.Fatal("actual native stepped CLI", e, string(reply))
					}
					must(json.NewDecoder(bytes.NewReader(reply)).Decode(&st))
					s, e = OpenStore(home)
					must(e)
					defer s.Close()
				} else {
					dt, e := parseArrayDType(json.RawMessage(fmt.Sprintf("%q", row.Dtype)))
					must(e)
					npy := append(arrayNpyHeader(dt, ed.Shape), content...)
					st, e = s.N5Write(context.Background(), r.Tree, cur, "/dataset", ed.Region, npy, true, false)
					must(e)
				}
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
					if row.Name == "large-raw-trimmed" && f.Path == "1/0/0" {
						if len(raw) < 16 || binary.BigEndian.Uint32(raw[4:8]) != 63 {
							return fmt.Errorf("existing legal trimmed edge repadded")
						}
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
	t.Logf("actual native rewritten N5 export %s count=%d", lane, len(checks))
}
func TestBacklogN5SparseFill2583(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var f struct {
		Path  string
		Files map[string]n5File2570
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/2565/fixtures.json")
	must(e)
	must(json.Unmarshal(b, &f))
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	r, e := s.FileTreeCreate()
	must(e)
	w, e := s.FileTreeOpen(r.Tree, r.Gen)
	must(e)
	n5Put2570(t, w, f.Path, "/dataset", f.Files)
	r, e = w.Commit()
	must(e)
	must(w.Close())
	st, e := s.N5Write(context.Background(), r.Tree, r.Gen, "/dataset", "0:65537:2,17:18", nil, false, true)
	must(e)
	if st.Removed != 1 || st.Written != 0 || st.Generation <= r.Gen {
		t.Fatal("sparse fill", st)
	}
	for _, q := range []string{"0,17", "32768,17"} {
		out, _, e := s.N5Read(context.Background(), r.Tree, st.Generation, "/dataset", q, false)
		must(e)
		if !bytes.Equal(out, []byte{0}) {
			t.Fatal("new fill", q, out)
		}
	}
	for _, q := range []struct {
		region string
		value  byte
	}{{"0,17", 13}, {"65536,32767", 29}} {
		out, _, e := s.N5Read(context.Background(), r.Tree, r.Gen, "/dataset", q.region, false)
		must(e)
		if !bytes.Equal(out, []byte{q.value}) {
			t.Fatal("old value", q, out)
		}
	}
	out, _, e := s.N5Read(context.Background(), r.Tree, st.Generation, "/dataset", "65536,32767", false)
	must(e)
	if !bytes.Equal(out, []byte{29}) {
		t.Fatal("unselected physical cell changed")
	}
	t.Logf("actual >2GiB sparse producer stepped zero fill removed %d selected existing block only", st.Removed)
}
func TestBacklogN5Hardlink2583(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	r, e := s.FileTreeCreate()
	must(e)
	w, e := s.FileTreeOpen(r.Tree, r.Gen)
	must(e)
	put := func(name string, b []byte) {
		must(w.MkdirAll(filepath.Dir(name), 0700))
		f, e := w.OpenFile(name, os.O_CREATE|os.O_WRONLY, 0600)
		must(e)
		n, e := f.WriteAt(b, 0)
		must(e)
		if n != len(b) {
			t.Fatal("write")
		}
		must(f.Close())
	}
	put("/dataset/attributes.json", []byte(`{"dimensions":[4],"blockSize":[2],"dataType":"uint8","compression":{"type":"raw"}}`))
	put("/dataset/0", []byte{0, 0, 0, 1, 0, 0, 0, 2, 13, 17})
	must(w.Link("/dataset/0", "/dataset/1"))
	r, e = w.Commit()
	must(e)
	must(w.Close())
	st, e := s.N5Write(context.Background(), r.Tree, r.Gen, "/dataset", "0", []byte{23}, false, false)
	must(e)
	b, _, e := s.N5Read(context.Background(), r.Tree, st.Generation, "/dataset", "", false)
	must(e)
	if !bytes.Equal(b, []byte{23, 17, 13, 17}) {
		t.Fatal("unselected hardlinked data changed", b)
	}
	b, _, e = s.N5Read(context.Background(), r.Tree, r.Gen, "/dataset", "", false)
	must(e)
	if !bytes.Equal(b, []byte{13, 17, 13, 17}) {
		t.Fatal("historical source changed", b)
	}
	rd, e := s.FileTreeOpenReader(r.Tree, st.Generation)
	must(e)
	defer rd.Close()
	a, e := rd.Stat("/dataset/0")
	must(e)
	z, e := rd.Stat("/dataset/1")
	must(e)
	if a.Ino == z.Ino || a.Nlink != 1 || z.Nlink != 1 {
		t.Fatal("independent cells not detached")
	}
}
