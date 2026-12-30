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
	"reflect"
	"sync"
	"syscall"
	"testing"
	"time"
)

func TestBacklogNativeMeshoptWireBatch4210(t *testing.T) {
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
	for _, encoded := range []bool{true} {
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
			var ranges []MeshoptWireRange
			var oldBytes int64
			oldBlocks := 0
			stamp := time.Now()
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
				ranges = append(ranges, MeshoptWireRange{int64(off), int64(size)})
				lo, hi := max(int64(1), int64(off)), min(v.bodyEnd, int64(off+size))
				for j, p := range v.points {
					end := v.bodyEnd
					if j+1 < len(v.points) {
						end = v.points[j+1].wire
					}
					if lo < hi && p.wire < hi && end > lo {
						n := min(int64(v.rows), v.count-p.element) * int64(v.stride)
						if p.element > 0 {
							n += int64(v.stride)
						}
						oldBlocks++
						oldBytes += n
					}
				}
			}
			oldNS := time.Since(stamp).Nanoseconds()
			// Include zero at exact EOF and repeated range. The two original duplicates
			// have independent return storage, and their aggregate output is charged.
			ranges = append(ranges, MeshoptWireRange{int64(len(q.wire)), 0})
			var outSize int64
			for _, x := range ranges {
				outSize += x.Size
			}
			lim := MeshoptWireBatchLimits{Ranges: len(ranges), Fragments: max(1, oldBlocks), PlainBytes: oldBytes, OutputBytes: outSize}
			stamp = time.Now()
			out, st, e := v.ReadRanges(ctx, ranges, lim)
			must(e)
			batchNS := time.Since(stamp).Nanoseconds()
			if len(out) != len(ranges) || st.PlainBytes > oldBytes || st.Blocks > oldBlocks || st.Fragments != oldBlocks || st.OutputBytes != outSize {
				t.Fatal("batch stats")
			}
			for j, x := range ranges {
				if !bytes.Equal(out[j], q.wire[x.Offset:x.Offset+x.Size]) {
					t.Fatal("exact caller order", j)
				}
			}
			// All exact caps permit, insufficient independent caps fail atomically.
			exact := MeshoptWireBatchLimits{len(ranges), max(1, st.Fragments), st.PlainBytes, st.OutputBytes}
			b2, st2, e := v.ReadRanges(ctx, ranges, exact)
			must(e)
			if st2 != st || !reflect.DeepEqual(out, b2) {
				t.Fatal("exact caps")
			}
			bads := []MeshoptWireBatchLimits{{exact.Ranges - 1, exact.Fragments, exact.PlainBytes, exact.OutputBytes}, {exact.Ranges, exact.Fragments, exact.PlainBytes, exact.OutputBytes - 1}}
			if st.PlainBytes > 0 {
				bad := exact
				bad.PlainBytes--
				bads = append(bads, bad)
			}
			if st.Fragments > 1 {
				bad := exact
				bad.Fragments--
				bads = append(bads, bad)
			}
			for _, bad := range bads {
				x, z, e := v.ReadRanges(ctx, ranges, bad)
				if e == nil || x != nil || z != (MeshoptWireBatchStats{}) {
					t.Fatal("under cap")
				}
			}
			for _, bad := range [][]MeshoptWireRange{{{0, 1}, {-1, 1}}, {{0, 1}, {int64(len(q.wire)), 1}}} {
				x, z, e := v.ReadRanges(ctx, bad, exact)
				if e == nil || x != nil || z != (MeshoptWireBatchStats{}) {
					t.Fatal("invalid range partial")
				}
			}
			x, z, e := v.ReadRanges(ctx, []MeshoptWireRange{{0, 1}, {0, 1}}, MeshoptWireBatchLimits{2, 1, 0, 2})
			must(e)
			x[0][0] ^= 1
			if x[1][0] != q.wire[0] || z.OutputBytes != 2 || z.Blocks != 0 {
				t.Fatal("duplicate alias/header")
			}
			c, cancel := context.WithCancel(ctx)
			cancel()
			x, z, e = v.ReadRanges(c, ranges, exact)
			if e == nil || x != nil || z != (MeshoptWireBatchStats{}) {
				t.Fatal("cancel batch")
			}
			t.Logf("actual %s rangeBlocks=%d->%d plaintext=%d->%d originalNS=%d batchNS=%d", q.name, oldBlocks, st.Blocks, oldBytes, st.PlainBytes, oldNS, batchNS)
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
