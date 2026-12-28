package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"reflect"

	"slices"
	"sort"
	"testing"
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

func levelGoneCount2735(l level2724, mask uint64) int {
	n := 0
	for _, a := range l.root {
		if a == nil {
			continue
		}
		for _, b := range a {
			if b == nil {
				continue
			}
			for _, p := range b {
				if p == nil {
					continue
				}
				for _, r := range p.rows {
					if mask&(1<<r.packIdx()) != 0 {
						n++
					}
				}
			}
		}
	}
	return n
}
func cleanLevel2735(l level2724, mask uint64) level2724 {
	if mask == 0 {
		return l
	}
	q := *l.root
	n := l.n
	for i, a := range q {
		if a == nil {
			continue
		}
		var l1 tailLevel1_2706
		changed1 := false
		for j, b := range a {
			if b == nil {
				continue
			}
			var l2 tailLevel2_2706
			changed2 := false
			for k, p := range b {
				if p == nil {
					continue
				}
				gone := 0
				for _, r := range p.rows {
					if mask&(1<<r.packIdx()) != 0 {
						gone++
					}
				}
				if gone == 0 {
					continue
				}
				if !changed2 {
					l2 = *b
					changed2 = true
				}
				n -= gone
				if len(p.rows) == gone {
					l2[k] = nil
					continue
				}
				v := make([]locRec, 0, len(p.rows)-gone)
				for _, r := range p.rows {
					if mask&(1<<r.packIdx()) == 0 {
						v = append(v, r)
					}
				}
				l2[k] = &tailPage2706{v}
			}
			if changed2 {
				if !changed1 {
					l1 = *a
					changed1 = true
				}
				l1[j] = &l2
			}
		}
		if changed1 {
			q[i] = &l1
		}
	}
	return level2724{&q, n}
}
func mergeAt2735(ls []level2724, i, j int, mask uint64) []level2724 {
	m := cleanLevel2735(ls[i], mask)
	for k := i + 1; k <= j; k++ {
		n := cleanLevel2735(ls[k], mask)
		q, _ := mergeTail2724(m.root, n.root)
		m = level2724{q, m.n + n.n}
	}
	var add []level2724
	if m.n > 0 {
		add = []level2724{m}
	}
	return slices.Concat(ls[:i], add, ls[j+1:])
}
func appendFrozen2735(old []level2724, ent []packEntry, pack uint32, tierNow tier, frozen map[*tailIndex2706]bool, mask uint64) []level2724 {
	q, _ := tailUpdate2706(&tailIndex2706{}, ent, pack, tierNow)
	ls := append(slices.Clone(old), level2724{q, len(ent)})
	total := 0
	for _, l := range ls {
		total += l.n
	}
	r := locRatio(total, locMaxLevels)
	for n := len(ls); n >= 2; n = len(ls) {
		a, b := ls[n-2], ls[n-1]
		free := !frozen[a.root] && !frozen[b.root]
		i := -1
		if free && a.n <= locSyncMerge && b.n <= locSyncMerge && (r*b.n >= a.n || n > locMaxLevels) {
			i = n - 2
		} else if n > locMaxLevels && free {
			i = n - 2
			if n >= 3 && a.n > locSyncMerge && !frozen[ls[n-3].root] && (b.n <= locSyncMerge || ls[n-3].n < b.n) {
				i = n - 3
			}
		}
		if i < 0 {
			break
		}
		ls = mergeAt2735(ls, i, i+1, mask)
	}
	return ls
}
func settled2735(ls []level2724, mask uint64) []level2724 {
	for {
		i, j := -1, -1
		for k, l := range ls {
			if l.n >= locPurgeMinRec && 4*levelGoneCount2735(l, mask) >= l.n {
				i, j = k, k
				break
			}
		}
		if i < 0 {
			total := 0
			for _, l := range ls {
				total += l.n
			}
			r := locRatio(total, locMaxLevels)
			for k := len(ls) - 1; k >= 1; k-- {
				if r*ls[k].n >= ls[k-1].n {
					i, j = k-1, k
					break
				}
			}
		}
		if i < 0 && len(ls) > locMaxLevels {
			for k := 1; k < len(ls); k++ {
				if j < 0 || ls[k].n+ls[k-1].n < ls[j].n+ls[j-1].n {
					i, j = k-1, k
				}
			}
		}
		if i < 0 {
			return ls
		}
		ls = mergeAt2735(ls, i, j, mask)
	}
}
func TestBacklogTailRetireFrozen2735(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	src, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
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
			v := src[off : off+512]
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
		_, verified, e := verifyPackFile(path)
		must(e)
		if len(verified) != len(ent) {
			t.Fatal("physical rows")
		}
		info, e := s.publishPack(tierNow, path, ent)
		must(e)
		packs = append(packs, info)
		rows = append(rows, ent)
	}
	for i := 0; i < 1000; i++ {
		queries[sha256.Sum256([]byte(fmt.Sprint(i)))] = true
	}
	st := &packState{packs: packs}
	var ls []level2724
	fs := map[*locIndex]bool{}
	ft := map[*tailIndex2706]bool{}
	var mask uint64
	type snap struct {
		st   *packState
		ls   []level2724
		mask uint64
	}
	var snaps []snap
	shape := func() {
		if len(st.levels) != len(ls) {
			t.Fatal("exact level count", len(st.levels), len(ls))
		}
		for j, l := range ls {
			if st.levels[j].size() != l.n {
				t.Fatal("exact level size", j, st.levels[j].size(), l.n)
			}
		}
	}
	for phase := 0; phase < 8; phase++ {
		for k, ent := range rows {
			if mask&(1<<k) != 0 {
				continue
			}
			lo, hi := len(ent)*phase/8, len(ent)*(phase+1)/8
			for i := lo; i < hi; i += 16 {
				part := ent[i:min(i+16, hi)]
				st, e = st.withRecords(uint32(k), ts[k], part, fs)
				must(e)
				ls = appendFrozen2735(ls, part, uint32(k), ts[k], ft, mask)
				shape()
			}
		}
		if phase == 2 || phase == 4 {
			snaps = append(snaps, snap{st, ls, mask})
		}
		if phase == 2 {
			fs[st.levels[len(st.levels)-1]] = true
			ft[ls[len(ls)-1].root] = true
		}
		if phase == 3 {
			st = st.withoutPacks([]int32{0})
			mask = 1
			shape()
		}
		if phase == 5 {
			fs = map[*locIndex]bool{}
			ft = map[*tailIndex2706]bool{}
		}
	}
	snaps = append(snaps, snap{st, ls, mask})
	st = st.settled()
	ls = settled2735(ls, mask)
	shape()
	snaps = append(snaps, snap{st, ls, mask})
	for i, q := range snaps {
		for sum := range queries {
			a, ao := q.st.lookup(sum)
			b, bo := levelsLookup2724(q.ls, sum, q.mask)
			if ao != bo || ao && a != b {
				t.Fatal("exact snapshot best", i)
			}
			if !reflect.DeepEqual(q.st.appendLocs(nil, sum), levelsAll2724(q.ls, sum, q.mask)) {
				t.Fatal("exact snapshot fallback order", i)
			}
		}
		t.Logf("actual snapshot=%d retired mask=%#x levels=%d exact queries=%d", i, q.mask, len(q.ls), len(queries))
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
