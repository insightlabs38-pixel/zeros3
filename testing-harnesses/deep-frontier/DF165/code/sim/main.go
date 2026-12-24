// sim replays page traces (cap.sh) through disk-cache policies of equal bytes. A trace line is "F key [pages]" (one
// fill's misses in the page cache above; contiguous missing pages are one GET) or "H key page" (a hit above).
// usage: sim PAGES TRACEPREFIX...   (phases 0 and 1 are joined; the process restarts between them)
package main

import (
	"bufio"
	"container/heap"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
)

type req struct {
	hit   bool
	file  int
	pages []int // global page ids
}

type policy interface {
	get(p int) bool
	put(p int, run int) bool // run: pages of the GET that fetched it; reports a write
	hint(p int)              // a hit in the memory cache above
	restart()
}

type trace struct {
	phase [2][]req
	files []int // page -> file
	idx   []int // page -> index in its file
}

func load(prefix string) *trace {
	t := &trace{}
	ids, fids := map[string]int{}, map[string]int{}
	page := func(key string, i int) int {
		k := key + " " + strconv.Itoa(i)
		id, ok := ids[k]
		if !ok {
			f, ok := fids[key]
			if !ok {
				f = len(fids)
				fids[key] = f
			}
			id = len(ids)
			ids[k] = id
			t.files = append(t.files, f)
			t.idx = append(t.idx, i)
		}
		return id
	}
	for ph := range 2 {
		f, err := os.Open(fmt.Sprintf("%s-%d", prefix, ph))
		if err != nil {
			panic(err)
		}
		sc := bufio.NewScanner(f)
		sc.Buffer(nil, 1<<24)
		for sc.Scan() {
			w := strings.Fields(strings.NewReplacer("[", "", "]", "").Replace(sc.Text()))
			r := req{hit: w[0] == "H"}
			for _, x := range w[2:] {
				i, _ := strconv.Atoi(x)
				r.pages = append(r.pages, page(w[1], i))
			}
			t.phase[ph] = append(t.phase[ph], r)
		}
		f.Close()
	}
	return t
}

type res struct{ gets, miss, writes int }

func run(t *trace, p policy) (out [2]res) {
	for ph := range 2 {
		if ph == 1 {
			p.restart()
		}
		o := &out[ph]
		for _, r := range t.phase[ph] {
			if r.hit {
				p.hint(r.pages[0])
				continue
			}
			if c, ok := p.(*paid); ok {
				c.reqLen = len(r.pages)
			}
			var miss []int
			for _, x := range r.pages {
				if !p.get(x) {
					miss = append(miss, x)
				}
			}
			for lo := 0; lo < len(miss); {
				hi := lo + 1
				for hi < len(miss) && t.idx[miss[hi]] == t.idx[miss[hi-1]]+1 {
					hi++
				}
				o.gets++
				o.miss += hi - lo
				for _, x := range miss[lo:hi] {
					if p.put(x, hi-lo) {
						o.writes++
					}
				}
				lo = hi
			}
		}
	}
	return out
}

// fileLRU is the pin: whole files leave, least recently used first; order and memory hits are not known to it, and
// after a restart files not touched yet leave first in name order.
type fileLRU struct {
	t       *trace
	n, used int
	slots   map[int]map[int]bool
	last    map[int]int
	clock   int
}

func (c *fileLRU) get(p int) bool {
	c.clock++
	f := c.t.files[p]
	if c.slots[f] != nil {
		c.last[f] = c.clock
	}
	return c.slots[f][p]
}
func (c *fileLRU) put(p, _ int) bool {
	f := c.t.files[p]
	if c.used+1 > c.n {
		for c.used > c.n*9/10 {
			v, old := -1, math.MaxInt
			for x := range c.slots {
				if x != f && (c.last[x] < old || c.last[x] == old && x < v) {
					v, old = x, c.last[x]
				}
			}
			if v < 0 {
				break
			}
			c.used -= len(c.slots[v])
			delete(c.slots, v)
		}
	}
	if c.used+1 > c.n {
		return false
	}
	if c.slots[f] == nil {
		c.slots[f] = map[int]bool{}
	}
	c.clock++
	c.last[f] = c.clock
	c.slots[f][p] = true
	c.used++
	return true
}
func (c *fileLRU) hint(int) {}
func (c *fileLRU) restart() { clear(c.last) }

