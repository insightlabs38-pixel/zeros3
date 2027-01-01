//go:build df254lab

package main

// DF254 lab, in process (go test -tags df254lab -run TestDF254Lab...; DF254_DATA: a prefix of files as DF249's code/data.py writes them, DF254_METRIC, DF254_N).

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"maps"
	"math"
	"math/rand/v2"
	"os"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func df254Load(t testing.TB, name string, limit int) [][]float32 {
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

func df254Peak(fn func()) (peak uint64) {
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

// df254Truth is the distance of the k-th row for each question.
func df254Truth(metric string, vs, qs [][]float32, k int) []float64 {
	out := make([]float64, len(qs))
	annPar(len(qs), func(i int) error {
		var l []float64
		for _, v := range vs {
			if v == nil {
				continue
			}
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

// df254Lab is a collection of vectors with an index.
type df254Lab struct {
	t       testing.TB
	s       *Store
	id, ann string
	metric  string
	schema  *TypedSchema
}

func (x *df254Lab) create(dim int) {
	sc := fmt.Sprintf(`{"fields":[{"name":"id","type":"int64"},{"name":"v","type":"vector(float32,%d)"}],"key":["id"]}`, dim)
	x.schema = df244Schema(x.t, sc)
	x.id = must2(x.s.TypedCreate(x.schema, "")).ID
}

func (x *df254Lab) put(rows map[int64][]float32, del []int64) {
	b := &TypedBatch{}
	flush := func() {
		if len(b.Ops) > 0 {
			must2(x.s.TypedCommit(x.id, b))
		}
		b = &TypedBatch{}
	}
	f, _ := x.schema.Field("v")
	for _, k := range slices.Sorted(maps.Keys(rows)) {
		v := make([]byte, 0, 4*len(rows[k]))
		for _, y := range rows[k] {
			v = binary.LittleEndian.AppendUint32(v, math.Float32bits(y))
		}
		if b.Ops = append(b.Ops, TypedOp{Op: "put", Key: []TypedValue{TypedInt(k)}, Set: []TypedCell{{f.ID, TypedValue{State: TypedPresent, B: v}}}}); len(b.Ops)*len(v) > 32<<20 || len(b.Ops) == 60000 {
			flush()
		}
	}
	for _, k := range del {
		b.Ops = append(b.Ops, TypedOp{Op: "delete", Key: []TypedValue{TypedInt(k)}})
	}
	flush()
}

func (x *df254Lab) ask(qs [][]float32, truth []float64, effort int) (recall float64, compared int, p50, p95 float64) {
	src := must2(x.s.RecordsOpen(x.id, 0))
	defer src.Close()
	hit := 0
	var lat []float64
	for pass := range 2 { // the first brings pages into memory
		hit, compared, lat = 0, 0, nil
		for i, q := range qs {
			at := time.Now()
			a, _, err := x.s.AnnNearest(x.t.Context(), x.ann, src, AnnQuery{Vector: q, K: 10, Effort: effort}, false)
			mustOKTB(x.t, err)
			lat = append(lat, float64(time.Since(at).Microseconds())/1e3)
			compared += a.Compared
			for _, h := range a.Hits {
				hit += b2i(h.Distance <= truth[i])
			}
		}
		_ = pass
	}
	slices.Sort(lat)
	return float64(hit) / float64(10*len(qs)), compared / len(qs), lat[len(lat)/2], lat[len(lat)*95/100]
}

// TestDF254LabChurn: an index kept up over many generations. DF254_TRACE: uniform (rows go by chance, others come), shift (rows nearest to one place come last, those far
// from it go first), return (what went comes again under its key), DF254_GENS generations of DF254_CHANGE rows that go and as many that come. It runs on the pin too.
func TestDF254LabChurn(t *testing.T) {
	data := os.Getenv("DF254_DATA")
	if data == "" {
		t.Skip("DF254_DATA")
	}
	num := func(k string) int { n, _ := strconv.Atoi(os.Getenv(k)); return n }
	df254Knobs()
	n, gens, change, trace := num("DF254_N"), num("DF254_GENS"), num("DF254_CHANGE"), os.Getenv("DF254_TRACE")
	metric, name := os.Getenv("DF254_METRIC"), data[strings.LastIndex(data, "/")+1:]+"/"+trace
	base, qs := df254Load(t, data+".base", n+gens*change), df254Load(t, data+".query", 300)
	r := rand.New(rand.NewPCG(254, 1))
	order := r.Perm(len(base))
	if trace == "shift" {
		d := make([]float64, len(base))
		for i := range base {
			d[i] = annDistance(metric, base[order[0]], base[i])
		}
		slices.SortStableFunc(order, func(a, b int) int {
			if d[a] > d[b] {
				return -1
			}
			return b2i(d[a] < d[b])
		})
		r.Shuffle(n, func(i, j int) { order[i], order[j] = order[j], order[i] })
		r.Shuffle(len(order)-n, func(i, j int) { order[n+i], order[n+j] = order[n+j], order[n+i] })
	}
	dir := t.TempDir()
	s := must2(openStoreWith(dir, true, true, true))
	x := &df254Lab{t: t, s: s, metric: metric}
	x.create(len(qs[0]))
	rows := map[int64][]float32{}
	var live, gone []int64
	for _, i := range order[:n] {
		rows[int64(i)] = base[i]
		live = append(live, int64(i))
	}
	x.put(rows, nil)
	def := VectorIndexDef{Source: x.id, Field: IndexField{Path: "v"}, Dim: len(qs[0]), Metric: metric}
	at := time.Now()
	res := must2(s.AnnCreate(def, AnnRefreshOptions{}))
	x.ann = res.ID
	fmt.Printf("%s %d x %d: built in %.1f s, %.1f MB\n", name, n, len(qs[0]), time.Since(at).Seconds(), float64(res.Bytes+res.NodeBytes)/1e6)
	var took, wait []float64
	var written, changed int64
	total := 0.0
	what := map[string]int{}
	next := n
	show := func(g int) {
		vs := make([][]float32, 0, len(rows))
		for _, v := range rows {
			vs = append(vs, v)
		}
		truth := df254Truth(metric, vs, qs, 10)
		out := ""
		for _, e := range []int{40, 80} {
			rc, c, p50, p95 := x.ask(qs, truth, e)
			out += fmt.Sprintf(" | %d: %.4f %d %.2f/%.2f ms", e, rc, c, p50, p95)
		}
		rd := must2(s.AnnOpen(x.ann, 0))
		root := must2(s.RecordsRootAt(x.ann, 0))
		st := rd.State()
		rd.Close()
		fmt.Printf("%s gen %d: vertices %d dead %d tail %d entries %d, index %.1f MB, refreshes %.1f s %.0f MB %v%s\n", name, g, st.Vertices, st.Dead, st.Vertices-st.Linked, st.Entries, float64(root.KeyBytes+root.ValueBytes)/1e6, total, float64(written)/1e6, what, out)
	}
	show(0)
	for g := 1; g <= gens; g++ {
		some, del := map[int64][]float32{}, []int64(nil)
		for range change {
			i := r.IntN(len(live))
			if trace == "shift" { // the oldest first
				i = 0
			}
			k := live[i]
			if trace == "shift" {
				live = live[1:]
			} else {
				live[i] = live[len(live)-1]
				live = live[:len(live)-1]
			}
			del = append(del, k)
			delete(rows, k)
		}
		for range change {
			k := int64(0)
			if trace == "return" && len(gone) > 4*change {
				i := r.IntN(len(gone))
				k = gone[i]
				gone[i] = gone[len(gone)-1]
				gone = gone[:len(gone)-1]
			} else {
				k = int64(order[next])
				next++
			}
			some[k] = base[k]
			rows[k] = base[k]
			live = append(live, k)
		}
		gone = append(gone, del...)
		x.put(some, del)
		stop, done, was := make(chan bool), make(chan bool), must2(s.RecordsRootAt(x.ann, 0)).Gen
		go func() { // a reader of the generation before
			defer close(done)
			for i := 0; ; i++ {
				select {
				case <-stop:
					return
				default:
				}
				rd := must2(s.AnnOpen(x.ann, was))
				at := time.Now()
				_, _, err := rd.Candidates(&AnnQuery{Vector: qs[i%len(qs)], K: 10, Effort: 80}, 80)
				wait = append(wait, float64(time.Since(at).Microseconds())/1e3)
				rd.Close()
				if err != nil {
					t.Error(err)
				}
				time.Sleep(2 * time.Millisecond)
			}
		}()
		at := time.Now()
		res := must2(s.AnnRefresh(x.ann, AnnRefreshOptions{}))
		d := time.Since(at).Seconds()
		close(stop)
		<-done
		took, total = append(took, d), total+d
		written, changed = written+res.Bytes+res.NodeBytes, changed+int64(2*change)
		b, _ := json.Marshal(res)
		kind := res.How
		for _, w := range []string{"repaired", "packed"} {
			if strings.Contains(string(b), `"`+w+`":`) {
				kind += "+" + w
			}
		}
		if res.Linked > 0 && res.How == "refreshed" {
			kind += "+linked"
		}
		what[kind]++
		if res.How != "refreshed" || strings.Contains(kind, "packed") {
			fmt.Printf("%s gen %d: %s in %.2f s, %.1f MB\n", name, g, kind, d, float64(res.Bytes+res.NodeBytes)/1e6)
		}
		if g%max(1, gens/max(6, num("DF254_SHOW"))) == 0 {
			show(g)
		}
	}
	slices.Sort(took)
	slices.Sort(wait)
	fmt.Printf("%s: %d rows changed; refreshes p50 %.3f s, p90 %.3f, max %.2f, together %.1f s, %.0f MB; a walk beside them p50 %.2f ms, p99 %.2f, max %.1f (%d)\n", name, changed, took[len(took)/2], took[len(took)*9/10], took[len(took)-1], total, float64(written)/1e6,
		wait[len(wait)/2], wait[len(wait)*99/100], wait[len(wait)-1], len(wait))
	if c := must2(s.AnnVerify(x.ann, 0)); len(c.Problems) > 0 {
		t.Fatal(c.Problems)
	}
	at = time.Now()
	fresh := must2(s.AnnCreate(def, AnnRefreshOptions{}))
	fmt.Printf("%s: built anew in %.1f s, %.1f MB\n", name, time.Since(at).Seconds(), float64(fresh.Bytes+fresh.NodeBytes)/1e6)
	x.ann = fresh.ID
	show(gens)
	mustOK(t, s.Close())
}

// TestDF254LabOlder: DF254_WRITE: an index built in parts, repaired, and one with a build beside it, in DF254_DIR; otherwise this engine, an older one, checks them, asks, and goes on.
func TestDF254LabOlder(t *testing.T) {
	dir := os.Getenv("DF254_DIR")
	if dir == "" {
		t.Skip("DF254_DIR")
	}
	s := must2(openStoreWith(dir, true, true, true))
	defer s.Close()
	x := &df254Lab{t: t, s: s, metric: "l2sq"}
	r := rand.New(rand.NewPCG(1, 1))
	vec := func() []float32 {
		v := make([]float32, 24)
		for i := range v {
			v[i] = float32(r.NormFloat64())
		}
		return v
	}
	if os.Getenv("DF254_WRITE") != "" {
		x.create(24)
		rows, del := map[int64][]float32{}, []int64(nil)
		for i := range 6000 {
			rows[int64(i)] = vec()
		}
		x.put(rows, nil)
		df254Older(t, x)
		for i := range 700 {
			del = append(del, int64(i))
		}
		x.put(nil, del)
		must2(s.AnnRefresh(x.ann, AnnRefreshOptions{}))
		df254Beside(t, x)
		mustOK(t, os.WriteFile(dir+".id", []byte(x.id+" "+x.ann), 0o600))
		return
	}
	b := must2(os.ReadFile(dir + ".id"))
	x.id, x.ann, _ = strings.Cut(string(b), " ")
	x.schema = df244Schema(t, `{"fields":[{"name":"id","type":"int64"},{"name":"v","type":"vector(float32,24)"}],"key":["id"]}`)
	check := func(when string) {
		c := must2(s.AnnVerify(x.ann, 0))
		src := must2(s.RecordsOpen(x.id, 0))
		defer src.Close()
		a, _, err := s.AnnNearest(t.Context(), x.ann, src, AnnQuery{Vector: vec(), K: 10}, false)
		mustOK(t, err)
		fmt.Printf("%s: %d problems, %d rows, dead %d; %d hits by %s\n", when, len(c.Problems), c.State.Rows, c.State.Dead, len(a.Hits), a.How)
	}
	check("as it was left")
	x.put(map[int64][]float32{9000: vec(), 9001: vec()}, []int64{5000})
	res := must2(s.AnnRefresh(x.ann, AnnRefreshOptions{}))
	check("after " + res.How)
	res = must2(s.AnnRefresh(x.ann, AnnRefreshOptions{Rebuild: true}))
	check("after " + res.How)
}
