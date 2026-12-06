package main

import (
	"bytes"
	"fmt"
	"os"
	"runtime"
	"slices"
	"testing"
	"time"
)

func local194(t *testing.T, s *Store, x fixture156, compressed bool) (*packState, map[[32]byte]packLoc) {
	t.Helper()
	var c *packCompressor
	if compressed {
		c = newPackCompressor()
	}
	b, e := s.newPackBuilder(tierWarm, c, len(x.list))
	if e != nil {
		t.Fatal(e)
	}
	defer b.Abort()
	for _, r := range x.list {
		b.Add(r.sum, x.source[r.sum])
	}
	f, en, e := b.Finish()
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { _ = os.Remove(f) })
	info, _, e := verifyPackFile(f)
	if e != nil {
		t.Fatal(e)
	}
	info.path = f
	st := &packState{packs: []packInfo{info}}
	loc := make(map[[32]byte]packLoc, len(en))
	for _, q := range en {
		loc[q.sha] = packLoc{codec: q.codec, stored: q.stored, logical: q.logical, off: q.off, tier: tierWarm}
	}
	return st, loc
}
func TestLR94PhysicalTrials(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	for _, x := range fixtureList156(t) {
		r := instrument156(x.list, func(k [32]byte) ([]byte, error) { return x.source[k], nil }, nativeDictMaxBytes, true)
		if len(r.cands) == 0 {
			continue
		}
		finals := []int{}
		wide := 0
		for i, d := range r.cands {
			if d != nil {
				finals = append(finals, i)
				if wide == 0 || len(d.data) > len(r.cands[wide].data) {
					wide = i
				}
			}
		}
		slices.SortStableFunc(finals, func(i, j int) int {
			if r.nets[i] > r.nets[j] {
				return -1
			}
			if r.nets[i] < r.nets[j] {
				return 1
			}
			return 0
		})
		finals = append([]int{0}, finals[:min(2, len(finals))]...)
		if wide != 0 && !slices.Contains(finals, wide) {
			finals = append(finals, wide)
		}
		for _, compressed := range []bool{false, true} {
			st, loc := local194(t, s, x, compressed)
			for rep := 0; rep < 3; rep++ {
				for group := 0; group < 3; group++ {
					n := []int{3, 6, 9}[(group+rep)%3]
					sample := segment156(sortBySize156(x, seq156(x.list)), n)
					bodies := make([]probe156, len(sample.indices))
					var rp packHandles
					var a, b runtime.MemStats
					runtime.GC()
					runtime.ReadMemStats(&a)
					begin := time.Now()
					var logical, stored int64
					for j, i := range sample.indices {
						k := x.list[i].sum
						l := loc[k]
						body, e := st.readPackedH(k, l, &rp)
						if e != nil {
							t.Fatal(e)
						}
						logical += int64(l.logical)
						stored += int64(l.stored) + packRecordHeaderSize
						bodies[j] = probe156{body: body}
					}
					rp.close()
					readNS := time.Since(begin).Nanoseconds()
					for j, i := range sample.indices {
						if !bytes.Equal(bodies[j].body, x.source[x.list[i].sum]) {
							t.Fatal("read parity")
						}
					}
					begin = time.Now()
					flat := newPackCompressor()
					for i, b := range bodies {
						v, _ := flat.encodeIndependent(b.body)
						bodies[i].independent = len(v)
					}
					for _, j := range finals {
						_ = minima156(bodies, r.cands[j])
					}
					scoreNS := time.Since(begin).Nanoseconds()
					runtime.ReadMemStats(&b)
					fmt.Printf("LR94IO %s %t %d %d %d %d %d %d %d\n", x.name, compressed, rep, n, len(finals), logical, stored, readNS, scoreNS)
				}
			}
		}
	}
}
