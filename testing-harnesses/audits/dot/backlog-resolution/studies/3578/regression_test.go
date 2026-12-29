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
	"time"
)

func TestBacklogNativeGoNARLineage3578(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	type statRow struct {
		Raw     int64
		RawSHA  string `json:"raw_sha"`
		Logical int64
	}
	var input struct {
		Sources  map[string]string
		Baseline map[string]statRow
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/3572/out/result.json")
	must(e)
	must(json.Unmarshal(b, &input))
	dir := t.TempDir()
	s, e := OpenStore(dir)
	must(e)
	type disk struct {
		Files, Logical, Allocated int64
		ByTop                     map[string]int64
	}
	measure := func() disk {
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
			z.Logical += st.Size()
			if a, ok := st.Sys().(*syscall.Stat_t); ok {
				z.Allocated += a.Blocks * 512
			}
			rp, e := filepath.Rel(dir, p)
			if e != nil {
				return e
			}
			top := rp
			for i, c := range rp {
				if c == os.PathSeparator {
					top = rp[:i]
					break
				}
			}
			z.ByTop[top] += st.Size()
			return nil
		}))
		return z
	}
	empty := measure()
	order := []string{"go1.26.0-source-release", "go1.27.0-installed-source"}
	write := func(w *FileTree, name string) (*FileTreeRoot, FileTreeSyncResult, time.Duration) {
		begin := time.Now()
		x, e := w.SyncDir(input.Sources[name], "/", FileTreeSyncOptions{Checksum: true})
		must(e)
		r, e := w.Commit()
		must(e)
		must(w.Close())
		return r, x, time.Since(begin)
	}
	verify := func(root *FileTreeRoot, name string) {
		r, e := s.FileTreeOpenReader(root.Tree, root.Gen)
		must(e)
		z, e := r.WriteNAR("/", io.Discard)
		must(e)
		must(r.Close())
		x := input.Baseline[name]
		if z.Wire != x.Raw || z.Logical != x.Logical || fmt.Sprintf("%x", z.SHA256) != x.RawSHA {
			t.Fatal(name, z, x)
		}
	}
	w, e := s.fileTreeNew()
	must(e)
	old, sync0, d0 := write(w, order[0])
	verify(old, order[0])
	oldSize := measure()
	w, e = s.FileTreeOpen(old.Tree, old.Gen)
	must(e)
	cur, sync1, d1 := write(w, order[1])
	if cur.Gen <= old.Gen || cur.Tree != old.Tree {
		t.Fatal("generational identity")
	}
	verify(cur, order[1])
	verify(old, order[0])
	newSize := measure()
	begin := time.Now()
	from := TransactionFrom{ID: old.Tree, Generation: old.Gen}
	to := TransactionFrom{ID: cur.Tree, Generation: cur.Gen}
	diff, e := s.FileTreeDiff(from, to, false, 30000)
	must(e)
	if diff.Status != "changed" || diff.Added+diff.Removed+diff.Changed == 0 || diff.More {
		t.Fatal("native diff", diff.Status, diff.More)
	}
	diffdur := time.Since(begin)
	eq, e := s.FileTreeDiff(to, to, false, 30000)
	must(e)
	if eq.Status != "equal" || len(eq.Changes) != 0 {
		t.Fatal("native same-generation diff")
	}
	z, e := s.Verify(true)
	must(e)
	if !z.OK() {
		t.Fatal(z.Issues)
	}
	must(s.Close())
	s, e = OpenStore(dir)
	must(e)
	verify(old, order[0])
	verify(cur, order[1])
	again, e := s.FileTreeDiff(from, to, false, 30000)
	must(e)
	a, e := json.Marshal(diff)
	must(e)
	b, e = json.Marshal(again)
	must(e)
	if string(a) != string(b) {
		t.Fatal("reopened exact diff")
	}
	must(s.Close())
	final := measure()
	row := struct {
		Empty, Old, New, Closed                  disk
		Sync0, Sync1                             FileTreeSyncResult
		Init, Update, Diff                       string
		Added, Removed, Changed, Renamed, Differ int64
		Listed                                   int
	}{empty, oldSize, newSize, final, sync0, sync1, d0.String(), d1.String(), diffdur.String(), diff.Added, diff.Removed, diff.Changed, diff.Renamed, diff.Differ, len(diff.Changes)}
	r, e := json.Marshal(row)
	must(e)
	t.Logf("actual two exact Go NAR source generations %s", r)
}
