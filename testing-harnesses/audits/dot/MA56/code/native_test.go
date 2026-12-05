package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"slices"
	"strconv"
	"testing"
	"time"
)

func ma56Graph(which string) (*rgGraph, *rgEval) {
	g := &rgGraph{pc: &rgPlanCache{}, rtab: &rgReadTab{m: map[[16]byte]rgReadCosts{}, used: map[[16]byte]bool{}}, craw: []bool{false, true}}
	var known []int8
	var sels []int32
	var add func(int, int) int32
	add = func(d, m int) int32 {
		v := int32(len(g.nodes))
		k := sha256.Sum256([]byte(fmt.Sprintf("MA56 chosen op %d", v)))
		opt := &rgOpt{id: k, comps: []int32{v % 2}}
		g.nodes = append(g.nodes, &rgNode{size: 65536 + int64(v)*901, live: v%5 != 1, opts: []*rgOpt{opt}})
		known = append(known, int8(d))
		sels = append(sels, 0)
		if d > 0 {
			for range m {
				opt.bases = append(opt.bases, add(d-1, m))
			}
		}
		return v
	}
	switch which {
	case "tiny":
		add(0, 0)
	case "shared":
		add(2, 2)
		g.nodes[0].opts[0].bases[1] = g.nodes[0].opts[0].bases[0]
	case "wide":
		add(2, 4)
	case "refusal":
		add(3, 4)
	case "rawtail":
		// Deliberately wide synthetic metadata state; the existing encoder
		// checks its limit only for selected options, not terminal raw slots.
		add(1, 70)
		for i := 1; i < len(sels); i++ {
			sels[i] = -1
		}
	case "unknown":
		add(2, 2)
		g.nodes[1].opts[0].id = [32]byte{}
	}
	ok := make([]bool, len(known))
	for i := range ok {
		ok[i] = true
	}
	return g, &rgEval{g: g, sel: sels, dep: known, depOK: ok}
}

func ma56Oracle(g *rgGraph, e *rgEval, v int32) ([16]byte, bool) {
	seen := map[int32]int{}
	var out []byte
	u := func(v uint64) { out = binary.AppendUvarint(out, v) }
	vInt := func(v int64) { out = binary.AppendVarint(out, v) }
	var visit func(int32) bool
	visit = func(x int32) bool {
		if id, ok := seen[x]; ok {
			u(uint64(id) + 1)
			return true
		}
		u(0)
		seen[x] = len(seen)
		if g.nodes[x].live {
			u(1)
		} else {
			u(0)
		}
		vInt(g.nodes[x].size)
		vInt(int64(e.depth(x)))
		if e.sel[x] < 0 {
			u(0)
			return true
		}
		op := e.opt(x)
		if op.id == ([32]byte{}) || len(seen) > rgReadMemoNodes {
			return false
		}
		out = append(out, op.id[:]...)
		for _, c := range op.comps {
			if g.craw[c] {
				u(1)
			} else {
				u(0)
			}
		}
		for _, x := range op.bases {
			if !visit(x) {
				return false
			}
		}
		return true
	}
	if !visit(v) {
		return [16]byte{}, false
	}
	h := sha256.Sum256(out)
	return [16]byte(h[:16]), true
}