// lists: LRU, SLRU, S3-FIFO on one structure.
type node struct {
	p, freq    int
	main       bool
	prev, next *node
}
type list struct {
	root node
	n    int
}

func (l *list) init() { l.root.next, l.root.prev = &l.root, &l.root }
func (l *list) front(x *node) {
	x.next, x.prev = l.root.next, &l.root
	l.root.next.prev = x
	l.root.next = x
	l.n++
}
func (l *list) del(x *node) { x.prev.next, x.next.prev = x.next, x.prev; l.n-- }

type lru struct {
	n     int
	m     map[int]*node
	l     list
	hints bool
}

func newLRU(n int, hints bool) *lru {
	c := &lru{n: n, m: map[int]*node{}, hints: hints}
	c.l.init()
	return c
}
func (c *lru) get(p int) bool {
	x := c.m[p]
	if x != nil {
		c.l.del(x)
		c.l.front(x)
	}
	return x != nil
}
func (c *lru) put(p, _ int) bool {
	if len(c.m) >= c.n {
		v := c.l.root.prev
		c.l.del(v)
		delete(c.m, v.p)
	}
	x := &node{p: p}
	c.m[p] = x
	c.l.front(x)
	return true
}
func (c *lru) hint(p int) {
	if c.hints {
		c.get(p)
	}
}
func (c *lru) restart() {}

type s3fifo struct {
	n, small int
	m        map[int]*node
	s, mn    list
	ghost    map[int]int
	gq       []int
	hints    bool
	cost     bool // solitary pages (a GET of at most 4) enter with one credit
	bypass   bool // while full, the pages of long GETs are not written on first sight
}

func newS3(n int, hints, cost, bypass bool) *s3fifo {
	c := &s3fifo{n: n, small: max(1, n/10), m: map[int]*node{}, ghost: map[int]int{}, hints: hints, cost: cost, bypass: bypass}
	c.s.init()
	c.mn.init()
	return c
}
func (c *s3fifo) get(p int) bool {
	x := c.m[p]
	if x != nil {
		x.freq = min(x.freq+1, 3)
	}
	return x != nil
}
func (c *s3fifo) hint(p int) {
	if c.hints {
		c.get(p)
	}
}
func (c *s3fifo) restart() {}
func (c *s3fifo) addGhost(p int) {
	c.ghost[p]++
	c.gq = append(c.gq, p)
	if len(c.gq) > c.n {
		q := c.gq[0]
		c.gq = c.gq[1:]
		if c.ghost[q]--; c.ghost[q] <= 0 {
			delete(c.ghost, q)
		}
	}
}
func (c *s3fifo) evict() {
	for {
		if c.s.n > c.small || c.mn.n == 0 {
			x := c.s.root.prev
			c.s.del(x)
			if x.freq > 0 {
				x.freq = 0
				c.mn.front(x)
				if len(c.m) < c.n {
					return
				}
				continue
			}
			delete(c.m, x.p)
			c.addGhost(x.p)
			return
		}
		x := c.mn.root.prev
		c.mn.del(x)
		if x.freq > 0 {
			x.freq--
			c.mn.front(x)
			continue
		}
		delete(c.m, x.p)
		return
	}
}
func (c *s3fifo) put(p, run int) bool {
	g := c.ghost[p] > 0
	if c.bypass && !g && run > 16 && len(c.m) >= c.n {
		c.addGhost(p)
		return false
	}
	for len(c.m) >= c.n {
		c.evict()
	}
	x := &node{p: p}
	c.m[p] = x
	if g {
		c.mn.front(x)
	} else {
		if c.cost && run <= 4 {
			x.freq = 1
		}
		c.s.front(x)
	}
	return true
}

