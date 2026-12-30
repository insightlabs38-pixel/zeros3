package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"os"
	"path/filepath"
	"sync"
	"syscall"
	"testing"
	"time"
)

func TestBacklogNativeMeshoptRecipeView4163(t *testing.T) {
	ctx := context.Background()
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var m []struct {
		Name, Wire, Decoded, WireSHA, DecodedSHA string
		WireBytes, DecodedBytes, Count           int64
		Stride                                   int
	}
	a, e := os.ReadFile("/tmp/zs-resume/studies/4158/out/fixture-manifest.json")
	must(e)
	must(json.Unmarshal(a, &m))
	var ref struct {
		Rows []struct{ Name, RecipeSHA string }
	}
	a, e = os.ReadFile("/tmp/zs-resume/studies/4159/out/result.json")
	must(e)
	must(json.Unmarshal(a, &ref))
	expect := map[string]string{}
	for _, r := range ref.Rows {
		expect[r.Name] = r.RecipeSHA
	}
	type item struct {
		wire, plain []byte
		name        string
		wh, ph      [32]byte
		count       int64
		stride      int
	}
	var items []item
	seen := map[string]bool{}
	for _, r := range m {
		if seen[r.WireSHA] {
			continue
		}
		seen[r.WireSHA] = true
		w, e := os.ReadFile(filepath.Join(os.Getenv("ZS4158_FIXTURES"), r.Wire))
		must(e)
		p, e := os.ReadFile(filepath.Join(os.Getenv("ZS4158_FIXTURES"), r.Decoded))
		must(e)
		wh, ph := sha256.Sum256(w), sha256.Sum256(p)
		if fmt.Sprintf("%x", wh) != r.WireSHA || fmt.Sprintf("%x", ph) != r.DecodedSHA {
			t.Fatal("actual source")
		}
		items = append(items, item{w, p, r.Name, wh, ph, r.Count, r.Stride})
	}
	if len(items) != 40 {
		t.Fatal("actual distinct wires")
	}
	l := MeshoptRecipeViewLimits{Recipe: MeshoptAttributeRecipeLimits{WireBytes: 4 << 20, PlainBytes: 8 << 20, RecipeBytes: 4 << 20}, Blocks: 100000}
	alloc := func(dir string) int64 {
		var n int64
		must(filepath.Walk(dir, func(_ string, f os.FileInfo, e error) error {
			if e != nil {
				return e
			}
			if x, ok := f.Sys().(*syscall.Stat_t); ok {
				n += x.Blocks * 512
			}
			return nil
		}))
		return n
	}
	for _, encoded := range []bool{false, true} {
		dir := t.TempDir()
		s, e := OpenStore(dir)
		must(e)
		w, e := s.fileTreeNew()
		must(e)
		put := func(path string, b []byte) { op := FileTreeOp{Op: "put", Path: path, Data: b}; must(w.Apply(&op)) }
		plainPath := func(p item) string { return fmt.Sprintf("/plain-%x", p.ph) }
		wirePath := func(p item) string { return fmt.Sprintf("/wire-%x", p.wh) }
		seen := map[[32]byte]bool{}
		receipts := map[[32]byte][32]byte{}
		recipeBytes := 0
		started := time.Now()
		for _, q := range items {
			if !seen[q.ph] {
				put(plainPath(q), q.plain)
				seen[q.ph] = true
			}
			if encoded {
				r, e := EncodeExactMeshoptAttributeRecipe(ctx, bytes.NewReader(q.wire), int64(len(q.wire)), bytes.NewReader(q.plain), q.count, q.stride, q.wh, q.ph, l.Recipe)
				must(e)
				if fmt.Sprintf("%x", sha256.Sum256(r)) != expect[q.name] {
					t.Fatal("independent recipe identity")
				}
				receipts[q.wh] = sha256.Sum256(r)
				recipeBytes += len(r)
				put(wirePath(q), r)
			} else {
				put(wirePath(q), q.wire)
			}
		}
		if len(seen) != 26 {
			t.Fatal("actual semantic dictionary")
		}
		root, e := w.Commit()
		must(e)
		must(w.Close())
		publishNS := time.Since(started).Nanoseconds()
		s.sealSegments()
		must(s.Close())
		disk := alloc(dir)
		s, e = OpenStore(dir)
		must(e)
		started = time.Now()
		queries := 0
		rng := rand.New(rand.NewSource(4163))
		largeTest := false
		for _, q := range items {
			var rr io.ReaderAt
			var closer io.Closer
			var v *MeshoptRecipeSourceView
			if encoded {
				v, e = s.FileTreeOpenMeshoptRecipeSource(ctx, root.Tree, root.Gen, wirePath(q), plainPath(q), root.Commitment(), receipts[q.wh], q.wh, q.ph, int64(len(q.wire)), int64(len(q.plain)), l)
				must(e)
				rr = v
				closer = v
			} else {
				rd, e := s.FileTreeOpenReader(root.Tree, root.Gen)
				must(e)
				f, e := rd.Open(wirePath(q))
				must(e)
				rr = f
				closer = rd
			}
			h := sha256.New()
			n, e := io.Copy(h, io.NewSectionReader(rr, 0, int64(len(q.wire))))
			must(e)
			if n != int64(len(q.wire)) || !bytes.Equal(h.Sum(nil), q.wh[:]) {
				t.Fatal("whole wire exact")
			}
			for i := 0; i < 64; i++ {
				off := rng.Intn(len(q.wire))
				if i == 0 {
					off = 0
				} else if i == 1 {
					off = len(q.wire) - 1
				} else if v != nil && i-2 < len(v.points) {
					off = max(0, int(v.points[i-2].wire)-3)
				}
				size := min(len(q.wire)-off, []int{1, 7, 4096, 16384}[rng.Intn(4)])
				b := make([]byte, size)
				n, e := rr.ReadAt(b, int64(off))
				if n != size || e != nil || !bytes.Equal(b, q.wire[off:off+size]) {
					t.Fatal("exact range", q.name, off, size, n, e)
				}
				queries++
			}
			if encoded && !largeTest && len(q.wire) > 65536 {
				largeTest = true
				var wg sync.WaitGroup
				for i := 0; i < 8; i++ {
					wg.Add(1)
					go func(i int) {
						defer wg.Done()
						off := len(q.wire) * i / 8
						n := min(4096, len(q.wire)-off)
						p := make([]byte, n)
						k, e := v.ReadAt(p, int64(off))
						if e != nil || k != n || !bytes.Equal(p, q.wire[off:off+n]) {
							t.Error("concurrent selected")
						}
					}(i)
				}
				wg.Wait()
				bad := q.wh
				bad[0] ^= 1
				if x, e := s.FileTreeOpenMeshoptRecipeSource(ctx, root.Tree, root.Gen, wirePath(q), plainPath(q), root.Commitment(), receipts[q.wh], bad, q.ph, int64(len(q.wire)), int64(len(q.plain)), l); e == nil {
					x.Close()
					t.Fatal("wrong original identity")
				}
				c, cancel := context.WithCancel(ctx)
				cancel()
				if _, e := v.ReadAtContext(c, make([]byte, 1), 0); e == nil {
					t.Fatal("cancel selected")
				}
				w, e := s.FileTreeOpen(root.Tree, root.Gen)
				must(e)
				op := FileTreeOp{Op: "put", Path: plainPath(q), Data: []byte("new generation")}
				must(w.Apply(&op))
				_, e = w.Commit()
				must(e)
				must(w.Close())
				p := make([]byte, 4096)
				n, e := v.ReadAt(p, 0)
				must(e)
				if n != 4096 || !bytes.Equal(p, q.wire[:4096]) {
					t.Fatal("old semantic source")
				}
			}
			must(closer.Close())
			if encoded {
				if _, e := v.ReadAt(make([]byte, 1), 0); e == nil {
					t.Fatal("closed read")
				}
			}
		}
		queryNS := time.Since(started).Nanoseconds()
		z, e := s.Verify(true)
		must(e)
		if !z.OK() {
			t.Fatal(z.Issues)
		}
		must(s.Close())
		t.Logf("actual encodedRecipe=%t originalWires=%d existingSemanticSources=%d recipeBytes=%d nativeAllocated=%d publishNS=%d fullAndSelectedNS=%d selected=%d", encoded, len(items), len(seen), recipeBytes, disk, publishNS, queryNS, queries)
	}
}
