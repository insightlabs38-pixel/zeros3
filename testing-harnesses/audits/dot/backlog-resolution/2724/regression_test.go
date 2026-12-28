package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"reflect"
	"runtime"
	"slices"
	"sort"
	"testing"
	"time"
)

type tailPage2706 struct{ rows []locRec }
type tailLevel2_2706 [16]*tailPage2706
type tailLevel1_2706 [16]*tailLevel2_2706
type tailIndex2706 [16]*tailLevel1_2706

func tailUpdate2706(old *tailIndex2706, entries []packEntry, pack uint32, t tier) (*tailIndex2706, int64) {
	q := *old
	recs := make([]locRec, len(entries))
	for i := range entries {
		recs[i] = mkLocRec(&entries[i], pack, t)
	}
	slices.SortFunc(recs, func(a, b locRec) int { return cmpLocRec(&a, &b) })
	var copied int64
	for i := 0; i < len(recs); {
		a := recs[i].sum[0] >> 4
		var l1 tailLevel1_2706
		if q[a] != nil {
			l1 = *q[a]
		}
		for i < len(recs) && recs[i].sum[0]>>4 == a {
			b := recs[i].sum[0] & 15
			var l2 tailLevel2_2706
			if l1[b] != nil {
				l2 = *l1[b]
			}
			for i < len(recs) && recs[i].sum[0]>>4 == a && recs[i].sum[0]&15 == b {
				c := recs[i].sum[1] >> 4
				j := i + 1
				for j < len(recs) && recs[j].sum[0]>>4 == a && recs[j].sum[0]&15 == b && recs[j].sum[1]>>4 == c {
					j++
				}
				var prev []locRec
				if l2[c] != nil {
					prev = l2[c].rows
				}
				next := make([]locRec, 0, len(prev)+j-i)
				x, y := 0, i
				for x < len(prev) && y < j {
					if cmpLocRec(&prev[x], &recs[y]) < 0 {
						next = append(next, prev[x])
						x++
					} else {
						next = append(next, recs[y])
						y++
					}
				}
				next = append(next, prev[x:]...)
				next = append(next, recs[y:j]...)
				l2[c] = &tailPage2706{next}
				copied += int64(len(next))
				i = j
			}
			l1[b] = &l2
		}
		q[a] = &l1
	}
	return &q, copied
}
func (q *tailIndex2706) lookup(sum [32]byte, gone uint64) (packLoc, bool) {
	a := q[sum[0]>>4]
	if a == nil {
		return packLoc{}, false
	}
	b := a[sum[0]&15]
	if b == nil {
		return packLoc{}, false
	}
	p := b[sum[1]>>4]
	if p == nil {
		return packLoc{}, false
	}
	i := sort.Search(len(p.rows), func(i int) bool { return bytes.Compare(p.rows[i].sum[:], sum[:]) >= 0 })
	if i == len(p.rows) || p.rows[i].sum != sum {
		return packLoc{}, false
	}
	for ; i < len(p.rows) && p.rows[i].sum == sum; i++ {
		if gone&(1<<p.rows[i].packIdx()) == 0 {
			return p.rows[i].loc(), true
		}
	}
	return packLoc{}, false
}

type level2724 struct {
	root *tailIndex2706
	n    int
}