// hyper: hyperbolic caching (Blankstein et al. 2017), sampled: least hits*cost/age leaves. gate refuses a page worth
// less than its victim.
type hyper struct {
	n     int
	pos   map[int]int
	e     []hent
	clock float64
	hist  map[int]float64 // ghost: hits of pages that left
	hq    []int
	bdp   float64 // pages per round trip
	gate  bool
	rng   *rand.Rand
}
type hent struct {
	p     int
	hits  float64
	cost  float64
	since float64
	last  float64
}

func newHyper(n int, bdp float64, gate bool) *hyper {
	return &hyper{n: n, pos: map[int]int{}, hist: map[int]float64{}, bdp: bdp, gate: gate, rng: rand.New(rand.NewPCG(1, 2))}
}
func (c *hyper) val(e *hent) float64 { return e.hits * e.cost / (c.clock - e.since + float64(c.n)/8) }
func (c *hyper) get(p int) bool {
	c.clock++
	i, ok := c.pos[p]
	if ok {
		e := &c.e[i]
		e.hits++
		if a := c.clock - e.since; a > float64(4*c.n) { // forget half
			e.hits, e.since = e.hits/2, c.clock-a/2
		}
	}
	return ok
}
func (c *hyper) hint(p int) {
	if i, ok := c.pos[p]; ok {
		c.e[i].hits++
	}
}
func (c *hyper) restart() {}
func (c *hyper) put(p, run int) bool {
	ne := hent{p: p, hits: 1 + c.hist[p], cost: 1 + c.bdp/float64(run), since: c.clock}
	if len(c.e) < c.n {
		c.pos[p] = len(c.e)
		c.e = append(c.e, ne)
		return true
	}
	v, low := 0, math.Inf(1)
	for range 32 {
		i := c.rng.IntN(len(c.e))
		if x := c.val(&c.e[i]); x < low {
			v, low = i, x
		}
	}
	if c.gate && c.val(&ne) < low {
		c.remember(p, 1)
		return false
	}
	old := c.e[v]
	c.remember(old.p, old.hits/2)
	delete(c.pos, old.p)
	c.e[v] = ne
	c.pos[p] = v
	return true
}
func (c *hyper) remember(p int, h float64) {
	c.hist[p] = h
	c.hq = append(c.hq, p)
	if len(c.hq) > c.n {
		delete(c.hist, c.hq[0])
		c.hq = c.hq[1:]
	}
}

// ext is hyper on extents of e pages of one object: a request that touches an extent counts once, an extent leaves
// whole, and its refetch costs its share of a round trip plus its pages.
type ext struct {
	t           *trace
	n, e, used  int
	bdp, k      float64
	hints, gate bool
	ghosts      bool
	pos         map[[2]int]int
	x           []xent
	clock       float64
	hist        map[[2]int]float64
	hq          [][2]int
	rng         *rand.Rand
	lastKey     [2]int
	pw          float64
}
type xent struct {
	k     [2]int
	pages map[int]bool
	share float64
	hits  float64
	since float64
	last  float64
}

