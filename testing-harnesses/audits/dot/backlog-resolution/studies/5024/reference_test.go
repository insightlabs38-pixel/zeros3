package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"
)

// Test-only compact builder. A publication policy has not been chosen.
// Every input block is checked by the incumbent reader. Root and all logical
// page fields remain unchanged; only the physical item/range mapping changes.
func compactIntervalReference4968(t *testing.T, s *Store, tree string, limit int64, encode bool) (uint64, int, int, int64) {
	t.Helper()
	g, e := s.ivOpen(tree, 0)
	if e != nil {
		t.Fatal(e)
	}
	defer g.close()
	h := g.head
	h.Pages = slices.Clone(h.Pages)
	h.Items = nil
	// Keep the source in the receipt for provenance, but do not bind the new
	// physical items to an external mutable source. All compose ranges are
	// generation and commitment pinned.
	commit := hex.EncodeToString(g.root.commit[:])
	sources := make([]ComposeSource, len(g.head.Items))
	for i, item := range g.head.Items {
		sources[i] = ComposeSource{Tree: tree, Generation: g.root.Gen, Commitment: commit, Path: item.Path}
	}
	var ops []FileTreeOp
	var blocks []*IntervalsBlock
	blocks = append(blocks, &h.Header)
	for i := range h.Pages {
		blocks = append(blocks, &h.Pages[i].IntervalsBlock)
	}
	blocks = append(blocks, &h.Trailer)
	var group []*IntervalsBlock
	var groupBytes int64
	var rangeCount int
	old := map[string]bool{}
	for _, x := range g.head.Items {
		old[x.Path] = true
	}
	seen := map[string]int{}
	flush := func() {
		if len(group) == 0 {
			return
		}
		hash := sha256.New()
		var merged []IntervalsRun
		var data []byte
		for _, block := range group {
			b, e := g.read(block)
			if e != nil {
				t.Fatal(e)
			}
			hash.Write(b)
			if encode {
				data = append(data, b...)
			}
			for _, r := range block.Runs {
				merged = ivAppend(merged, r)
			}
		}
		id := hex.EncodeToString(hash.Sum(nil))
		path := ivData + id
		item, ok := seen[path]
		if !ok {
			item = len(h.Items)
			seen[path] = item
			h.Items = append(h.Items, IntervalsItem{Path: path, SHA256: id, Size: groupBytes})
			if !old[path] {
				if encode {
					ops = append(ops, FileTreeOp{Op: "put", Path: path, Data: data})
				} else {
					rr := make([]RootRange, 0, len(merged))
					for _, r := range merged {
						n := r[2]
						rr = append(rr, RootRange{From: &sources[r[0]], Offset: r[1], Length: &n})
					}
					ops = append(ops, FileTreeOp{Op: "compose", Path: path, Ranges: rr, All: true, SHA256: id})
					rangeCount += len(rr)
				}
			}
		} else if h.Items[item].Size != groupBytes {
			t.Fatal("hash length mismatch")
		}
		var at int64
		for _, block := range group {
			block.Runs = []IntervalsRun{{int64(item), at, block.Bytes}}
			at += block.Bytes
		}
		if at != groupBytes {
			t.Fatal("group geometry")
		}
		group = nil
		groupBytes = 0
	}
	for _, block := range blocks {
		if block.Bytes == 0 {
			block.Runs = nil
			continue
		}
		if len(group) > 0 && groupBytes+block.Bytes > limit {
			flush()
		}
		group = append(group, block)
		groupBytes += block.Bytes
	}
	flush()
	if h.Root != ivRoot(&h) {
		t.Fatal("root changed before publication")
	}
	if e := h.check(); e != nil {
		t.Fatal(e)
	}
	for path := range old {
		if _, ok := seen[path]; !ok {
			ops = append(ops, FileTreeOp{Op: "remove", Path: path})
		}
	}
	head, e := json.Marshal(&h)
	if e != nil {
		t.Fatal(e)
	}
	ops = append(ops, FileTreeOp{Op: "put", Path: ivHead, Data: append(head, '\n')})
	r, e := s.FileTreeApply(tree, FileTreeApplyOptions{Expect: g.root.Gen, Commitment: g.root.commit}, func(fn func(int, *FileTreeOp) error) error {
		for i := range ops {
			op := ops[i]
			if e := fn(i+1, &op); e != nil {
				return e
			}
		}
		return nil
	})
	if e != nil {
		t.Fatal(e)
	}
	return r.Root.Gen, len(h.Items), rangeCount, int64(len(head))
}

