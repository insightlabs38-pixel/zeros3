package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sync"
	"syscall"
	"testing"
	"time"
)

type aliasKey948 struct {
	sha   [32]byte
	total int64
}

func collapse948(ms []wholeMember) ([]wholeMember, []int) {
	by := map[aliasKey948][]int{}
	var out []wholeMember
	cover := make([]int, len(ms))
	for j, m := range ms {
		key := aliasKey948{m.want, m.total}
		found := -1
		for _, i := range by[key] {
			if slices.Equal(m.refs, out[i].refs) {
				found = i
				break
			}
		}
		if found < 0 {
			found = len(out)
			out = append(out, m)
			by[key] = append(by[key], found)
		}
		cover[j] = found
	}
	return out, cover
}
func cpu948() time.Duration {
	var r syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}
func TestBacklogWholeAlias948(t *testing.T) {
	w := os.Getenv("ZEROS3_BACKLOG_948_ROOT")
	a, e := os.ReadFile(filepath.Join(w, "ingest84/corpus/real-cldr-crd-concat"))
	if e != nil {
		t.Fatal(e)
	}
	b, e := os.ReadFile(filepath.Join(w, "exe71/6a8f18084021014b79f5b379c56c77554baa746e/zeros3"))
	if e != nil {
		t.Fatal(e)
	}
	for _, n := range []int{512, 128, 32} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			dir := t.TempDir()
			s, e := OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			defer func() { s.Close() }()
			s.setRepMode(repModeOff)
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			const keys = 512
			key := func(i int) string { return fmt.Sprintf("family/%04d/object/%05d", i/16, i) }
			body := func(i int) []byte {
				id := i % n
				raw := a
				if id%2 == 1 {
					raw = b
				}
				off := (id * 17333) % (len(raw) - (256 << 10))
				return raw[off : off+(256<<10)]
			}
			for i := range keys {
				raw := body(i)
				done := s.beginOp()
				ing, e := s.ingestStream(bytes.NewReader(raw), true, ingestOptions{size: int64(len(raw)), overlapFlush: true})
				if e == nil {
					_, e = s.commitIngested("b", key(i), ing, "application/octet-stream", nil, putCondition{})
				}
				done()
				if e != nil {
					t.Fatal(e)
				}
			}
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			co := defaultCompactOptions()
			co.TargetBytes = 2 << 20
			co.MinBytes = 1
			co.Compress = true
			co.PackSmall = true
			if _, e = compactStore(dir, co); e != nil {
				t.Fatal(e)
			}
			s, e = OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			for i := 0; i < keys; i += 13 {
				ent, m, e := s.headServed("b", key(i))
				if e != nil {
					t.Fatal(e)
				}
				v, e := s.readServedRange(m, 0, ent.size)
				if e != nil || sha256.Sum256(v) != sha256.Sum256(body(i)) {
					t.Fatal("native source", i, e)
				}
			}
			vr, e := s.Verify(true)
			if e != nil || !vr.OK() {
				t.Fatal("whole original native deep", e, vr.Issues)
			}
			rr, e := s.reachabilityScanOpts(reachOpts{deep: true, keepManifests: true})
			if e != nil {
				t.Fatal(e)
			}
			if rr.Invalid != 0 || rr.Corrupt != 0 || rr.Missing != 0 {
				t.Fatal("fixture reach", rr.Issues)
			}
			uuids := slices.Sorted(maps.Keys(rr.manifests))
			bad := make([]bool, rr.tbl.len())
			for _, i := range rr.invalidChunks {
				bad[i] = true
			}
			var ms []wholeMember
			var scratch []uint32
			for k, id := range uuids {
				var found []VerifyIssue
				ms = s.wholeCollect(&rr, bad, id, k, &scratch, &found, ms)
				if len(found) > 0 {
					t.Fatal(found)
				}
			}
			var totalRefs int
			for _, m := range ms {
				totalRefs += len(m.refs)
			}
			if totalRefs >= wholePlanRefs || len(ms) < keys/2 {
				t.Fatal("fixture does not represent whole-object plan", len(ms), totalRefs)
			}
			for _, mode := range []int{0, 1, 1, 0, 0, 1} {
				s.purgeReadCaches()
				runtime.GC()
				var ma, mb runtime.MemStats
				runtime.ReadMemStats(&ma)
				start, cp := time.Now(), cpu948()
				active := ms
				var cover []int
				if mode == 1 {
					active, cover = collapse948(ms)
				}
				if mode == 1 {
					for j, m := range ms {
						r := active[cover[j]]
						if r.want != m.want || r.total != m.total || !slices.Equal(r.refs, m.refs) {
							t.Fatal("exact alias proof inputs")
						}
					}
				}
				grouping := time.Since(start)
				plan := planWhole(rr.tbl, active, s.wholeOrder(rr.tbl, active), verifyReuseBudget())
				planned := time.Since(start)
				tr := &packTrace{}
				s.packTrace = tr
				var mu sync.Mutex
				var issues []string
				s.runWhole(rr.tbl, active, plan, maintWorkers(), func(j int, k, d string) {
					mu.Lock()
					issues = append(issues, fmt.Sprintf("%d %s %s", j, k, d))
					mu.Unlock()
				})
				s.packTrace = nil
				if len(issues) > 0 {
					t.Fatal(issues)
				}
				runtime.ReadMemStats(&mb)
				var hashed int64
				for _, m := range active {
					hashed += m.total
				}
				t.Logf("alias948 uniqueinput=%d mode=%d requested=%d represented=%d totalrefs=%d active_refs=%d reads=%d planned_peak=%d stored=%d calls=%d hashed=%d group=%s plan=%s wall=%s cpu=%s alloc=%d", n, mode, len(ms), len(active), totalRefs, len(plan.seqR), len(plan.reads), plan.peak, tr.StoredBytes.Load(), tr.ReadAts.Load(), hashed, grouping, planned, time.Since(start), cpu948()-cp, mb.TotalAlloc-ma.TotalAlloc)
			}
		})
	}
}