func newExt(t *trace, n, e int, bdp float64, hints, gate, ghosts bool, k, pw float64) *ext {
	return &ext{t: t, n: n, e: e, bdp: bdp, hints: hints, gate: gate, ghosts: ghosts, k: k, pw: pw, pos: map[[2]int]int{}, hist: map[[2]int]float64{}, rng: rand.New(rand.NewPCG(1, 2))}
}
func (c *ext) key(p int) [2]int { return [2]int{c.t.files[p], c.t.idx[p] / c.e} }
func (c *ext) val(x *xent) float64 {
	n := float64(len(x.pages))
	return math.Pow(x.hits, c.pw) * (min(x.share, 1)*c.bdp + n) / n / (c.clock - x.since + c.k*float64(c.n))
}
func (c *ext) touch(p int) bool {
	k := c.key(p)
	i, ok := c.pos[k]
	if !ok {
		return false
	}
	x := &c.x[i]
	if !x.pages[p] {
		return false
	}
	if k != c.lastKey {
		x.hits++
		c.lastKey = k
		if a := c.clock - x.since; a > float64(4*c.n) {
			x.hits, x.since = x.hits/2, c.clock-a/2
		}
	}
	return true
}
func (c *ext) get(p int) bool { c.clock++; return c.touch(p) }
func (c *ext) hint(p int) {
	if c.hints {
		c.touch(p)
	}
}
func (c *ext) restart() {}
func (c *ext) drop(i int) {
	x := &c.x[i]
	delete(c.pos, x.k)
	c.used -= len(x.pages)
	if c.ghosts {
		c.hist[x.k] = x.hits / 2
		c.hq = append(c.hq, x.k)
		if len(c.hq) > c.n/c.e+64 {
			delete(c.hist, c.hq[0])
			c.hq = c.hq[1:]
		}
	}
	l := len(c.x) - 1
	if i != l {
		c.x[i] = c.x[l]
		c.pos[c.x[i].k] = i
	}
	c.x = c.x[:l]
}
func (c *ext) put(p, run int) bool {
	k := c.key(p)
	c.lastKey = k
	i, ok := c.pos[k]
	if !ok {
		i = len(c.x)
		c.pos[k] = i
		c.x = append(c.x, xent{k: k, pages: map[int]bool{}, hits: 1 + c.hist[k], since: c.clock})
	}
	c.x[i].pages[p] = true
	c.x[i].share += 1 / float64(run)
	c.used++
	for c.used > c.n {
		v, low := -1, math.Inf(1)
		for range 32 {
			j := c.rng.IntN(len(c.x))
			if x := c.val(&c.x[j]); x < low && (c.gate || c.x[j].k != k) {
				v, low = j, x
			}
		}
		if v < 0 {
			for j := range c.x {
				if c.x[j].k != k {
					v = j
				}
			}
		}
		if c.x[v].k == k {
			c.drop(v)
			return false
		}
		c.drop(v)
	}
	return true
}

// paid keeps, per extent of e pages, the cost its reads would have had without it: each request adds its pages and
// its share of one round trip, whether it was a hit or the fill itself. The extent with the least such cost per page
// and unit of time leaves whole. half ages the sums; k is the least age, in cache sizes.
type paid struct {
	t      *trace
	n, e   int
	used   int
	bdp, k float64
	hints  bool
	smp    int
	pos    map[[2]int]int
	x      []pent
	clock  float64
	rng    *rand.Rand
	ghost  map[[2]int]float64
	gq     [][2]int
	gw     float64
	reqLen int
	whole  bool    // the gate applies unless a full extent fits
	gate   float64 // >0: a page of a new extent worth less than gate times the victim is not written
}
type pent struct {
	k      [2]int
	pages  map[int]bool
	credit float64
	since  float64
}

func newPaid(t *trace, n, e int, bdp, k, gw float64, hints bool) *paid {
	return &paid{t: t, n: n, e: e, bdp: bdp, k: k, gw: gw, hints: hints, smp: 32, pos: map[[2]int]int{}, ghost: map[[2]int]float64{}, rng: rand.New(rand.NewPCG(1, 2))}
}
func (c *paid) key(p int) [2]int { return [2]int{c.t.files[p], c.t.idx[p] / c.e} }
func (c *paid) val(x *pent) float64 {
	return x.credit / float64(len(x.pages)) / (c.clock - x.since + c.k*float64(c.n))
}
func (c *paid) add(x *pent, v float64) {
	x.credit += v
	if a := c.clock - x.since; a > float64(4*c.n) {
		x.credit, x.since = x.credit/2, c.clock-a/2
	}
}
func (c *paid) get(p int) bool { // the request's length is not known here: a hit run is priced as its extent's pages
	c.clock++
	i, ok := c.pos[c.key(p)]
	if !ok || !c.x[i].pages[p] {
		return false
	}
	c.add(&c.x[i], 1+c.bdp/float64(c.reqLen))
	return true
}

