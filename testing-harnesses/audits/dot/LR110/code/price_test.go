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

func TestLR110ReleasePricing(t *testing.T) {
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
				baseByPath, targetByPath := lr110Pairs(t, s, bp), lr110Pairs(t, s, tp)
				targetPath := make(map[[32]byte]struct {
					path    string
					ordinal int
				})
				for _, path := range slices.Sorted(maps.Keys(targetByPath)) {
					for i, k := range targetByPath[path] {
						if _, ok := targetPath[k]; !ok {
							targetPath[k] = struct {
								path    string
								ordinal int
							}{path, i}
						}
					}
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
				type score struct {
					sha [32]byte
					n   int
				}
				var baseline, nearBytes, sketchBytes, unionBytes, top1Bytes, sharedBaseBytes, logical, extra int
				var eligible, chosen, trials, top1Trials int
				var encNS, decNS, top1NS int64
				extraKeys := make(map[[32]byte]bool)
				inTarget := make(map[[32]byte]bool)
				for _, x := range tp.plan {
					inTarget[x.sha] = true
				}
				for _, x := range tp.plan {
					if _, ok := data[x.sha]; ok {
						continue
					}
					tgt, _, e := s.casReadOrVirtual(x.sha)
					if e != nil || len(tgt) != int(x.length) {
						t.Fatal(e, len(tgt))
					}
					logical += len(tgt)
					enc, _ := scratch.encode(tgt)
					unit := len(enc)
					baseline += unit
					nb, sb, ub, lean, shared := unit, unit, unit, unit, unit
					if unit < 96 {
						nearBytes += unit
						sketchBytes += unit
						unionBytes += unit
						top1Bytes += unit
						sharedBaseBytes += unit
						continue
					}
					eligible++
					loc := targetPath[x.sha]
					near := map[[32]byte]bool{}
					ds := baseByPath[loc.path]
					for j := max(0, loc.ordinal-1); j < min(len(ds), loc.ordinal+2); j++ {
						near[ds[j]] = true
					}
					tf := authFeatures(tgt, 12)
					rawScores := make([]score, 0, len(features))
					for k, f := range features {
						if n := lr110Match(tf, f); n > 0 {
							rawScores = append(rawScores, score{k, n})
						}
					}
					slices.SortFunc(rawScores, func(a, b score) int {
						if a.n != b.n {
							return b.n - a.n
						}
						return bytes.Compare(a.sha[:], b.sha[:])
					})
					sketch := map[[32]byte]bool{}
					for _, q := range rawScores[:min(3, len(rawScores))] {
						sketch[q.sha] = true
					}
					candidate := maps.Clone(near)
					maps.Copy(candidate, sketch)
					var selected []byte
					var selectedBase [32]byte
					for _, y := range slices.SortedFunc(maps.Keys(candidate), func(a, b [32]byte) int { return bytes.Compare(a[:], b[:]) }) {
						if len(data[y]) < 32 {
							continue
						}
						start := time.Now()
						blob, refs, e := xdEncode([]xdSrc{{sha: y, data: data[y]}}, tgt, 128<<10)
						took := time.Since(start).Nanoseconds()
						encNS += took
						top := len(rawScores) > 0 && y == rawScores[0].sha
						if top {
							top1Trials++
							top1NS += took
						}
						trials++
						if e != nil || len(refs) != 1 {
							continue
						}
						size := len(blob) + 1 // codec selector; envelope already pays base digest, length, target proof and tables
						if top {
							lean = min(lean, size)
						}
						if inTarget[y] {
							shared = min(shared, size)
						}
						if near[y] {
							nb = min(nb, size)
						}
						if sketch[y] {
							sb = min(sb, size)
						}
						if size < ub {
							ub, selected, selectedBase = size, blob, y
						}
					}
					if selected != nil {
						chosen++
						decNS += lr110Restore(t, selected, tgt, data)
						if !inTarget[selectedBase] && !extraKeys[selectedBase] {
							extra += len(data[selectedBase])
							extraKeys[selectedBase] = true
						}
					}
					nearBytes += nb
					sketchBytes += sb
					unionBytes += ub
					top1Bytes += lean
					sharedBaseBytes += shared
				}
				if int64(baseline) != ex.StoredPayloadBytes || int64(logical) != ex.PayloadLogicalBytes {
					t.Fatalf("pricing does not match exact native baseline %d/%d vs %d/%d", baseline, logical, ex.StoredPayloadBytes, ex.PayloadLogicalBytes)
				}
				fmt.Printf("LR110PRICE %s %s base=%d target=%d novel=%d eligible=%d total=%d payload=%d near=%d sketch=%d union=%d top1=%d already-shared=%d chosen=%d trials=%d top1-trials=%d top1-encode-ns=%d extra-base-bytes=%d acquire-ns=%d encode-ns=%d verify-decode-ns=%d\n", v.name, shape, len(bp.plan), len(tp.plan), ex.PayloadChunks, eligible, ex.BundleBytes, baseline, nearBytes, sketchBytes, unionBytes, top1Bytes, sharedBaseBytes, chosen, trials, top1Trials, top1NS, extra, acquire, encNS, decNS)
			})
		}
	}
}
