package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math/rand"
	"reflect"
	"runtime"
	"slices"
	"sync"
	"testing"
	"time"
)

func ma2713Fixture(t testing.TB, n int) (*Store, *digestTable, []wholeMember) {
	t.Helper()
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { s.Close() })
	tbl := newDigestTable(0)
	var ms []wholeMember
	r := rand.New(rand.NewSource(2713))
	var b [101]byte
	for m := 0; m < 16; m++ {
		var payload bytes.Buffer
		w := wholeMember{}
		for j := m; j < n; j += 16 {
			if _, e := r.Read(b[:]); e != nil {
				t.Fatal(e)
			}
			d := sha256.Sum256(b[:])
			if _, e := s.casWriteSum(d, b[:]); e != nil {
				t.Fatal(e)
			}
			c, _ := tbl.add(d, int64(len(b)))
			w.refs = append(w.refs, uint32(c))
			payload.Write(b[:])
		}
		w.total = int64(payload.Len())
		w.want = sha256.Sum256(payload.Bytes())
		ms = append(ms, w)
	}
	return s, tbl, ms
}
func ma2713Reports(run func(*digestTable, []wholeMember, *wholePlan, int, func(int, string, string)), tbl *digestTable, ms []wholeMember, p *wholePlan, w int) []string {
	var out []string
	var mu sync.Mutex
	run(tbl, ms, p, w, func(j int, k, d string) {
		mu.Lock()
		defer mu.Unlock()
		out = append(out, fmt.Sprintf("%d|%s|%s", j, k, d))
	})
	slices.Sort(out)
	return out
}
func TestMA2713UniqueReadRingExact(t *testing.T) {
	s, tbl, ms := ma2713Fixture(t, 1537)
	for _, wantDamage := range []bool{false, true} {
		if wantDamage {
			ms[0].total++
			ms[1].want = [32]byte{}
			for _, i := range []int{31, 511, 901} {
				corruptChunkAnyLayout(t, s, tbl.keys[i])
			}
		}
		for _, share := range []bool{false, true} {
			members := slices.Clone(ms)
			if share {
				members = append(members, ms[2])
			}
			for _, cap := range []int64{0, 1 << 20} {
				p := planWhole(tbl, members, s.wholeOrder(tbl, members), cap)
				if (!share || cap == 0) != (len(p.reads) == len(p.seqR)) {
					t.Fatal("fixture does not exercise requested branch")
				}
				for _, w := range []int{1, 2, 4, 9} {
					old := ma2713Reports(s.ma2713StockRunWhole, tbl, members, p, w)
					got := ma2713Reports(s.runWhole, tbl, members, p, w)
					if !reflect.DeepEqual(old, got) || !wantDamage && len(got) != 0 || wantDamage && len(got) < 2 {
						t.Fatal(w, share, cap, old, got)
					}
				}
			}
		}
	}
}
func TestMA2713PairedNoReuseExecution(t *testing.T) {
	s, tbl, ms := ma2713Fixture(t, 32768)
	p := planWhole(tbl, ms, s.wholeOrder(tbl, ms), 64<<20)
	if len(p.reads) != len(p.seqR) {
		t.Fatal("fixture unexpectedly reused a read")
	}
	for _, w := range []int{1, 4} {
		modes := []struct {
			name string
			fn   func(*digestTable, []wholeMember, *wholePlan, int, func(int, string, string))
		}{{"stock", s.ma2713StockRunWhole}, {"ring", s.runWhole}}
		for _, x := range modes {
			if a := ma2713Reports(x.fn, tbl, ms, p, w); len(a) != 0 {
				t.Fatal(a)
			}
		}
		for i := 0; i < 5; i++ {
			for j := range 2 {
				x := modes[(i+j)%2]
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				start := time.Now()
				got := ma2713Reports(x.fn, tbl, ms, p, w)
				elapsed := time.Since(start)
				runtime.ReadMemStats(&b)
				if len(got) != 0 {
					t.Fatal(got)
				}
				t.Logf("MA2713 workers=%d pair=%d mode=%s elapsed_ns=%d alloc=%d", w, i, x.name, elapsed.Nanoseconds(), b.TotalAlloc-a.TotalAlloc)
			}
		}
	}
}
