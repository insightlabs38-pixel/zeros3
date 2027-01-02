package compactdegree

import (
	"bufio"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"hash/maphash"
	"math"
	"os"
	"runtime"
	"slices"
	"testing"
	"time"
)

type slot struct {
	k int64
	n uint64
}
type countTable struct {
	slots       []slot
	size, limit int
	seed        maphash.Seed
	maxProbe    int
}

func power(n int) int {
	v := 1
	for v < n {
		v *= 2
	}
	return v
}
func newTable(limit, upper int) (*countTable, bool) {
	n := power(max(8, (upper*4+2)/3))
	if n > limit/16 {
		n = 8
		for n <= limit/32 {
			n *= 2
		}
	}
	if n > limit/16 || n < 8 {
		return nil, false
	}
	return &countTable{slots: make([]slot, n), limit: limit, seed: maphash.MakeSeed()}, true
}
func (t *countTable) find(k int64) (int, bool) {
	mask := len(t.slots) - 1
	i := int(maphash.Comparable(t.seed, k) & uint64(mask))
	for probe := 0; probe < 128 && probe < len(t.slots); probe++ {
		if probe+1 > t.maxProbe {
			t.maxProbe = probe + 1
		}
		s := t.slots[i]
		if s.n == 0 || s.k == k {
			return i, true
		}
		i = (i + 1) & mask
	}
	return 0, false
}
func (t *countTable) add(k int64) bool {
	i, ok := t.find(k)
	if !ok {
		return false
	}
	if t.slots[i].n != 0 {
		if t.slots[i].n == math.MaxUint64 {
			return false
		}
		t.slots[i].n++
		return true
	}
	if t.size+1 > len(t.slots)*3/4 {
		old := t.slots
		if len(old) > t.limit/48 {
			return false
		} // actual overlap old+2x new16B each
		next := &countTable{slots: make([]slot, 2*len(old)), limit: t.limit, seed: maphash.MakeSeed()}
		for _, s := range old {
			if s.n == 0 {
				continue
			}
			j, ok := next.find(s.k)
			if !ok {
				return false
			}
			next.slots[j] = s
			next.size++
		}
		j, ok := next.find(k)
		if !ok {
			return false
		}
		next.slots[j] = slot{k, 1}
		next.size++
		next.maxProbe = max(next.maxProbe, t.maxProbe)
		*t = *next
		return true
	}
	t.slots[i] = slot{k, 1}
	t.size++
	return true
}
func (t *countTable) get(k int64) uint64 {
	i, ok := t.find(k)
	if !ok || t.slots[i].n == 0 {
		return 0
	}
	return t.slots[i].n
}

type event struct{ T, V int64 }

func TestExactDegreeTable5502(t *testing.T) {
	f, e := os.Open(os.Getenv("ZS_PYPI5500"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	g, e := gzip.NewReader(f)
	if e != nil {
		t.Fatal(e)
	}
	defer g.Close()
	var rows []event
	sc := bufio.NewScanner(g)
	sc.Buffer(make([]byte, 65536), 1<<20)
	for sc.Scan() {
		var x event
		if e = json.Unmarshal(sc.Bytes(), &x); e != nil {
			t.Fatal(e)
		}
		rows = append(rows, x)
	}
	if sc.Err() != nil || len(rows) != 21559 {
		t.Fatal(sc.Err(), len(rows))
	}
	source := rows[1024:7168]
	var times []int64
	for _, x := range source {
		times = append(times, x.T)
	}
	slices.Sort(times)
	var checksum uint64
	for _, percent := range []int{5, 50, 100, 250, 500, 950} {
		cutoff := times[min(len(times)-1, len(times)*percent/1000)]
		var values []int64
		for _, x := range source {
			if x.T <= cutoff {
				values = append(values, x.V)
			}
		}
		values = append(values, 0, math.MinInt64, math.MaxInt64, 0)
		truth := map[int64]uint64{}
		for _, x := range values {
			truth[x]++
		}
		for _, budget := range []int{32 << 10, 64 << 10, 128 << 10, 256 << 10} {
			tab, ok := newTable(budget, len(values))
			if !ok {
				t.Fatal("initial")
			}
			admitted := true
			for _, v := range values {
				if !tab.add(v) {
					admitted = false
					break
				}
			}
			if !admitted {
				t.Logf("pct%d budget%d unique%d declined slots%d", percent, budget, len(truth), len(tab.slots))
				continue
			}
			if tab.size != len(truth) {
				t.Fatal("cardinality")
			}
			for k, n := range truth {
				if tab.get(k) != n {
					t.Fatal(k, n)
				}
			}
			for _, x := range rows {
				if tab.get(x.V) != truth[x.V] {
					t.Fatal("lookup")
				}
			}
			var pointerTime, compactTime time.Duration
			var pointerAlloc, compactAlloc uint64
			var expected uint64
			for round := 0; round < 8; round++ {
				for _, compact := range []bool{round%2 == 0, round%2 != 0} {
					var before, after runtime.MemStats
					runtime.ReadMemStats(&before)
					start := time.Now()
					var sum uint64
					if compact {
						tab, ok := newTable(budget, len(values))
						if !ok {
							t.Fatal("repeat initial")
						}
						for _, v := range values {
							if !tab.add(v) {
								t.Fatal("repeat bounded probe")
							}
						}
						for _, x := range rows {
							sum += tab.get(x.V)
						}
					} else {
						m := map[int64]*uint64{}
						for _, v := range values {
							if n := m[v]; n != nil {
								*n++
							} else {
								n := new(uint64)
								*n = 1
								m[v] = n
							}
						}
						for _, x := range rows {
							if n := m[x.V]; n != nil {
								sum += *n
							}
						}
					}
					end := time.Since(start)
					runtime.ReadMemStats(&after)
					if compact {
						compactTime += end
						compactAlloc += after.TotalAlloc - before.TotalAlloc
					} else {
						pointerTime += end
						pointerAlloc += after.TotalAlloc - before.TotalAlloc
					}
					if expected == 0 {
						expected = sum
					} else if sum != expected {
						t.Fatal("checksum")
					}
				}
			}
			checksum += expected
			t.Logf("pct%d budget%d rows%d unique%d slots%d slotBytes%d maxProbe%d checksum%d pointerNs%d compactNs%d pointerAlloc%d compactAlloc%d", percent, budget, len(values), len(truth), len(tab.slots), 16*len(tab.slots), tab.maxProbe, expected, pointerTime.Nanoseconds(), compactTime.Nanoseconds(), pointerAlloc, compactAlloc)
		}
	}
	// Exact overflow refusal leaves count unchanged.
	tab, _ := newTable(1024, 8)
	i, ok := tab.find(math.MinInt64)
	if !ok {
		t.Fatal("find")
	}
	tab.slots[i] = slot{math.MinInt64, math.MaxUint64}
	tab.size = 1
	if tab.add(math.MinInt64) || tab.get(math.MinInt64) != math.MaxUint64 {
		t.Fatal("overflow")
	}
	fmt.Println("all exact checksum", checksum)
}
