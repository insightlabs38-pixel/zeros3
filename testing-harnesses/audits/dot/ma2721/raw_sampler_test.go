package main

import (
	"encoding/binary"
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
	"testing"
)

func ma2721Input(n, shape int, seed uint64) ([]packEntry, *liveSet) {
	es := make([]packEntry, n)
	r := rand.New(rand.NewPCG(seed, 43))
	l := &liveSet{chunks: newDigestTable(0), manifests: newDigestTable(0)}
	for i := range es {
		d := &es[i]
		binary.LittleEndian.PutUint64(d.sha[:], r.Uint64())
		binary.LittleEndian.PutUint64(d.sha[8:], uint64(i))
		d.off = uint64(i)
		d.logical = uint32(r.IntN(32768))
		if shape == 1 {
			d.logical = uint32(i % 3)
		}
		if i%9 == 0 {
			d.codec = packCodecDict
		}
		if shape != 3 && (shape != 2 || i%5 == 0) {
			l.chunks.add(d.sha, int64(d.logical))
		}
	}
	return es, l
}
func ma2721StockPositions(es []packEntry, l *liveSet, seed uint64) (p [rawSampleStrata]int, total int64) {
	es = slices.DeleteFunc(es, func(e packEntry) bool { return isPackDict(e.codec) || !l.has(e.sha) })
	ends := make([]int64, len(es))
	for i, e := range es {
		total += int64(e.logical)
		ends[i] = total
	}
	if total == 0 {
		return
	}
	rng := rand.New(rand.NewPCG(seed, uint64(total)))
	for j, k := range rawSampleOrder {
		a, z := int64(k)*total/rawSampleStrata, (int64(k)+1)*total/rawSampleStrata
		i, _ := slices.BinarySearch(ends, a+rng.Int64N(max(1, z-a))+1)
		p[j] = int(es[i].off)
	}
	return
}
func TestMA2721SamplePositionsExact(t *testing.T) {
	for trial := 0; trial < 250; trial++ {
		n := trial * 13 % 753
		if trial >= 246 {
			n = 524288
		}
		es, l := ma2721Input(n, trial%4, uint64(trial))
		copyForStock := slices.Clone(es)
		a, at := ma2721StockPositions(copyForStock, l, uint64(trial)*77)
		b, bt := rawSampleIndices(es, l, uint64(trial)*77)
		if a != b || at != bt {
			t.Fatal(trial, at, bt, a, b)
		}
		for i, e := range es {
			if int(e.off) != i {
				t.Fatal("input order changed", trial, i)
			}
		}
	}
}

func TestMA2721PhysicalSampleExact(t *testing.T) {
	s, ref, _ := controlledPacks(t, []int{100, 30, 0, 50})
	rr := reachabilityResult{ReferencedChunks: ref, JournalOK: true}
	live := rr.liveSet()
	st := s.packSnap()
	for _, u := range s.packUsages(ref) {
		_, entries, e := loadPackFile(st.packs[u.idx].path)
		mustOK(t, e)
		for _, limit := range []int64{0, 32 << 10, 128 << 10, 1 << 20} {
			a, b := newRawSampler(st, live, 0), newRawSampler(st, live, 0)
			p, e1 := a.ma2721StockSaving(u, slices.Clone(entries), limit)
			q, e2 := b.savingOf(u, entries, limit)
			a.close()
			b.close()
			if math.Float64bits(p) != math.Float64bits(q) || fmt.Sprint(e1) != fmt.Sprint(e2) || a.read != b.read {
				t.Fatal("physical sampled pricing or byte budget changed", u.ID, limit, p, q, e1, e2, a.read, b.read)
			}
		}
	}
}

var ma2721Result [rawSampleStrata]int

func BenchmarkMA2721SelectSamples(b *testing.B) {
	for _, c := range []struct{ n, shape int }{{96, 0}, {2048, 1}, {32768, 0}, {32768, 2}, {262144, 0}, {262144, 2}, {262144, 3}} {
		es, l := ma2721Input(c.n, c.shape, 7)
		for _, p := range []struct {
			name string
			f    func([]packEntry, *liveSet, uint64) ([rawSampleStrata]int, int64)
		}{{"stock", ma2721StockPositions}, {"blocked", rawSampleIndices}} {
			b.Run(fmt.Sprintf("%d/%d/%s", c.n, c.shape, p.name), func(b *testing.B) {
				work := make([]packEntry, len(es))
				b.ReportAllocs()
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					copy(work, es)
					ma2721Result, _ = p.f(work, l, uint64(i))
				}
			})
		}
	}
}
