package main

import (
	"bytes"
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math/rand"
	"os"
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

func tailUpdate2706(old *tailIndex2706, entries []packEntry) (*tailIndex2706, int64) {
	q := *old
	recs := make([]locRec, len(entries))
	for i := range entries {
		recs[i] = mkLocRec(&entries[i], 0, tierCold)
	}
	slices.SortFunc(recs, func(a, b locRec) int { return bytes.Compare(a.sum[:], b.sum[:]) })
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
					if bytes.Compare(prev[x].sum[:], recs[y].sum[:]) < 0 {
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
func (q *tailIndex2706) lookup(sum [32]byte) (packLoc, bool) {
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
	return p.rows[i].loc(), true
}
func TestBacklogActiveTailPersistent2706(t *testing.T) {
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
	must(s.CreateBucket("fixture"))
	const n = 16384
	const size = 512
	b, e := s.newPackBuilder(tierCold, nil, n)
	must(e)
	data := map[[32]byte][]byte{}
	for i := 0; i < n; i++ {
		v := src[i*size : (i+1)*size]
		sum := sha256.Sum256(v)
		if _, dup := data[sum]; dup {
			continue
		}
		data[sum] = v
		b.addEncoded(sum, len(v), v, packCodecRaw)
	}
	path, entries, e := b.Finish()
	must(e)
	_, exact, e := verifyPackFile(path)
	must(e)
	if len(exact) != len(entries) || len(entries) < 12000 {
		t.Fatal("actual physical rows", len(entries))
	}
	info, e := s.publishPack(tierCold, path, entries)
	must(e)
	// Real physical source pack, replay the actual row stream as immutable
	// active-segment publication snapshots (no duplicate or retirement).
	queries := make([][32]byte, 0, 2*len(entries))
	for i, x := range entries {
		queries = append(queries, x.sha, sha256.Sum256([]byte(fmt.Sprintf("absent/%d", i))))
	}
	rng := rand.New(rand.NewSource(2706))
	rng.Shuffle(len(queries), func(i, j int) { queries[i], queries[j] = queries[j], queries[i] })
	for _, batch := range []int{1, 8, 64} {
		for rep := 0; rep < 3; rep++ {
			var stock *packState
			var alt *tailIndex2706
			var stockOld *packState
			var altOld *tailIndex2706
			mid := len(entries) / 2 / batch * batch
			for a0 := 0; a0 < 2; a0++ {
				arm := (a0 + rep) % 2
				runtime.GC()
				var m0, m1 runtime.MemStats
				runtime.ReadMemStats(&m0)
				before := locSyncRecordsIn.Load()
				at := time.Now()
				var copied int64
				if arm == 0 {
					stock = &packState{packs: []packInfo{info}}
					for i := 0; i < len(entries); i += batch {
						stock, e = stock.withRecords(0, tierCold, entries[i:min(i+batch, len(entries))], nil)
						must(e)
						if i+batch == mid {
							stockOld = stock
						}
					}
					copied = locSyncRecordsIn.Load() - before
				} else {
					alt = &tailIndex2706{}
					for i := 0; i < len(entries); i += batch {
						var c int64
						alt, c = tailUpdate2706(alt, entries[i:min(i+batch, len(entries))])
						copied += c
						if i+batch == mid {
							altOld = alt
						}
					}
				}
				wall := time.Since(at)
				runtime.ReadMemStats(&m1)
				t.Logf("actual rows=%d batch=%d rep=%d arm=%d copy rows=%d publish wall=%s alloc=%d", len(entries), batch, rep, arm, copied, wall, m1.TotalAlloc-m0.TotalAlloc)
			}
			if stockOld == nil || altOld == nil || len(stock.clash) != 0 {
				t.Fatal("actual snapshots or clash")
			}
			for i, x := range entries {
				a, ao := stock.lookup(x.sha)
				d, do := alt.lookup(x.sha)
				if !ao || !do || a != d {
					t.Fatal("exact physical lookup", i)
				}
				aa, aaok := stockOld.lookup(x.sha)
				dd, ddok := altOld.lookup(x.sha)
				if aaok != ddok || aaok != (i < mid) || aaok && aa != dd {
					t.Fatal("exact older immutable snapshot", i)
				}
			}
			for a0 := 0; a0 < 2; a0++ {
				arm := (a0 + rep) % 2
				at := time.Now()
				hits := 0
				for j := 0; j < 4; j++ {
					for _, sum := range queries {
						var got packLoc
						var ok bool
						if arm == 0 {
							got, ok = stock.lookup(sum)
						} else {
							got, ok = alt.lookup(sum)
						}
						if ok {
							hits++
							if int(got.logical) != size {
								t.Fatal("exact selected length")
							}
						}
					}
				}
				if hits != 4*len(entries) {
					t.Fatal("actual positive/negative lookup", hits)
				}
				t.Logf("actual rows=%d batch=%d rep=%d arm=%d mixed lookup wall=%s hits=%d", len(entries), batch, rep, arm, time.Since(at), hits)
			}
		}
	}
	// Real selected native current objects and exact deep pack/source proof.
	for i, x := range entries[:256] {
		v := data[x.sha]
		md := md5.Sum(v)
		k := fmt.Sprintf("sample/%03d", i)
		m := buildManifestV1FromRefs([]chunkRef{{SHA256: hex.EncodeToString(x.sha[:]), Length: int64(len(v))}}, int64(len(v)), x.sha, hex.EncodeToString(md[:]), "application/octet-stream", nil)
		_, _, e = s.publish(publicationIntent{bucket: "fixture", key: k, man: m})
		must(e)
		_, got, e := s.GetObject("fixture", k)
		must(e)
		if !bytes.Equal(v, got) {
			t.Fatal("exact native sample", i)
		}
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