func (c *paid) hint(p int) {
	if !c.hints {
		return
	}
	if i, ok := c.pos[c.key(p)]; ok && c.x[i].pages[p] {
		c.add(&c.x[i], 1+c.bdp/4)
	}
}
func (c *paid) restart() {}
func (c *paid) put(p, run int) bool {
	k := c.key(p)
	i, ok := c.pos[k]
	if !ok {
		if c.gate > 0 && (c.used >= c.n || c.whole && c.used+c.e > c.n) {
			low := math.Inf(1)
			for range c.smp {
				low = min(low, c.val(&c.x[c.rng.IntN(len(c.x))]))
			}
			if (1+c.bdp/float64(run))/(c.k*float64(c.n)) < c.gate*low {
				return false
			}
		}
		i = len(c.x)
		c.pos[k] = i
		c.x = append(c.x, pent{k: k, pages: map[int]bool{}, credit: c.gw * c.ghost[k], since: c.clock})
	}
	c.x[i].pages[p] = true
	c.add(&c.x[i], 1+c.bdp/float64(run))
	c.used++
	for c.used > c.n {
		v, low := -1, math.Inf(1)
		for range c.smp {
			j := c.rng.IntN(len(c.x))
			if x := c.val(&c.x[j]); x < low && c.x[j].k != k {
				v, low = j, x
			}
		}
		if v < 0 {
			continue
		}
		x := &c.x[v]
		delete(c.pos, x.k)
		c.used -= len(x.pages)
		if c.gw > 0 {
			c.ghost[x.k] = x.credit
			c.gq = append(c.gq, x.k)
			if len(c.gq) > c.n/4 {
				delete(c.ghost, c.gq[0])
				c.gq = c.gq[1:]
			}
		}
		l := len(c.x) - 1
		if v != l {
			c.x[v] = c.x[l]
			c.pos[c.x[v].k] = v
		}
		c.x = c.x[:l]
	}
	return true
}

// belady evicts the page used furthest ahead (page misses, an upper bound on reuse; not optimal in GETs).
type belady struct {
	n    int
	next map[int][]int
	at   int
	in   map[int]bool
	h    bheap
}
type bheap [][2]int

func (h bheap) Len() int           { return len(h) }
func (h bheap) Less(i, j int) bool { return h[i][0] > h[j][0] }
func (h bheap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *bheap) Push(x any)        { *h = append(*h, x.([2]int)) }
func (h *bheap) Pop() any          { o := *h; x := o[len(o)-1]; *h = o[:len(o)-1]; return x }
func newBelady(n int, t *trace) *belady {
	b := &belady{n: n, next: map[int][]int{}, in: map[int]bool{}}
	k := 0
	for _, ph := range t.phase {
		for _, r := range ph {
			if !r.hit {
				for _, p := range r.pages {
					b.next[p] = append(b.next[p], k)
					k++
				}
			}
		}
	}
	return b
}
func (b *belady) nx(p int) int {
	if q := b.next[p]; len(q) > 0 {
		return q[0]
	}
	return math.MaxInt
}
func (b *belady) get(p int) bool {
	b.next[p] = b.next[p][1:]
	if b.in[p] {
		heap.Push(&b.h, [2]int{b.nx(p), p})
	}
	return b.in[p]
}
func (b *belady) put(p, _ int) bool {
	if b.nx(p) == math.MaxInt {
		return false
	}
	b.in[p] = true
	heap.Push(&b.h, [2]int{b.nx(p), p})
	for len(b.in) > b.n {
		x := heap.Pop(&b.h).([2]int)
		if b.in[x[1]] && b.nx(x[1]) == x[0] {
			delete(b.in, x[1])
			if x[1] == p {
				return false
			}
		}
	}
	return true
}
func (b *belady) hint(int) {}
func (b *belady) restart() {}

