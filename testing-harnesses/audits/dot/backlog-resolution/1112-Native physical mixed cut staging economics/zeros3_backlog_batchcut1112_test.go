package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type batch1112Input struct {
	c    []compactCandidate
	meta map[[32]byte]bool
}

func batch1112Nominal(x batch1112Input, target int64) (out [][]compactCandidate) {
	var cur []compactCandidate
	var nominal, actual int64
	limit := target + target/8
	for _, c := range x.c {
		real := c.size + packRecordHeaderSize
		charge := real
		if x.meta[c.sum] {
			charge = 256 + packRecordHeaderSize
		}
		if len(cur) > 0 && actual+real > limit {
			out = append(out, cur)
			cur = nil
			nominal, actual = 0, 0
		}
		cur = append(cur, c)
		nominal += charge
		actual += real
		if nominal >= target {
			out = append(out, cur)
			cur = nil
			nominal, actual = 0, 0
		}
	}
	if len(cur) > 0 {
		if actual < target/packMinFraction && len(out) > 0 {
			prior := int64(0)
			for _, c := range out[len(out)-1] {
				prior += c.size + packRecordHeaderSize
			}
			if prior+actual <= limit {
				out[len(out)-1] = append(out[len(out)-1], cur...)
				return
			}
		}
		out = append(out, cur)
	}
	return
}
func batch1112Signature(t *testing.T, x batch1112Input, bb [][]compactCandidate) (map[int]bool, int64, int64) {
	all := map[[32]byte]int64{}
	for _, c := range x.c {
		all[c.sum] = c.size
	}
	cuts := map[int]bool{}
	var maxBytes, total int64
	var data int
	for _, b := range bb {
		var size int64
		for _, c := range b {
			n, ok := all[c.sum]
			if !ok || n != c.size {
				t.Fatal("exact record coverage", c)
			}
			delete(all, c.sum)
			size += c.size + packRecordHeaderSize
			if !x.meta[c.sum] {
				data++
			}
		}
		cuts[data] = true
		maxBytes = max(maxBytes, size)
		total += size
	}
	if len(all) > 0 {
		t.Fatal("lost records", len(all))
	}
	return cuts, maxBytes, total
}
func TestBacklogNativeManifestCuts1112(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_1112_ROOT")
	for _, family := range []string{"fused684-study/qkv.safetensors", "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt"} {
		raw, e := os.ReadFile(filepath.Join(root, family))
		if e != nil || len(raw) < 1<<20 {
			t.Fatal(e)
		}
		prev := map[string]map[int]bool{}
		for _, profile := range []string{"base", "metadata-shift"} {
			t.Run(filepath.Base(family)+"/"+profile, func(t *testing.T) {
				s, e := OpenStore(t.TempDir())
				if e != nil {
					t.Fatal(e)
				}
				defer s.Close()
				if e = s.CreateBucket("b"); e != nil {
					t.Fatal(e)
				}
				seen := map[[32]byte]bool{}
				metaBodies := map[[32]byte][]byte{}
				x := batch1112Input{meta: map[[32]byte]bool{}}
				var mbytes int64
				add := func(id [32]byte, n int64, isMeta bool) {
					if !seen[id] {
						seen[id] = true
						x.c = append(x.c, compactCandidate{sum: id, size: n})
					}
					if isMeta {
						x.meta[id] = true
					}
				}
				for i := 0; i < 72; i++ {
					n := (96 + i%5*37) << 10
					off := i * 71471 % (len(raw) - n)
					body := raw[off : off+n]
					md := map[string]string{"class": "sample"}
					if profile == "metadata-shift" {
						md["label"] = strings.Repeat("x", 16+i%8*113)
					}
					done := s.beginOp()
					ing, e := s.ingestStream(bytes.NewReader(body), true, ingestOptions{size: int64(n), overlapFlush: true})
					if e != nil {
						done()
						t.Fatal(e)
					}
					entry, e := s.commitIngested("b", fmt.Sprintf("object-%03d", i), ing, "application/octet-stream", md, putCondition{})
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
					mb, e := s.loadManifestBytes(entry.manifestUUID, entry.manifestSHA256)
					if e != nil {
						t.Fatal(e)
					}
					add(entry.manifestSHA256, int64(len(mb)), true)
					metaBodies[entry.manifestSHA256] = bytes.Clone(mb)
					mbytes += int64(len(mb))
				}
				target := int64(1 << 20)
				if filepath.Base(family) == "qkv.safetensors" {
					target = 2 << 20
				}
				for _, target := range []int64{target} {
					for _, mode := range []string{"stock", "fixed-meta"} {
						var bb [][]compactCandidate
						if mode == "stock" {
							p, tail := planPackBatches(x.c, target, target/packMinFraction)
							bb = p
							if len(tail) > 0 {
								bb = append(bb, tail)
							}
						} else {
							bb = batch1112Nominal(x, target)
						}
						cuts, peak, total := batch1112Signature(t, x, bb)
						key := fmt.Sprintf("%d/%s", target, mode)
						missing, added := 0, 0
						if profile == "base" {
							prev[key] = cuts
						} else {
							for x := range prev[key] {
								if !cuts[x] {
									missing++
								}
							}
							for x := range cuts {
								if !prev[key][x] {
									added++
								}
							}
						}
						t.Logf("batchcut1112 family=%s profile=%s target=%d mode=%s records=%d manifests=%d meta_bytes=%d batches=%d peak_logical=%d total_logical=%d changed_cuts=%d+%d", filepath.Base(family), profile, target, mode, len(x.c), len(x.meta), mbytes, len(bb), peak, total, missing, added)
						// Native physical staging and full pack verification, never publish staged packs.
						read := func(id [32]byte) ([]byte, error) {
							if b, ok := metaBodies[id]; ok {
								if sha256.Sum256(b) != id {
									return nil, fmt.Errorf("manifest identity")
								}
								return b, nil
							}
							return s.casRead(id)
						}
						for _, tier := range []tier{tierHot, tierWarm} {
							if e = s.prepareTier(tier); e != nil {
								t.Fatal(e)
							}
							var comp *packCompressor
							if tier == tierWarm {
								comp = newPackCompressor()
							}
							var bytes, largest int64
							var nrec int
							var stageNS, proofNS int64
							for _, group := range bb {
								at := time.Now()
								path, ents, e := s.stagePack(tier, group, read, func(_ compactCandidate, e error) error { return e }, comp)
								stageNS += time.Since(at).Nanoseconds()
								if e != nil {
									t.Fatal("stage", e)
								}
								fi, e := os.Stat(path)
								if e != nil {
									t.Fatal(e)
								}
								dataCount := 0
								for _, ent := range ents {
									if isPackDict(ent.codec) {
										continue
									}
									if dataCount >= len(group) || ent.sha != group[dataCount].sum || int64(ent.logical) != group[dataCount].size {
										t.Fatal("record order", dataCount)
									}
									dataCount++
								}
								if dataCount != len(group) {
									t.Fatal("data record count", dataCount, len(group))
								}
								bytes += fi.Size()
								largest = max(largest, fi.Size())
								nrec += dataCount
								at = time.Now()
								info, _, e := verifyPackFile(path)
								if e != nil {
									t.Fatal("pack identity", e)
								}
								// checkPackRecords requires the canonical filename; rename inside private staging only.
								canonical := filepath.Join(filepath.Dir(path), info.id+packFileSuffix)
								if e = os.Rename(path, canonical); e != nil {
									t.Fatal(e)
								}
								path = canonical
								if e = checkPackRecords(path); e != nil {
									t.Fatal("record proof", e)
								}
								proofNS += time.Since(at).Nanoseconds()
								if e = os.Remove(path); e != nil {
									t.Fatal(e)
								}
							}
							t.Logf("batchcut1112 PHYSICAL family=%s profile=%s target=%d mode=%s tier=%s packs=%d records=%d bytes=%d largest=%d stage_ns=%d proof_ns=%d", filepath.Base(family), profile, target, mode, tier, len(bb), nrec, bytes, largest, stageNS, proofNS)
						}

					}
				}
				if v, e := s.Verify(true); e != nil || !v.OK() {
					t.Fatal("source whole native deep", e, v.Issues)
				}
			})
		}
	}
}
