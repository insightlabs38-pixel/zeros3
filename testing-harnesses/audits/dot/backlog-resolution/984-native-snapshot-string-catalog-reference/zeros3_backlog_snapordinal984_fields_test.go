package main

import (
	"runtime"
	"slices"
	"syscall"
	"testing"
	"time"
	"unsafe"
)

type ordCatalog984 struct{ keys, uuids []string }
type ordTable984 struct {
	cat         *ordCatalog984
	id, bucket  string
	fp          [32]byte
	raw         []snapshotRoot
	keys, uuids []uint32
	sums        [][32]byte
}

func (t *ordTable984) n() int {
	if t.cat != nil {
		return len(t.sums)
	}
	return len(t.raw)
}
func (t *ordTable984) root(i int) snapshotRoot {
	if t.cat == nil {
		return t.raw[i]
	}
	return snapshotRoot{key: t.cat.keys[t.keys[i]], uuid: t.cat.uuids[t.uuids[i]], sha: t.sums[i]}
}
func catCost984(c *ordCatalog984) int64 {
	if c == nil {
		return 0
	}
	n := int64(unsafe.Sizeof(*c)) + 16*int64(cap(c.keys)+cap(c.uuids))
	for _, s := range c.keys {
		n += int64(len(s))
	}
	for _, s := range c.uuids {
		n += int64(len(s))
	}
	return n
}
func flatCost984(s snapshotRootSet) int64 {
	n := 64 * int64(cap(s.roots))
	for _, r := range s.roots {
		n += int64(len(r.key) + len(r.uuid))
	}
	return n
}
func tabCost984(t ordTable984) int64 {
	if t.cat == nil {
		return flatCost984(snapshotRootSet{roots: t.raw})
	}
	return int64(cap(t.keys)+cap(t.uuids))*4 + int64(cap(t.sums))*32
}
func makeOrd984(sets []snapshotRootSet, groupSize int) (out []ordTable984, groups int) {
	out = make([]ordTable984, len(sets))
	for at := 0; at < len(sets); at += groupSize {
		end := min(len(sets), at+groupSize)
		c := &ordCatalog984{}
		keyID, uuidID := map[string]uint32{}, map[string]uint32{}
		var raw int64
		for i := at; i < end; i++ {
			s := sets[i]
			raw += flatCost984(s)
			for _, r := range s.roots {
				if _, ok := keyID[r.key]; !ok {
					keyID[r.key] = uint32(len(c.keys))
					c.keys = append(c.keys, r.key)
				}
				if _, ok := uuidID[r.uuid]; !ok {
					uuidID[r.uuid] = uint32(len(c.uuids))
					c.uuids = append(c.uuids, r.uuid)
				}
			}
		}
		// Exact immutable catalog shares existing string backing. Tables own
		// separate row arrays so retirement does not pin other row vectors.
		var est int64
		for i := at; i < end; i++ {
			est += 40 * int64(len(sets[i].roots))
		}
		use := est+catCost984(c) < raw
		if use {
			groups++
		}
		for i := at; i < end; i++ {
			s := sets[i]
			t := ordTable984{id: s.id, bucket: s.bucket, fp: s.fp}
			if !use {
				t.raw = s.roots
			} else {
				t.cat = c
				t.keys = make([]uint32, len(s.roots))
				t.uuids = make([]uint32, len(s.roots))
				t.sums = make([][32]byte, len(s.roots))
				for j, r := range s.roots {
					t.keys[j] = keyID[r.key]
					t.uuids[j] = uuidID[r.uuid]
					t.sums[j] = r.sha
				}
			}
			out[i] = t
		}
	}
	return
}
func steps984(sets []snapshotRootSet, packed []ordTable984) []reachStep {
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
func cpuOrd984() int64 {
	var r syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return r.Utime.Nano() + r.Stime.Nano()
}
func studySnapOrdinal984(t *testing.T, sets []snapshotRootSet) {
	wanted := steps984(sets, nil)
	var raw int64
	for _, s := range sets {
		raw += flatCost984(s)
	}
	for _, size := range []int{2, 4, 8, 16} {
		runtime.GC()
		var a, b runtime.MemStats
		runtime.ReadMemStats(&a)
		cpu, at := cpuOrd984(), time.Now()
		tabs, groups := makeOrd984(sets, size)
		buildCPU, buildWall := cpuOrd984()-cpu, time.Since(at)
		runtime.ReadMemStats(&b)
		seen := map[*ordCatalog984]bool{}
		var retained, worstSingle, flatSingle int64
		for i, tb := range tabs {
			n := tabCost984(tb)
			retained += n
			if tb.cat != nil && !seen[tb.cat] {
				seen[tb.cat] = true
				retained += catCost984(tb.cat)
			}
			if tb.cat != nil {
				n += catCost984(tb.cat)
			}
			if n > worstSingle {
				worstSingle = n
				flatSingle = flatCost984(sets[i])
			}
			if tb.id != sets[i].id || tb.bucket != sets[i].bucket || tb.fp != sets[i].fp || tb.n() != len(sets[i].roots) {
				t.Fatal("exact root boundaries")
			}
			for j, r := range sets[i].roots {
				if tb.root(j) != r {
					t.Fatal("exact root", i, j)
				}
			}
		}
		t.Logf("ord984 groupsize=%d active_catalogs=%d roots=%d raw=%d estimated_retained=%d max_single_survivor=%d original_corresponding=%d build_cpu_ns=%d build_wall=%s build_alloc=%d", size, groups, len(wanted), raw, retained, worstSingle, flatSingle, buildCPU, buildWall, b.TotalAlloc-a.TotalAlloc)
		for trial := 0; trial < 6; trial++ {
			for q := 0; q < 2; q++ {
				alt := (trial+q)%2 == 1
				runtime.GC()
				runtime.ReadMemStats(&a)
				cpu, at := cpuOrd984(), time.Now()
				var steps []reachStep
				for rep := 0; rep < 8; rep++ {
					if alt {
						steps = steps984(sets, tabs)
					} else {
						steps = steps984(sets, nil)
					}
				}
				wall, cpu := time.Since(at), cpuOrd984()-cpu
				runtime.ReadMemStats(&b)
				if !slices.Equal(steps, wanted) {
					t.Fatal("actual native reachStep row order/content")
				}
				t.Logf("ord984steps groupsize=%d trial=%d alt=%t cpu_ns=%d wall=%s alloc=%d", size, trial, alt, cpu, wall, b.TotalAlloc-a.TotalAlloc)
			}
		}
	}
}
