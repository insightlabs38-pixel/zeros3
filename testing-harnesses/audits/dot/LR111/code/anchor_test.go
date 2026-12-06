package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
)

func TestLR111AnchorBudget(t *testing.T) {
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
				ex, e := s.exportDeltaMode(bid, tid, io.Discard, true, true)
				if e != nil {
					t.Fatal(e)
				}

				type pair struct {
					src   xdSrc
					tgt   []byte
					plain int
				}
				var pairs []pair
				var payload int
				for _, c := range tp.plan {
					if _, ok := data[c.sha]; ok {
						continue
					}
					d, e := s.casRead(c.sha)
					if e != nil {
						tst.Fatal(e)
					}
					plain, _ := scratch.encode(d)
					payload += len(plain)
					if len(plain) < 96 {
						continue
					}
					tf := authFeatures(d, 12)
					var win [32]byte
					hits := 0
					for _, b := range bp.plan {
						if n := lr110Match(features[b.sha], tf); n > hits {
							win, hits = b.sha, n
						}
					}
					if hits > 0 {
						pairs = append(pairs, pair{xdSrc{win, data[win]}, d, len(plain)})
					}
				}
				if int64(payload) != ex.StoredPayloadBytes {
					tst.Fatal("native price disagrees", payload, ex.StoredPayloadBytes)
				}
				original := make([][]byte, len(pairs))
				for i, c := range pairs {
					blob, _, e := xdEncode([]xdSrc{c.src}, c.tgt, 128<<10)
					if e != nil {
						tst.Fatal(e)
					}
					original[i] = blob
				}
				for rep := range 5 {
					for step := range 6 {
						mode := (rep + step) % 6
						runtime.GC()
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						start := time.Now()
						p := dwDcoreDefaultParams()
						if mode == 2 {
							p.MinSampleBits = 2
						} else if mode == 3 {
							p.MinSampleBits = 4
						} else if mode == 4 {
							p.MinSampleBits = 3
						} else if mode == 5 {
							p.MinSampleBits = 5
						}
						keep := payload
						var reuse []uint64
						output := make([][]byte, len(pairs))
						table := 0
						for j, c := range pairs {
							var take *[]uint64
							if mode > 0 {
								take = &reuse
							}
							x, e := dwDcoreBuildIndexInto([][]byte{c.src.data}, p, take)
							if e != nil {
								tst.Fatal(e)
							}
							ops := x.Match(c.tgt)
							table = max(table, cap(x.table))
							if take != nil {
								reuse = x.table
							}
							blob, refs, e := xdEncodeOps([]xdSrc{c.src}, xdFromDw(ops), c.tgt, 128<<10)
							if e != nil {
								tst.Fatal(e)
							}
							output[j] = blob
							if len(refs) == 1 && len(blob)+16 < c.plain {
								keep -= c.plain - len(blob)
							}
						}
						ns := time.Since(start).Nanoseconds()
						runtime.ReadMemStats(&b)
						for j, c := range pairs {
							if mode <= 1 && !bytes.Equal(output[j], original[j]) {
								tst.Fatal("recycle changed bytes")
							}
							h, more, e := xdParseHeader(output[j])
							if e != nil || more {
								tst.Fatal(e)
							}
							if len(h.bases) == 1 && len(output[j])+16 < c.plain {
								lr110Restore(tst, output[j], c.tgt, data)
							}
						}
						fmt.Printf("LR111ANCHOR %s %s %d %d %d %d %d %d %d %d\n", v.name, shape, rep, mode, len(pairs), payload, keep, ns, b.TotalAlloc-a.TotalAlloc, table*8)
					}
				}
			})
		}
	}
}
