package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"testing"
)

type duckDBChanged4962 struct {
	raw  []byte
	zero int
}

func (r *duckDBChanged4962) ReadAt(p []byte, off int64) (int, error) {
	n, e := bytes.NewReader(r.raw).ReadAt(p, off)
	if off == 0 {
		r.zero++
		if r.zero >= 2 && n > 40 {
			p[40] ^= 1
		}
	}
	return n, e
}
func TestDuckDBCheckpointTree4962(t *testing.T) {
	var pairs struct {
		Rows []struct {
			Base, Target string
			SameLogical  bool
		}
	}
	var src struct {
		Rows []struct {
			Profile, File, SourceSHA string
			SourceBytes, BlockSize   int64
		}
	}
	readJSON := func(path string, v any) {
		b, e := os.ReadFile(path)
		if e != nil || json.Unmarshal(b, v) != nil {
			t.Fatal(path, e)
		}
	}
	readJSON("/tmp/zs-resume/studies/4731/out/reference.json", &pairs)
	readJSON("/tmp/zs-resume/studies/4717/out/source.json", &src)
	type item struct {
		raw []byte
		bs  uint64
		sha [32]byte
	}
	items := map[string]item{}
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	for _, x := range src.Rows {
		b, e := os.ReadFile(filepath.Join(os.Getenv("ZS4717_ROOT"), x.File))
		must(e)
		d := sha256.Sum256(b)
		if hex.EncodeToString(d[:]) != x.SourceSHA || int64(len(b)) != x.SourceBytes {
			t.Fatal("source")
		}
		items[x.Profile] = item{b, uint64(x.BlockSize), d}
	}
	ctx := context.Background()
	l := DuckDBCheckpointTreeLimits{MaxSource: 128 << 20, MaxPhysical: 512 << 20, MaxMetadata: 64 << 20, MaxBlocks: 100000, MaxSlots: 100000, MaxPhysicalPieces: 100000}
	for _, p := range pairs.Rows {
		base, target := items[p.Base], items[p.Target]
		t.Run(p.Base+"--"+p.Target, func(t *testing.T) {
			dir := t.TempDir()
			s, e := OpenStore(dir)
			must(e)
			tree := newUUIDv7()
			a, e := s.PublishDuckDBCheckpointTree(ctx, bytes.NewReader(base.raw), int64(len(base.raw)), base.sha, tree, "/db", "auto", FileTreeApplyOptions{Create: true}, l)
			must(e)
			if a.Layout != "physical" || a.AllocationBytes != base.bs || a.Applied.Root == nil {
				t.Fatal(a)
			}
			opt := FileTreeApplyOptions{Expect: a.Applied.Root.Gen, Commitment: a.Applied.Root.Commitment()}
			appliedOpt := opt
			planCalls := 0
			appliedOpt.plan = func(head *FileTreeRoot) (bool, error) {
				if head.Gen != opt.Expect || head.Commitment() != opt.Commitment {
					t.Fatal("caller plan head proof")
				}
				planCalls++
				return false, nil
			}
			b, e := s.PublishDuckDBCheckpointTree(ctx, bytes.NewReader(target.raw), int64(len(target.raw)), target.sha, tree, "/db", "auto", appliedOpt, l)
			must(e)
			if planCalls != 1 {
				t.Fatal("caller plan not preserved", planCalls)
			}
			want := "physical"
			if b.Layout != want || b.Applied.Root == nil || b.SourceSHA != target.sha {
				t.Fatal(b, want)
			}
			verify := func(root *FileTreeRoot, x item) {
				f, e := s.FileTreeOpenReader(root.Tree, root.Gen)
				must(e)
				defer f.Close()
				q, e := f.Open("/db")
				must(e)
				got := make([]byte, len(x.raw))
				n, e := q.ReadAt(got, 0)
				if n != len(got) || e != nil && e != io.EOF || !bytes.Equal(got, x.raw) {
					t.Fatal("source exact", n, e)
				}
			}
			verify(a.Applied.Root, base)
			verify(b.Applied.Root, target)
			// A changed geometry is no longer an automatic CDC switch.
			// Explicit CDC and automatic fallback under a physical-piece
			// allowance must still publish exact data; explicit physical
			// must refuse an insufficient allowance without a named root.
			if base.bs != target.bs {
				tight := l
				tight.MaxPhysicalPieces = 0
				for _, mode := range []string{"cdc", "auto"} {
					other := newUUIDv7()
					opts := l
					if mode == "auto" {
						opts = tight
					}
					c, e := s.PublishDuckDBCheckpointTree(ctx, bytes.NewReader(target.raw), int64(len(target.raw)), target.sha, other, "/db", mode, FileTreeApplyOptions{Create: true}, opts)
					must(e)
					if c.Layout != "cdc" || c.Applied.Root == nil {
						t.Fatal("CDC path", mode, c)
					}
					verify(c.Applied.Root, target)
				}
				other := newUUIDv7()
				if _, e := s.PublishDuckDBCheckpointTree(ctx, bytes.NewReader(target.raw), int64(len(target.raw)), target.sha, other, "/db", "physical", FileTreeApplyOptions{Create: true}, tight); e == nil {
					t.Fatal("explicit physical budget bypass")
				}
				if _, e := s.FileTreeRootAt(other, 0); e == nil {
					t.Fatal("failed physical created root")
				}
			}
			h, e := s.FileTreeRootAt(tree, 0)
			must(e)
			if _, e = s.PublishDuckDBCheckpointTree(ctx, bytes.NewReader(base.raw), int64(len(base.raw)), base.sha, tree, "/db", "physical", opt, l); e == nil && h.Gen != opt.Expect {
				t.Fatal("stale publication accepted")
			}
			stale, e := s.FileTreeRootAt(tree, 0)
			must(e)
			if stale.Commitment() != h.Commitment() {
				t.Fatal("stale changed root")
			}
			// Independently mutate the main header only on the staging pass. Both
			// storage paths must refuse without naming any new root.
			for _, mode := range []string{"physical", "cdc"} {
				changed := &duckDBChanged4962{raw: target.raw}
				if _, e = s.PublishDuckDBCheckpointTree(ctx, changed, int64(len(target.raw)), target.sha, tree, "/db", mode, FileTreeApplyOptions{Expect: h.Gen, Commitment: h.Commitment()}, l); e == nil {
					t.Fatal("changed source admitted", mode)
				}
				after, e := s.FileTreeRootAt(tree, 0)
				must(e)
				if after.Commitment() != h.Commitment() {
					t.Fatal("changed source publication", mode)
				}
			}
			s.sealSegments()
			must(s.Close())
			s, e = OpenStore(dir)
			must(e)
			defer s.Close()
			verify(a.Applied.Root, base)
			verify(b.Applied.Root, target)
			v, e := s.Verify(true)
			must(e)
			if !v.OK() {
				t.Fatal(v.Issues)
			}
			t.Logf("actual same geometry=%t auto=%s pieces=%d verified/staged physical=%d root=%d", base.bs == target.bs, b.Layout, b.Pieces, b.PhysicalBytes, b.Applied.Root.Gen)
		})
	}
}
