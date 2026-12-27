package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestBacklogActualFileTreeForkScale2418(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != "f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69" {
		t.Fatal("owner")
	}
	dir := t.TempDir()
	baseDir := filepath.Join(dir, "base")
	s, e := OpenStore(baseDir)
	must(e)
	defer func() { s.Close() }()
	name := func(i int) string { return fmt.Sprintf("/dir%02d/file%03d", i/16, i) }
	content := func(i int) []byte { at := (i * 11939) % (len(raw) - 16384); return raw[at : at+16384] }
	create := func(store *Store) *FileTreeRoot {
		r, e := store.FileTreeCreate()
		must(e)
		w, e := store.FileTreeOpen(r.Tree, r.Gen)
		must(e)
		for i := range 8 {
			must(w.Mkdir(fmt.Sprintf("/dir%02d", i), 0755))
		}
		for i := range 128 {
			f, e := w.OpenFile(name(i), os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0644)
			must(e)
			p := content(i)
			n, e := f.WriteAt(p, 0)
			must(e)
			if n != len(p) {
				t.Fatal("source write")
			}
			must(f.Close())
		}
		r, e = w.Commit()
		must(e)
		must(w.Close())
		if r.Counts.Files != 128 || r.Counts.Bytes != 128*16384 {
			t.Fatal("actual base geometry", r.Counts)
		}
		return r
	}
	source := create(s)
	s.sealSegments()
	must(s.Close())
	controlDir := filepath.Join(dir, "control")
	must(os.CopyFS(controlDir, os.DirFS(baseDir)))
	read := func(store *Store, r *FileTreeRoot, index int, want []byte) {
		rd, e := store.FileTreeOpenReader(r.Tree, r.Gen)
		must(e)
		defer rd.Close()
		if rd.Root().commit != r.commit {
			t.Fatal("root identity")
		}
		f, e := rd.Open(name(index))
		must(e)
		p := make([]byte, len(want))
		n, e := f.ReadAt(p, 0)
		must(e)
		if n != len(p) || !bytes.Equal(p, want) {
			t.Fatal("exact root read", r.Tree, index)
		}
	}
	inventory := func(st *Store) (int, int, int64) {
		rr, e := st.reachabilityScan(false, nil)
		must(e)
		if !rr.OK() {
			t.Fatal(rr.Issues)
		}
		ids, e := st.FileTrees()
		must(e)
		return len(ids), rr.tbl.len(), st.allocatedBytes()
	}
	ctrl, e := OpenStore(controlDir)
	must(e)
	r0, k0, a0 := inventory(ctrl)
	start := time.Now()
	var materialized []*FileTreeRoot
	for range 64 {
		materialized = append(materialized, create(ctrl))
	}
	dt := time.Since(start)
	ctrl.sealSegments()
	r1, k1, a1 := inventory(ctrl)
	for _, r := range []*FileTreeRoot{materialized[0], materialized[63]} {
		read(ctrl, r, 17, content(17))
	}
	v, e := ctrl.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	must(ctrl.Close())
	t.Logf("ordinary_materialized=64 logical_ingest=%d roots=%d→%d unique_records=%d→%d allocated=%d→%d wall=%s", 64*128*16384, r0, r1, k0, k1, a0, a1, dt)
	s, e = OpenStore(baseDir)
	must(e)
	r0, k0, a0 = inventory(s)
	forks := make([]*FileTreeRoot, 0, 2048)
	for _, bound := range []int{64, 512, 2048} {
		start := time.Now()
		prior := len(forks)
		for len(forks) < bound {
			r, e := s.FileTreeFork(source.Tree, source.Gen)
			must(e)
			if !r.sameMap(source) || r.Origin != source.commit || r.Tree == source.Tree || r.Gen != 1 {
				t.Fatal("native exact shared map")
			}
			forks = append(forks, r)
		}
		elapsed := time.Since(start)
		roots, records, alloc := inventory(s)
		if roots != r0+bound || records != k0 {
			t.Fatal("actual root-only fanout", roots, records, k0)
		}
		t.Logf("forks=%d added=%d unique_records=%d root_ids=%d allocated_delta=%d logical_shared_bytes=%d wall=%s", bound, bound-prior, records, roots, alloc-a0, int64(bound)*source.Counts.Bytes, elapsed)
	}
	edited := map[int]*FileTreeRoot{}
	var editedBytes int64
	start = time.Now()
	for i := 0; i < len(forks); i += 16 {
		old := forks[i]
		w, e := s.FileTreeOpen(old.Tree, old.Gen)
		must(e)
		f, e := w.OpenFile(name(i%128), os.O_WRONLY, 0644)
		must(e)
		at := (i * 8191) % (len(raw) - 4096)
		p := raw[at : at+4096]
		n, e := f.WriteAt(p, 4096)
		must(e)
		if n != len(p) {
			t.Fatal("edit")
		}
		must(f.Close())
		r, e := w.Commit()
		must(e)
		must(w.Close())
		if r.Parent != old.commit || r.Tree != old.Tree {
			t.Fatal("edited lineage")
		}
		edited[i] = r
		editedBytes += int64(n)
		if i < 64 || i >= 1984 {
			want := bytes.Clone(content(i % 128))
			copy(want[4096:], p)
			read(s, r, i%128, want)
			read(s, old, i%128, content(i%128))
			read(s, source, i%128, content(i%128))
		}
	}
	s.sealSegments()
	r2, k2, a2 := inventory(s)
	t.Logf("edited_forks=%d actual_payload_written=%d roots=%d unique_records=%d allocated=%d duration=%s", len(edited), editedBytes, r2, k2, a2, time.Since(start))
	start = time.Now()
	deleted := 0
	for i := 1; i < 1024; i += 2 {
		must(s.FileTreeDelete(forks[i].Tree))
		deleted++
	}
	r3, k3, a3 := inventory(s)
	if r3 != r2-deleted {
		t.Fatal("exact retirement", r3, r2, deleted)
	}
	t.Logf("retired_unmodified=%d roots=%d unique_records=%d allocated=%d wall=%s", deleted, r3, k3, a3, time.Since(start))
	v, e = s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	must(s.Close())
	_, e = gcCollect(baseDir, true)
	must(e)
	s, e = OpenStore(baseDir)
	must(e)
	read(s, source, 17, content(17))
	read(s, forks[2047], 17, content(17))
	for _, i := range []int{0, 2032} {
		r := edited[i]
		at := (i * 8191) % (len(raw) - 4096)
		want := bytes.Clone(content(i % 128))
		copy(want[4096:], raw[at:at+4096])
		read(s, r, i%128, want)
	}
	v, e = s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	r4, k4, a4 := inventory(s)
	if r4 != r3 || k4 != k3 {
		t.Fatal("exact live closure after GC")
	}
	t.Logf("final roots=%d unique_records=%d allocation=%d", r4, k4, a4)
}
