package main

import (
	"bytes"
	"container/heap"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"runtime"
	"slices"
	"testing"
	"time"
)

type ps452Head struct {
	id remoteProtID
	r  int
}
type ps452Heap []ps452Head

func (h ps452Heap) Len() int { return len(h) }
func (h ps452Heap) Less(i, j int) bool {
	c := cmpProtID(h[i].id, h[j].id)
	return c < 0 || c == 0 && h[i].r < h[j].r
}
func (h ps452Heap) Swap(i, j int) { h[i], h[j] = h[j], h[i] }
func (h *ps452Heap) Push(v any)   { *h = append(*h, v.(ps452Head)) }
func (h *ps452Heap) Pop() any     { a := *h; i := len(a) - 1; v := a[i]; *h = a[:i]; return v }
func ps452Stream(runs [][]remoteProtID, visit func(remoteProtID)) {
	// Same tie semantics as native mergeSortedIDs: earliest run wins.
	at := make([]int, len(runs))
	h := make(ps452Heap, 0, len(runs))
	for i, r := range runs {
		if len(r) > 0 {
			h = append(h, ps452Head{r[0], i})
		}
	}
	heap.Init(&h)
	var prior [32]byte
	first := true
	for len(h) > 0 {
		v := h[0]
		if first || v.id.ID != prior {
			visit(v.id)
			prior = v.id.ID
			first = false
		}
		r := v.r
		at[r]++
		if at[r] == len(runs[r]) {
			heap.Pop(&h)
		} else {
			h[0].id = runs[r][at[r]]
			heap.Fix(&h, 0)
		}
	}
}

type ps452Receipt struct {
	count, bytes int64
	sum          [32]byte
	hits         int
}

func ps452ReceiptOf(emit func(func(remoteProtID)), qs [][32]byte) ps452Receipt {
	var out ps452Receipt
	h := sha256.New()
	var b [8]byte
	j := 0
	emit(func(v remoteProtID) {
		out.count++
		out.bytes += v.Size
		h.Write(v.ID[:])
		binary.BigEndian.PutUint64(b[:], uint64(v.Size))
		h.Write(b[:])
		for j < len(qs) && bytes.Compare(qs[j][:], v.ID[:]) < 0 {
			j++
		}
		if j < len(qs) && qs[j] == v.ID {
			out.hits++
			j++
		}
	})
	copy(out.sum[:], h.Sum(nil))
	return out
}
func ps452ID(n uint64) [32]byte { var b [32]byte; binary.BigEndian.PutUint64(b[:8], n); return b }
func ps452Root(t *testing.T, r, n, overlap int) []byte {
	m := remoteRootManifest{Repository: "11111111111111111111111111111111", Backup: fmt.Sprintf("20261223-171000-%016x", r+1), StoreID: "local-model", Created: time.Unix(5, 0), InventoryBytes: 1}
	m.Entries = make([]remoteRootEntry, 0, n)
	// Simulate overlap of immutable physical object IDs, with same size
	// in every root. Different sizes are not needed for scale; test tie separately.
	for i := 0; i < n; i++ {
		var x uint64
		if i < overlap {
			x = uint64(i)*4 + 1
		} else {
			x = uint64(overlap+i+r*n)*4 + 1
		}
		id := ps452ID(x)
		m.Entries = append(m.Entries, remoteRootEntry{Kind: 1, ID: id, Size: int64(1024 + x%65536), SHA256: id})
	}
	raw, e := m.encode()
	if e != nil {
		t.Fatal(e)
	}
	return raw
}
func TestBacklogProtStream452(t *testing.T) {
	tie := [][]remoteProtID{{{ID: ps452ID(0), Size: 1}, {ID: ps452ID(4), Size: 2}}, {{ID: ps452ID(0), Size: 3}, {ID: ps452ID(5), Size: 4}}, nil}
	var got []remoteProtID
	ps452Stream(tie, func(x remoteProtID) { got = append(got, x) })
	if !slices.Equal(got, mergeSortedIDs(tie)) {
		t.Fatal("first-root tie semantics")
	}
	for _, n := range []int{100000, 1000000} {
		for _, pct := range []int{0, 50, 95} {
			t.Run(fmt.Sprintf("%d/%d", n, pct), func(t *testing.T) {
				var b remoteProtectedBuilder
				for r := 0; r < 3; r++ {
					raw := ps452Root(t, r, n, n*pct/100)
					if _, e := b.decode(raw); e != nil {
						t.Fatal(e)
					}
					runtime.KeepAlive(raw)
				}
				qs := make([][32]byte, 0, 100000)
				for i := 0; i < 100000; i++ {
					qs = append(qs, ps452ID(uint64(i)*(uint64(3*n)*4/100000+1)))
				}
				runs := b.runs[1]
				if len(runs) != 3 {
					t.Fatal("all roots required")
				}
				var expected ps452Receipt
				for rep := 0; rep < 3; rep++ {
					for j := 0; j < 2; j++ {
						stream := (rep+j)%2 == 1
						runtime.GC()
						var a, z runtime.MemStats
						runtime.ReadMemStats(&a)
						start := time.Now()
						var receipt ps452Receipt
						var union []remoteProtID
						if stream {
							receipt = ps452ReceiptOf(func(v func(remoteProtID)) { ps452Stream(runs, v) }, qs)
						} else {
							union = mergeSortedIDs(runs)
							receipt = ps452ReceiptOf(func(v func(remoteProtID)) {
								for _, id := range union {
									v(id)
								}
							}, qs)
						}
						wall := time.Since(start)
						runtime.ReadMemStats(&z)
						if rep == 0 && j == 0 {
							expected = receipt
						} else if expected != receipt {
							t.Fatal("exact protected receipt", receipt, expected)
						}
						t.Logf("n=%d overlap=%d rep=%d stream=%t wall=%s alloc=%d retained_union_backing=%d receipt=%+v", n, pct, rep, stream, wall, z.TotalAlloc-a.TotalAlloc, cap(union)*40, receipt)
						runtime.KeepAlive(union)
					}
				}
				runtime.KeepAlive(b)
			})
		}
	}
}
