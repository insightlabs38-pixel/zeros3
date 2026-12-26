package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestBacklogNativeAtomicZarrTree1951(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	root := "/tmp/zs-resume/studies/1937/data"
	s, e := OpenStore(t.TempDir())
	ok(e)
	defer s.Close()
	ok(s.CreateBucket("source"))
	creds := Credentials{AccessKeyID: "LOCAL1951", SecretAccessKey: "owned-test-catalogue-only"}
	server := httptest.NewServer(NewServer(s, creds, "us-east-1"))
	defer server.Close()
	cfg := syncClientConfig{Endpoint: server.URL, Creds: creds, Region: "us-east-1"}
	load := func(name string, inline bool) (map[string][]byte, []datasetRef, int64) {
		p := filepath.Join(root, name)
		m := map[string][]byte{}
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
		var packed []byte
		cat := map[string]any{}
		var total int64
		for _, k := range slices.Sorted(maps.Keys(m)) {
			b := m[k]
			total += int64(len(b))
			if k == "zarr.json" || inline {
				cat[k] = "base64:" + base64.StdEncoding.EncodeToString(b)
				continue
			}
			cat[k] = []any{"s3://source/" + name, int64(len(packed)), int64(len(b))}
			packed = append(packed, b...)
		}
		if !inline {
			_, e := s.PutObject("source", name, packed, "application/octet-stream", nil)
			ok(e)
		}
		raw, e := json.Marshal(map[string]any{"version": 1, "refs": cat})
		ok(e)
		refs, e := datasetCatalog(raw)
		ok(e)
		return m, refs, total
	}
	before, a, asz := load("t5-zstd-base", false)
	after, b, bsz := load("t5-zstd-edit", false)
	sharded, c, csz := load("t5-shard-edit", true)
	id := newUUIDv7()
	first, e := datasetZarrTree(cfg, a, id, true, 0)
	ok(e)
	if first.Status != "committed" || first.Generation == 0 || first.Objects != len(before) || first.Bytes != asz {
		t.Fatal("create receipt", first)
	}
	check := func(tree string, gen uint64, want map[string][]byte) {
		r, e := s.FileTreeOpenReader(tree, gen)
		ok(e)
		defer r.Close()
		seen := map[string]bool{}
		ok(r.Walk("", func(x FileTreeInfo) error {
			if x.Type == fs.ModeDir {
				return nil
			}
			v, yes := want[x.Path]
			if !yes {
				return fmt.Errorf("unexpected %s", x.Path)
			}
			f, e := r.Open(x.Path)
			if e != nil {
				return e
			}
			b := make([]byte, f.Info.Size)
			n, e := f.ReadAt(b, 0)
			if n != len(b) {
				if e == nil {
					e = io.ErrUnexpectedEOF
				}
				return e
			}
			if !bytes.Equal(b, v) {
				return fmt.Errorf("wrong bytes %s", x.Path)
			}
			seen[x.Path] = true
			return nil
		}))
		if len(seen) != len(want) {
			t.Fatal("missing actual catalogue files", len(seen), len(want))
		}
	}
	check(id, first.Generation, before)
	next, e := datasetZarrTree(cfg, b, id, false, first.Generation)
	ok(e)
	if next.Generation != first.Generation+1 || next.Objects != len(after) || next.Bytes != bsz {
		t.Fatal("replacement result", next)
	}
	check(id, 0, after)
	check(id, first.Generation, before)
	var out bytes.Buffer
	ok((treeClient{cfg}).cat(id, first.Generation, "c/32/0", 0, -1, &out))
	if !bytes.Equal(out.Bytes(), before["c/32/0"]) {
		t.Fatal("old remote generation must retain omitted-fill bytes")
	}
	if e = (treeClient{cfg}).cat(id, next.Generation, "c/32/0", 0, -1, &out); e == nil {
		t.Fatal("new remote generation retains stale fill")
	}
	if _, e = datasetZarrTree(cfg, b, id, false, first.Generation); e == nil {
		t.Fatal("stale expected generation")
	}
	bad := slices.Clone(b)
	for i := range bad {
		if bad[i].url != "" {
			bad[i].n = 1 << 50
			break
		}
	}
	if _, e = datasetZarrTree(cfg, bad, id, false, next.Generation); e == nil {
		t.Fatal("out-of-range catalogue")
	}
	conflict := append(slices.Clone(b), datasetRef{key: "c", data: []byte("not a directory")})
	if _, e = datasetZarrTree(cfg, conflict, id, false, next.Generation); e == nil {
		t.Fatal("catalogue file/directory conflict")
	}
	head, e := s.FileTreeRootAt(id, 0)
	ok(e)
	if head.Gen != next.Generation {
		t.Fatal("failed operation moved head")
	}
	// Explicitly refuse replacing a tree without root Zarr metadata.
	other := newUUIDv7()
	_, e = s.FileTreeApply(other, FileTreeApplyOptions{Create: true}, func(fn func(int, *FileTreeOp) error) error {
		x := FileTreeOp{Op: "put", Path: "ordinary", Data: []byte("owned ordinary")}
		return fn(1, &x)
	})
	ok(e)
	h, e := s.FileTreeRootAt(other, 0)
	ok(e)
	if _, e = datasetZarrTree(cfg, b, other, false, h.Gen); e == nil {
		t.Fatal("arbitrary tree replacement")
	}
	// Inlines include actual large physical shard bodies; tree bulk staging path.
	large, e := datasetZarrTree(cfg, c, "new", true, 0)
	ok(e)
	if large.Objects != len(sharded) || large.Bytes != csz {
		t.Fatal("inline shard receipt")
	}
	check(large.Tree, large.Generation, sharded)
	v, e := s.Verify(true)
	ok(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	t.Logf("actual remote local loopback Zarr base=%d files/%d bytes edit=%d/%d generation%d→%d sharded inline=%d/%d; exact old/new/large, stale/missing/path guards, deep PASS", len(before), asz, len(after), bsz, first.Generation, next.Generation, len(sharded), csz)
}
