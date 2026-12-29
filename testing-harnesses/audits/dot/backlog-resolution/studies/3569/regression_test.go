package main

import (
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

func TestBacklogNativeNARStorageBaseline3569(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	type row struct {
		Name, Source  string
		Wire, Logical int64
		WireSHA       string `json:"wire_sha"`
	}
	var panel struct{ Rows []row }
	b, e := os.ReadFile("/tmp/zs-resume/studies/3543/out/result.json")
	must(e)
	must(json.Unmarshal(b, &panel))
	refs := map[string]row{}
	for _, x := range panel.Rows {
		refs[x.Name] = x
	}
	type disk struct {
		Files, Bytes, Allocated int64
		ByTop                   map[string]int64
	}
	measure := func(dir string) disk {
		z := disk{ByTop: map[string]int64{}}
		must(filepath.WalkDir(dir, func(p string, d fs.DirEntry, e error) error {
			if e != nil {
				return e
			}
			if !d.Type().IsRegular() {
				return nil
			}
			st, e := d.Info()
			if e != nil {
				return e
			}
			z.Files++
			z.Bytes += st.Size()
			if raw, ok := st.Sys().(*syscall.Stat_t); ok {
				z.Allocated += raw.Blocks * 512
			}
			r, e := filepath.Rel(dir, p)
			if e != nil {
				return e
			}
			top := r
			for i, c := range r {
				if c == os.PathSeparator {
					top = r[:i]
					break
				}
			}
			z.ByTop[top] += st.Size()
			return nil
		}))
		return z
	}
	importTree := func(s *Store, x row) {
		tree, e := s.fileTreeNew()
		must(e)
		_, e = tree.SyncDir(x.Source, "/", FileTreeSyncOptions{Checksum: true})
		must(e)
		root, e := tree.Commit()
		must(e)
		must(tree.Close())
		r, e := s.FileTreeOpenReader(root.Tree, root.Gen)
		must(e)
		res, e := r.WriteNAR("/", io.Discard)
		must(e)
		if res.Wire != x.Wire || res.Logical != x.Logical || fmt.Sprintf("%x", res.SHA256) != x.WireSHA {
			t.Fatal("actual official NAR identity", x.Name, res)
		}
		must(r.Close())
	}
	run := func(names ...string) disk {
		dir := t.TempDir()
		s, e := OpenStore(dir)
		must(e)
		for _, name := range names {
			importTree(s, refs[name])
		}
		z, e := s.Verify(true)
		must(e)
		if !z.OK() {
			t.Fatal(z.Issues)
		}
		must(s.Close())
		return measure(dir)
	}
	empty := run()
	original := run("original")
	holdout := run("holdout")
	shared := run("original", "holdout")
	result := struct{ Empty, Original, Holdout, Shared disk }{empty, original, holdout, shared}
	raw, e := json.Marshal(result)
	must(e)
	t.Logf("actual exact native regular-file store accounting %s", raw)
	t.Logf("native shared marginal vs independent store regular-file bytes=%d vs %d, allocated=%d vs %d", shared.Bytes-empty.Bytes, original.Bytes+holdout.Bytes-2*empty.Bytes, shared.Allocated-empty.Allocated, original.Allocated+holdout.Allocated-2*empty.Allocated)
}