// Full decoded chunk lengths actually named by live data items; metadata,
// on-disk encoding, original object history and other roots are not included.
func intervalChunkCharge4968(t *testing.T, g *ivGen) (int, int64, int64, int) {
	t.Helper()
	seen := map[[32]byte]int64{}
	var inline int64
	var extents int
	for _, x := range g.head.Items {
		f, e := g.rd.Open(x.Path)
		if e != nil {
			t.Fatal(e)
		}
		p := ftKey(f.Info.Ino, ftKindExtent)
		it := g.rd.st.view.iter(p)
		for it.next() && strings.HasPrefix(it.key, p) {
			e, xerr := ftDecodeExtent(it.key, it.val)
			if xerr != nil {
				t.Fatal(xerr)
			}
			extents++
			if e.flags == ftInline {
				inline += e.n
			}
			e.chunks(func(sum [32]byte, n int64) {
				if old, ok := seen[sum]; ok && old != n {
					t.Fatal("inconsistent chunk length")
				}
				seen[sum] = n
			})
		}
		if e := it.err(); e != nil {
			t.Fatal(e)
		}
	}
	var total int64
	for _, n := range seen {
		total += n
	}
	return len(seen), total, inline, extents
}
func TestIntervalStreamedAdaptiveCompaction5024(t *testing.T) {
	ctx := context.Background()
	root := os.Getenv("ZS_INTERVAL4968")
	for _, name := range []string{"hg38", "mm10"} {
		b, e := os.ReadFile(filepath.Join(root, name+".bed"))
		if e != nil {
			t.Fatal(e)
		}
		for _, mode := range []string{"scatter", "dense"} {
			for _, arm := range []string{"auto"} {
				t.Run(name+"/"+mode+"/"+arm, func(t *testing.T) {
					must := func(e error) {
						t.Helper()
						if e != nil {
							t.Fatal(e)
						}
					}
					dir := t.TempDir()
					s, e := OpenStore(dir)
					must(e)
					defer func() {
						if s != nil {
							s.Close()
						}
					}()
					must(s.CreateBucket("lab"))
					_, e = s.PutObject("lab", "genes", b, "", nil)
					must(e)
					tree := newUUIDv7()
					lay := IntervalsLayout{Preset: "bed"}
					first, e := s.IntervalsChange(ctx, IntervalsChange{Version: intervalsAPI, Tree: tree, Create: true, Layout: &lay, Source: &ComposeSource{Bucket: "lab", Key: "genes"}})
					must(e)
					if first.Bytes != int64(len(b)) {
						t.Fatal("input length")
					}
					var drop []string
					lines := bytes.Split(bytes.TrimSuffix(b, []byte{'\n'}), []byte{'\n'})
					if mode == "scatter" {
						for i := 101; i < len(lines); i += 101 {
							drop = append(drop, string(lines[i]))
						}
					} else {
						for _, line := range lines[len(lines)/4 : len(lines)/4+len(lines)/10] {
							drop = append(drop, string(line))
						}
					}
					changed, e := s.IntervalsChange(ctx, IntervalsChange{Version: intervalsAPI, Tree: tree, Expect: first.Generation, Remove: drop})
					must(e)
					var expected bytes.Buffer
					// Independent duplicate-aware one-removal-per-line oracle.
					counts := map[string]int{}
					for _, d := range drop {
						counts[d]++
					}
					for _, line := range lines {
						if counts[string(line)] > 0 {
							counts[string(line)]--
							continue
						}
						expected.Write(line)
						expected.WriteByte('\n')
					}
					var before bytes.Buffer
					_, e = s.IntervalsExport(ctx, tree, changed.Generation, "", &before, nil)
					must(e)
					if !bytes.Equal(before.Bytes(), expected.Bytes()) {
						t.Fatal("pre-compaction export differs", name, mode, len(before.Bytes()), expected.Len())
					}
					g, e := s.ivOpen(tree, changed.Generation)
					must(e)
					var itemBefore int64
					for _, x := range g.head.Items {
						itemBefore += x.Size
					}
					oldHeadBytes, e := json.Marshal(&g.head)
					must(e)
					oldItems, oldHead := len(g.head.Items), len(oldHeadBytes)
					oldChunks, oldCharge, oldInline, oldExtents := intervalChunkCharge4968(t, g)
					g.close()
					t0 := time.Now()
					newGen, items, ranges, headBytes := changed.Generation, oldItems, 0, int64(oldHead)
					newGen, items, ranges, headBytes = compactIntervalStream5024(t, s, tree, 1<<20)
					spent := time.Since(t0)
					v, e := s.IntervalsVerify(ctx, tree, newGen)
					must(e)
					if !v.OK || v.Root != changed.Root {
						t.Fatalf("verify %+v", v)
					}
					query := []string{"chr1:100001-1000000", "chr2:200001-2500000", "chr1:100001-1000000", "absent"}
					for _, r := range query {
						var a, z bytes.Buffer
						qa, e := s.IntervalsQuery(ctx, IntervalsQuery{Tree: tree, Generation: changed.Generation, Regions: []string{r}}, &a)
						must(e)
						qz, e := s.IntervalsQuery(ctx, IntervalsQuery{Tree: tree, Generation: newGen, Regions: []string{r}}, &z)
						must(e)
						if qa.Records != qz.Records || !bytes.Equal(a.Bytes(), z.Bytes()) {
							t.Fatal("query changed", r)
						}
					}
					g, e = s.ivOpen(tree, newGen)
					must(e)
					var itemAfter int64
					for _, x := range g.head.Items {
						itemAfter += x.Size
					}
					newChunks, newCharge, newInline, newExtents := intervalChunkCharge4968(t, g)
					g.close()
					if newGen != changed.Generation && itemAfter != int64(expected.Len()) {
						t.Fatal("retained live logical item bytes", itemAfter, expected.Len())
					}
					// Reopen and delete only the archived generation we just compacted, plus
					// original generation, then verify compacted bytes. No physical reclaim
					// claim until real mark/sweep and independent reachability measurement.
					must(s.FileTreeDeleteGeneration(tree, first.Generation))
					if newGen != changed.Generation {
						must(s.FileTreeDeleteGeneration(tree, changed.Generation))
					}
					must(s.DeleteObject("lab", "genes"))
					zero := 0
					prune, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "lab", Key: "genes", KeepLast: &zero})
					must(e)
					if len(prune.Versions) != 1 {
						t.Fatalf("expected one former source history: %+v", prune)
					}
					must(s.ApplyHistoryPrune(&prune))
					remaining, current, e := s.ListVersions("lab", "genes")
					must(e)
					if len(remaining) != 0 || current != nil {
						t.Fatal("source version still retained", len(remaining), current)
					}

					must(s.Close())
					s = nil
					s, e = OpenStore(dir)
					must(e)
					var out bytes.Buffer
					_, e = s.IntervalsExport(ctx, tree, newGen, "", &out, nil)
					must(e)
					if !bytes.Equal(out.Bytes(), expected.Bytes()) {
						t.Fatal("reopened export differs")
					}
					v, e = s.IntervalsVerify(ctx, tree, newGen)
					must(e)
					if !v.OK || v.Root != changed.Root {
						t.Fatal("reopened verification", v)
					}
					must(s.Close())
					s = nil
					beforeGC := intervalDisk4994(t, dir)
					s, e = OpenStore(dir)
					must(e)
					gc, e := s.gcOffline(true)
					must(e)
					if gc.HistoricalRootCount != 0 || !gc.LiveSetOK {
						t.Fatal("source history or live set", gc.HistoricalRootCount, gc.LiveSetOK)
					}
					must(s.Close())
					s = nil
					afterGC := intervalDisk4994(t, dir)
					s, e = OpenStore(dir)
					must(e)
					rr, e := s.reachabilityScan(false, nil)
					must(e)
					rep, e := s.repack(&rr, repackOptions{TargetBytes: 8 << 20, MaxLivePercent: 100, sealProof: true})
					must(e)
					must(s.Close())
					s = nil
					afterRepack := intervalDisk4994(t, dir)
					s, e = OpenStore(dir)
					must(e)
					v, e = s.IntervalsVerify(ctx, tree, newGen)
					must(e)
					if !v.OK || v.Root != changed.Root {
						t.Fatal("post-repack verify", v)
					}
					out.Reset()
					_, e = s.IntervalsExport(ctx, tree, newGen, "", &out, nil)
					must(e)
					if !bytes.Equal(out.Bytes(), expected.Bytes()) {
						t.Fatal("post-repack export")
					}
					t.Logf("physical name=%s mode=%s arm=%s before=%v after_gc=%v after_repack=%v gc=%+v repack=%+v", name, mode, arm, beforeGC, afterGC, afterRepack, gc, rep)
					t.Logf("name=%s mode=%s arm=%s input_sha=%x export_sha=%x source=%d removed=%d logical_before=%d after=%d old_items=%d items=%d ranges=%d old_head=%d head=%d wall_ms=%d chunks_before=%d after=%d decoded_chunk_charge_before=%d after=%d inline_before=%d after=%d extents_before=%d after=%d exact=true", name, mode, arm, sha256.Sum256(b), sha256.Sum256(out.Bytes()), len(b), len(drop), itemBefore, itemAfter, oldItems, items, ranges, oldHead, headBytes, spent.Milliseconds(), oldChunks, newChunks, oldCharge, newCharge, oldInline, newInline, oldExtents, newExtents)
				})
			}
		}
	}
}

