//go:build df254lab

package main

import (
	"cmp"
	"fmt"
	"math"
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

// df254Ask walks a graph in memory and measures what it kept by the vectors.
func df254Ask(t testing.TB, g *annGraph, vs, qs [][]float32, truth []float64, effort int) (recall float64, compared int) {
	hits, cs := make([]int, len(qs)), make([]int, len(qs))
	mustOKTB(t, annPar(len(qs), func(i int) error {
		q := g.p.code(qs[i])
		if g.st.Bits == 8 {
			q = q.narrow()
		}
		w := g.walker()
		defer g.pool.Put(w)
		if err := g.walk(w, &q, g.entries, effort, nil, false, g.asked, math.MaxInt); err != nil {
			return err
		}
		var l []float64
		for _, c := range w.beam {
			_, _, tw, _ := g.linksOf(c.v, &annIO{})
			for _, v := range append([]uint32{c.v}, tw...) {
				k, _ := g.key(v, &annIO{})
				n, _ := strconv.Atoi(k)
				l = append(l, annDistance(g.p.def.Metric, qs[i], vs[n]))
			}
		}
		slices.Sort(l)
		for _, d := range l[:min(10, len(l))] {
			hits[i] += b2i(d <= truth[i])
		}
		cs[i] = w.compared
		return nil
	}))
	h, c := 0, 0
	for i := range hits {
		h, c = h+hits[i], c+cs[i]
	}
	return float64(h) / float64(10*len(qs)), c / len(qs)
}

// TestDF254LabParts: one graph, and graphs of parts that share their borders, merged (DiskANN's way): what each finds for what work, and what it takes.
func TestDF254LabParts(t *testing.T) {
	data := os.Getenv("DF254_DATA")
	if data == "" {
		t.Skip("DF254_DATA")
	}
	metric := os.Getenv("DF254_METRIC")
	n, _ := strconv.Atoi(os.Getenv("DF254_N"))
	base, qs := df254Load(t, data+".base", n), df254Load(t, data+".query", 500)
	n = len(base)
	name := data[strings.LastIndex(data, "/")+1:]
	p := &annPlan{def: VectorIndexDef{Dim: len(base[0]), Metric: metric, Degree: 32, Effort: 100, Spread: 120}}
	truth := df254Truth(metric, base, qs, 10)
	rows := make([]annNew, n)
	annPar(n, func(i int) error { rows[i] = annNew{strconv.Itoa(i), p.code(base[i])}; return nil })
	g := &annGraph{p: p, private: true}
	at := time.Now()
	entries := must2(g.annPlace(rows))
	placed := time.Since(at)
	if g.st.Bits == 8 {
		annPar(n, func(i int) error { rows[i].pt = rows[i].pt.narrow(); return nil })
	}
	say := func(f string, a ...any) { fmt.Printf("%s %d x %d: %s\n", name, n, len(base[0]), fmt.Sprintf(f, a...)) }
	show := func(what string, g *annGraph, took time.Duration) {
		s, l := "", 0
		for _, e := range []int{20, 40, 80, 160} {
			r, c := df254Ask(t, g, base, qs, truth, e)
			s += fmt.Sprintf(" | %d: %.4f %d", e, r, c)
		}
		for i := range g.links {
			for _, x := range g.links[i].Load().links {
				l += len(x)
			}
		}
		say("%s %.1f s, links %.1f, entries %d%s", what, took.Seconds(), float64(l)/float64(n), len(g.entries), s)
	}
	plain := func() {
		mustOK(t, g.add8(slices.Clone(rows)))
		at = time.Now()
		mustOK(t, g.link(entries))
	}
	if os.Getenv("DF254_PLAIN") != "" {
		plain()
		say("placed in %.1f s, bits %d", placed.Seconds(), g.st.Bits)
		show("one graph", g, time.Since(at))
	}
	// Of each row the nearest entries.
	type near struct {
		d float64
		e int32
	}
	nears := make([][]near, n)
	at = time.Now()
	annPar(n, func(i int) error {
		l := make([]near, len(entries))
		for j, e := range entries {
			l[j] = near{g.between(&rows[i].pt, &rows[e].pt), int32(j)}
		}
		slices.SortFunc(l, func(a, b near) int { return cmp.Or(cmp.Compare(a.d, b.d), cmp.Compare(a.e, b.e)) })
		nears[i] = slices.Clone(l[:min(64, len(l))])
		return nil
	})
	weight := make([]int, len(entries))
	for i := range nears {
		weight[nears[i][0].e]++
	}
	var parts int
	part := make([]int, len(entries))
	var split func(l []int, most int)
	split = func(l []int, most int) {
		sum := 0
		for _, e := range l {
			sum += weight[e]
		}
		if sum <= most || len(l) == 1 {
			for _, e := range l {
				part[e] = parts
			}
			parts++
			return
		}
		far := func(from int) int {
			b, by := 0, -1.0
			for _, e := range l {
				if d := g.between(&rows[entries[from]].pt, &rows[entries[e]].pt); d > by {
					b, by = e, d
				}
			}
			return b
		}
		a := far(l[0])
		b := far(a)
		side := map[int]float64{}
		for _, e := range l {
			side[e] = g.between(&rows[entries[a]].pt, &rows[entries[e]].pt) - g.between(&rows[entries[b]].pt, &rows[entries[e]].pt)
		}
		l = slices.Clone(l)
		slices.SortFunc(l, func(x, y int) int { return cmp.Or(cmp.Compare(side[x], side[y]), cmp.Compare(x, y)) })
		// halves, in whole parts of most
		k, have := 0, 0
		for k < len(l)-1 && (have < sum/2 || k == 0) {
			have += weight[l[k]]
			k++
		}
		split(l[:k], most)
		split(l[k:], most)
	}
	all := make([]int, len(entries))
	for i := range all {
		all[i] = i
	}
	isEntry := map[uint32]bool{}
	for _, e := range entries {
		isEntry[e] = true
	}
	for _, c := range []struct {
		of   int
		eps  float64 // of squared distances; 0: always
		more int
	}{{4, 0, 1}, {4, 1.05, 1}, {4, 1.1, 1}, {4, 1.2, 1}, {4, 1.2, 2}, {16, 0, 1}, {16, 1.05, 1}, {16, 1.1, 1}, {16, 1.2, 1}, {16, 1.2, 2}} {
		if x := os.Getenv("DF254_OF"); x != "" && !strings.Contains(x, fmt.Sprint("/", c.of, "-", c.eps, "-", c.more, "/")) {
			continue
		}
		parts = 0
		split(all, n/c.of+n/c.of/5)
		member := make([][]uint32, parts)
		total := 0
		for i, l := range nears {
			in := []int{part[l[0].e]}
			for _, x := range l[1:] {
				if len(in) > c.more || c.eps > 0 && x.d > l[0].d*c.eps {
					break
				}
				if !slices.Contains(in, part[x.e]) {
					in = append(in, part[x.e])
				}
			}
			for _, q := range in {
				member[q] = append(member[q], uint32(i))
				total++
			}
		}
		at := time.Now()
		got := make([][]uint32, n)
		big := 0
		for _, m := range member {
			big = max(big, len(m))
			sub := &annGraph{p: p, private: true, st: AnnState{Bits: g.st.Bits, Longest: g.st.Longest}}
			own := make([]annNew, len(m))
			var ent []uint32
			for j, v := range m {
				if own[j] = rows[v]; isEntry[v] {
					ent = append(ent, uint32(j))
				}
			}
			sub.st.PageV, sub.st.PageL = 64, annPageLinks
			mustOK(t, sub.add8(own))
			mustOK(t, sub.link(ent))
			for j, v := range m {
				k, l, _, _ := sub.linksOf(uint32(j), &annIO{})
				if k == annTwin {
					continue
				}
				for _, x := range l {
					got[v] = append(got[v], m[x])
				}
			}
		}
		built := time.Since(at)
		h := &annGraph{p: p, private: true, st: AnnState{Bits: g.st.Bits, Longest: g.st.Longest, PageV: 64, PageL: annPageLinks}}
		mustOK(t, h.add8(slices.Clone(rows)))
		h.links = make([]atomic.Pointer[annLinks], annPages(n, annPageLinks))
		h.st.Linked = n
		for i := range h.links {
			c := min(annPageLinks, n-i*annPageLinks)
			h.links[i].Store(&annLinks{own: true, kind: slices.Repeat([]byte{annLinked}, c), links: make([][]uint32, c), twins: map[int][]uint32{}})
		}
		cut := atomic.Int64{}
		mustOK(t, annPar(n, func(v int) error {
			l := got[v]
			slices.Sort(l)
			l = slices.Compact(l)
			if len(l) > 40 {
				cut.Add(1)
				c := make([]annCand, len(l))
				for j, x := range l {
					c[j] = annCand{v: x, d: g.between(&rows[v].pt, &rows[x].pt)}
				}
				l, _ = h.choose(uint32(v), c)
			}
			h.links[v/annPageLinks].Load().links[v%annPageLinks] = l
			return nil
		}))
		for _, e := range entries {
			h.entries = append(h.entries, e)
		}
		_, lost, _ := h.reach()
		mustOK(t, h.join())
		show(fmt.Sprintf("%d parts, within %.1f, %d more: members %.2f, largest %d, built %.1f s, pruned %d, lost %d:", parts, c.eps, c.more, float64(total)/float64(n), big, built.Seconds(), cut.Load(), len(lost)), h, time.Since(at))
	}
}

// add8 is add for rows that are narrow already.
func (g *annGraph) add8(rows []annNew) error {
	bits := g.st.Bits
	g.st.Bits = 16
	err := g.add(rows)
	g.st.Bits = bits
	return err
}

// TestDF254LabBuild: an index of a collection built in one piece and in parts of DF254_ROOM MiB, through the store; cut after every DF254_STEPS generations.
func TestDF254LabBuild(t *testing.T) {
	data := os.Getenv("DF254_DATA")
	if data == "" {
		t.Skip("DF254_DATA")
	}
	n, _ := strconv.Atoi(os.Getenv("DF254_N"))
	metric, name := os.Getenv("DF254_METRIC"), data[strings.LastIndex(data, "/")+1:]
	base, qs := df254Load(t, data+".base", n), df254Load(t, data+".query", 500)
	truth := df254Truth(metric, base, qs, 10)
	dir := t.TempDir()
	s := must2(openStoreWith(dir, true, true, true))
	x := &df254Lab{t: t, s: s, metric: metric}
	all := map[int64][]float32{}
	for i, v := range base {
		all[int64(i)] = v
	}
	x.create(len(base[0]))
	x.put(all, nil)
	base, all = nil, nil
	for _, room := range strings.Split(os.Getenv("DF254_ROOM"), ",") {
		mib, _ := strconv.Atoi(room)
		annPartBytes = int64(mib) << 20
		was := dirBytes(t, dir)
		var res *AnnResult
		steps := 0
		var longest time.Duration
		at := time.Now()
		last := at
		stop := make(chan bool)
		if f := os.Getenv("DF254_HEAP"); f != "" { // a profile of the heap where it is largest
			go func() {
				most := uint64(0)
				var m runtime.MemStats
				for {
					select {
					case <-stop:
						return
					case <-time.After(100 * time.Millisecond):
					}
					if runtime.ReadMemStats(&m); m.HeapAlloc > most+most/20 {
						most = m.HeapAlloc
						w := must2(os.Create(f + "." + room))
						pprof.Lookup("heap").WriteTo(w, 0)
						w.Close()
					}
				}
			}()
		}
		peak := df254Peak(func() {
			testHook = func(p string) {
				if p == hookIndexStep {
					steps++
					longest, last = max(longest, time.Since(last)), time.Now()
				}
			}
			res = must2(s.AnnCreate(VectorIndexDef{Source: x.id, Field: IndexField{Path: "v"}, Dim: len(qs[0]), Metric: metric}, AnnRefreshOptions{}))
			testHook = nil
		})
		took := time.Since(at)
		close(stop)
		x.ann = res.ID
		out := ""
		for _, e := range []int{40, 80, 160, 320} {
			r, c, p50, _ := x.ask(qs, truth, e)
			out += fmt.Sprintf(" | %d: %.4f %d %.2f ms", e, r, c, p50)
		}
		c := must2(s.AnnVerify(res.ID, 0))
		if len(c.Problems) > 0 {
			t.Fatal(c.Problems)
		}
		root := must2(s.RecordsRootAt(res.ID, 0))
		fmt.Printf("%s %d x %d, part %d MiB: %.1f s, heap +%.0f MB, %d generations at most %.1f s apart, written %.1f MB (disk +%.1f), index %.1f MB, entries %d, links %.1f%s\n", name, n, len(qs[0]), mib, took.Seconds(), float64(peak)/1e6, steps, longest.Seconds(),
			float64(res.Bytes+res.NodeBytes)/1e6, float64(dirBytes(t, dir)-was)/1e6, float64(root.KeyBytes+root.ValueBytes)/1e6, res.State.Entries, float64(c.Links)/float64(res.State.Rows), out)
	}
	mustOK(t, s.Close())
}

func df254Knobs() {
	num := func(k string, p *int) {
		if n, err := strconv.Atoi(os.Getenv(k)); err == nil {
			*p = n
		}
	}
	num("DF254_SHARE", &annRepairShare)
}

func df254Older(t *testing.T, x *df254Lab) {
	annPartBytes = 1 << 20
	res := must2(x.s.AnnCreate(VectorIndexDef{Source: x.id, Field: IndexField{Path: "v"}, Dim: 24, Metric: "l2sq"}, AnnRefreshOptions{}))
	x.ann = res.ID
	fmt.Printf("built in %d steps\n", res.Steps)
}

func df254Beside(t *testing.T, x *df254Lab) {
	res, err := x.s.AnnRefresh(x.ann, AnnRefreshOptions{Rebuild: true, Steps: 4})
	fmt.Printf("beside it: %v, %+v\n", err, res.Stage)
}
