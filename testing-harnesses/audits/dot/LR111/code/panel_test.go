package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func lr110Inputs(t *testing.T, path, shape string) map[string][]byte {
	t.Helper()
	b, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	if shape == "gzip" {
		return map[string][]byte{"release": b}
	}
	z, e := gzip.NewReader(bytes.NewReader(b))
	if e != nil {
		t.Fatal(e)
	}
	defer z.Close()
	if shape == "tar" {
		d, e := io.ReadAll(io.LimitReader(z, 32<<20))
		if e != nil || len(d) >= 32<<20 {
			t.Fatal(e, len(d))
		}
		return map[string][]byte{"release": d}
	}
	result := make(map[string][]byte)
	r := tar.NewReader(z)
	for {
		h, e := r.Next()
		if e == io.EOF {
			break
		}
		if e != nil {
			t.Fatal(e)
		}
		if h.Typeflag != tar.TypeReg {
			continue
		}
		_, name, ok := strings.Cut(h.Name, "/")
		if !ok || name == "" || h.Size > 16<<20 {
			t.Fatal("unexpected source release entry", h.Name, h.Size)
		}
		b, e := io.ReadAll(r)
		if e != nil {
			t.Fatal(e)
		}
		if _, exists := result[name]; exists {
			t.Fatal("duplicate source release member", name)
		}
		result[name] = b
	}
	return result
}
func lr110Pairs(t *testing.T, s *Store, p bundleSnapshotPlan) map[string][][32]byte {
	t.Helper()
	out := make(map[string][][32]byte)
	for _, e := range p.d.Entries {
		sha, err := decodeHexSHA256(e.ManifestSHA256)
		if err != nil {
			t.Fatal(err)
		}
		_, m, err := s.readBundleManifest(bundleManifestRef{uuid: e.ManifestUUID, sha: sha})
		if err != nil {
			t.Fatal(err)
		}
		ds := make([][32]byte, len(m.Chunks))
		for i, c := range m.Chunks {
			ds[i], _ = decodeHexSHA256(c.SHA256)
		}
		out[e.Key] = ds
	}
	return out
}
func lr110Match(a, b []uint64) int {
	n, i, j := 0, 0, 0
	for i < len(a) && j < len(b) {
		if a[i] == b[j] {
			n++
			i++
			j++
		} else if a[i] < b[j] {
			i++
		} else {
			j++
		}
	}
	return n
}
func lr110Restore(t *testing.T, blob, want []byte, base map[[32]byte][]byte) int64 {
	t.Helper()
	start := time.Now()
	h, more, e := xdParseHeader(blob)
	if e != nil || more || h.total != int64(len(blob)) || h.size != int64(len(want)) {
		t.Fatal("envelope", more, e, h.total)
	}
	out := make([]byte, len(want))
	for i, f := range h.frames {
		ops, e := xdDecodeFrame(&h, i, blob[f.poff:f.poff+f.plen])
		if e != nil {
			t.Fatal(e)
		}
		for _, op := range ops {
			dst := out[op.tpos : op.tpos+op.n]
			if op.base < 0 {
				copy(dst, op.lit)
				continue
			}
			row := h.bases[op.base]
			src, ok := base[row.SHA]
			if !ok || int64(len(src)) != row.Size {
				t.Fatal("non-base dependency")
			}
			copy(dst, src[op.off:op.off+op.n])
			if len(op.res) > 0 {
				for j, x := range op.res {
					dst[j] += x
				}
			}
		}
	}
	if !bytes.Equal(out, want) || sha256.Sum256(out) != h.sha {
		t.Fatal("not exact")
	}
	return time.Since(start).Nanoseconds()
}

