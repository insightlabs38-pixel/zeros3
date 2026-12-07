package main

import (
	"crypto/sha256"
	"fmt"
	"math/bits"
	"reflect"
	"testing"
)

type lr185Key = [32]byte
type lr185Verdict struct {
	identity lr185Key
	rows     int
	valid    bool
}

func lr185Cost(v *lr185Verdict) int64 {
	return 310 + 64 + 40*int64(v.rows)
}

type lr185Visit struct {
	k lr185Key
	v *lr185Verdict
}

func lr185Stock(prev map[lr185Key]*lr185Verdict, visits []lr185Visit, budget int64) (map[lr185Key]*lr185Verdict, int64) {
	next := make(map[lr185Key]*lr185Verdict, len(prev))
	var used int64
	for _, x := range visits {
		if !x.v.valid || next[x.k] != nil {
			continue
		}
		cost := lr185Cost(x.v)
		if cost > budget-used {
			continue
		}
		used += cost
		next[x.k] = x.v
	}
	return next, used
}

type lr185Entry struct {
	v    *lr185Verdict
	slot int
}
type lr185Part struct{ m map[lr185Key]lr185Entry }
type lr185Memo struct {
	parts []*lr185Part
	used  int64
	n     int
}

type lr185Edit struct {
	seen  []uint64
	seenN int
	add   map[lr185Key]*lr185Verdict
}

func lr185Partition(k lr185Key, mask int) int { return (int(k[1])<<8 | int(k[0])) & mask }
func lr185ShardEpoch(prev lr185Memo, visits []lr185Visit, budget int64) (lr185Memo, int) {
	ed := make([]lr185Edit, len(prev.parts))
	next := lr185Memo{parts: make([]*lr185Part, len(prev.parts))}
	mask := len(ed) - 1
	for _, x := range visits {
		if !x.v.valid {
			continue
		}
		part := lr185Partition(x.k, mask)
		old, e := prev.parts[part], &ed[part]
		if e.add[x.k] != nil {
			continue
		}
		var oldEntry lr185Entry
		if old != nil {
			oldEntry = old.m[x.k]
		}
		word, bit := oldEntry.slot/64, uint64(1)<<uint(oldEntry.slot%64)
		if oldEntry.v != nil && len(e.seen) != 0 && e.seen[word]&bit != 0 {
			continue
		}
		cost := lr185Cost(x.v)
		if cost > budget-next.used {
			continue
		}
		next.used += cost
		next.n++
		if oldEntry.v != nil && *oldEntry.v == *x.v {
			if len(e.seen) == 0 {
				e.seen = make([]uint64, (len(old.m)+63)/64)
			}
			e.seen[word] |= bit
			e.seenN++
		} else {
			if e.add == nil {
				e.add = map[lr185Key]*lr185Verdict{}
			}
			e.add[x.k] = x.v
		}
	}
	shared := 0
	for i, e := range ed {
		old := prev.parts[i]
		if old != nil && e.seenN == len(old.m) && len(e.add) == 0 {
			next.parts[i] = old
			shared++
			continue
		}
		n := e.seenN + len(e.add)
		if n == 0 {
			continue
		}
		p := &lr185Part{m: make(map[lr185Key]lr185Entry, n)}
		if e.seenN != 0 {
			for k, v := range old.m {
				if e.seen[v.slot/64]&(uint64(1)<<uint(v.slot%64)) != 0 {
					p.m[k] = lr185Entry{v.v, len(p.m)}
				}
			}
		}
		for k, v := range e.add {
			p.m[k] = lr185Entry{v, len(p.m)}
		}
		next.parts[i] = p
	}
	return next, shared
}

func lr185Flatten(s lr185Memo) map[lr185Key]*lr185Verdict {
	out := make(map[lr185Key]*lr185Verdict, s.n)
	for _, p := range s.parts {
		if p != nil {
			for k, v := range p.m {
				out[k] = v.v
			}
		}
	}
	return out
}

