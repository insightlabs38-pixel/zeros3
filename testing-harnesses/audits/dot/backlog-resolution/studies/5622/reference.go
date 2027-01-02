package main

import (
	"archive/tar"
	"bufio"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
)

const one = uint64(1) << 63

type triple struct {
	a, b uint32
	typ  int8
}
type graph struct {
	name    string
	sha     [32]byte
	ids     []uint32
	edges   []triple
	off, to []uint32
}

func cmpT(a, b triple) int {
	if a.a != b.a {
		if a.a < b.a {
			return -1
		}
		return 1
	}
	if a.b != b.b {
		if a.b < b.b {
			return -1
		}
		return 1
	}
	return int(a.typ) - int(b.typ)
}
func parse(name string, raw []byte) graph {
	g := graph{name: name, sha: sha256.Sum256(raw)}
	ids := map[uint32]bool{}
	s := bufio.NewScanner(bytes.NewReader(raw))
	for s.Scan() {
		v := s.Text()
		if v == "" || v[0] == '#' {
			continue
		}
		f := strings.Fields(v)
		if len(f) != 3 {
			panic("source triple")
		}
		a, e := strconv.ParseUint(f[0], 10, 32)
		b, e2 := strconv.ParseUint(f[1], 10, 32)
		t, e3 := strconv.ParseInt(f[2], 10, 8)
		if e != nil || e2 != nil || e3 != nil || t < -1 || t > 2 {
			panic("source")
		}
		g.edges = append(g.edges, triple{uint32(a), uint32(b), int8(t)})
		ids[uint32(a)], ids[uint32(b)] = true, true
	}
	if s.Err() != nil {
		panic(s.Err())
	}
	for i := range ids {
		g.ids = append(g.ids, i)
	}
	slices.Sort(g.ids)
	slices.SortFunc(g.edges, cmpT)
	at := map[uint32]uint32{}
	for i, v := range g.ids {
		at[v] = uint32(i)
	}
	g.off = make([]uint32, len(g.ids)+1)
	for _, e := range g.edges {
		g.off[at[e.a]+1]++
	}
	for i := 1; i < len(g.off); i++ {
		g.off[i] += g.off[i-1]
	}
	g.to = make([]uint32, len(g.edges))
	for i, e := range g.edges {
		g.to[i] = at[e.b]
	}
	return g
}
func load(p string) []graph {
	f, e := os.Open(p)
	if e != nil {
		panic(e)
	}
	defer f.Close()
	z, e := gzip.NewReader(f)
	if e != nil {
		panic(e)
	}
	defer z.Close()
	r := tar.NewReader(z)
	var gs []graph
	for {
		h, e := r.Next()
		if e == io.EOF {
			break
		}
		if e != nil {
			panic(e)
		}
		n := filepath.Base(h.Name)
		if !strings.HasPrefix(n, "as-caida") || !strings.HasSuffix(n, ".txt") {
			continue
		}
		b, e := io.ReadAll(r)
		if e != nil {
			panic(e)
		}
		gs = append(gs, parse(n, b))
	}
	slices.SortFunc(gs, func(a, b graph) int { return strings.Compare(a.name, b.name) })
	if len(gs) != 122 {
		panic(fmt.Sprint("actual windows ", len(gs)))
	}
	return gs
}

type link5622 struct{ a, b int }
type adjacency5622 []map[int]bool

func edges5622(g graph, id map[uint32]int) map[link5622]bool {
	m := map[link5622]bool{}
	for _, e := range g.edges {
		a, b := id[e.a], id[e.b]
		if a > b {
			a, b = b, a
		}
		if a != b {
			m[link5622{a, b}] = true
		}
	}
	return m
}
func adj5622(n int, es map[link5622]bool) adjacency5622 {
	g := make(adjacency5622, n)
	for i := range g {
		g[i] = map[int]bool{}
	}
	for e := range es {
		g[e.a][e.b] = true
		g[e.b][e.a] = true
	}
	return g
}

// Independent Batagelj-Zaversnik bin sort peel.
func peel5622(g adjacency5622) ([]int, int64) {
	n := len(g)
	d := make([]int, n)
	mx := 0
	for v, p := range g {
		d[v] = len(p)
		mx = max(mx, d[v])
	}
	bins := make([]int, mx+1)
	for _, v := range d {
		bins[v]++
	}
	st := 0
	for i, x := range bins {
		bins[i] = st
		st += x
	}
	pos, vert := make([]int, n), make([]int, n)
	for v, k := range d {
		pos[v] = bins[k]
		vert[pos[v]] = v
		bins[k]++
	}
	for i := mx; i > 0; i-- {
		bins[i] = bins[i-1]
	}
	bins[0] = 0
	var visits int64
	for _, v := range vert {
		for u := range g[v] {
			visits++
			if d[u] > d[v] {
				du := d[u]
				pu, pw := pos[u], bins[du]
				w := vert[pw]
				if u != w {
					pos[u] = pw
					vert[pu] = w
					pos[w] = pu
					vert[pw] = u
				}
				bins[du]++
				d[u]--
			}
		}
	}
	return d, visits
}

type work5622 struct{ visits, limit, changed int64 }

func (w *work5622) use() bool { w.visits++; return w.visits <= w.limit }