func TestMA56KeyAndCost(t *testing.T) {
	h := sha256.New()
	for _, which := range []string{"tiny", "shared", "wide", "refusal", "rawtail", "unknown"} {
		g, e := ma56Graph(which)
		for _, whole := range []bool{false, true} {
			want, keyable := ma56Oracle(g, e, 0)
			_, k, ok, hit := ma56ReadCostKey(g, e, 0, whole)
			if ok != keyable || k != want || hit {
				t.Fatalf("%s key=%x %t hit=%t expected=%x %t", which, k, ok, hit, want, keyable)
			}
			if ok {
				used := rgReadCosts{sparse: 19, whole: 37, hasWhole: whole}
				g.rtab.m[k] = used
				got, kk, ok, hit := ma56ReadCostKey(g, e, 0, whole)
				if !ok || !hit || kk != k || got != used || !g.rtab.used[k] {
					t.Fatalf("read hit changed %s %+v %x", which, got, kk)
				}
				delete(g.rtab.m, k)
			}
			fmt.Fprintf(h, "%s whole=%t key=%x keyable=%t misses=%d hits=%d\n", which, whole, k, ok, g.pc.st.ReadMisses, g.pc.st.ReadHits)
		}
		if which == "shared" {
			v, ok := ma56Oracle(g, e, 0)
			g.craw[0] = !g.craw[0]
			n, keyable := ma56Oracle(g, e, 0)
			_, got, gotKey, _ := ma56ReadCostKey(g, e, 0, false)
			if !ok || !keyable || !gotKey || v == n || got != n {
				t.Fatal("raw marker did not bind the exact key")
			}
		}
	}
	t.Logf("MA56KEY scope=synthetic cases=12 receipt=%x", h.Sum(nil))
}
func ma56CacheRows(t testing.TB, n int, mode string) (*rgGraph, [][16]byte) {
	t.Helper()
	g := &rgGraph{pc: &rgPlanCache{dir: t.TempDir(), budget: 1 << 41, start: time.Now(), used: map[string]bool{}},
		rtab: &rgReadTab{m: make(map[[16]byte]rgReadCosts, n), used: map[[16]byte]bool{}, dirty: true, k: sha256.Sum256([]byte("MA56 test read table"))}}
	keys := make([][16]byte, n)
	for i := range keys {
		var b [8]byte
		binary.LittleEndian.PutUint64(b[:], uint64(i)+1)
		a := sha256.Sum256(b[:])
		k := [16]byte(a[:16])
		keys[i] = k
		c := rgReadCosts{float64(i*13+17) * 0.019, float64(i*83+41) * 0.012, i%6 != 0}
		if mode == "compressible" {
			c.sparse = 0
			c.whole = 0
		}
		if i%4093 == 0 && mode != "compressible" {
			c.sparse = math.Float64frombits(0xffffffffffffffff)
		}
		g.rtab.m[k] = c
		if mode == "dense" && i%19 != 0 || mode != "dense" && i%7 == 0 {
			g.rtab.used[k] = true
		}
	}
	return g, keys
}
func ma56Wire(g *rgGraph, keys [][16]byte) []byte {
	t := g.rtab
	keys = slices.Clone(keys)
	slices.SortFunc(keys, func(a, b [16]byte) int {
		if t.used[a] != t.used[b] {
			if t.used[a] {
				return -1
			}
			return 1
		}
		return bytes.Compare(a[:], b[:])
	})
	keys = keys[:min(len(keys), rgReadTabMax)]
	raw := binary.AppendUvarint(nil, uint64(len(keys)))
	for _, k := range keys {
		c := t.m[k]
		raw = append(raw, k[:]...)
		raw = binary.AppendUvarint(raw, math.Float64bits(c.sparse))
		raw = binary.AppendUvarint(raw, math.Float64bits(c.whole))
		var whole uint64
		if c.hasWhole {
			whole = 1
		}
		raw = binary.AppendUvarint(raw, whole)
	}
	return raw
}
func TestMA56SaveExact(t *testing.T) {
	for _, n := range []int{0, 127, 8192, rgReadTabMax + 97} {
		for _, mode := range []string{"sparse", "dense", "compressible"} {
			t.Run(fmt.Sprintf("%d/%s", n, mode), func(t *testing.T) {
				g, keys := ma56CacheRows(t, n, mode)
				g.saveReadTab()
				payload := g.pc.get('R', g.rtab.k)
				ref := ma56Wire(g, keys)
				if !bytes.Equal(payload, ref) {
					t.Fatalf("serialized cache differs, got=%d want=%d", len(payload), len(ref))
				}
				packed, err := os.ReadFile(g.pc.path(g.rtab.k))
				if err != nil {
					t.Fatal(err)
				}
				t.Logf("MA56SAVE rows=%d shape=%s raw=%d digest=%x packed=%d pdigest=%x", n, mode, len(ref), sha256.Sum256(ref), len(packed), sha256.Sum256(packed))
			})
		}
	}
}

