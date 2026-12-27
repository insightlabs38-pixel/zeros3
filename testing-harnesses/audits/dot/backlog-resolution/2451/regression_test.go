package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestBacklogLargeRegenerableWorkspace2451(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	revs := []int{207, 211, 215, 219, 223, 227, 231, 235}
	hashes := []string{"82d7f29757b2dc5492b6c55b2819abeffe2ba1be0f3cdee65889697540dbf2e3", "8f450045c86dc828df445e503a83873fd9c6c22e395e51cc9972c6d9e06494cd", "6438045b34f2516f57387b7673921b676fee8764e5c425d92509769e8f9b0ae7", "f8b8e0af53b5e770a3e36fe67455d721fe5b37a4791f91b03f738bf3cfb62890", "c4969c134c4d26c73f6dc06187daee2d0f1e64e7d3f632db636aa2dba31c9a84", "20b29ccd86c029b8afe8df5e6f065527837c6cc27107ceddaffd0939148b4253", "83eb56a44ba0ebf9c3165ef94bf6343ba788b9ed236b9f558603864714831a2d", "f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69"}
	gzipIt := func(b []byte) []byte {
		var out bytes.Buffer
		w, e := gzip.NewWriterLevel(&out, gzip.BestSpeed)
		must(e)
		_, e = w.Write(b)
		must(e)
		must(w.Close())
		return out.Bytes()
	}
	var sourceBytes, artifactBytes int64
	var inputs, artifacts [][]byte
	start := time.Now()
	for i, n := range revs {
		b, e := os.ReadFile(fmt.Sprintf("/tmp/zs-base%d/zeros3.go", n))
		must(e)
		if fmt.Sprintf("%x", sha256.Sum256(b)) != hashes[i] {
			t.Fatal("actual owner revision", n)
		}
		x := gzipIt(b)
		inputs = append(inputs, b)
		artifacts = append(artifacts, x)
		sourceBytes += int64(len(b))
		artifactBytes += int64(len(x))
	}
	generationWall := time.Since(start)
	if !bytes.Equal(artifacts[0], gzipIt(inputs[0])) {
		t.Fatal("deterministic producer control")
	}
	read := func(r *FileTreeReader, path string) ([]byte, error) {
		f, e := r.Open(path)
		if e != nil {
			return nil, e
		}
		return io.ReadAll(io.NewSectionReader(f, 0, f.Info.Size))
	}
	parent := t.TempDir()
	for _, selective := range []bool{false, true} {
		dir := filepath.Join(parent, fmt.Sprint(selective))
		s, e := OpenStore(dir)
		must(e)
		tree, e := s.FileTreeCreate()
		must(e)
		var side *FileTreeRoot
		if selective {
			side, e = s.FileTreeCreate()
			must(e)
		}
		apply := func(r *FileTreeRoot, ops ...FileTreeOp) *FileTreeRoot {
			x, e := s.FileTreeApply(r.Tree, FileTreeApplyOptions{Expect: r.Gen, Commitment: r.commit}, func(fn func(int, *FileTreeOp) error) error {
				for i := range ops {
					if e := fn(i+1, &ops[i]); e != nil {
						return e
					}
				}
				return nil
			})
			must(e)
			return x.Root
		}
		var gens []*FileTreeRoot
		start := time.Now()
		for i, b := range inputs {
			ops := []FileTreeOp{{Op: "put", Path: "/source.go", Data: b}}
			if selective {
				receipt := fmt.Sprintf("format=explicit-recoverable-v1\nsource=%x\nartifact=%x\nproducer=go-gzip-best-speed\n", sha256.Sum256(b), sha256.Sum256(artifacts[i]))
				ops = append(ops, FileTreeOp{Op: "put", Path: "/regeneration.receipt", Data: []byte(receipt)})
				side = apply(side, FileTreeOp{Op: "put", Path: "/artifact.gz", Data: artifacts[i]})
				_, e = s.FileTreeRetain(side.Tree, 1)
				must(e)
			} else {
				ops = append(ops, FileTreeOp{Op: "put", Path: "/artifact.gz", Data: artifacts[i]})
			}
			tree = apply(tree, ops...)
			gens = append(gens, tree)
		}
		elapsed := time.Since(start)
		s.sealSegments()
		before := s.allocatedBytes()
		must(s.Close())
		_, e = gcCollect(dir, true)
		must(e)
		s, e = OpenStore(dir)
		must(e)
		afterGC := s.allocatedBytes()
		must(s.Close())
		rep, e := repackStore(dir, repackOptions{TargetBytes: 16 << 20, MaxLivePercent: 100, Compress: true, KeepUnchanged: false, Layout: layoutLocality})
		must(e)
		if !rep.LiveSetOK {
			t.Fatal(rep.Issues)
		}
		s, e = OpenStore(dir)
		must(e)
		var regenerated int
		for i, r := range gens {
			rd, e := s.FileTreeOpenReader(r.Tree, r.Gen)
			must(e)
			b, e := read(rd, "/source.go")
			must(e)
			if !bytes.Equal(b, inputs[i]) {
				t.Fatal("source exact", i)
			}
			p, e := read(rd, "/artifact.gz")
			if selective {
				if !errors.Is(e, fs.ErrNotExist) {
					t.Fatal("omitted artifact present", i, e)
				}
				q, e := read(rd, "/regeneration.receipt")
				must(e)
				if !bytes.Contains(q, []byte(fmt.Sprintf("artifact=%x", sha256.Sum256(artifacts[i])))) {
					t.Fatal("receipt digest")
				}
				if i == 0 || i == 3 || i == 7 {
					if !bytes.Equal(gzipIt(b), artifacts[i]) {
						t.Fatal("exact regenerated artifact", i)
					}
					regenerated++
				}
			} else {
				must(e)
				if !bytes.Equal(p, artifacts[i]) {
					t.Fatal("ordinary exact artifact", i)
				}
			}
			must(rd.Close())
		}
		if selective {
			rd, e := s.FileTreeOpenReader(side.Tree, 0)
			must(e)
			b, e := read(rd, "/artifact.gz")
			must(e)
			if !bytes.Equal(b, artifacts[len(artifacts)-1]) {
				t.Fatal("latest sidecar exact")
			}
			must(rd.Close())
		}
		v, e := s.Verify(true)
		must(e)
		if !v.OK() {
			t.Fatal(v.Issues)
		}
		rr, e := s.reachabilityScan(false, nil)
		must(e)
		if !rr.OK() {
			t.Fatal(rr.Issues)
		}
		var pb int64
		for _, p := range s.packSnap().packs {
			pb += p.size
		}
		t.Logf("selective=%v full_real_revisions=%d source_logical=%d artifacts_logical=%d producer_wall=%s publication_wall=%s alloc_before_gc=%d after_gc=%d after_repack=%d pack_bytes=%d live_records=%d exact_regenerations=%d", selective, len(gens), sourceBytes, artifactBytes, generationWall, elapsed, before, afterGC, s.allocatedBytes(), pb, rr.tbl.len(), regenerated)
		must(s.Close())
		must(os.RemoveAll(dir))
	}
}
