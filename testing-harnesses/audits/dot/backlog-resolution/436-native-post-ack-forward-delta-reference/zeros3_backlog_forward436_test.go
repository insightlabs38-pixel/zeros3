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

func o436ReadAll(t *testing.T, s *Store, versions [][]byte) {
	t.Helper()
	for i, b := range versions {
		key := fmt.Sprintf("release/%02d", i)
		o436Check(t, s, key, b)
		_, m, e := s.headServed("b", key)
		if e != nil {
			t.Fatal(e)
		}
		for j := range 16 {
			off := int64((j*97123 + 13) % (len(b) - 4096))
			p, e := s.readServedRange(m, off, off+4096)
			if e != nil || !bytes.Equal(p, b[off:off+4096]) {
				t.Fatal("exact range", key, e)
			}
		}
	}
}
func TestBacklogForward436(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	panels := []struct {
		name  string
		files []string
	}{
		{"Go", []string{"wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt", "wholetrace47/corpus/410606201f1b97f87b007ecedd0cd6629031b185.go.txt", "wholetrace47/corpus/acf2bf82de896654b4f975ba9620f85de9106e7e.go.txt"}},
		{"ELF", []string{"elf116-corpus/rg-14.1.1.elf", "elf116-corpus/rg-15.0.0.elf", "elf116-corpus/rg-15.1.0.elf"}},
		{"DLL", []string{"clr112-corpus/newtonsoft.json-13.0.2.dll", "clr112-corpus/newtonsoft.json-13.0.3.dll", "clr112-corpus/newtonsoft.json-13.0.4.dll"}},
		{"DEX", []string{"dex111-corpus/loop-20300.dex", "dex111-corpus/loop-20301.dex", "dex111-corpus/loop-20302.dex"}},
	}
	for _, f := range panels {
		t.Run(f.name, func(t *testing.T) {
			var data [][]byte
			for _, path := range f.files {
				b, e := os.ReadFile(filepath.Join(root, path))
				if e != nil {
					t.Fatal(e)
				}
				data = append(data, b)
				t.Logf("input=%s sha=%x len=%d", path, sha256.Sum256(b), len(b))
			}
			for _, arm := range []string{"baseline", "forward", "deferred"} {
				t.Run(arm, func(t *testing.T) {
					dir := t.TempDir()
					s, e := OpenStore(dir)
					if e != nil {
						t.Fatal(e)
					}
					defer func() { s.Close() }()
					if e = s.CreateBucket("b"); e != nil {
						t.Fatal(e)
					}
					s.writeBinaryManifests = true
					if e = s.ensureFeature(agFeature); e != nil {
						t.Fatal(e)
					}
					prev := map[[32]byte]bool{}
					var total time.Duration
					var puts time.Duration
					for i, b := range data {
						at := time.Now()
						key := fmt.Sprintf("release/%02d", i)
						done := s.beginOp()
						ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b)), overlapFlush: true})
						if e == nil {
							_, e = s.commitIngested("b", key, ing, "application/octet-stream", nil, putCondition{})
						}
						done()
						if e != nil {
							t.Fatal(e)
						}
						put := time.Since(at)
						puts += put
						if arm == "forward" && i > 0 {
							at = time.Now()
							a := data[i-1]
							baseID, targetID := sha256.Sum256(a), sha256.Sum256(b)
							old, e := s.authLoad(baseID)
							if e != nil {
								t.Fatal(e)
							}
							pinCost := int64(0)
							var depth byte = 1
							if old == nil {
								_, m, e := s.headServed("b", fmt.Sprintf("release/%02d", i-1))
								if e != nil {
									t.Fatal(e)
								}
								m, e = s.listWhole(m)
								if e != nil {
									t.Fatal(e)
								}
								old = &authRecord{SHA: baseID, Size: int64(len(a)), Form: authFormPin, Gen: 1}
								for j := range m.chunkCount() {
									old.Pieces = append(old.Pieces, authPiece{m.sum(j), m.length(j)})
								}
								p, e := old.marshal()
								if e != nil {
									t.Fatal(e)
								}
								pinCost = int64(len(p))
							} else {
								depth = old.Depth + 1
							}
							if depth > 3 {
								t.Fatal("reference depth bound")
							}
							src := xdSrc{sha: baseID, data: a}
							idx, e := dwDcoreBuildIndex([][]byte{a}, dwDcoreDefaultParams())
							if e != nil {
								t.Fatal(e)
							}
							blob, refs, e := xdEncodeOpsPol([]xdSrc{src}, xdFromDw(idx.Match(b)), b, targetID, xdEncOpts{span: 128 << 10, coding: true, resid: true, demote: true, dict: true})
							if e != nil {
								t.Fatal(e)
							}
							blob, e = xdRecodeFrames(blob, []xdSrc{src}, xdCoders{static: true, lzrc: true}, 0, 0)
							if e != nil {
								t.Fatal(e)
							}
							rec := &authRecord{SHA: targetID, Size: int64(len(b)), Gen: 1, Form: authFormDelta, Depth: depth, Bases: refs}
							patchBytes := pinCost
							off := 0
							seen := map[[32]byte]bool{}
							for _, end := range authPieceEnds(blob) {
								id := sha256.Sum256(blob[off:end])
								rec.Pieces = append(rec.Pieces, authPiece{id, int64(end - off)})
								if !prev[id] && !seen[id] {
									patchBytes += authStagedChunkPrice(blob[off:end], false)
									seen[id] = true
								}
								off = end
							}
							recData, e := rec.marshal()
							if e != nil {
								t.Fatal(e)
							}
							patchBytes += int64(len(recData))
							newBytes := int64(0)
							seen = map[[32]byte]bool{}
							for _, c := range ing.chunks {
								id, e := decodeHexSHA256(c.SHA256)
								if e != nil {
									t.Fatal(e)
								}
								if prev[id] || seen[id] {
									continue
								}
								seen[id] = true
								raw, e := s.casRead(id)
								if e != nil {
									t.Fatal(e)
								}
								newBytes += authStagedChunkPrice(raw, false)
							}
							accepted := patchBytes < newBytes
							if accepted {
								if pinCost > 0 {
									if _, _, e = s.authProve(old, 0); e != nil {
										t.Fatal(e)
									}
									if e = s.authPublish(old); e != nil {
										t.Fatal(e)
									}
								}
								ps, e := s.authWritePieces(t.Context(), blob)
								if e != nil {
									t.Fatal(e)
								}
								if len(ps) != len(rec.Pieces) {
									t.Fatal("piece count")
								}
								for j := range ps {
									if ps[j] != rec.Pieces[j] {
										t.Fatal("piece identity")
									}
								}
								if _, _, e = s.authProve(rec, 0); e != nil {
									t.Fatal(e)
								}
								if e = s.authPublish(rec); e != nil {
									t.Fatal(e)
								}
							}
							cost := time.Since(at)
							total += cost
							t.Logf("family=%s index=%d depth=%d delta_price=%d incremental_CDC_price=%d envelope=%d accepted=%t encode_prove_publish=%s native_put=%s", f.name, i, depth, patchBytes, newBytes, len(blob), accepted, cost, put)
						}
						for _, r := range ing.chunks {
							id, e := decodeHexSHA256(r.SHA256)
							if e != nil {
								t.Fatal(e)
							}
							prev[id] = true
						}
						if _, e = s.placeAuthorityArchive(t.Context(), 0, false, 0, archiveMinBenefit, 0); e != nil {
							t.Fatal(e)
						}
						o436ReadAll(t, s, data[:i+1])
						o436Deep(t, s)
						l, p := o436Bytes(t, dir)
						t.Logf("stage family=%s arm=%s index=%d logical=%d allocated=%d", f.name, arm, i, l, p)
					}
					if arm == "deferred" {
						at := time.Now()
						r, e := s.AuthorityOptimize(t.Context(), OptimizePolicy{AuthPolicy: AuthPolicy{Apply: true, Order: "newest", AllowDelta: true, AllowRep: true, Workers: 2, MaxDepth: 3}, Profile: "archive", FastReencode: true})
						if e != nil || r.Failed != 0 {
							t.Fatal(e, r.Failed)
						}
						total = time.Since(at)
						if _, e = s.placeAuthorityArchive(t.Context(), 0, false, 0, archiveMinBenefit, 0); e != nil {
							t.Fatal(e)
						}
					}
					if e = s.Close(); e != nil {
						t.Fatal(e)
					}
					s, e = OpenStore(dir)
					if e != nil {
						t.Fatal(e)
					}
					o436ReadAll(t, s, data)
					o436Deep(t, s)
					l, p := o436Bytes(t, dir)
					t.Logf("final family=%s arm=%s logical=%d physical=%d cumulative_put=%s added_work=%s", f.name, arm, l, p, puts, total)
				})
			}
		})
	}
}
