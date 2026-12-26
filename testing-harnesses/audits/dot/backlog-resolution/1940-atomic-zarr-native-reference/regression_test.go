package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestBacklogReferenceAtomicZarr1940(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	root := "/tmp/zs-resume/studies/1937/data"
	load := func(name string) map[string][]byte {
		m := map[string][]byte{}
		p := filepath.Join(root, name)
		ok(filepath.WalkDir(p, func(f string, x fs.DirEntry, e error) error {
			if e != nil {
				return e
			}
			if x.IsDir() {
				return nil
			}
			rel, e := filepath.Rel(p, f)
			if e != nil {
				return e
			}
			b, e := os.ReadFile(f)
			if e != nil {
				return e
			}
			m[filepath.ToSlash(rel)] = b
			return nil
		}))
		return m
	}
	old, newer := load("t5-zstd-base"), load("t5-zstd-edit")
	if len(old) != 127 || len(newer) != 126 {
		t.Fatalf("actual physical fixtures %d/%d", len(old), len(newer))
	}
	s, e := OpenStore(t.TempDir())
	ok(e)
	defer s.Close()
	ok(s.CreateBucket("inputs"))
	ok(s.CreateBucket("ordinary"))
	for _, name := range slices.Sorted(maps.Keys(old)) {
		_, e := s.PutObject("inputs", "v1/"+name, old[name], "application/octet-stream", nil)
		ok(e)
		_, e = s.PutObject("ordinary", name, old[name], "application/octet-stream", nil)
		ok(e)
	}
	for _, name := range slices.Sorted(maps.Keys(newer)) {
		_, e := s.PutObject("inputs", "v2/"+name, newer[name], "application/octet-stream", nil)
		ok(e)
	}
	// Same ordinary per-key publication order used by datasetZarr (metadata last),
	// on owned native scratch; don't claim a live server/CLI was invoked.
	var changed, removed []string
	for k, v := range newer {
		if !bytes.Equal(v, old[k]) {
			changed = append(changed, k)
		}
	}
	slices.Sort(changed)
	for k := range old {
		if _, yes := newer[k]; !yes {
			removed = append(removed, k)
		}
	}
	slices.Sort(removed)
	if len(changed) != 2 || len(removed) != 1 {
		t.Fatal("expected controlled changes", changed, removed)
	}
	ordinary := func() map[string][]byte {
		m := map[string][]byte{}
		for k := range old {
			_, man, e := s.HeadObject("ordinary", k)
			if e != nil {
				t.Fatal(e)
			}
			b, e := s.manifestBytes(man)
			ok(e)
			m[k] = b
		}
		return m
	}
	equal := func(a, b map[string][]byte) bool {
		if len(a) != len(b) {
			return false
		}
		for k, v := range a {
			if q, yes := b[k]; !yes || !bytes.Equal(v, q) {
				return false
			}
		}
		return true
	}
	_, e = s.PutObject("ordinary", changed[0], newer[changed[0]], "application/octet-stream", nil)
	ok(e)
	if m := ordinary(); equal(m, old) || equal(m, newer) {
		t.Fatal("ordinary intermediate should be neither exact generation")
	}
	_, e = s.PutObject("ordinary", changed[1], newer[changed[1]], "application/octet-stream", nil)
	ok(e)
	// Metadata unchanged but even writing it last does not remove old omitted
	// fill chunk in ordinary catalog materialization.
	_, e = s.PutObject("ordinary", "zarr.json", newer["zarr.json"], "application/json", nil)
	ok(e)
	if m := ordinary(); equal(m, newer) || !bytes.Equal(m[removed[0]], old[removed[0]]) {
		t.Fatal("expected stale omitted fill object")
	}
	id := newUUIDv7()
	commit := func(ops []FileTreeOp, opt FileTreeApplyOptions) (FileTreeApplied, error) {
		return s.FileTreeApply(id, opt, func(fn func(n int, op *FileTreeOp) error) error {
			for i := range ops {
				if e := fn(i+1, &ops[i]); e != nil {
					return e
				}
			}
			return nil
		})
	}
	compose := func(v, k string, data []byte) FileTreeOp {
		return FileTreeOp{Op: "compose", Path: k, All: true, From: &ComposeSource{Bucket: "inputs", Key: v + "/" + k}, SHA256: fmt.Sprintf("%x", sha256.Sum256(data))}
	}
	var ops []FileTreeOp
	dirs := map[string]bool{}
	for _, k := range slices.Sorted(maps.Keys(old)) {
		p := filepath.ToSlash(filepath.Dir(k))
		if p != "." && !dirs[p] {
			dirs[p] = true
			ops = append(ops, FileTreeOp{Op: "mkdir", Path: p, All: true})
		}
		ops = append(ops, compose("v1", k, old[k]))
	}
	a, e := commit(ops, FileTreeApplyOptions{Create: true})
	ok(e)
	read := func(r *FileTreeReader) map[string][]byte {
		m := map[string][]byte{}
		ok(r.Walk("", func(x FileTreeInfo) error {
			if x.Type == fs.ModeDir {
				return nil
			}
			if x.Type != 0 {
				return fmt.Errorf("not regular")
			}
			f, e := r.Open(x.Path)
			if e != nil {
				return e
			}
			v := make([]byte, f.Info.Size)
			n, e := f.ReadAt(v, 0)
			if n != len(v) {
				if e == nil {
					e = io.ErrUnexpectedEOF
				}
				return e
			}
			m[x.Path] = v
			return nil
		}))
		return m
	}
	pinned, e := s.FileTreeOpenReader(id, a.Root.Gen)
	ok(e)
	defer pinned.Close()
	if !equal(read(pinned), old) {
		t.Fatal("first exact generation")
	}
	var update []FileTreeOp
	for _, k := range changed {
		update = append(update, compose("v2", k, newer[k]))
	}
	for _, k := range removed {
		update = append(update, FileTreeOp{Op: "remove", Path: k})
	}
	bad := append(slices.Clone(update), FileTreeOp{Op: "invalid-local-fixture", Path: "zarr.json"})
	if _, e = commit(bad, FileTreeApplyOptions{Expect: a.Root.Gen, Commitment: a.Root.commit}); e == nil {
		t.Fatal("invalid update should refuse")
	}
	live, e := s.FileTreeOpenReader(id, 0)
	ok(e)
	if live.Root().Gen != a.Root.Gen || !equal(read(live), old) {
		t.Fatal("failed batch changed head")
	}
	live.Close()
	hits := 0
	previous := testHook
	defer func() { testHook = previous }()
	testHook = func(point string) {
		if point != hookTreeApplied {
			return
		}
		hits++
		r, e := s.FileTreeOpenReader(id, 0)
		ok(e)
		defer r.Close()
		if r.Root().Gen != a.Root.Gen || !equal(read(r), old) {
			t.Fatal("prepublication observed mixed state")
		}
	}
	b, e := commit(update, FileTreeApplyOptions{Expect: a.Root.Gen, Commitment: a.Root.commit})
	testHook = previous
	ok(e)
	if hits != 1 || b.Root.Gen != a.Root.Gen+1 {
		t.Fatal("publication boundary", hits)
	}
	if !equal(read(pinned), old) {
		t.Fatal("pinned old reader changed")
	}
	live, e = s.FileTreeOpenReader(id, 0)
	ok(e)
	if !equal(read(live), newer) {
		t.Fatal("new whole generation mismatch")
	}
	live.Close()
	if _, e = commit(update, FileTreeApplyOptions{Expect: a.Root.Gen, Commitment: a.Root.commit}); e == nil {
		t.Fatal("old expected generation accepted")
	}
	pinned.Close()
	ok(s.Close())
	s, e = OpenStore(s.root)
	ok(e)
	defer s.Close()
	for gen, want := range map[uint64]map[string][]byte{a.Root.Gen: old, b.Root.Gen: newer} {
		r, e := s.FileTreeOpenReader(id, gen)
		ok(e)
		if !equal(read(r), want) {
			t.Fatal("reopen exact")
		}
		r.Close()
	}
	v, e := s.Verify(true)
	ok(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	t.Logf("actual Zarr v3 physical files %d→%d changed=%d absent=%d native generation%d→%d, ordinary observed mixed+stale, native abort/prepublish/pinned/reopen exact", len(old), len(newer), len(changed), len(removed), a.Root.Gen, b.Root.Gen)
}
