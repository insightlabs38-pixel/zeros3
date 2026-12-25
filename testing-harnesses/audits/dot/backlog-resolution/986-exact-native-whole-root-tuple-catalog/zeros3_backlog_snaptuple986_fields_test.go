package main

import (
	"runtime"
	"slices"
	"sort"
	"syscall"
	"testing"
	"time"
	"unsafe"
)

type tupCat986 struct{ rows []snapshotRoot }
type tupTable986 struct {
	cat        *tupCat986
	id, bucket string
	fp         [32]byte
	raw        []snapshotRoot
	ids        []uint32
}

func (t *tupTable986) n() int {
	if t.cat != nil {
		return len(t.ids)
	}
	return len(t.raw)
}
func (t *tupTable986) root(i int) snapshotRoot {
	if t.cat == nil {
		return t.raw[i]
	}
	return t.cat.rows[t.ids[i]]
}
func rootsCost986(rows []snapshotRoot) int64 {
	type strRef struct {
		p *byte
		n int
	}
	seen := map[strRef]bool{}
	n := 64 * int64(cap(rows))
	for _, r := range rows {
		for _, v := range []string{r.key, r.uuid} {
			if len(v) > 0 {
				k := strRef{unsafe.StringData(v), len(v)}
				if !seen[k] {
					seen[k] = true
					n += int64(len(v))
				}
			}
		}
	}
	return n
}
func catCost986(c *tupCat986) int64 {
	if c == nil {
		return 0
	}
	return int64(unsafe.Sizeof(*c)) + rootsCost986(c.rows)
}
func tabCost986(t tupTable986) int64 {
	if t.cat == nil {
		return rootsCost986(t.raw)
	}
	return 4 * int64(cap(t.ids))
}
func promising986(sets []snapshotRootSet) bool {
	// Performance-only sampling guard. Correctness and native source
	// checks are unrelated; false negatives only choose raw representation.
	for i := 1; i < len(sets); i++ {
		if sets[i-1].bucket != sets[i].bucket {
			continue
		}
		a, b := sets[i-1].roots, sets[i].roots
		if len(a) == 0 || len(b) == 0 {
			continue
		}
		matches := 0
		for j := 0; j < min(24, len(b)); j++ {
			row := b[j*len(b)/min(24, len(b))]
			k := sort.Search(len(a), func(k int) bool { return a[k].key >= row.key })
			if k < len(a) && a[k] == row {
				matches++
				if matches >= 3 {
					return true
				}
			}
		}
	}
	return false
}
func compact986(sets []snapshotRootSet, gsize int) (out []tupTable986, groups, skipped int) {
	out = make([]tupTable986, len(sets))
	for at := 0; at < len(sets); at += gsize {
		end := min(len(sets), at+gsize)
		var raw int64
		n := 0
		for i := at; i < end; i++ {
			s := sets[i]
			out[i] = tupTable986{id: s.id, bucket: s.bucket, fp: s.fp, raw: s.roots}
			n += len(s.roots)
			raw += rootsCost986(s.roots)
		}
		if !promising986(sets[at:end]) {
			skipped++
			continue
		}
		c := &tupCat986{}
		rowIDs := map[snapshotRoot]uint32{}
		keys, uuids := map[string]string{}, map[string]string{}
		for i := at; i < end; i++ {
			for _, r := range sets[i].roots {
				if _, ok := rowIDs[r]; ok {
					continue
				}
				if v, ok := keys[r.key]; ok {
					r.key = v
				} else {
					keys[r.key] = r.key
				}
				if v, ok := uuids[r.uuid]; ok {
					r.uuid = v
				} else {
					uuids[r.uuid] = r.uuid
				}
				rowIDs[r] = uint32(len(c.rows))
				c.rows = append(c.rows, r)
			}
		}
		if catCost986(c)+4*int64(n) >= raw {
			continue
		}
		groups++
		for i := at; i < end; i++ {
			t := &out[i]
			t.cat = c
			t.raw = nil
			t.ids = make([]uint32, len(sets[i].roots))
			for j, r := range sets[i].roots {
				t.ids[j] = rowIDs[r]
			}
		}
	}
	return
}
func steps986(sets []snapshotRootSet, packed []tupTable986) []reachStep {
	n := 0
	for _, s := range sets {
		n += len(s.roots)
	}
	out := make([]reachStep, 0, n)
	for i, s := range sets {
		if packed == nil {
			for _, r := range s.roots {
				out = append(out, reachStep{kind: stepManifest, scope: scopeSnapshot, bucket: s.bucket, key: r.key, key2: s.id, uuid: r.uuid, sha: r.sha})
			}
		} else {
			p := &packed[i]
			for j := 0; j < p.n(); j++ {
				r := p.root(j)
				out = append(out, reachStep{kind: stepManifest, scope: scopeSnapshot, bucket: p.bucket, key: r.key, key2: p.id, uuid: r.uuid, sha: r.sha})
			}
		}
	}
	return out
}
func cpu986() int64 {
	var r syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return r.Utime.Nano() + r.Stime.Nano()
}
func studySnapTuple986(t *testing.T, sets []snapshotRootSet) {
	wanted := steps986(sets, nil)
	var raw int64
	for _, s := range sets {
		raw += rootsCost986(s.roots)
	}
	for _, size := range []int{2, 4, 8, 16} {
		runtime.GC()
		var a, b runtime.MemStats
		runtime.ReadMemStats(&a)
		cpu, at := cpu986(), time.Now()
		tabs, groups, skip := compact986(sets, size)
		buildCPU, wall := cpu986()-cpu, time.Since(at)
		runtime.ReadMemStats(&b)
		seen := map[*tupCat986]bool{}
		var held, single, origSingle int64
		for i, tb := range tabs {
			n := tabCost986(tb)
			held += n
			if tb.cat != nil && !seen[tb.cat] {
				held += catCost986(tb.cat)
				seen[tb.cat] = true
			}
			if tb.cat != nil {
				n += catCost986(tb.cat)
			}
			if n > single {
				single = n
				origSingle = rootsCost986(sets[i].roots)
			}
			if tb.id != sets[i].id || tb.bucket != sets[i].bucket || tb.fp != sets[i].fp || tb.n() != len(sets[i].roots) {
				t.Fatal("exact snapshot geometry")
			}
			for j, r := range sets[i].roots {
				if tb.root(j) != r {
					t.Fatal("exact tuple", i, j)
				}
			}
		}
		t.Logf("tuple986 groupsize=%d active_catalogs=%d skipped=%d roots=%d raw=%d retained=%d maxsingle=%d originalsingle=%d build_cpu_ns=%d build_wall=%s alloc=%d", size, groups, skip, len(wanted), raw, held, single, origSingle, buildCPU, wall, b.TotalAlloc-a.TotalAlloc)
		for trial := 0; trial < 8; trial++ {
			for q := 0; q < 2; q++ {
				alt := (trial+q)%2 == 1
				runtime.GC()
				runtime.ReadMemStats(&a)
				cpu, at := cpu986(), time.Now()
				var out []reachStep
				for rep := 0; rep < 8; rep++ {
					if alt {
						out = steps986(sets, tabs)
					} else {
						out = steps986(sets, nil)
					}
				}
				wall, cpu := time.Since(at), cpu986()-cpu
				runtime.ReadMemStats(&b)
				if !slices.Equal(out, wanted) {
					t.Fatal("exact original native reachStep sequence")
				}
				t.Logf("tuple986steps groupsize=%d trial=%d alt=%t cpu_ns=%d wall=%s alloc=%d", size, trial, alt, cpu, wall, b.TotalAlloc-a.TotalAlloc)
			}
		}
	}
}
