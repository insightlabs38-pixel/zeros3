package main

import (
	"bytes"
	"compress/gzip"
	"fmt"
	"os"
	"slices"
	"testing"
)

type discardSpan2847 struct{ lo, hi int64 }

func discardPages2847(spans []discardSpan2847, unit int64) (int64, int) {
	if len(spans) == 0 {
		return 0, 0
	}
	slices.SortFunc(spans, func(a, b discardSpan2847) int {
		if a.lo < b.lo {
			return -1
		}
		if a.lo > b.lo {
			return 1
		}
		return 0
	})
	lo, hi := spans[0].lo, spans[0].hi
	var total int64
	var n int
	add := func() {
		a, b := (lo+unit-1)/unit*unit, hi/unit*unit
		if b > a {
			total += b - a
			n++
		}
	}
	for _, r := range spans[1:] {
		if r.lo <= hi {
			hi = max(hi, r.hi)
		} else {
			add()
			lo, hi = r.lo, r.hi
		}
	}
	add()
	return total, n
}
func TestBacklogNativeDeadFrameGeometry2847(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	var buf bytes.Buffer
	z := gzip.NewWriter(&buf)
	_, e = z.Write(raw)
	must(e)
	must(z.Close())
	src := buf.Bytes()
	for _, q := range []struct {
		mode, pattern string
		n, sz         int
	}{{"txn", "sequential", 1024, 1024}, {"txn", "interleaved", 1024, 1024}, {"split", "sequential", 40, 32768}, {"split", "interleaved", 40, 32768}} {
		t.Run(q.mode+"/"+q.pattern, func(t *testing.T) {
			t.Setenv("ZEROS3_PUBLICATION", q.mode)
			home := t.TempDir()
			s, e := OpenStore(home)
			must(e)
			must(s.CreateBucket("fixture"))
			must(s.KeepVersions("fixture"))
			for i := 0; i < q.n; i++ {
				_, e = s.PutObject("fixture", fmt.Sprintf("%04d", i), src[i*q.sz:(i+1)*q.sz], "", nil)
				must(e)
			}
			s.sealSegments()
			dead := func(i int) bool {
				if q.pattern == "sequential" {
					return i < q.n/2
				}
				return i%2 == 0
			}
			for i := 0; i < q.n; i++ {
				if dead(i) {
					must(s.DeleteObject("fixture", fmt.Sprintf("%04d", i)))
				}
			}
			keep := 0
			pr, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "fixture", KeepLast: &keep})
			must(e)
			must(s.ApplyHistoryPrune(&pr))
			s.sealSegments()
			must(s.Close())
			s, e = OpenStore(home)
			must(e)
			defer s.Close()
			rr, e := s.reachabilityScan(false, nil)
			must(e)
			if !rr.OK() {
				t.Fatal(rr.Issues)
			}
			live := rr.liveSet()
			var physical, deadFrames, deadPayload int64
			var reclaimed [3]int64
			var payloadPages [3]int64
			var ranges [3]int
			packs := 0
			st := s.packSnap()
			for i, p := range st.packs {
				if st.isGone(uint32(i)) || p.open {
					continue
				}
				info, entries, e := verifyPackFileWhile(p.path, nil)
				must(e)
				packs++
				physical += info.size
				var full, payload []discardSpan2847
				for _, r := range entries {
					if isPackDict(r.codec) || live.has(r.sha) {
						continue
					}
					lo, hi := int64(r.off), int64(r.off)+int64(r.stored)
					if lo < r.recHdr() || hi > info.size {
						t.Fatal("native verified frame geometry")
					}
					deadPayload += hi - lo
					deadFrames += hi - lo + r.recHdr()
					full = append(full, discardSpan2847{lo - r.recHdr(), hi})
					payload = append(payload, discardSpan2847{lo, hi})
				}
				for j, unit := range []int64{4096, 16384, 65536} {
					n, r := discardPages2847(slices.Clone(full), unit)
					reclaimed[j] += n
					ranges[j] += r
					n, _ = discardPages2847(slices.Clone(payload), unit)
					payloadPages[j] += n
				}
			}
			if packs == 0 || deadPayload == 0 {
				t.Fatal("actual dead geometry not exercised", packs, deadPayload)
			}
			for j := range reclaimed {
				if reclaimed[j] > deadFrames || payloadPages[j] > deadPayload || payloadPages[j] > reclaimed[j] {
					t.Fatal("geometry bound")
				}
			}
			for i := 0; i < q.n; i++ {
				if dead(i) {
					continue
				}
				_, b, e := s.GetObject("fixture", fmt.Sprintf("%04d", i))
				must(e)
				if !bytes.Equal(b, src[i*q.sz:(i+1)*q.sz]) {
					t.Fatal("live body", i)
				}
			}
			v, e := s.Verify(true)
			must(e)
			if !v.OK() {
				t.Fatal(v.Issues)
			}
			t.Logf("verified native %s %s n=%d size=%d packs=%d physical=%d dead frame=%d payload=%d hypothetical aligned whole-frame bytes at4/16/64KiB=%v ranges=%v payload-only=%v (no mutation)", q.mode, q.pattern, q.n, q.sz, packs, physical, deadFrames, deadPayload, reclaimed, ranges, payloadPages)
		})
	}
}
