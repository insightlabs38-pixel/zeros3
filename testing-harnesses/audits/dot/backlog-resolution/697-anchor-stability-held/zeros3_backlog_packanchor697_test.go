package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func pack697Anchor(x batch692Input, target int64, weighted bool) (out [][]compactCandidate) {
	var cur []compactCandidate
	var n int64
	minimum, maximum := target/2, target+target/2
	for _, c := range x.c {
		cost := c.size + packRecordHeaderSize
		if len(cur) > 0 && n+cost > maximum {
			out = append(out, cur)
			cur = nil
			n = 0
		}
		cur = append(cur, c)
		n += cost
		anchor := false
		if !x.meta[c.sum] && n >= minimum {
			v := binary.BigEndian.Uint64(c.sum[:8])
			if weighted {
				anchor = v%uint64(target) < uint64(min(target, cost))
			} else {
				anchor = v%uint64(max(int64(1), target/(64<<10))) == 0
			}
		}
		if anchor || n >= maximum {
			out = append(out, cur)
			cur = nil
			n = 0
		}
	}
	if len(cur) > 0 {
		if n < target/packMinFraction && len(out) > 0 {
			prev := int64(0)
			for _, c := range out[len(out)-1] {
				prev += c.size + packRecordHeaderSize
			}
			if prev+n <= maximum {
				out[len(out)-1] = append(out[len(out)-1], cur...)
				return
			}
		}
		out = append(out, cur)
	}
	return
}
func pack697Sign(bb [][]compactCandidate) map[[32]byte]int64 {
	out := map[[32]byte]int64{}
	for _, b := range bb {
		h := sha256.New()
		var n int64
		for _, c := range b {
			h.Write(c.sum[:])
			h.Write(binary.BigEndian.AppendUint64(nil, uint64(c.size)))
			n += c.size + packRecordHeaderSize
		}
		var key [32]byte
		copy(key[:], h.Sum(nil))
		out[key] = n
	}
	return out
}
func TestBacklogNativePackAnchor697(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_697_ROOT")
	for _, family := range []string{"fused684-study/qkv.safetensors", "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt"} {
		t.Run(filepath.Base(family), func(t *testing.T) {
			raw, e := os.ReadFile(filepath.Join(root, family))
			if e != nil || len(raw) < 1<<20 {
				t.Fatal(e)
			}
			dir := t.TempDir()
			s, e := OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			seen := map[[32]byte]bool{}
			all := batch692Input{meta: map[[32]byte]bool{}}
			add := func(id [32]byte, n int64, meta bool) {
				if !seen[id] {
					seen[id] = true
					all.c = append(all.c, compactCandidate{sum: id, size: n})
				}
				if meta {
					all.meta[id] = true
				}
			}
			for i := 0; i < 144; i++ {
				n := (96 + i%5*37) << 10
				off := i * 71471 % (len(raw) - n)
				done := s.beginOp()
				ing, e := s.ingestStream(bytes.NewReader(raw[off:off+n]), true, ingestOptions{size: int64(n), overlapFlush: true})
				if e != nil {
					done()
					t.Fatal(e)
				}
				entry, e := s.commitIngested("b", fmt.Sprintf("object-%03d", i), ing, "application/octet-stream", nil, putCondition{})
				done()
				if e != nil {
					t.Fatal(e)
				}
				for _, c := range ing.chunks {
					id, e := decodeHexSHA256(c.SHA256)
					if e != nil {
						t.Fatal(e)
					}
					add(id, c.Length, false)
				}
				m, e := s.loadManifestBytes(entry.manifestUUID, entry.manifestSHA256)
				if e != nil {
					t.Fatal(e)
				}
				add(entry.manifestSHA256, int64(len(m)), true)
			}
			prior := map[string]map[[32]byte]int64{}
			deleted := map[int]bool{}
			for epoch := 0; epoch <= 3; epoch++ {
				if epoch > 0 {
					for i := epoch; i < 144; i += 13 - epoch*2 {
						if !deleted[i] {
							if e = s.DeleteObject("b", fmt.Sprintf("object-%03d", i)); e != nil {
								t.Fatal(e)
							}
							deleted[i] = true
						}
					}
					if e = s.Close(); e != nil {
						t.Fatal(e)
					}
					zero := 0
					if _, e = pruneHistoryStore(dir, historyPruneOptions{Bucket: "b", KeepLast: &zero}, true); e != nil {
						t.Fatal(e)
					}
					s, e = OpenStore(dir)
					if e != nil {
						t.Fatal(e)
					}
				}
				rr, e := s.reachabilityScan(false, nil)
				if e != nil {
					t.Fatal(e)
				}
				live := rr.liveSet()
				x := batch692Input{meta: all.meta}
				for _, c := range all.c {
					if live.has(c.sum) {
						x.c = append(x.c, c)
					}
				}
				if len(x.c) == 0 {
					t.Fatal("empty live cohort")
				}
				for _, target := range []int64{1 << 20, 2 << 20, 8 << 20} {
					for _, mode := range []string{"stock", "anchor", "weighted"} {
						var bb [][]compactCandidate
						if mode == "stock" {
							p, tail := planPackBatches(x.c, target, target/packMinFraction)
							bb = p
							if len(tail) > 0 {
								bb = append(bb, tail)
							}
						} else {
							bb = pack697Anchor(x, target, mode == "weighted")
						}
						_, peak, total := batch692Signature(t, x, bb)
						sig := pack697Sign(bb)
						key := fmt.Sprintf("%d/%s", target, mode)
						var reused int64
						num := 0
						for id, n := range sig {
							if previous, ok := prior[key][id]; ok && previous == n {
								reused += n
								num++
							}
						}
						t.Logf("packanchor697 family=%s epoch=%d deleted=%d target=%d mode=%s records=%d packs=%d peak=%d retained_exact_batches=%d retained_logical=%d live_logical=%d hypothetical_rewrite=%d", filepath.Base(family), epoch, len(deleted), target, mode, len(x.c), len(bb), peak, num, reused, total, total-reused)
						prior[key] = sig
					}
				}
				if v, e := s.Verify(true); e != nil || !v.OK() {
					t.Fatal("native deep after real prune", e, v.Issues)
				}
			}
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
		})
	}
}
