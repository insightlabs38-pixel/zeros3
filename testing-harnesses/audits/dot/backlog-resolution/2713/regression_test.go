package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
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

func TestBacklogTailMultiPack2713(t *testing.T) {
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
	queries := map[[32]byte][]byte{}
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
			queries[sum] = v
			b.addEncoded(sum, len(v), v, packCodecRaw)
		}
		path, ent, e := b.Finish()
		must(e)
		_, exact, e := verifyPackFile(path)
		must(e)
		if len(exact) != len(ent) {
			t.Fatal("native physical rows")
		}
		info, e := s.publishPack(tierNow, path, ent)
		must(e)
		packs = append(packs, info)
		rows = append(rows, ent)
	}
	for i := 0; i < 1000; i++ {
		queries[sha256.Sum256([]byte(fmt.Sprintf("missing%d", i)))] = nil
	}
	stock := &packState{packs: packs}
	alt := &tailIndex2706{}
	var oldStock *packState
	var oldAlt *tailIndex2706
	for phase := 0; phase < 8; phase++ {
		for k, ent := range rows {
			lo, hi := len(ent)*phase/8, len(ent)*(phase+1)/8
			for i := lo; i < hi; i += 16 {
				part := ent[i:min(i+16, hi)]
				stock, e = stock.withRecords(uint32(k), ts[k], part, nil)
				must(e)
				alt, _ = tailUpdate2706(alt, part, uint32(k), ts[k])
			}
		}
		if phase == 3 {
			oldStock, oldAlt = stock, alt
		}
	}
	if len(stock.clash) != 0 {
		t.Fatal(stock.clash)
	}
	for _, snap := range []struct {
		name  string
		stock *packState
		alt   *tailIndex2706
	}{{"old", oldStock, oldAlt}, {"current", stock, alt}} {
		for _, mask := range []uint64{0, 1, 2, 3, 4, 8, 12, 15} {
			var ids []int32
			for k := range packs {
				if mask&(1<<k) != 0 {
					ids = append(ids, int32(k))
				}
			}
			st := snap.stock.withoutPacks(ids)
			mismatch, hit, miss := 0, 0, 0
			for sum := range queries {
				a, ao := st.lookup(sum)
				b, bo := snap.alt.lookup(sum, mask)
				if ao != bo || ao && a != b {
					mismatch++
				}
				if ao {
					hit++
				} else {
					miss++
				}
			}
			t.Logf("actual %s retired=%#x hit=%d miss=%d preference mismatches=%d", snap.name, mask, hit, miss, mismatch)
			if mismatch != 0 {
				t.Errorf("exact historical selection mismatch")
			}
		}
	}
	ver, e := s.Verify(true)
	must(e)
	if !ver.OK() {
		t.Fatal(ver.Issues)
	}
}