// Actual regular-file logical and allocated bytes, grouped by top-level store path.
// Each arm starts from an independent new store; no external data roots survive.
func intervalDisk4994(t *testing.T, root string) map[string][3]int64 {
	t.Helper()
	result := map[string][3]int64{}
	e := filepath.WalkDir(root, func(path string, d os.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if !d.Type().IsRegular() {
			return nil
		}
		info, e := d.Info()
		if e != nil {
			return e
		}
		rel, e := filepath.Rel(root, path)
		if e != nil {
			return e
		}
		key := strings.Split(rel, string(os.PathSeparator))[0]
		st, ok := info.Sys().(*syscall.Stat_t)
		if !ok {
			t.Fatal("allocated blocks unavailable")
		}
		x := result[key]
		x[0]++
		x[1] += info.Size()
		x[2] += st.Blocks * 512
		result[key] = x
		return nil
	})
	if e != nil {
		t.Fatal(e)
	}
	return result
}

// Test-only bounded streaming writer; no new production endpoint or default.
func compactIntervalStream5024(t *testing.T, s *Store, tree string, limit int64) (uint64, int, int, int64) {
	t.Helper()
	g, e := s.ivOpen(tree, 0)
	if e != nil {
		t.Fatal(e)
	}
	defer g.close()
	h := g.head
	var oldBytes int64
	for _, x := range h.Items {
		oldBytes += x.Size
	}
	headBytes, e := json.Marshal(&h)
	if e != nil {
		t.Fatal(e)
	}
	// Minor scattered deletes are a poor automatic compaction target in both
	// real controls, especially while unrelated source history may still be live.
	if oldBytes <= h.Bytes || oldBytes-h.Bytes < oldBytes/50 {
		return g.root.Gen, len(h.Items), 0, int64(len(headBytes))
	}
	h.Pages = slices.Clone(h.Pages)
	h.Items = nil
	old := map[string]bool{}
	sources := make([]ComposeSource, len(g.head.Items))
	commitment := hex.EncodeToString(g.root.commit[:])
	for i, x := range g.head.Items {
		old[x.Path] = true
		sources[i] = ComposeSource{Tree: tree, Generation: g.root.Gen, Commitment: commitment, Path: x.Path}
	}
	defer s.beginOp()()
	defer s.maintTouch()
	writer, e := s.FileTreeOpen(tree, g.root.Gen)
	if e != nil {
		t.Fatal(e)
	}
	defer writer.Close()
	if writer.Head().commit != g.root.commit {
		t.Fatal("head changed")
	}
	var group []*IntervalsBlock
	var buffer []byte
	var count, ranges, puts int
	var peak int
	seen := map[string]int{}
	flush := func() {
		if len(group) == 0 {
			return
		}
		var merged []IntervalsRun
		for _, b := range group {
			data, e := g.read(b)
			if e != nil {
				t.Fatal(e)
			}
			buffer = append(buffer, data...)
			for _, r := range b.Runs {
				merged = ivAppend(merged, r)
			}
		}
		if len(buffer) > peak {
			peak = len(buffer)
		}
		sum := sha256.Sum256(buffer)
		id := hex.EncodeToString(sum[:])
		path := ivData + id
		item, ok := seen[path]
		if !ok {
			item = len(h.Items)
			seen[path] = item
			h.Items = append(h.Items, IntervalsItem{Path: path, SHA256: id, Size: int64(len(buffer))})
			if !old[path] {
				if len(merged) <= 4 {
					rr := make([]RootRange, 0, len(merged))
					for _, r := range merged {
						n := r[2]
						rr = append(rr, RootRange{From: &sources[r[0]], Offset: r[1], Length: &n})
					}
					e = writer.Apply(&FileTreeOp{Op: "compose", Path: path, Ranges: rr, All: true, SHA256: id})
					ranges += len(rr)
				} else {
					e = writer.Apply(&FileTreeOp{Op: "put", Path: path, Data: buffer})
					puts++
				}
				if e != nil {
					t.Fatal(e)
				}
			}
		} else if h.Items[item].Size != int64(len(buffer)) {
			t.Fatal("content identity length")
		}
		var pos int64
		for _, b := range group {
			b.Runs = []IntervalsRun{{int64(item), pos, b.Bytes}}
			pos += b.Bytes
		}
		if pos != int64(len(buffer)) {
			t.Fatal("geometry")
		}
		group = nil
		buffer = buffer[:0]
		count++
	}
	blocks := []*IntervalsBlock{&h.Header}
	for i := range h.Pages {
		blocks = append(blocks, &h.Pages[i].IntervalsBlock)
	}
	blocks = append(blocks, &h.Trailer)
	var pending int64
	for _, b := range blocks {
		if b.Bytes == 0 {
			b.Runs = nil
			continue
		}
		if b.Bytes > limit {
			t.Fatal("oversized block outside experimental group budget")
		}
		if pending+b.Bytes > limit {
			flush()
			pending = 0
		}
		group = append(group, b)
		pending += b.Bytes
	}
	flush()
	if h.Root != ivRoot(&h) {
		t.Fatal("logical root changed")
	}
	if e = h.check(); e != nil {
		t.Fatal(e)
	}
	for path := range old {
		if _, ok := seen[path]; !ok {
			if e = writer.Apply(&FileTreeOp{Op: "remove", Path: path}); e != nil {
				t.Fatal(e)
			}
		}
	}
	headBytes, e = json.Marshal(&h)
	if e != nil {
		t.Fatal(e)
	}
	if e = writer.Apply(&FileTreeOp{Op: "put", Path: ivHead, Data: append(headBytes, '\n')}); e != nil {
		t.Fatal(e)
	}
	r, e := writer.Commit()
	if e != nil {
		t.Fatal(e)
	}
	t.Logf("auto groups=%d puts=%d mapped_ranges=%d peak_group_bytes=%d avoided_logical=%d", count, puts, ranges, peak, oldBytes-h.Bytes)
	return r.Gen, len(h.Items), ranges, int64(len(headBytes))
}
