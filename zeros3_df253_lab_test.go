//go:build df253lab

package main

// DF253 lab, in process (go test -tags df253lab -run TestDF253Lab -v; DF253_DATA: a prefix of files as DF249's code/data.py writes them, DF253_METRIC,
// DF253_N, DF253_PARTS of a b c e r s x, DF253_BITS, DF253_CELLS): what a cell index costs to make and keep, what it finds for what work, warm and cold, in the store, beside the
// exact way of 16zz10 and the graph of 16zz11 on the same rows and questions. The data are never in the repository.

import (
	"cmp"
	"encoding/binary"
	"fmt"
	"math/rand/v2"
	"os"
	"runtime"
	"runtime/pprof"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func df253Load(t testing.TB, name string, limit int) (out [][]byte, dim int) {
	b, err := os.ReadFile(name)
	mustOKTB(t, err)
	n, d := int(binary.LittleEndian.Uint32(b)), int(binary.LittleEndian.Uint32(b[4:]))
	if limit > 0 {
		n = min(n, limit)
	}
	for i := range n {
		out = append(out, b[8+4*i*d:][:4*d:4*d])
	}
	return out, d
}

func df253Peak(fn func()) (peak uint64) {
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	base := m.HeapAlloc
	var stop atomic.Bool
	done := make(chan bool)
	go func() {
		for !stop.Load() {
			runtime.ReadMemStats(&m)
			peak = max(peak, m.HeapAlloc-min(base, m.HeapAlloc))
			time.Sleep(50 * time.Millisecond)
		}
		close(done)
	}()
	fn()
	stop.Store(true)
	<-done
	return peak
}

func df253P(l []time.Duration, p int) float64 {
	l = slices.Sorted(slices.Values(l))
	return float64(l[len(l)*p/100].Nanoseconds()) / 1e6
}

func TestDF253Lab(t *testing.T) {
	prefix, metric := os.Getenv("DF253_DATA"), cmp.Or(os.Getenv("DF253_METRIC"), "l2sq")
	num := func(k string, or int) int { n, _ := strconv.Atoi(os.Getenv(k)); return cmp.Or(n, or) }
	parts := cmp.Or(os.Getenv("DF253_PARTS"), "q")
	if prefix == "" {
		t.Skip("DF253_DATA")
	}
	name := prefix[strings.LastIndexByte(prefix, '/')+1:]
	say := func(f string, a ...any) { fmt.Printf(name+" "+f+"\n", a...) }
	base, dim := df253Load(t, prefix+".base", num("DF253_N", 0))
	qs, _ := df253Load(t, prefix+".query", num("DF253_Q", 300))
	dir := t.TempDir()
	s, err := OpenStore(dir)
	mustOK(t, err)
	defer s.Close()
	x := df244Schema(t, fmt.Sprintf(`{"fields":[{"name":"id","type":"int64"},{"name":"v","type":"vector(float32,%d)"}],"key":["id"]}`, dim))
	id := must2(s.TypedCreate(x, "")).ID
	put := func(rows map[int64][]byte, ids []int64) {
		for l := range slices.Chunk(ids, min(1<<17, max(1, (128<<20)/(4*dim)))) {
			b := &TypedBatch{}
			for _, i := range l {
				if rows[i] == nil {
					b.Ops = append(b.Ops, TypedOp{Op: "delete", Key: []TypedValue{TypedInt(i)}})
				} else {
					b.Ops = append(b.Ops, TypedOp{Op: "put", Key: []TypedValue{TypedInt(i)}, Set: []TypedCell{{2, TypedBytes(rows[i])}}})
				}
			}
			must2(s.TypedCommit(id, b))
		}
	}
	n := len(base)
	kept := n
	if strings.Contains(parts, "r") {
		kept = n * 9 / 10 // the others come later
	}
	rows, ids := map[int64][]byte{}, []int64{}
	for i := range kept {
		rows[int64(i)], ids = base[i], append(ids, int64(i))
	}
	at := time.Now()
	put(rows, ids)
	say("== %d rows of %d, %s: loaded in %.1f s, store %.1f MB", kept, dim, metric, time.Since(at).Seconds(), float64(dirBytes(t, dir))/1e6)
	truth := func() [][]VectorCandidate {
		tr := must2(s.TypedOpen(id, 0))
		defer tr.Close()
		out, _, err := tr.Nearest(t.Context(), &VectorSearch{Field: "v", Metric: VectorMetric(metric), Queries: qs, K: 10})
		mustOK(t, err)
		return out
	}
	want := truth()
	was := dirBytes(t, dir)
	var res *QuantResult
	at = time.Now()
	def := QuantIndexDef{Source: id, Field: IndexField{Path: "v"}, Metric: metric, Bits: num("DF253_BITS", 0), Cells: num("DF253_CELLS", 0)}
	if f := os.Getenv("DF253_PROFB"); f != "" {
		w := must2(os.Create(f))
		mustOK(t, pprof.StartCPUProfile(w))
	}
	peak := df253Peak(func() { res = must2(s.QuantCreate(t.Context(), def, AnnRefreshOptions{})) })
	took := time.Since(at)
	pprof.StopCPUProfile()
	st := res.State
	say("cells: built in %.1f s on %d cores, heap +%.0f MB, disk +%.1f MB = %.1f bytes a row; %d cells, the largest %d", took.Seconds(), runtime.GOMAXPROCS(0), float64(peak)/1e6, float64(dirBytes(t, dir)-was)/1e6,
		float64(dirBytes(t, dir)-was)/float64(st.Rows), st.Cells, st.Largest)
	forget := func() {
		s.vols.ann, s.vols.quant, s.vols.cache, s.vols.vecs = annCache{}, quantCache{}, volCache{}, vecCache{}
		s.purgeReadCaches()
	}
	show := func(label string, qs [][]byte, want [][]VectorCandidate, cold bool, one func(q []byte) ([]VectorCandidate, string)) {
		var lat []time.Duration
		hit, all := 0, 0
		more := ""
		for i, q := range qs {
			if cold {
				forget()
			}
			at := time.Now()
			l, m := one(q)
			lat, more = append(lat, time.Since(at)), m
			far := want[i][len(want[i])-1].Distance
			for _, h := range l {
				hit += b2i(h.Distance <= far)
			}
			all += len(want[i])
		}
		say("%-22s recall@10 %.4f, p50 %.3f ms, p95 %.3f ms%s", label, float64(hit)/float64(all), df253P(lat, 50), df253P(lat, 95), more)
	}
	cells := func(label string, qs [][]byte, want [][]VectorCandidate, q QuantQuery, cold bool) {
		tr := must2(s.TypedOpen(id, 0))
		defer tr.Close()
		var sum QuantAnswer
		i := 0
		show(label, qs, want, cold, func(v []byte) ([]VectorCandidate, string) {
			r := must2(s.QuantFor(res.ID, tr.rd.root))
			defer r.Close()
			q.Value, q.K = v, 10
			a := must2(r.Search(t.Context(), tr, q))
			sum.Cells, sum.Routed, sum.Refined, sum.Read, sum.Pages, sum.Bytes = sum.Cells+a.Cells, sum.Routed+a.Routed, sum.Refined+a.Refined, sum.Read+a.Read, sum.Pages+a.Pages, sum.Bytes+a.Bytes
			i++
			n := int64(i)
			return a.Hits, fmt.Sprintf(", cells %d, routed %d, refined %d, rows %d, pages %d, %d KB", sum.Cells/i, sum.Routed/n, sum.Refined/n, sum.Read/n, sum.Pages/n, sum.Bytes/n/1000)
		})
	}
	if f := os.Getenv("DF253_PROF"); f != "" {
		w := must2(os.Create(f))
		cells("warm", qs, want, QuantQuery{Cells: 128}, false)
		mustOK(t, pprof.StartCPUProfile(w))
		for range 10 {
			cells("profiled", qs, want, QuantQuery{Cells: num("DF253_PROFC", 64)}, false)
		}
		pprof.StopCPUProfile()
		w.Close()
	}
	if strings.Contains(parts, "q") {
		cells("warming", qs, want, QuantQuery{Cells: 256}, false)
		for _, c := range []int{8, 16, 32, 64, 128, 256, 512} {
			cells(fmt.Sprintf("cells %d", c), qs, want, QuantQuery{Cells: c}, false)
		}
		cells("cells 32 again", qs, want, QuantQuery{Cells: 32}, false)
		cells("complete", qs[:50], want, QuantQuery{Complete: true}, false)
	}
	if strings.Contains(parts, "z") { // how likely the likely bound must be
		for _, z := range []float64{1, 1.5, 2, 2.5, 3, 4} {
			quantLikely = z
			cells(fmt.Sprintf("deviations %.1f, 128", z), qs, want, QuantQuery{Cells: 128}, false)
		}
		quantLikely = 2.5
	}
	var ann *AnnResult
	graph := func(label string, qs [][]byte, want [][]VectorCandidate, effort int, cold bool) {
		src := must2(s.TypedOpen(id, 0))
		defer src.Close()
		f, _ := src.schema.Field("v")
		pages, size, i := 0, int64(0), 0
		show(label, qs, want, cold, func(v []byte) ([]VectorCandidate, string) {
			a, _, err := s.AnnNearest(t.Context(), ann.ID, src.rd, AnnQuery{Vector: annQuestion(f.Type, v), Value: v, K: 10, Effort: effort}, false)
			mustOK(t, err)
			var l []VectorCandidate
			for _, h := range a.Hits {
				l = append(l, VectorCandidate{h.Key, h.Distance})
			}
			i, pages, size = i+1, pages+a.Pages, size+a.Bytes
			return l, fmt.Sprintf(", pages %d, %d KB", pages/i, size/int64(i)/1000)
		})
	}
	exact := func(label string, qs [][]byte, want [][]VectorCandidate, cold bool) {
		tr := must2(s.TypedOpen(id, 0))
		defer tr.Close()
		show(label, qs, want, cold, func(v []byte) ([]VectorCandidate, string) {
			l, _, err := tr.Nearest(t.Context(), &VectorSearch{Field: "v", Metric: VectorMetric(metric), Queries: [][]byte{v}, K: 10})
			mustOK(t, err)
			return l[0], ""
		})
	}
	if strings.Contains(parts, "a") {
		was := dirBytes(t, dir)
		at := time.Now()
		peak := df253Peak(func() {
			ann = must2(s.AnnCreate(VectorIndexDef{Source: id, Field: IndexField{Path: "v"}, Metric: metric}, AnnRefreshOptions{}))
		})
		say("graph: built in %.1f s, heap +%.0f MB, disk +%.1f MB = %.1f bytes a row, bits %d", time.Since(at).Seconds(), float64(peak)/1e6, float64(dirBytes(t, dir)-was)/1e6, float64(dirBytes(t, dir)-was)/float64(st.Rows), ann.State.Bits)
		exact("exact, warming", qs[:20], want, false)
		graph("graph, warming", qs, want, 400, false)
		for _, e := range []int{40, 80, 160, 320, 640} {
			graph(fmt.Sprintf("graph %d", e), qs, want, e, false)
			if c := e / 5 * 4; c <= 512 {
				cells(fmt.Sprintf("beside: cells %d", c), qs, want, QuantQuery{Cells: c}, false)
			}
		}
		exact("exact", qs[:50], want, false)
		exact("exact, again", qs[:50], want, false)
	}
	if strings.Contains(parts, "c") {
		for round := range 2 {
			for _, c := range []int{16, 64, 256} {
				cells(fmt.Sprintf("cold %d: cells %d", round, c), qs[:40], want, QuantQuery{Cells: c}, true)
			}
			cells(fmt.Sprintf("cold %d: complete", round), qs[:12], want, QuantQuery{Complete: true}, true)
			if ann != nil {
				for _, e := range []int{80, 320} {
					graph(fmt.Sprintf("cold %d: graph %d", round, e), qs[:40], want, e, true)
				}
			}
			exact(fmt.Sprintf("cold %d: exact", round), qs[:12], want, true)
		}
	}
	if strings.Contains(parts, "r") { // generations
		r := rand.New(rand.NewPCG(1, 2))
		next := int64(kept)
		for round, k := range []int{0, 1, 20, 20, 1000, n - kept - 1041} {
			var l []int64
			for range k {
				rows[next], l = base[next], append(l, next)
				next++
			}
			for range k / 2 {
				i := r.Int64N(int64(kept))
				if rows[i] = nil; !slices.Contains(l, i) {
					l = append(l, i)
				}
			}
			if k == 0 {
				continue
			}
			at := time.Now()
			put(rows, l)
			a := time.Since(at)
			at = time.Now()
			y := must2(s.QuantRefresh(t.Context(), res.ID, AnnRefreshOptions{}))
			b := time.Since(at)
			more := ""
			if ann != nil {
				at = time.Now()
				g := must2(s.AnnRefresh(ann.ID, AnnRefreshOptions{}))
				more = fmt.Sprintf("; graph %s in %.1f ms, %.1f KB", g.How, float64(time.Since(at).Microseconds())/1e3, float64(g.Bytes+g.NodeBytes)/1e3)
			}
			say("round %d, +%d -%d: rows %.1f ms; cells %s in %.1f ms, %d cells, %.1f KB (%d chunks), spread %.4g of %.4g%s", round, k, k/2, float64(a.Microseconds())/1e3, y.How, float64(b.Microseconds())/1e3, y.Written, float64(y.Bytes+y.NodeBytes)/1e3, y.Chunks, y.State.Now, y.State.Spread, more)
		}
		want = truth()
		cells("refreshed: warming", qs, want, QuantQuery{Cells: 256}, false)
		cells("refreshed: cells 64", qs, want, QuantQuery{Cells: 64}, false)
		if chk := must2(s.QuantVerify(t.Context(), res.ID, 0)); len(chk.Problems) > 0 {
			t.Fatal(chk.Problems)
		}
		at := time.Now()
		y := must2(s.QuantRefresh(t.Context(), res.ID, AnnRefreshOptions{Rebuild: true}))
		say("rebuilt in %.1f s, %d cells", time.Since(at).Seconds(), y.State.Cells)
		cells("rebuilt: warming", qs, want, QuantQuery{Cells: 256}, false)
		cells("rebuilt: cells 64", qs, want, QuantQuery{Cells: 64}, false)
	}
}
