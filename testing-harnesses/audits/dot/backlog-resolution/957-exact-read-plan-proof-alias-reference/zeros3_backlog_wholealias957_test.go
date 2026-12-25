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

type aliasKey957 struct {
	sha   [32]byte
	total int64
}

func certify957(ms []wholeMember, p *wholePlan) ([]int, int64) {
	by := map[aliasKey957][]int{}
	ids := make([][]int32, len(ms))
	pos := make([][]int, len(ms))
	out := make([]int, len(ms))
	for j, m := range ms {
		out[j] = j
		key := aliasKey957{m.want, m.total}
		by[key] = append(by[key], j)
	}
	// Only identical expected whole-tuples can have an alias. Retain sequence
	// vectors for potential alias classes only, and certify exact read IDs plus
	// representative-before-alias order for every feed ordinal.
	for q, j := range p.seqM {
		m := ms[j]
		if len(by[aliasKey957{m.want, m.total}]) > 1 {
			ids[j] = append(ids[j], p.seqR[q])
			pos[j] = append(pos[j], q)
		}
	}
	var bytes int64
	for _, group := range by {
		for k, j := range group {
			for _, i := range group[:k] {
				if out[i] != i || !slices.Equal(ms[j].refs, ms[i].refs) || !slices.Equal(ids[j], ids[i]) || len(ids[i]) != len(ms[i].refs) {
					continue
				}
				before := true
				for n, q := range pos[j] {
					if pos[i][n] >= q {
						before = false
						break
					}
				}
				if before {
					out[j] = i
					bytes += ms[j].total
					break
				}
			}
		}
	}
	return out, bytes
}
func cpu957() time.Duration {
	var r syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}
func TestBacklogWholeAlias957(t *testing.T) {
	w := os.Getenv("ZEROS3_BACKLOG_957_ROOT")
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
			for _, budget := range []int64{verifyReuseBudget(), 0} {
				plan := planWhole(rr.tbl, ms, s.wholeOrder(rr.tbl, ms), budget)
				for _, mode := range []int{0, 1, 1, 0} {
					s.purgeReadCaches()
					runtime.GC()
					var ma, mb runtime.MemStats
					runtime.ReadMemStats(&ma)
					start, cp := time.Now(), cpu957()
					var alias []int
					var saved int64
					if mode == 1 {
						alias, saved = certify957(ms, plan)
					}
					cert := time.Since(start)
					var mu sync.Mutex
					var issues []string
					report := func(j int, k, d string) {
						mu.Lock()
						issues = append(issues, fmt.Sprintf("%d %s %s", j, k, d))
						mu.Unlock()
					}
					if mode == 0 {
						s.runWhole(rr.tbl, ms, plan, maintWorkers(), report)
					} else {
						s.runWhole957(rr.tbl, ms, plan, maintWorkers(), alias, report)
					}
					if len(issues) > 0 {
						t.Fatal(issues)
					}
					runtime.ReadMemStats(&mb)
					var count int
					for j, r := range alias {
						if j != r {
							count++
						}
					}
					t.Logf("cert957 uniqueinput=%d budget=%d mode=%d members=%d alias=%d savedhash=%d refs=%d reads=%d planpeak=%d cert=%s wall=%s cpu=%s alloc=%d", n, budget, mode, len(ms), count, saved, len(plan.seqR), len(plan.reads), plan.peak, cert, time.Since(start), cpu957()-cp, mb.TotalAlloc-ma.TotalAlloc)
				}
			}

		})
	}
}