func lr185Hash(i int) lr185Key {
	return sha256.Sum256(fmt.Appendf(nil, "LR185 deterministic manifest %d", i))
}
func lr185Fixture(n int, mode string) ([]lr185Visit, []lr185Visit) {
	one := make([]lr185Visit, n)
	for i := range one {
		h := lr185Hash(i)
		one[i] = lr185Visit{h, &lr185Verdict{h, 1 + i%3, true}}
	}
	next := append([]lr185Visit(nil), one...)
	for i, x := range next {
		changed := false
		switch mode {
		case "uniform-0.01":
			changed = i%10000 == 0
		case "uniform-0.1":
			changed = i%1000 == 0
		case "uniform-1":
			changed = i%100 == 0
		case "uniform-10":
			changed = i%10 == 0
		case "clustered":
			changed = x.k[0] < 4 && i%3 == 0
		case "all":
			changed = true
		}
		if changed {
			k := lr185Hash(2*n + i)
			// Keep clustered key replacements in the same digest shard for that
			// synthetic pressure control; do not model these as real hashes.
			if mode == "clustered" {
				k[0] = x.k[0]
			}
			next[i] = lr185Visit{k, &lr185Verdict{k, 1 + i%3, true}}
		} else if int(x.k[0])%8 == 1 {
			// Fresh read accepted the same bytes; never change content equality.
			other := *x.v
			next[i].v = &other
		}
	}
	if mode == "retired" {
		next = next[:n-n/8]
	}
	// Shared roots can visit some keys repeatedly; admission remains first use.
	next = append(next, next[:len(next)/32]...)
	return one, next
}
func TestLR185EpochExact(t *testing.T) {
	for _, n := range []int{0, 1, 127, 4096, 20000} {
		for _, mode := range []string{"quiet", "uniform-0.01", "uniform-0.1", "uniform-1", "uniform-10", "clustered", "all", "retired"} {
			first, next := lr185Fixture(n, mode)
			for _, shards := range []int{16, 256, 1024} {
				for _, budget := range []int64{0, 2572, 1 << 20, 64 << 20} {
					oldStock, c := lr185Stock(nil, first, budget)
					old, _ := lr185ShardEpoch(lr185Memo{parts: make([]*lr185Part, shards)}, first, budget)
					if c != old.used || !reflect.DeepEqual(oldStock, lr185Flatten(old)) {
						t.Fatal("seed mismatch", n, mode, shards, budget)
					}
					want, v := lr185Stock(oldStock, next, budget)
					got, shared := lr185ShardEpoch(old, next, budget)
					if v != got.used || !reflect.DeepEqual(lr185Flatten(got), want) || !reflect.DeepEqual(lr185Flatten(old), oldStock) {
						t.Fatal("epoch mismatch", n, mode, shards, budget, shared)
					}
				}
			}
		}
	}
}

func TestLR185ImmutableOldReaders(t *testing.T) {
	one, next := lr185Fixture(4096, "uniform-1")
	const budget = 64 << 20
	old, _ := lr185ShardEpoch(lr185Memo{parts: make([]*lr185Part, 256)}, one, budget)
	want := lr185Flatten(old)
	done := make(chan bool, 1)
	go func() {
		for range 12 {
			if !reflect.DeepEqual(lr185Flatten(old), want) {
				done <- false
				return
			}
		}
		done <- true
	}()
	for range 12 {
		out, _ := lr185ShardEpoch(old, next, budget)
		if out.n != len(one) {
			t.Fatal("same-size churn changed count", out.n)
		}
	}
	if !<-done {
		t.Fatal("old immutable generation changed")
	}
}

var lr185StockSink map[lr185Key]*lr185Verdict
var lr185MemoSink lr185Memo

func BenchmarkLR185Epoch(b *testing.B) {
	for _, n := range []int{25000, 100000} {
		for _, mode := range []string{"quiet", "uniform-0.01", "uniform-0.1", "uniform-1", "uniform-10", "clustered", "all", "retired"} {
			one, next := lr185Fixture(n, mode)
			const budget = 64 << 20
			old, _ := lr185Stock(nil, one, budget)
			for _, shards := range []int{0, 64, 256, 1024, -1} {
				var oldPart lr185Memo
				if shards > 0 {
					oldPart, _ = lr185ShardEpoch(lr185Memo{parts: make([]*lr185Part, shards)}, one, budget)
				}
				b.Run(fmt.Sprintf("%d/%s/shards=%d", n, mode, shards), func(b *testing.B) {
					b.ReportAllocs()
					shared := 0
					for range b.N {
						if shards > 0 {
							var f int
							lr185MemoSink, f = lr185ShardEpoch(oldPart, next, budget)
							shared += f
						} else {
							lr185StockSink, _ = lr185Stock(old, next, budget)
						}
					}
					b.ReportMetric(float64(shared)/float64(b.N), "shared/op")
					b.ReportMetric(float64(bits.OnesCount(uint(max(0, shards-1)))), "partition_bits")
				})
			}
		}
	}
}