// Single update: collect equal-core connected affected candidates, then peel
// within the candidate region using higher-core vertices as fixed support.
func edit5622(g adjacency5622, core []int, e link5622, add bool, w *work5622) bool {
	a, b := e.a, e.b
	if add {
		if g[a][b] {
			panic("duplicate insertion")
		}
		g[a][b] = true
		g[b][a] = true
	} else {
		if !g[a][b] {
			panic("missing deletion")
		}
		delete(g[a], b)
		delete(g[b], a)
	}
	k := min(core[a], core[b])
	if !add && k == 0 {
		panic("deletion core zero")
	}
	cand := map[int]bool{}
	var q []int
	push := func(v int) {
		if core[v] == k && !cand[v] {
			cand[v] = true
			q = append(q, v)
		}
	}
	push(a)
	push(b)
	for i := 0; i < len(q); i++ {
		v := q[i]
		for u := range g[v] {
			if !w.use() {
				return false
			}
			push(u)
		}
	}
	support := make(map[int]int, len(q))
	var drop []int
	threshold := k
	if add {
		threshold++
	}
	for _, v := range q {
		n := 0
		for u := range g[v] {
			if !w.use() {
				return false
			}
			if core[u] > k || cand[u] {
				n++
			}
		}
		support[v] = n
		if n < threshold {
			drop = append(drop, v)
		}
	}
	removed := map[int]bool{}
	for i := 0; i < len(drop); i++ {
		v := drop[i]
		if removed[v] {
			continue
		}
		removed[v] = true
		for u := range g[v] {
			if !w.use() {
				return false
			}
			if cand[u] && !removed[u] {
				support[u]--
				if support[u] == threshold-1 {
					drop = append(drop, u)
				}
			}
		}
	}
	for _, v := range q {
		if add && !removed[v] {
			core[v]++
			w.changed++
		}
		if !add && removed[v] {
			core[v]--
			w.changed++
		}
	}
	return true
}
func changes5622(a, b map[link5622]bool) (gone, add []link5622) {
	for e := range a {
		if !b[e] {
			gone = append(gone, e)
		}
	}
	for e := range b {
		if !a[e] {
			add = append(add, e)
		}
	}
	cmp := func(a, b link5622) int {
		if a.a != b.a {
			return a.a - b.a
		}
		return a.b - b.b
	}
	slices.SortFunc(gone, cmp)
	slices.SortFunc(add, cmp)
	return
}
func main() {
	gs := load(os.Args[1])
	m := map[uint32]bool{}
	for _, g := range gs {
		for _, v := range g.ids {
			m[v] = true
		}
	}
	var keys []uint32
	for v := range m {
		keys = append(keys, v)
	}
	slices.Sort(keys)
	ids := map[uint32]int{}
	for i, v := range keys {
		ids[v] = i
	}
	n := len(keys)
	prev := edges5622(gs[0], ids)
	g := adj5622(n, prev)
	core, _ := peel5622(g)
	var totalCold, totalDynamic, extra, changed, updates int64
	var finished, fallback int
	var coldNs, incNs int64
	// Actual chronological epochs with deterministic exact fallback to full source if local work exceeds 2x cold adjacency visits.
	for i := 1; i < len(gs); i++ {
		next := edges5622(gs[i], ids)
		gone, add := changes5622(prev, next)
		target := adj5622(n, next)
		st := time.Now()
		want, c := peel5622(target)
		coldNs += time.Since(st).Nanoseconds()
		w := work5622{limit: 2 * c}
		st = time.Now()
		ok := true
		for _, e := range gone {
			if !edit5622(g, core, e, false, &w) {
				ok = false
				break
			}
		}
		if ok {
			for _, e := range add {
				if !edit5622(g, core, e, true, &w) {
					ok = false
					break
				}
			}
		}
		if ok {
			if !slices.Equal(core, want) {
				panic(fmt.Sprintf("local core %d", i))
			}
			finished++
		} else {
			// Recompute, not claim the incomplete state, preserving independent source identity.
			core, extra = peel5622(target)
			if !slices.Equal(core, want) {
				panic("fallback")
			}
			w.visits += extra
			g = target
			fallback++
		}
		incNs += time.Since(st).Nanoseconds()
		totalCold += c
		totalDynamic += w.visits
		changed += w.changed
		updates += int64(len(gone) + len(add))
		prev = next
	}
	fmt.Printf("chronological vertices%d transitions121 edits%d finished%d fallback%d coldVisits%d dynamicVisits%d changedLocal%d coldNs%d dynamicNs%d exact=yes\n", n, updates, finished, fallback, totalCold, totalDynamic, changed, coldNs, incNs)
	// Isolate small real edge changes on 14 evenly spaced actual source epochs.
	for _, limit := range []int{1, 8, 64} {
		var baseVis, localVis, change int64
		var exact, fb int
		for i := 1; i < len(gs); i += 9 {
			old, now := edges5622(gs[i-1], ids), edges5622(gs[i], ids)
			gone, add := changes5622(old, now)
			g := adj5622(n, old)
			core, _ := peel5622(g)
			w := work5622{limit: 1 << 40}
			count := 0
			selected := map[link5622]bool{}
			for e := range old {
				selected[e] = true
			}
			for _, e := range gone {
				if count >= limit {
					break
				}
				if !edit5622(g, core, e, false, &w) {
					panic("small deletion")
				}
				delete(selected, e)
				count++
			}
			for _, e := range add {
				if count >= limit {
					break
				}
				if !edit5622(g, core, e, true, &w) {
					panic("small addition")
				}
				selected[e] = true
				count++
			}
			want, b := peel5622(adj5622(n, selected))
			if !slices.Equal(core, want) {
				panic(fmt.Sprint("small core", i, limit))
			}
			baseVis += b
			localVis += w.visits
			change += w.changed
			exact++
			if w.visits > b {
				fb++
			}
		}
		fmt.Printf("smallLimit%d epochs%d coldVisits%d localVisits%d changed%d localExceedsCold%d exact=yes\n", limit, exact, baseVis, localVis, change, fb)
	}
}