func main() {
	n, _ := strconv.Atoi(os.Args[1])
	fmt.Printf("%-22s %-14s %6s %7s %7s | %6s %7s %7s | cost(GET*20ms+miss/50MBps) s\n", "trace", "policy", "gets0", "miss0", "wr0", "gets1", "miss1", "wr1")
	sums := map[string][]float64{}
	writes := map[string]int{}
	var order []string
	defer func() {
		for _, k := range order {
			g := 0.0
			for _, x := range sums[k] {
				g += math.Log(x)
			}
			fmt.Printf("%-16s geomean %.3f writes %d ", k, math.Exp(g/float64(len(sums[k]))), writes[k])
			for _, x := range sums[k] {
				fmt.Printf(" %.2f", x)
			}
			fmt.Println()
		}
	}()
	for ai, a := range os.Args[2:] {
		t := load(a)
		base := 0.0
		type arm struct {
			name string
			p    policy
		}
		arms := []arm{{"file-lru (pin)", &fileLRU{t: t, n: n, slots: map[int]map[int]bool{}, last: map[int]int{}}},
			{"lru", newLRU(n, false)}, {"lru+hint", newLRU(n, true)},
			{"s3fifo", newS3(n, false, false, false)}, {"s3+h+c+bypass", newS3(n, true, true, true)},
			{"hyper", newHyper(n, 0, false)}, {"hyper+cost", newHyper(n, 61, false)}, {"belady", newBelady(n, t)}}
		if os.Getenv("EXT") != "" {
			arms = arms[:1]
			for _, e := range []int{1, 4, 8, 16, 32} {
				arms = append(arms, arm{fmt.Sprintf("ext%d", e), newExt(t, n, e, 61, false, false, false, .125, 1)},
					arm{fmt.Sprintf("ext%d+g", e), newExt(t, n, e, 61, false, false, true, .125, 1)},
					arm{fmt.Sprintf("ext%d+h", e), newExt(t, n, e, 61, true, false, false, .125, 1)},
					arm{fmt.Sprintf("ext%d+nocost", e), newExt(t, n, e, 0, false, false, false, .125, 1)},
					arm{fmt.Sprintf("ext%d+g k.5", e), newExt(t, n, e, 61, false, false, true, .5, 1)})
			}
		}
		if os.Getenv("PAID") != "" {
			arms = arms[:1]
			for _, e := range []int{1, 2, 4, 8, 16, 32} {
				arms = append(arms, arm{fmt.Sprintf("paid%d", e), newPaid(t, n, e, 61, 1, 0, false)})
			}
			for _, w := range []bool{false, true} {
				for _, g := range []float64{1, 1.5, 2, 3} {
					p := newPaid(t, n, 8, 61, 1, 0, false)
					p.gate, p.whole = g, w
					arms = append(arms, arm{fmt.Sprintf("paid8 gate%g %v", g, w), p})
				}
			}
			arms = append(arms, arm{"paid8+hints", newPaid(t, n, 8, 61, 1, 0, true)}, arm{"paid8+ghost", newPaid(t, n, 8, 61, 1, .5, false)})
		}
		for _, x := range arms {
			if ai == 0 {
				order = append(order, x.name)
			}
			r := run(t, x.p)
			g, m := r[0].gets+r[1].gets, r[0].miss+r[1].miss
			c := float64(g)*.02 + float64(m)*16384/50e6
			sums[x.name] = append(sums[x.name], 0)
			writes[x.name] += r[0].writes + r[1].writes
			if base == 0 {
				base = c
			}
			sums[x.name][len(sums[x.name])-1] = c / base
			if os.Getenv("Q") != "" {
				continue
			}
			nm := a[strings.LastIndex(a, "/")+1:]
			fmt.Printf("%-22s %-15s %6d %7d %7d | %6d %7d %7d | %6.1f %.2fx\n", nm, x.name, r[0].gets, r[0].miss, r[0].writes, r[1].gets, r[1].miss, r[1].writes, c, c/base)
		}
	}
}
