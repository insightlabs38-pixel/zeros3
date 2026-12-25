package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"hash"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"unsafe"
)

type oh432Stat struct {
	arrays, rows                          int
	capacity, uniqueAlias, exactDuplicate int64
	ptrs                                  map[uintptr]bool
	hashes                                map[[32]byte]any
}

func oh432Record[T comparable](m map[string]*oh432Stat, name string, v []T, hashFn func(hash.Hash, T)) {
	if len(v) == 0 {
		return
	}
	s := m[name]
	if s == nil {
		s = &oh432Stat{ptrs: map[uintptr]bool{}, hashes: map[[32]byte]any{}}
		m[name] = s
	}
	var zero T
	cost := int64(cap(v)) * int64(unsafe.Sizeof(zero))
	s.arrays++
	s.rows += len(v)
	s.capacity += cost
	ptr := uintptr(unsafe.Pointer(unsafe.SliceData(v)))
	if s.ptrs[ptr] {
		return
	}
	s.ptrs[ptr] = true
	s.uniqueAlias += cost
	h := sha256.New()
	for _, v := range v {
		hashFn(h, v)
	}
	var sum [32]byte
	h.Sum(sum[:0])
	if old, ok := s.hashes[sum]; ok {
		if q, ok := old.([]T); ok && slices.Equal(q, v) {
			s.exactDuplicate += cost
		}
	} else {
		s.hashes[sum] = v
	}
}
func oh432Word(h hash.Hash, x uint64) {
	var b [8]byte
	binary.LittleEndian.PutUint64(b[:], x)
	h.Write(b[:])
}
func oh432I32(h hash.Hash, x int32) { oh432Word(h, uint64(x)) }
func oh432I64(h hash.Hash, x int64) { oh432Word(h, uint64(x)) }
func oh432Copy(h hash.Hash, x rgCopy) {
	oh432I64(h, x.tpos)
	oh432I64(h, x.n)
	oh432I64(h, x.off)
	oh432I32(h, x.base)
}
func oh432Unit(h hash.Hash, x rgUnit) {
	oh432I64(h, x.tpos)
	oh432I64(h, x.tend)
	oh432I32(h, x.p0)
	oh432I32(h, x.p1)
}
func oh432Prog(h hash.Hash, x rgProgOp) {
	oh432I64(h, x.off)
	oh432Word(h, uint64(x.n))
	oh432I32(h, x.base)
}
func oh432Tree(t *testing.T, dir string) []byte {
	t.Helper()
	var files []string
	if e := filepath.WalkDir(dir, func(p string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if !d.IsDir() && filepath.Ext(p) == ".yaml" {
			files = append(files, p)
		}
		return nil
	}); e != nil {
		t.Fatal(e)
	}
	slices.Sort(files)
	var b []byte
	for _, f := range files {
		p, e := os.ReadFile(f)
		if e != nil {
			t.Fatal(e)
		}
		b = append(b, p...)
		if len(b) >= 4<<20 {
			break
		}
	}
	return b
}
func oh432Panel(t *testing.T, name string, bodies [][]byte) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	for i, b := range bodies {
		done := s.beginOp()
		ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b))})
		if e == nil {
			_, e = s.commitIngested("b", fmt.Sprintf("versions/%02d", i), ing, "application/octet-stream", nil, putCondition{})
		}
		done()
		if e != nil {
			t.Fatal(e)
		}
	}
	var graph *rgGraph
	pol := OptimizePolicy{AuthPolicy: AuthPolicy{AllowDelta: true, Order: "oldest", MaxDepth: 2, MaxBases: 2, Candidates: 3, Workers: 2, MinSaving: .01, ReserveFreeBytes: 128 << 20}, Profile: "mixed", Algorithm: "global", Discovery: "sketch", observeDiscovery: func(g *rgGraph, v int32, found rgCandSet) { graph = g }}
	runtime.GC()
	var a, z runtime.MemStats
	runtime.ReadMemStats(&a)
	rep, e := s.AuthorityOptimize(t.Context(), pol)
	if e != nil || rep.Failed != 0 || graph == nil {
		t.Fatal(e)
	}
	runtime.GC()
	runtime.ReadMemStats(&z)
	stats := map[string]*oh432Stat{}
	opts, nonlive := 0, 0
	for _, nd := range graph.nodes {
		if !nd.live {
			nonlive++
		}
		for _, o := range nd.opts {
			opts++
			oh432Record(stats, "bases", o.bases, oh432I32)
			oh432Record(stats, "enc", o.enc, oh432I32)
			oh432Record(stats, "pieces", o.pieces, oh432I32)
			oh432Record(stats, "comps", o.comps, oh432I32)
			oh432Record(stats, "hdr", o.hdr, oh432I32)
			oh432Record(stats, "units", o.units, oh432Unit)
			oh432Record(stats, "copies", o.copies, oh432Copy)
			oh432Record(stats, "dicts", o.dicts, oh432Copy)
			oh432Record(stats, "dictN", o.dictN, oh432I64)
			oh432Record(stats, "prog", o.prog, oh432Prog)
		}
	}
	var total, dup int64
	for _, k := range slices.Sorted(mapsKeys432(stats)) {
		v := stats[k]
		total += v.uniqueAlias
		dup += v.exactDuplicate
		t.Logf("family=%s field=%s actual_arrays=%d rows=%d summed_capacity=%d distinct_backings=%d exact_duplicate_backings=%d", name, k, v.arrays, v.rows, v.capacity, v.uniqueAlias, v.exactDuplicate)
	}
	t.Logf("family=%s native_nodes=%d nonlive=%d options=%d option_struct_bytes=%d selected_arrays=%d exact_duplicate_arrays=%d heap_before=%d heap_after=%d actual_plan_bytes=%d", name, len(graph.nodes), nonlive, opts, int64(opts)*int64(unsafe.Sizeof(rgOpt{})), total, dup, a.HeapAlloc, z.HeapAlloc, rep.Planned.Bytes)
	for i, want := range bodies {
		_, m, e := s.headServed("b", fmt.Sprintf("versions/%02d", i))
		if e != nil {
			t.Fatal(e)
		}
		b, e := s.readServedRange(m, 0, int64(len(want)))
		if e != nil || !bytes.Equal(b, want) {
			t.Fatal("native exact body", e)
		}
	}
	if r, e := s.Verify(true); e != nil || !r.OK() {
		t.Fatal(e, r.Issues)
	}
}
func mapsKeys432(m map[string]*oh432Stat) func(func(string) bool) {
	return func(y func(string) bool) {
		for k := range m {
			if !y(k) {
				return
			}
		}
	}
}
func TestBacklogOptionHeap432(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	var goHist, elf, gateway [][]byte
	for i, id := range []string{"f6020da0439d4ae0cfb017bd66b943afba88cefd", "410606201f1b97f87b007ecedd0cd6629031b185", "acf2bf82de896654b4f975ba9620f85de9106e7e", "6a8f18084021014b79f5b379c56c77554baa746e"} {
		b, e := os.ReadFile(filepath.Join(root, "wholetrace47", "corpus", id+".go.txt"))
		if e != nil {
			t.Fatal(e)
		}
		goHist = append(goHist, b)
		if i != 2 {
			b, e = os.ReadFile(filepath.Join(root, "exe71", id, "zeros3"))
			if e != nil {
				t.Fatal(e)
			}
			elf = append(elf, b[:8<<20])
		}
	}
	for _, i := range []int{1, 3, 5} {
		b := oh432Tree(t, filepath.Join(root, "ref72-structured", "gateway-crd", fmt.Sprintf("%02d", i)))
		gateway = append(gateway, b)
	}
	oh432Panel(t, "Go", goHist)
	oh432Panel(t, "ELF-window", elf)
	oh432Panel(t, "Gateway", gateway)
}
