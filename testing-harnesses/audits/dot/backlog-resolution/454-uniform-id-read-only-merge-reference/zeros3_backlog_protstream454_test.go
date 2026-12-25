package main

import (
	"bytes"
	"container/heap"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math/rand/v2"
	"runtime"
	"slices"
	"testing"
	"time"
)

type ps454Head struct {
	id remoteProtID
	r  int
}
type ps454Heap []ps454Head

func (h ps454Heap) Len() int { return len(h) }
func (h ps454Heap) Less(i, j int) bool {
	c := cmpProtID(h[i].id, h[j].id)
	return c < 0 || c == 0 && h[i].r < h[j].r
}
func (h ps454Heap) Swap(i, j int) { h[i], h[j] = h[j], h[i] }
func (h *ps454Heap) Push(v any)   { *h = append(*h, v.(ps454Head)) }
func (h *ps454Heap) Pop() any     { a := *h; i := len(a) - 1; v := a[i]; *h = a[:i]; return v }
func ps454Stream(runs [][]remoteProtID, visit func(remoteProtID)) {
	// Same tie semantics as native mergeSortedIDs: earliest run wins.
	at := make([]int, len(runs))
	h := make(ps454Heap, 0, len(runs))
	for i, r := range runs {
		if len(r) > 0 {
			h = append(h, ps454Head{r[0], i})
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

func ps454Direct(runs [][]remoteProtID, visit func(remoteProtID)) {
	pos := make([]int, len(runs))
	h := make([]int, 0, len(runs))
	less := func(a, b int) bool { c := cmpProtID(runs[a][pos[a]], runs[b][pos[b]]); return c < 0 || c == 0 && a < b }
	down := func(i int) {
		for {
			l, m := 2*i+1, i
			if l < len(h) && less(h[l], h[m]) {
				m = l
			}
			if r := l + 1; r < len(h) && less(h[r], h[m]) {
				m = r
			}
			if i == m {
				return
			}
			h[i], h[m] = h[m], h[i]
			i = m
		}
	}
	for i, r := range runs {
		if len(r) > 0 {
			h = append(h, i)
		}
	}
	for i := len(h)/2 - 1; i >= 0; i-- {
		down(i)
	}
	var last [32]byte
	first := true
	for len(h) > 0 {
		r := h[0]
		v := runs[r][pos[r]]
		if first || v.ID != last {
			visit(v)
			last = v.ID
			first = false
		}
		pos[r]++
		if pos[r] == len(runs[r]) {
			h[0] = h[len(h)-1]
			h = h[:len(h)-1]
		}
		if len(h) > 0 {
			down(0)
		}
	}
}

type ps454Receipt struct {
	count, bytes int64
	sum          [32]byte
	hits         int
}

func ps454ReceiptOf(emit func(func(remoteProtID)), qs [][32]byte) ps454Receipt {
	var out ps454Receipt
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
func ps454ID(n uint64) [32]byte {
	var b [8]byte
	binary.BigEndian.PutUint64(b[:], n)
	return sha256.Sum256(b[:])
}
func ps454Root(t *testing.T, r, n, overlap int) []byte {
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
		id := ps454ID(x)
		m.Entries = append(m.Entries, remoteRootEntry{Kind: 1, ID: id, Size: int64(1024 + x%65536), SHA256: id})
	}
	slices.SortFunc(m.Entries, func(a, b remoteRootEntry) int { return a.less(b) })
	raw, e := m.encode()
	if e != nil {
		t.Fatal(e)
	}
	return raw
}
func TestBacklogProtStream454(t *testing.T) {
	tie := [][]remoteProtID{{{Size: 1}, {ID: ps454ID(4), Size: 2}}, {{Size: 3}, {ID: ps454ID(5), Size: 4}}, nil}
	var got []remoteProtID
	ps454Stream(tie, func(x remoteProtID) { got = append(got, x) })
	var direct []remoteProtID
	ps454Direct(tie, func(x remoteProtID) { direct = append(direct, x) })
	if !slices.Equal(got, mergeSortedIDs(tie)) || !slices.Equal(direct, got) {
		t.Fatal("first-root tie semantics")
	}
	for _, n := range []int{100000, 1000000} {
		for _, pct := range []int{0, 50, 95} {
			t.Run(fmt.Sprintf("%d/%d", n, pct), func(t *testing.T) {
				var b remoteProtectedBuilder
				for r := 0; r < 3; r++ {
					raw := ps454Root(t, r, n, n*pct/100)
					if _, e := b.decode(raw); e != nil {
						t.Fatal(e)
					}
					runtime.KeepAlive(raw)
				}
				qs := make([][32]byte, 0, 100000)
				for i := 0; i < 100000; i++ {
					qs = append(qs, ps454ID(uint64(i)*(uint64(3*n)*4/100000+1)))
				}
				slices.SortFunc(qs, func(a, b [32]byte) int { return bytes.Compare(a[:], b[:]) })
				runs := b.runs[1]
				if len(runs) != 3 {
					t.Fatal("all roots required")
				}
				var expected ps454Receipt
				for rep := 0; rep < 3; rep++ {
					for j := 0; j < 3; j++ {
						mode := (rep + j) % 3
						runtime.GC()
						var a, z runtime.MemStats
						runtime.ReadMemStats(&a)
						start := time.Now()
						var receipt ps454Receipt
						var union []remoteProtID
						if mode == 1 {
							receipt = ps454ReceiptOf(func(v func(remoteProtID)) { ps454Stream(runs, v) }, qs)
						} else if mode == 2 {
							receipt = ps454ReceiptOf(func(v func(remoteProtID)) { ps454Direct(runs, v) }, qs)
						} else {
							union = mergeSortedIDs(runs)
							receipt = ps454ReceiptOf(func(v func(remoteProtID)) {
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
						t.Logf("n=%d overlap=%d rep=%d mode=%d wall=%s alloc=%d retained_union_backing=%d receipt=%+v", n, pct, rep, mode, wall, z.TotalAlloc-a.TotalAlloc, cap(union)*40, receipt)
						runtime.KeepAlive(union)
					}
				}
				// Provider list order is not universally guaranteed. Compare
				// read-only exact arbitrary-order membership without relying on
				// ordered stream advancement; all roots remain native validated.
				shuffled := slices.Clone(qs)
				rng := rand.New(rand.NewPCG(454, uint64(n+pct)))
				for i := len(shuffled) - 1; i > 0; i-- {
					j := rng.IntN(i + 1)
					shuffled[i], shuffled[j] = shuffled[j], shuffled[i]
				}
				union := mergeSortedIDs(runs)
				var expectedMembership [32]byte
				for rep := 0; rep < 3; rep++ {
					for j := 0; j < 2; j++ {
						multi := (rep+j)%2 == 1
						h := sha256.New()
						hit := 0
						at := time.Now()
						for _, q := range shuffled {
							found := false
							if multi {
								for _, run := range runs {
									_, ok := slices.BinarySearchFunc(run, remoteProtID{ID: q}, cmpProtID)
									if ok {
										found = true
										break
									}
								}
							} else {
								_, found = slices.BinarySearchFunc(union, remoteProtID{ID: q}, cmpProtID)
							}
							if found {
								hit++
								h.Write([]byte{1})
							} else {
								h.Write([]byte{0})
							}
						}
						wall := time.Since(at)
						var digest [32]byte
						copy(digest[:], h.Sum(nil))
						if rep == 0 && j == 0 {
							expectedMembership = digest
						} else if digest != expectedMembership {
							t.Fatal("arbitrary-order exact membership")
						}
						t.Logf("lookup_only n=%d overlap=%d rep=%d multi_run=%t queries=%d hits=%d wall=%s membership_sha=%x", n, pct, rep, multi, len(shuffled), hit, wall, digest)
					}
				}
				runtime.KeepAlive(union)
				runtime.KeepAlive(b)
			})
		}
	}
}
