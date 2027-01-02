//go:build df264lab

package main

// Lab of DF264. ZEROS3_DF264_STORE: a directory with a store for each graph, made by TestDF264Load from ZEROS3_DF264_EDGES, lines "from to weight".

import (
	"bufio"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestDF264Load(t *testing.T) {
	s, err := OpenStore(os.Getenv("ZEROS3_DF264_STORE"))
	mustOK(t, err)
	defer s.Close()
	x := df260Schema(t, `{"vertex_properties":[],"labels":[],"edge_properties":[{"name":"w","type":"int64"}],"types":[{"name":"to","undirected":`+strconv.FormatBool(os.Getenv("UNDIRECTED") != "")+`}]}`)
	id := must2(s.GraphCreate(x, "")).ID
	f := must2(os.Open(os.Getenv("ZEROS3_DF264_EDGES")))
	defer f.Close()
	from := time.Now()
	src, err := GraphPairs(bufio.NewReaderSize(f, 1<<20), "to", x, []string{"w"})
	mustOK(t, err)
	res, err := s.GraphLoad(t.Context(), id, src, GraphLoadOptions{Memory: 2 << 30})
	mustOK(t, err)
	fmt.Println("graph", id, res.Vertices, res.Edges, time.Since(from))
	from = time.Now()
	ix, err := s.AdjCreate(AdjacencyDef{Source: id}, AdjRefreshOptions{})
	mustOK(t, err)
	fmt.Println("index", ix.ID, time.Since(from))
}

// TestDF264Run asks what the lines of ZEROS3_DF264_ASK say: a name, a form (anaForce), how often, a request.
func TestDF264Run(t *testing.T) {
	s, err := OpenStore(os.Getenv("ZEROS3_DF264_STORE"))
	mustOK(t, err)
	defer s.Close()
	var id string
	for _, x := range must2(s.Records()) {
		if r := must2(s.RecordsRootAt(x, 0)); r.graph() {
			id = x
		}
	}
	type ask struct {
		name  string
		force int
		n     int
		q     AnalyticsRequest
		took  []time.Duration
		work  AnalyticsWork
		out   AnalyticsOutcome
	}
	var l []*ask
	most := 0
	for line := range strings.Lines(os.Getenv("ZEROS3_DF264_ASK")) {
		f := strings.SplitN(strings.TrimSpace(line), " ", 4)
		if len(f) < 4 {
			continue
		}
		a := &ask{name: f[0], force: must2(strconv.Atoi(f[1])), n: must2(strconv.Atoi(f[2]))}
		mustOK(t, json.Unmarshal([]byte(f[3]), &a.q))
		a.q.Graph = id
		l, most = append(l, a), max(most, a.n)
	}
	for i := range most { // in turns
		for _, a := range l {
			if i >= a.n {
				continue
			}
			anaForce = a.force % 100
			anaStep = 2
			if x, err := strconv.Atoi(os.Getenv("SEEK")); err == nil {
				anaSeek = x
			}
			if a.force >= 100 {
				anaStep = float64(a.force/100) / 4
			}
			if os.Getenv("COLD") != "" {
				s.purgeReadCaches()
			}
			runtime.GC()
			from := time.Now()
			mustOK(t, s.Analytics(t.Context(), &a.q, func(r *AnalyticsRun) error {
				a.took = append(a.took, time.Since(from))
				a.work, a.out = r.Work, r.Outcome
				if p := os.Getenv("ZEROS3_DF264_OUT"); p != "" && i == 0 {
					f := must2(os.Create(filepath.Join(p, a.name)))
					w := bufio.NewWriter(f)
					_, typ := r.Def.column()
					r.Each(func(id uint64, v TypedValue) error {
						fmt.Fprintf(w, "%d %s\n", id, typ.appendJSON(nil, &v))
						return nil
					})
					w.Flush()
					f.Close()
				}
				return nil
			}))
		}
	}
	for _, a := range l {
		slices.Sort(a.took)
		w, _ := json.Marshal(a.work)
		o, _ := json.Marshal(a.out)
		fmt.Printf("%-18s ms %.1f .. %.1f  %s  %s\n", a.name, float64(a.took[0].Microseconds())/1000, float64(a.took[len(a.took)/2].Microseconds())/1000, w, o)
	}
}

// TestDF264Fold goes on with an index that was not done.
func TestDF264Fold(t *testing.T) {
	s, err := OpenStore(os.Getenv("ZEROS3_DF264_STORE"))
	mustOK(t, err)
	defer s.Close()
	if l := must2(s.AdjList("")); len(l) == 0 {
		for _, x := range must2(s.Records()) {
			if must2(s.RecordsRootAt(x, 0)).graph() {
				from := time.Now()
				must2(s.AdjCreate(AdjacencyDef{Source: x}, AdjRefreshOptions{}))
				fmt.Println("index", time.Since(from))
			}
		}
	}
	for _, x := range must2(s.AdjList("")) {
		from := time.Now()
		fmt.Println(x.ID, x.State.Complete, x.State.Runs, x.State.Fold != nil)
		r, err := s.AdjRefresh(x.ID, AdjRefreshOptions{})
		mustOK(t, err)
		fmt.Println(r.Root.Gen, time.Since(from))
	}
}

// TestDF264Floats compares ranks by integers with the same loop over the same partitions in float64, in turns, and with a push of floats in the order of the store.
func TestDF264Floats(t *testing.T) {
	s, err := OpenStore(os.Getenv("ZEROS3_DF264_STORE"))
	mustOK(t, err)
	defer s.Close()
	var id string
	for _, x := range must2(s.Records()) {
		if r := must2(s.RecordsRootAt(x, 0)); r.graph() {
			id = x
		}
	}
	mustOK(t, s.Analytics(t.Context(), &AnalyticsRequest{Graph: id, Algorithm: "pagerank", AnalyticsOptions: AnalyticsOptions{Memory: 2 << 30}}, func(a *AnalyticsRun) error {
		r := a.r
		var took [2][]time.Duration
		var ranks []float64
		for range 7 {
			from := time.Now()
			o := a.Outcome
			o.Rounds = 0
			must2(r.pagerank(&o))
			took[0] = append(took[0], time.Since(from))
			from = time.Now()
			ranks = df264FloatRank(r, o.Rounds)
			took[1] = append(took[1], time.Since(from))
		}
		off := 0.0
		for i, x := range ranks {
			off += max(x-float64(a.val[i])/anaOne, float64(a.val[i])/anaOne-x)
		}
		for i := range took {
			slices.Sort(took[i])
		}
		fmt.Printf("%d steps over what stayed, ms least and median: integers %v %v, floats %v %v; apart %.3g\n", a.Outcome.Rounds, took[0][0], took[0][3], took[1][0], took[1][3], off)
		return nil
	}))
}

func df264FloatRank(r *anaRun, rounds int) []float64 {
	x, y, gives, deg := make([]float64, r.n), make([]float64, r.n), make([]float64, r.n), make([]uint32, r.n)
	r.each(r.part, func(sc *anaScratch, c int) error {
		for _, u := range must2(r.in.get(sc, c)).to {
			atomic.AddUint32(&deg[u], 1)
		}
		return nil
	})
	for i := range x {
		x[i] = 1 / float64(r.n)
	}
	d := r.def.Damping
	parts := make([][2]float64, r.part)
	for range rounds {
		r.each(r.part, func(_ *anaScratch, c int) error {
			lo, hi := r.span(c)
			idle := 0.0
			for v := lo; v < hi; v++ {
				if deg[v] > 0 {
					gives[v] = x[v] * d / float64(deg[v])
				} else {
					gives[v] = 0
					idle += x[v]
				}
			}
			parts[c][0] = idle
			return nil
		})
		idle := 0.0
		for c := range parts {
			idle += parts[c][0]
		}
		base := (1 - d + d*idle) / float64(r.n)
		r.each(r.part, func(sc *anaScratch, c int) error {
			p := must2(r.in.get(sc, c))
			lo, _ := r.span(c)
			for i, from := range p.off[:len(p.off)-1] {
				sum := 0.0
				for _, u := range p.to[from:p.off[i+1]] {
					sum += gives[u]
				}
				y[int(lo)+i] = sum + base
			}
			return nil
		})
		r.each(r.part, func(_ *anaScratch, c int) error {
			lo, hi := r.span(c)
			off := 0.0
			for v := lo; v < hi; v++ {
				off += math.Abs(x[v] - y[v])
			}
			parts[c][1] = off
			return nil
		})
		x, y = y, x
	}
	return x
}

// TestDF264Keep makes results, proves them, and says what they take.
func TestDF264Keep(t *testing.T) {
	s, err := OpenStore(os.Getenv("ZEROS3_DF264_STORE"))
	mustOK(t, err)
	defer s.Close()
	var id string
	for _, x := range must2(s.Records()) {
		if r := must2(s.RecordsRootAt(x, 0)); r.graph() {
			id = x
		}
	}
	g := must2(s.RecordsRootAt(id, 0))
	w := int64(1)
	for _, q := range []AnalyticsRequest{{Algorithm: "weak"}, {Algorithm: "strong"}, {Algorithm: "pagerank"}, {Algorithm: "levels", Sources: []GraphRef{GraphID(0)}}, {Algorithm: "distances", Sources: []GraphRef{GraphID(0)}, Weight: "w"}} {
		q.Graph, q.Memory = id, 2<<30
		from := time.Now()
		x := must2(s.AnalyticsCreate(t.Context(), &q))
		made := time.Since(from)
		from = time.Now()
		p, err := s.AnalyticsVerify(t.Context(), x.Root.ID, 0, AnalyticsOptions{Memory: 2 << 30})
		mustOK(t, err)
		proved := time.Since(from)
		from = time.Now()
		rd, how, err := s.AnalyticsFor(t.Context(), x.Root.ID, g)
		mustOK(t, err)
		rd.Close()
		fmt.Printf("%-10s create %v, verify %v, for %v (%s); %d rows, %.2f bytes a row, error said %.3g, proven %.3g\n", q.Algorithm, made, proved, time.Since(from), how, x.Root.Rows, float64(x.NodeBytes)/float64(max(x.Root.Rows, w)), x.Outcome.Error, p.Error)
		mustOK(t, s.RecordsDelete(x.Root.ID))
	}
}

// TestDF264Revisions has the files of ZEROS3_DF264_REVISIONS (as-caida) as generations of one graph, and a result for each of them.
func TestDF264Revisions(t *testing.T) {
	s, err := OpenStore(t.TempDir())
	mustOK(t, err)
	defer s.Close()
	x := df260Schema(t, `{"vertex_properties":[],"labels":[],"edge_properties":[],"types":[{"name":"to"}]}`)
	id := must2(s.GraphCreate(x, "")).ID
	files := must2(filepath.Glob(os.Getenv("ZEROS3_DF264_REVISIONS") + "/*.txt"))
	slices.Sort(files)
	at := map[[2]uint64]uint64{} // edges there are, by ID
	known := map[uint64]bool{}
	next := uint64(0)
	var results []string
	for i, f := range files {
		now := map[[2]uint64]bool{}
		for line := range strings.Lines(string(must2(os.ReadFile(f)))) {
			if l := strings.Fields(line); line[0] != '#' {
				now[[2]uint64{must2(strconv.ParseUint(l[0], 10, 64)), must2(strconv.ParseUint(l[1], 10, 64))}] = true
			}
		}
		b := &GraphBatch{}
		changed := 0
		for e, n := range at {
			if !now[e] {
				b.Ops = append(b.Ops, df264Op(t, fmt.Sprintf(`{"op":"delete","edge":{"id":%d}}`, n)))
				delete(at, e)
				changed++
			}
		}
		for e := range now {
			if _, ok := at[e]; ok {
				continue
			}
			for _, v := range e {
				if !known[v] {
					known[v] = true
					b.Ops = append(b.Ops, df264Op(t, fmt.Sprintf(`{"op":"insert","again":true,"vertex":{"id":%d}}`, v)))
				}
			}
			at[e] = next
			b.Ops = append(b.Ops, df264Op(t, fmt.Sprintf(`{"op":"insert","edge":{"id":%d,"type":"to","from":%d,"to":%d}}`, next, e[0], e[1])))
			next++
			changed++
		}
		must2(s.GraphCommit(id, b))
		if i == 0 {
			must2(s.AdjCreate(AdjacencyDef{Source: id}, AdjRefreshOptions{}))
			for _, a := range []string{"weak", "strong", "pagerank"} {
				results = append(results, must2(s.AnalyticsCreate(t.Context(), &AnalyticsRequest{Graph: id, Algorithm: a})).Root.ID)
			}
			continue
		}
		from := time.Now()
		must2(s.AdjRefresh(must2(s.AdjList(id))[0].ID, AdjRefreshOptions{}))
		ix := time.Since(from)
		fmt.Printf("%s %d changed, index %v", filepath.Base(f), changed, ix.Round(time.Microsecond))
		for _, r := range results {
			from = time.Now()
			y := must2(s.AnalyticsRefresh(t.Context(), r, 0, AnalyticsOptions{}))
			fmt.Printf("; %s %v %d bytes %s", y.Def.Algorithm, time.Since(from).Round(time.Microsecond), y.NodeBytes, y.Work.Way)
		}
		fmt.Println()
	}
	out := os.Getenv("ZEROS3_DF264_OUT")
	for _, r := range results {
		for i := range files { // each generation's own, by asking for it
			rd, how, err := s.AnalyticsFor(t.Context(), r, must2(s.RecordsRootAt(id, uint64(i+2))))
			mustOK(t, err)
			k := must2(anaAdmit(rd.Root()))
			if how != "generation" || rd.Root().Gen != uint64(i+1) {
				t.Fatal(how, rd.Root().Gen)
			}
			if i%7 == 0 {
				must2(s.AnalyticsVerify(t.Context(), r, uint64(i+1), AnalyticsOptions{}))
			}
			f := must2(os.Create(fmt.Sprintf("%s/%s.%s", out, filepath.Base(files[i]), k.Def.Algorithm)))
			w := bufio.NewWriter(f)
			it := rd.rd.view.iter(typedPartRow)
			sel := must2(rd.pick(nil, false))
			var row TypedRow
			_, typ := k.Def.column()
			for it.next() {
				mustOK(t, sel.row(it.key, it.val, &row))
				fmt.Fprintf(w, "%d %s\n", row.Values[0].Num.lo, typ.appendJSON(nil, &row.Values[1]))
			}
			w.Flush()
			f.Close()
			rd.Close()
		}
	}
}
