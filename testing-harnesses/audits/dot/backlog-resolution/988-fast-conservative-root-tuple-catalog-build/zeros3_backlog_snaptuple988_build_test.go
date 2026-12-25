package main

import (
	"runtime"
	"slices"
	"testing"
	"time"
)

// The incumbent native memo accounting uses row count+text lengths,
// not a second address-based map per snapshot. The exact retained backing
// estimator is used outside the timed prototype to check conservative charge.
func flatCharge988(r []snapshotRoot) int64 {
	n := 64 * int64(len(r))
	for _, x := range r {
		n += int64(len(x.key) + len(x.uuid))
	}
	return n
}
func fastCompact988(sets []snapshotRootSet, group int) (out []tupTable988, charge int64, used, skipped int) {
	out = make([]tupTable988, len(sets))
	for at := 0; at < len(sets); at += group {
		end := min(len(sets), at+group)
		var raw int64
		for i := at; i < end; i++ {
			s := sets[i]
			out[i] = tupTable988{id: s.id, bucket: s.bucket, fp: s.fp, raw: s.roots}
			raw += flatCharge988(s.roots)
		}
		if !promising988(sets[at:end]) {
			skipped++
			charge += raw
			continue
		}
		hint := len(sets[at].roots) * 5 / 4
		c := &tupCat988{rows: make([]snapshotRoot, 0, hint)}
		rowIDs := make(map[snapshotRoot]uint32, hint)
		keys, uuids := make(map[string]string, hint), make(map[string]string, hint)
		var stringCharge int64
		var rowsCharge int64
		packed := make([][]uint32, end-at)
		for i := at; i < end; i++ {
			s := sets[i]
			ids := make([]uint32, len(s.roots))
			packed[i-at] = ids
			rowsCharge += 4 * int64(cap(ids))
			for j, r := range s.roots {
				if k, ok := rowIDs[r]; ok {
					ids[j] = k
					continue
				}
				if v, ok := keys[r.key]; ok {
					r.key = v
				} else {
					keys[r.key] = r.key
					stringCharge += int64(len(r.key))
				}
				if v, ok := uuids[r.uuid]; ok {
					r.uuid = v
				} else {
					uuids[r.uuid] = r.uuid
					stringCharge += int64(len(r.uuid))
				}
				k := uint32(len(c.rows))
				rowIDs[r] = k
				c.rows = append(c.rows, r)
				ids[j] = k
			}
		}
		catCharge := 64*int64(cap(c.rows)) + stringCharge + 24 // slice header, conservative exact owned tuple backing
		if catCharge+rowsCharge >= raw {
			charge += raw
			continue
		}
		charge += catCharge + rowsCharge
		used++
		for i := at; i < end; i++ {
			out[i].cat = c
			out[i].raw = nil
			out[i].ids = packed[i-at]
		}
	}
	return
}
func studySnapTupleBuild988(t *testing.T, sets []snapshotRootSet) {
	want := steps988(sets, nil)
	for _, group := range []int{8, 16} {
		for trial := 0; trial < 6; trial++ {
			for k := 0; k < 2; k++ {
				alt := (trial+k)%2 == 1
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				cpu, at := cpu988(), time.Now()
				var out []tupTable988
				var charged int64
				var used, skip int
				if alt {
					out, charged, used, skip = fastCompact988(sets, group)
				} else {
					out, used, skip = compact988(sets, group)
				}
				wall, cpu := time.Since(at), cpu988()-cpu
				runtime.ReadMemStats(&b)
				alloc := b.TotalAlloc - a.TotalAlloc
				seen := map[*tupCat988]bool{}
				var actual int64
				for i, p := range out {
					actual += tabCost988(p)
					if p.cat != nil && !seen[p.cat] {
						seen[p.cat] = true
						actual += catCost988(p.cat)
					}
					if p.n() != len(sets[i].roots) {
						t.Fatal("exact row number")
					}
					for j, r := range sets[i].roots {
						if p.root(j) != r {
							t.Fatal("exact identity/order")
						}
					}
				}
				if alt && charged < actual {
					t.Fatal("nonconservative charge", charged, actual)
				}
				if !slices.Equal(steps988(sets, out), want) {
					t.Fatal("exact native step order")
				}
				t.Logf("tuple988 group=%d trial=%d alt=%t cats=%d skipped=%d charged=%d actual=%d cpu_ns=%d wall=%s alloc=%d", group, trial, alt, used, skip, charged, actual, cpu, wall, alloc)
			}
		}
	}
}