func mergeTail2724(a, b *tailIndex2706) (*tailIndex2706, int) {
	q := *a
	copied := 0
	for i, x := range b {
		if x == nil {
			continue
		}
		if q[i] == nil {
			q[i] = x
			continue
		}
		l1 := *q[i]
		for j, y := range x {
			if y == nil {
				continue
			}
			if l1[j] == nil {
				l1[j] = y
				continue
			}
			l2 := *l1[j]
			for k, z := range y {
				if z == nil {
					continue
				}
				if l2[k] == nil {
					l2[k] = z
					continue
				}
				prev := l2[k].rows
				next := make([]locRec, 0, len(prev)+len(z.rows))
				u, v := 0, 0
				for u < len(prev) && v < len(z.rows) {
					if cmpLocRec(&prev[u], &z.rows[v]) <= 0 {
						next = append(next, prev[u])
						u++
					} else {
						next = append(next, z.rows[v])
						v++
					}
				}
				next = append(next, prev[u:]...)
				next = append(next, z.rows[v:]...)
				l2[k] = &tailPage2706{next}
				copied += len(next)
			}
			l1[j] = &l2
		}
		q[i] = &l1
	}
	return &q, copied
}
func appendLevel2724(old []level2724, ent []packEntry, pack uint32, t tier) ([]level2724, int) {
	q, _ := tailUpdate2706(&tailIndex2706{}, ent, pack, t)
	next := append(slices.Clone(old), level2724{q, len(ent)})
	total := 0
	for _, l := range next {
		total += l.n
	}
	r := locRatio(total, locMaxLevels)
	copied := 0
	for n := len(next); n >= 2; n = len(next) {
		a, b := next[n-2], next[n-1]
		i := -1
		if a.n <= locSyncMerge && b.n <= locSyncMerge && (r*b.n >= a.n || n > locMaxLevels) {
			i = n - 2
		} else if n > locMaxLevels {
			i = n - 2
			if n >= 3 && a.n > locSyncMerge && (b.n <= locSyncMerge || next[n-3].n < b.n) {
				i = n - 3
			}
		}
		if i < 0 {
			break
		}
		m, c := mergeTail2724(next[i].root, next[i+1].root)
		copied += c
		next = slices.Concat(next[:i], []level2724{{m, next[i].n + next[i+1].n}}, next[i+2:])
	}
	return next, copied
}
func levelsLookup2724(ls []level2724, sum [32]byte, mask uint64) (packLoc, bool) {
	var best packLoc
	ok := false
	for _, l := range ls {
		a, yes := l.root.lookup(sum, mask)
		if yes && (!ok || a.tier < best.tier) {
			best, ok = a, true
		}
	}
	return best, ok
}
func levelsAll2724(ls []level2724, sum [32]byte, mask uint64) []packLoc {
	var dst []packLoc
	for _, l := range ls {
		a := l.root[sum[0]>>4]
		if a == nil {
			continue
		}
		b := a[sum[0]&15]
		if b == nil {
			continue
		}
		p := b[sum[1]>>4]
		if p == nil {
			continue
		}
		i := sort.Search(len(p.rows), func(i int) bool { return bytes.Compare(p.rows[i].sum[:], sum[:]) >= 0 })
		for ; i < len(p.rows) && p.rows[i].sum == sum; i++ {
			r := p.rows[i]
			if mask&(1<<r.packIdx()) == 0 {
				dst = append(dst, r.loc())
			}
		}
	}
	slices.SortStableFunc(dst, func(a, b packLoc) int {
		if a.tier < b.tier {
			return -1
		}
		if a.tier > b.tier {
			return 1
		}
		return 0
	})
	return dst
}
func TestBacklogTailLevel2724(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	source, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	var packs []packInfo
	var rows [][]packEntry
	ts := []tier{tierCold, tierCold, tierWarm, tierHot}
	queries := map[[32]byte]bool{}
	for k, tierNow := range ts {
		b, e := s.newPackBuilder(tierNow, nil, 4096)
		must(e)
		seen := map[[32]byte]bool{}
		for i := 0; i < 4096; i++ {
			off := (i + k*1024) * 512
			v := source[off : off+512]
			sum := sha256.Sum256(v)
			if seen[sum] {
				continue
			}
			seen[sum] = true
			queries[sum] = true
			b.addEncoded(sum, len(v), v, packCodecRaw)
		}
		path, ent, e := b.Finish()
		must(e)
		_, exact, e := verifyPackFile(path)
		must(e)
		if len(exact) != len(ent) {
			t.Fatal("actual rows")
		}
		info, e := s.publishPack(tierNow, path, ent)
		must(e)
		packs = append(packs, info)
		rows = append(rows, ent)
	}
	for i := 0; i < 1000; i++ {
		queries[sha256.Sum256([]byte(fmt.Sprint(i)))] = true
	}
	for _, batch := range []int{1, 16, 64} {
		for rep := 0; rep < 3; rep++ {
			var st, old *packState
			var ls, lsOld []level2724
			for j := 0; j < 2; j++ {
				arm := (rep + j) % 2
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				at := time.Now()
				var copyN int64
				if arm == 0 {
					st = &packState{packs: packs}
					before := locSyncRecordsIn.Load()
					for phase := 0; phase < 8; phase++ {
						for k, ent := range rows {
							lo, hi := len(ent)*phase/8, len(ent)*(phase+1)/8
							for i := lo; i < hi; i += batch {
								st, e = st.withRecords(uint32(k), ts[k], ent[i:min(i+batch, hi)], nil)
								must(e)
							}
						}
						if phase == 3 {
							old = st
						}
					}
					copyN = locSyncRecordsIn.Load() - before
				} else {
					ls = nil
					for phase := 0; phase < 8; phase++ {
						for k, ent := range rows {
							lo, hi := len(ent)*phase/8, len(ent)*(phase+1)/8
							for i := lo; i < hi; i += batch {
								var c int
								ls, c = appendLevel2724(ls, ent[i:min(i+batch, hi)], uint32(k), ts[k])
								copyN += int64(c)
							}
						}
						if phase == 3 {
							lsOld = ls
						}
					}
				}
				wall := time.Since(at)
				runtime.ReadMemStats(&b)
				t.Logf("actual batch=%d rep=%d arm=%d publish wall=%s alloc=%d merge copied rows=%d", batch, rep, arm, wall, b.TotalAlloc-a.TotalAlloc, copyN)
			}
			for _, snap := range []struct {
				st *packState
				ls []level2724
			}{{old, lsOld}, {st, ls}} {
				if len(snap.st.levels) != len(snap.ls) {
					t.Fatal("level geometry")
				}
				for i, l := range snap.st.levels {
					if l.size() != snap.ls[i].n {
						t.Fatal("level row count")
					}
				}
				for _, mask := range []uint64{0, 1, 2, 3, 4, 8, 12, 15} {
					var ids []int32
					for k := range packs {
						if mask&(1<<k) != 0 {
							ids = append(ids, int32(k))
						}
					}
					st := snap.st.withoutPacks(ids)
					for sum := range queries {
						a, ao := st.lookup(sum)
						b, bo := levelsLookup2724(snap.ls, sum, mask)
						if ao != bo || ao && a != b {
							t.Fatal("exact selection", batch, mask)
						}
						if !reflect.DeepEqual(st.appendLocs(nil, sum), levelsAll2724(snap.ls, sum, mask)) {
							t.Fatal("exact fallback order", batch, mask)
						}
					}
				}
			}
		}
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