func TestMA56AuthorityPlanAndReuse(t *testing.T) {
	l := df24Lab(t)
	p := df24Policy(OptimizePolicy{})
	p.Apply = false
	makePlan := func() OptimizeReport {
		t.Helper()
		r, e := l.s.AuthorityOptimize(t.Context(), p)
		if e != nil {
			t.Fatal(e)
		}
		return r
	}
	a, b := makePlan(), makePlan()
	if a.Reuse == nil || b.Reuse == nil || b.Reuse.ReadHits == 0 {
		t.Fatalf("expected persistent read cache hits, cold %+v warm %+v", a.Reuse, b.Reuse)
	}
	normalize := func(x OptimizeReport) []byte {
		b, e := json.Marshal([]any{x.Planned, x.Changes})
		mustOK(t, e)
		return b
	}
	raw := normalize(a)
	if !bytes.Equal(raw, normalize(b)) {
		t.Fatalf("cold/warm plan diverged: %+v %+v", a.Planned, b.Planned)
	}
	t.Logf("MA56PLAN changes=%d cached_reads=%d plan=%x", len(a.Changes), b.Reuse.ReadHits, sha256.Sum256(raw))
}

func TestMA56MemoryFloor(t *testing.T) {
	for _, c := range []struct{ bound, live, gogc, want int64 }{
		{100, 50, 0, 100}, {100, 150, 0, 150}, {100, 150, 100, 300}, {100, 150, -1, 150}, {100, 150, 200, 450}, {0, 0, 100, 0}, {0, math.MaxInt64, 100, math.MaxInt64}, {math.MaxInt64, 1, 1, math.MaxInt64},
	} {
		if got := authSoftLimit(c.bound, c.live, c.gogc); got != c.want {
			t.Fatalf("memory floor %+v got=%d", c, got)
		}
	}
	t.Log("MA56FLOOR eight exact soft-limit controls")
}

var ma56Sink [16]byte

func BenchmarkMA56Key(b *testing.B) {
	for _, which := range []string{"tiny", "shared", "wide", "rawtail", "refusal"} {
		b.Run(which, func(b *testing.B) {
			g, e := ma56Graph(which)
			b.ReportAllocs()
			for b.Loop() {
				_, ma56Sink, _, _ = ma56ReadCostKey(g, e, 0, false)
			}
		})
	}
}
func BenchmarkMA56Save(b *testing.B) {
	for _, n := range []int{8192, rgReadTabMax + 97} {
		for _, mode := range []string{"sparse", "dense", "compressible"} {
			b.Run(strconv.Itoa(n)+"/"+mode, func(b *testing.B) {
				g, _ := ma56CacheRows(b, n, mode)
				b.ReportAllocs()
				for b.Loop() {
					g.saveReadTab()
				}
			})
		}
	}
}

func TestMA56Prepare(t *testing.T) {
	dir := os.Getenv("MA56_SAVE")
	if dir == "" {
		t.Skip("dedicated native fixture prep")
	}
	l := df24Lab(t)
	l.close()
	mustOK(t, os.MkdirAll(dir, 0o700))
	mustOK(t, os.CopyFS(dir, os.DirFS(l.dir)))
	t.Log("MA56PREP genuine optimizer history copied before analysis")
}

func BenchmarkMA56Native(b *testing.B) {
	dir := os.Getenv("MA56_STORE")
	if dir == "" {
		b.Fatal("MA56_STORE required for actual warm optimization")
	}
	s, e := OpenStore(dir)
	if e != nil {
		b.Fatal(e)
	}
	defer s.Close()
	p := df24Policy(OptimizePolicy{})
	p.Apply = false
	before, e := s.AuthorityOptimize(b.Context(), p)
	if e != nil {
		b.Fatal(e)
	}
	b.ReportAllocs()
	for b.Loop() {
		rep, e := s.AuthorityOptimize(b.Context(), p)
		if e != nil || rep.Reuse == nil || rep.Reuse.ReadHits == 0 || rep.Planned.Objective != before.Planned.Objective {
			b.Fatalf("warm optimizer changed or missing persistent table: %v %+v", e, rep.Reuse)
		}
	}
}
