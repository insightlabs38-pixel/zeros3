//go:build df249lab

package main

// DF249 lab, in process (go test -tags df249lab -run TestDF249Lab -v; DF249_DATA: a prefix of files as code/conv.py writes them, DF249_METRIC, DF249_N,
// DF249_PARTS): what an index of real vectors costs to make, to keep and to refresh, what it finds for what work, warm and cold, and
// what the same graph costs as one opaque record per vertex.

import (
	"cmp"
	"encoding/binary"
	"fmt"
	"math"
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

func df249Load(t testing.TB, name string, limit int) [][]float32 {
	b, err := os.ReadFile(name)
	mustOKTB(t, err)
	n, d := int(binary.LittleEndian.Uint32(b)), int(binary.LittleEndian.Uint32(b[4:]))
	if limit > 0 {
		n = min(n, limit)
	}
	out := make([][]float32, n)
	for i := range out {
		out[i] = make([]float32, d)
		for j := range d {
			out[i][j] = math.Float32frombits(binary.LittleEndian.Uint32(b[8+4*(i*d+j):]))
		}
	}
	return out
}

func df249Peak(fn func()) (peak uint64) {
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

func df249P(l []time.Duration, p int) float64 {
	slices.Sort(l)
	return float64(l[len(l)*p/100].Nanoseconds()) / 1e6
}

// df249Truths is the distance of the K-th row for each question.
func df249Truths(metric string, rows df249Model, qs [][]float32, k int) []float64 {
	var vs [][]float32
	for _, v := range rows {
		vs = append(vs, v)
	}
	out := make([]float64, len(qs))
	annPar(len(qs), func(i int) error {
		var l []float64
		for _, v := range vs {
			d := annDistance(metric, qs[i], v)
			if d != d || len(l) == k && d >= l[k-1] {
				continue
			}
			at, _ := slices.BinarySearch(l, d)
			if l = slices.Insert(l, at, d); len(l) > k {
				l = l[:k]
			}
		}
		out[i] = l[k-1]
		return nil
	})
	return out
}

func TestDF249Lab(t *testing.T) {
	data := os.Getenv("DF249_DATA")
	if data == "" {
		t.Skip("DF249_DATA")
	}
	metric, parts := os.Getenv("DF249_METRIC"), os.Getenv("DF249_PARTS")
	n, _ := strconv.Atoi(os.Getenv("DF249_N"))
	base, qs := df249Load(t, data+".base", n), df249Load(t, data+".query", 300)
	name := data[strings.LastIndex(data, "/")+1:]
	say := func(f string, a ...any) { fmt.Printf("%s %s\n", name, fmt.Sprintf(f, a...)) }
	dir := t.TempDir()
	s := must2(openStoreWith(dir, true, true, true))
	hold := len(base) / 10 // the last tenth, by a hash, comes later
	ids := rand.New(rand.NewPCG(1, 1)).Perm(len(base))
	rows := df249Model{}
	for _, i := range ids[hold:] {
		rows[int64(i)] = base[i]
	}
	start := time.Now()
	id := df249Create(t, s, rows)
	say("%d rows of %d, %s: loaded in %.1f s, %.1f MB of vectors, store %.1f MB", len(rows), len(base[0]), metric, time.Since(start).Seconds(), float64(len(rows)*len(base[0])*4)/1e6, float64(dirBytes(t, dir))/1e6)
	def := VectorIndexDef{Source: id, Field: IndexField{Path: "v"}, Dim: len(base[0]), Metric: metric}
	if b, _ := strconv.Atoi(os.Getenv("DF249_BITS")); b > 0 {
		def.Bits = b
	}
	was := dirBytes(t, dir)
	var res *AnnResult
	start = time.Now()
	peak := df249Peak(func() { res = must2(s.AnnCreate(def, AnnRefreshOptions{})) })
	took := time.Since(start)
	sizes := func(id string) (out [7]int64) {
		rd := must2(s.RecordsOpen(id, 0))
		defer rd.Close()
		for next := ""; ; {
			var err error
			next, err = rd.Scan(RecordsScan{After: next}, func(r Record) error {
				if r.Key[0] < 7 {
					out[r.Key[0]] += int64(len(r.Key)) + r.Size
				}
				return nil
			})
			mustOK(t, err)
			if next == "" {
				return out
			}
		}
	}
	z := sizes(res.ID)
	chk := must2(s.AnnVerify(res.ID, 0))
	if len(chk.Problems) > 0 {
		t.Fatal(chk.Problems)
	}
	say("built in %.1f s on %d cores, heap +%.0f MB, disk +%.1f MB; bits %d, entries %d, links %.1f a vertex, twins %d; KB: rows %d, codes %d, links %d (%.1f bytes a vertex)", took.Seconds(), runtime.GOMAXPROCS(0),
		float64(peak)/1e6, float64(dirBytes(t, dir)-was)/1e6, res.State.Bits, res.State.Entries, float64(chk.Links)/float64(len(rows)), chk.Twins, z[1]/1000, z[2]/1000, z[3]/1000, float64(z[3])/float64(len(rows)))
	ask := func(label string, truth []float64, q AnnQuery, cold bool) {
		src := must2(s.RecordsOpen(id, 0))
		defer src.Close()
		var lat []time.Duration
		hit, compared, read, pages := 0, 0, 0, 0
		var size int64
		for i, v := range qs {
			if cold {
				s.vols.ann = annCache{}
				s.vols.cache = volCache{}
				s.purgeReadCaches()
			}
			q.Vector = v
			at := time.Now()
			a, _, err := s.AnnNearest(t.Context(), res.ID, src, q, false)
			mustOK(t, err)
			lat = append(lat, time.Since(at))
			compared, read, pages, size = compared+a.Compared, read+a.Read, pages+a.Pages, size+a.Bytes
			for _, h := range a.Hits {
				hit += b2i(h.Distance <= truth[i])
			}
		}
		n := len(qs)
		say("%s: recall@10 %.4f, compared %d, rows read %d, p50 %.3f ms, p95 %.3f ms, pages %d, %d KB", label, float64(hit)/float64(10*n), compared/n, read/n, df249P(lat, 50), df249P(lat, 95), pages/n, size/int64(n)/1000)
	}
	truth := df249Truths(metric, rows, qs, 10)
	if f := os.Getenv("DF249_PROF"); f != "" {
		w := must2(os.Create(f))
		mustOK(t, pprof.StartCPUProfile(w))
		for range 5 {
			ask("walk 80", truth, AnnQuery{K: 10, Effort: 80}, false)
		}
		pprof.StopCPUProfile()
		w.Close()
	}
	if strings.Contains(parts, "q") {
		ask("warming", truth, AnnQuery{K: 10, Effort: 400}, false)
		for _, e := range []int{20, 40, 64, 80, 160, 320} {
			ask(fmt.Sprintf("walk %d", e), truth, AnnQuery{K: 10, Effort: e}, false)
		}
		for _, r := range []int{10, 20, 80} {
			ask(fmt.Sprintf("walk 80 read %d", r), truth, AnnQuery{K: 10, Effort: 80, Read: r}, false)
		}
		ask("walk 80 again", truth, AnnQuery{K: 10, Effort: 80}, false)
		old := qs
		qs = qs[:60]
		ask("codes", truth, AnnQuery{K: 10, Effort: 80, Scan: true}, false)
		ask("cold walk 80", truth, AnnQuery{K: 10, Effort: 80}, true)
		src := must2(s.RecordsOpen(id, 0))
		var lat []time.Duration
		for i, v := range qs[:12] {
			at := time.Now()
			a := must2(s.AnnScan(t.Context(), def, src, AnnQuery{Vector: v, K: 10}))
			if lat = append(lat, time.Since(at)); a.Hits[9].Distance != truth[i] {
				t.Fatal("the scan is not the truth")
			}
		}
		src.Close()
		say("scan of the rows: p50 %.1f ms, p95 %.1f ms", df249P(lat, 50), df249P(lat, 95))
		qs = old
	}
	if strings.Contains(parts, "o") { // one opaque record per vertex: key, code, links as u32
		g := must2(s.AnnOpen(res.ID, 0))
		put := func(id string, g *AnnReader) (int64, int64) {
			var b RecordBatch
			var size, chunks int64
			flush := func() {
				r := must2(s.RecordsCommit(id, &b))
				size, chunks = size+r.NodeBytes+r.ChunkBytes, chunks+r.ChunksNew
				b = RecordBatch{}
			}
			for v := range uint32(g.Nodes()) {
				x := must2(g.g.point(v, &annIO{}))
				rec := binary.LittleEndian.AppendUint32(nil, math.Float32bits(x.lo))
				rec = append(binary.LittleEndian.AppendUint32(rec, math.Float32bits(x.hi)), x.c8...)
				for _, c := range x.c16 {
					rec = append(rec, byte(c), byte(c>>8))
				}
				k := must2(g.g.key(v, &annIO{}))
				rec = append(append(rec, byte(len(k))), k...)
				if int(v) < g.g.st.Linked {
					_, l, tw, err := g.g.linksOf(v, &annIO{})
					mustOK(t, err)
					for _, y := range append(slices.Clone(l), tw...) {
						rec = binary.LittleEndian.AppendUint32(rec, y)
					}
				}
				b.Ops = append(b.Ops, RecordOp{Op: "put", Key: annRowKey + k, Value: binary.AppendUvarint(nil, uint64(v))})
				if b.Ops = append(b.Ops, RecordOp{Op: "put", Key: annVertKey + string(binary.BigEndian.AppendUint32(nil, v)), Value: rec}); len(b.Ops) == 1<<16 {
					flush()
				}
			}
			flush()
			return size, chunks
		}
		opaque := must2(s.RecordsCreate("")).ID
		size, chunks := put(opaque, g)
		say("opaque records: %.1f MB in %d chunks; pages: %.1f MB in %d chunks", float64(size)/1e6, chunks, float64(res.Bytes+res.NodeBytes)/1e6, res.Chunks)
		// The tail goes in: what each form writes for the same change.
		some := df249Model{}
		for _, i := range ids[:annTail(len(base))+20] {
			some[int64(i)] = base[i]
		}
		f := must2(s.RecordsFork(id, 0, "")).ID
		df249Put(t, s, f, some, nil)
		x := must2(s.RecordsFork(res.ID, 0, "")).ID
		y := must2(s.AnnRefresh(x, AnnRefreshOptions{Source: f}))
		h := must2(s.AnnOpen(x, 0))
		size, chunks = put(opaque, h)
		say("%d new rows linked at once: opaque records %.1f MB, pages %.1f MB (%d chunks)", len(some), float64(size)/1e6, float64(y.Bytes+y.NodeBytes)/1e6, y.Chunks)
		g.Close()
		h.Close()
	}
	if strings.Contains(parts, "i") {
		total := time.Duration(0)
		for round, at := 0, 0; at < hold; round++ {
			n := []int{1, 20, 20, 20, 1000}[min(round, 4)]
			some := df249Model{}
			var del []int64
			for _, i := range ids[at:min(hold, at+n)] {
				some[int64(i)] = base[i]
				if old := ids[hold+i%(len(ids)-hold)]; i%2 == 0 && rows[int64(old)] != nil {
					del = append(del, int64(old))
					delete(rows, int64(old))
				}
			}
			at += n
			for k, v := range some {
				rows[k] = v
			}
			begin := time.Now()
			df249Put(t, s, id, some, del)
			mid := time.Now()
			x := must2(s.AnnRefresh(res.ID, AnnRefreshOptions{}))
			d := time.Since(mid)
			if total += d; round < 6 || x.How != "refreshed" {
				say("round %d, +%d -%d: rows %.1f ms; index %s in %.1f ms, %.1f KB in %d chunks, linked %d", round, len(some), len(del), float64(mid.Sub(begin).Microseconds())/1e3, x.How, float64(d.Microseconds())/1e3, float64(x.NodeBytes+x.Bytes)/1e3, x.Chunks, x.Linked)
			}
		}
		truth = df249Truths(metric, rows, qs, 10)
		r := must2(s.AnnOpen(res.ID, 0))
		say("after %d rows more: %+v", hold, struct{ Vertices, Linked, Dead, Entries int }{r.g.st.Vertices, r.g.st.Linked, r.g.st.Dead, r.g.st.Entries})
		r.Close()
		ask("warming", truth, AnnQuery{K: 10, Effort: 400}, false)
		ask(fmt.Sprintf("kept by refreshes of together %.1f s: walk 80", total.Seconds()), truth, AnnQuery{K: 10, Effort: 80}, false)
		begin := time.Now()
		x := must2(s.AnnRefresh(res.ID, AnnRefreshOptions{Rebuild: true}))
		say("rebuilt in %.1f s, %.1f MB", time.Since(begin).Seconds(), float64(x.NodeBytes+x.Bytes)/1e6)
		ask("warming", truth, AnnQuery{K: 10, Effort: 400}, false)
		ask("rebuilt: walk 80", truth, AnnQuery{K: 10, Effort: 80}, false)
	}
	if strings.Contains(parts, "s") { // rows that come in the order of the kind they are of: the index has seen half of the kinds only
		far := make([]float64, len(base))
		for i := range base {
			far[i] = annDistance(metric, base[0], base[i])
		}
		by := make([]int, len(base))
		for i := range by {
			by[i] = i
		}
		slices.SortFunc(by, func(a, b int) int { return cmp.Compare(far[a], far[b]) })
		rows = df249Model{}
		for _, i := range by[:len(by)*6/10] {
			rows[int64(i)] = base[i]
		}
		id = df249Create(t, s, rows)
		def.Source = id
		res = must2(s.AnnCreate(def, AnnRefreshOptions{}))
		begin := time.Now()
		for at := len(rows); at < len(by); at += 2000 {
			some := df249Model{}
			for _, i := range by[at:min(len(by), at+2000)] {
				some[int64(i)], rows[int64(i)] = base[i], base[i]
			}
			df249Put(t, s, id, some, nil)
			if x := must2(s.AnnRefresh(res.ID, AnnRefreshOptions{})); x.How != "refreshed" {
				say("skew: %s", x.How)
			}
		}
		say("skew: %d rows near one place first, then the others by 2000: %.1f s", len(by)*6/10, time.Since(begin).Seconds())
		truth = df249Truths(metric, rows, qs, 10)
		ask("warming", truth, AnnQuery{K: 10, Effort: 400}, false)
		ask("skew: walk 80", truth, AnnQuery{K: 10, Effort: 80}, false)
	}
	mustOK(t, s.Close())
}
