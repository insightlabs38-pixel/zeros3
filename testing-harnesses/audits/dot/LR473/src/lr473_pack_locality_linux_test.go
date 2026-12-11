package main

import (
	"bytes"
	"fmt"
	"runtime"
	"slices"
	"testing"
	"time"
)

type lr473Span struct {
	pack   int32
	lo, hi int64
}

func lr473Costs(rows []lr473Span, gap, limit int64) (int, int64) {
	if len(rows) == 0 {
		return 0, 0
	}
	rows = slices.Clone(rows)
	slices.SortFunc(rows, func(a, b lr473Span) int {
		if a.pack < b.pack {
			return -1
		}
		if a.pack > b.pack {
			return 1
		}
		if a.lo < b.lo {
			return -1
		}
		if a.lo > b.lo {
			return 1
		}
		return 0
	})
	n, total := 0, int64(0)
	a := rows[0]
	for _, b := range rows[1:] {
		if a.pack == b.pack && b.lo-a.hi <= gap && b.hi-a.lo <= limit {
			a.hi = max(a.hi, b.hi)
			continue
		}
		n++
		total += a.hi - a.lo
		a = b
	}
	return n + 1, total + a.hi - a.lo
}

func TestLR473PackLocality(t *testing.T) {
	g1CDCSpecific(t, "layout")
	t.Setenv("ZEROS3_MAINT_WORKERS", "2")
	for _, shape := range []string{"round-robin", "lexical", "rich-overwrite"} {
		t.Run(shape, func(t *testing.T) {
			root := t.TempDir()
			s, e := OpenStore(root)
			mustOK(t, e)
			mustOK(t, s.CreateBucket("b"))
			const count = 3200
			want := map[string][]byte{}
			for i := range count {
				tenant, seq := i%4, i/4
				if shape == "lexical" {
					tenant, seq = i/800, i%800
				}
				key := fmt.Sprintf("tenant-%d/item-%06d", tenant, seq)
				width := 1024
				if seq%3 == 0 {
					width = 4096
				}
				body := df72Text(2300+i, width)
				var fields map[string]string
				if shape == "rich-overwrite" {
					fields = map[string]string{"policy": string(bytes.Repeat([]byte(fmt.Sprintf("owner%d-region02-", tenant)), 25))}
					if seq%5 == 0 {
						_, e = s.PutObject("b", key, df72Text(6000+i, width), "text/plain", fields)
						mustOK(t, e)
					}
				}
				_, e = s.PutObject("b", key, body, "text/plain", fields)
				mustOK(t, e)
				want[key] = body
			}
			s.sealSegments()
			mustOK(t, s.Close())
			defer lr473ClusterMetadata.Store(false)
			type fingerprint struct {
				codec           byte
				stored, logical uint32
			}
			previous := map[[32]byte]fingerprint{}
			var prevSize int64
			for _, phase := range []string{"ordinary", "clustered"} {
				dir := t.TempDir()
				copyTreeT(t, root, dir)
				lr473ClusterMetadata.Store(phase == "clustered")
				{
					var allocA, allocB runtime.MemStats
					runtime.ReadMemStats(&allocA)
					start := time.Now()
					r, e := repackStore(dir, repackOptions{MaxLivePercent: 50, RawMinBenefit: archiveMinBenefit, TargetBytes: 4 << 20, Compress: true})
					mustOK(t, e)
					dt := time.Since(start)
					runtime.ReadMemStats(&allocB)
					t.Logf("LR473-repack shape=%s phase=%s ns=%d alloc=%d", shape, phase, dt.Nanoseconds(), allocB.TotalAlloc-allocA.TotalAlloc)
					if r.PacksWritten == 0 {
						t.Fatal("no repack")
					}
				}
				st, e := OpenStore(dir)
				mustOK(t, e)
				v, e := st.Verify(true)
				mustOK(t, e)
				if !v.OK() {
					t.Fatal("deep verify")
				}
				ps := st.packSnap()
				var size int64
				for _, p := range ps.packs {
					size += p.size
				}
				if phase == "ordinary" {
					prevSize = size
				} else if prevSize != size {
					t.Fatal("record layout changed aggregate pack size", prevSize, size)
				}
				for _, p := range ps.packs {
					_, entries, e := loadPackFile(p.path)
					mustOK(t, e)
					for _, e := range entries {
						fp := fingerprint{e.codec, e.stored, e.logical}
						if phase == "ordinary" {
							previous[e.sha] = fp
						} else {
							if got, ok := previous[e.sha]; !ok || got != fp {
								t.Fatal("record changed codec or size", e.sha, got, fp)
							}
						}
					}
				}
				for _, q := range []struct {
					prefix, after string
					maxKeys       int
				}{{"", "", 1000}, {"", "tenant-1/item-000199", 1000}, {"tenant-0/", "", 100}, {"tenant-0/", "tenant-0/item-000499", 100}, {"tenant-3/", "", 800}} {
					page, e := st.ListObjectsV2("b", q.prefix, "", q.after, q.maxKeys)
					mustOK(t, e)
					var spans, hyp []lr473Span
					var reqBytes, next int64
					for _, obj := range page.contents {
						loc, ok := ps.lookup(obj.entry.manifestSHA256)
						if !ok {
							t.Fatal("missing packed manifest")
						}
						hdr := packRecHdr(ps.packs[loc.pack].v2)
						off := int64(loc.off)
						spans = append(spans, lr473Span{loc.pack, off - hdr, off + int64(loc.stored)})
						n := hdr + int64(loc.stored)
						reqBytes += n
						// Upper bound only: unchanged record bytes, magically adjacent for
						// this query. The real writer must satisfy conflicting requests.
						hyp = append(hyp, lr473Span{0, next, next + n})
						next += n
						_, got, e := st.GetObject("b", obj.key)
						mustOK(t, e)
						if !bytes.Equal(got, want[obj.key]) {
							t.Fatal("replay changed", obj.key)
						}
					}
					for _, gap := range []int64{0, 128, 512} {
						n, read := lr473Costs(spans, gap, 16<<10)
						best, idealBytes := lr473Costs(hyp, 0, 16<<10)
						if idealBytes != reqBytes || read < reqBytes {
							t.Fatal("invalid accounting")
						}
						t.Logf("LR473 shape=%s phase=%s prefix=%q after=%q keys=%d packs=%d pack_bytes=%d gap=%d reads=%d payload_bytes=%d served_bytes=%d ideal_reads=%d", shape, phase, q.prefix, q.after, len(spans), len(ps.packs), size, gap, n, reqBytes, read, best)
					}
				}
				mustOK(t, st.Close())
			}
		})
	}
}