func TestLR111FastEncodePricing(t *testing.T) {
	root := os.Getenv("LR110_CORPUS")
	if root == "" {
		t.Fatal("LR110_CORPUS is required")
	}
	for _, v := range []struct{ name, base, target string }{
		{"cmark", "cmark-0.31.0.tgz", "cmark-0.31.1.tgz"},
		{"lz4", "lz4-v1.9.4.tgz", "lz4-v1.10.0.tgz"},
		{"jq", "jq-jq-1.7.1.tgz", "jq-jq-1.8.1.tgz"},
		{"litestream", "litestream-v0.3.12.tgz", "litestream-v0.3.13.tgz"},
	} {
		for _, shape := range []string{"tree", "tar", "gzip"} {
			t.Run(v.name+"-"+shape, func(t *testing.T) {
				tst := t
				s, e := OpenStore(t.TempDir())
				if e != nil {
					t.Fatal(e)
				}
				defer s.Close()
				const b = "release"
				if e = s.CreateBucket(b); e != nil {
					t.Fatal(e)
				}
				lastBodies := make(map[string][32]byte)
				write := func(name string) string {
					files := lr110Inputs(t, filepath.Join(root, name), shape)
					prev, e := s.captureSnapshotEntries(b, "")
					if e != nil {
						t.Fatal(e)
					}
					for _, m := range prev {
						if _, ok := files[m.Key]; !ok {
							if e = s.DeleteObject(b, m.Key); e != nil {
								t.Fatal(e)
							}
						}
					}
					nextBodies := make(map[string][32]byte, len(files))
					for _, k := range slices.Sorted(maps.Keys(files)) {
						sum := sha256.Sum256(files[k])
						nextBodies[k] = sum
						if old, ok := lastBodies[k]; ok && sum == old {
							continue
						}
						if _, e = s.PutObject(b, k, files[k], "application/octet-stream", nil); e != nil {
							t.Fatal(e)
						}
					}
					lastBodies = nextBodies
					entries, e := s.captureSnapshotEntries(b, "")
					if e != nil {
						t.Fatal(e)
					}
					id := newUUIDv7()
					if e = s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: id, CreatedAt: time.Unix(11000, 0).UTC(), SourceBucket: b, Entries: entries}); e != nil {
						t.Fatal(e)
					}
					return id
				}
				bid, tid := write(v.base), write(v.target)
				s.sealSegments()
				bp, e := s.planBundleSnapshot(bid)
				if e != nil {
					t.Fatal(e)
				}
				tp, e := s.planBundleSnapshot(tid)
				if e != nil {
					t.Fatal(e)
				}
				scratch := newCompressor(true)
				start := time.Now()
				data := make(map[[32]byte][]byte, len(bp.plan))
				features := make(map[[32]byte][]uint64, len(bp.plan))
				for _, x := range bp.plan {
					raw, _, e := s.casReadOrVirtual(x.sha)
					if e != nil || len(raw) != int(x.length) {
						t.Fatal(e, len(raw))
					}
					data[x.sha] = raw
					if len(raw) >= 512 {
						features[x.sha] = authFeatures(raw, 12)
					}
				}
				acquire := time.Since(start).Nanoseconds()
				ex, e := s.exportDeltaMode(bid, tid, io.Discard, true, true)
				if e != nil {
					t.Fatal(e)
				}

				const count = 5
				for rep := range count {
					var wire [5]int
					var work [5]int64
					var eligible, hasCandidate, fWins, xWins int
					var proofNS, rankNS int64
					for _, c := range tp.plan {
						if _, ok := data[c.sha]; ok {
							continue
						}
						t, e := s.casRead(c.sha)
						if e != nil {
							panic(e)
						}
						plain, _ := scratch.encode(t)
						old := len(plain)
						modeBest := [5]int{old, old, old, old, old}
						forOnce := func() {
							if old < 96 {
								return
							}
							eligible++
							here := time.Now()
							tf := authFeatures(t, 12)
							maxScore := 0
							var next [32]byte
							for _, b := range bp.plan {
								if k := lr110Match(features[b.sha], tf); k > maxScore {
									maxScore = k
									next = b.sha
								}
							}
							rankNS += time.Since(here).Nanoseconds()
							if maxScore == 0 {
								return
							}
							hasCandidate++
							src := xdSrc{next, data[next]}
							var fast, full []byte
							var fns, xns int64
							if rep%2 == 0 {
								fast, fns = lr111Timed(src, t, old, true)
								full, xns = lr111Timed(src, t, old, false)
							} else {
								full, xns = lr111Timed(src, t, old, false)
								fast, fns = lr111Timed(src, t, old, true)
							}
							work[0] += xns
							work[1] += fns
							if len(fast) > 0 {
								fWins++
								modeBest[1] = len(fast)
								proofNS += lr110Restore(tst, fast, t, data)
							}
							if len(full) > 0 {
								xWins++
								modeBest[0] = len(full)
								proofNS += lr110Restore(tst, full, t, data)
							}
							for j, k := range []int{10, 25, 50} {
								work[j+2] += fns
								if modeBest[1]*100 <= k*old {
									modeBest[j+2] = modeBest[1]
								} else {
									modeBest[j+2] = min(modeBest[0], modeBest[1])
									work[j+2] += xns
								}
							}
						}
						forOnce()
						for m, x := range modeBest {
							wire[m] += x
						}
					}
					fmt.Printf("LR111PAY %s %s %d %d %d %d %d %d %d %d %d %d %d %d %d %d %d %d %d %d %d\n", v.name, shape, rep, ex.BundleBytes, ex.StoredPayloadBytes, eligible, hasCandidate, fWins, xWins, wire[0], wire[1], wire[2], wire[3], wire[4], work[0], work[1], work[2], work[3], work[4], acquire, rankNS+proofNS)
				}
			})
		}
	}
}
