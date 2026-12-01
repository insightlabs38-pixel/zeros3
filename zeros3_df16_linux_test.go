//go:build linux

package main

import (
	"bytes"
	"cmp"
	"compress/flate"
	"container/heap"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// DF16: shared compression context across immutable records. This file is
// the research harness; it never changes the engine. Every size below is an
// exact DEFLATE level-6 stream length (the native frame codec).

const df16Win = 32 << 10 // DEFLATE window: a dictionary byte farther than this from a program byte is unreachable

// df16Seg is one dictionary source range: base index (in the candidate base
// list), offset and length. A dictionary is the concatenation of its segments.
type df16Seg struct {
	base     int
	off, len int64
}

type df16Frame struct {
	tpos, span int64
	prog       []byte
	ops        []xdOp
	lits       [][2]int // literal payload ranges inside prog
}

// df16Framing serializes ops into frame programs exactly as xdEncodeOpsSum
// (program == 0) or framing.patch's xdEncodeOpsFramed (program > 0) do. base
// numbers are renumbered in first-use order like the native encoder.
func df16Framing(ops []xdOp, frameSpan, program int64) []df16Frame {
	used := map[int]int{}
	for _, o := range ops {
		if _, ok := used[o.base]; o.base >= 0 && !ok {
			used[o.base] = len(used)
		}
	}
	var out []df16Frame
	var cur df16Frame
	var at int64
	closeFrame := func() {
		if cur.span == 0 {
			return
		}
		out = append(out, cur)
		cur = df16Frame{tpos: at}
	}
	for _, o := range ops {
		if o.base < 0 {
			for lit := o.lit; len(lit) > 0; {
				n := min(len(lit), xdLitSplit)
				if program > 0 {
					n = min(n, max(1, int(program)-len(cur.prog)))
				}
				cur.prog = append(cur.prog, 0)
				cur.prog = binary.AppendUvarint(cur.prog, uint64(n))
				cur.lits = append(cur.lits, [2]int{len(cur.prog), len(cur.prog) + n})
				cur.prog = append(cur.prog, lit[:n]...)
				cur.ops = append(cur.ops, xdOp{tpos: at, n: int64(n), base: -1, lit: lit[:n]})
				cur.span += int64(n)
				at += int64(n)
				lit = lit[n:]
				if cur.span >= frameSpan || len(cur.prog) >= xdLitSplit || program > 0 && int64(len(cur.prog)) >= program {
					closeFrame()
				}
			}
			continue
		}
		cur.prog = append(cur.prog, 1)
		cur.prog = binary.AppendUvarint(cur.prog, uint64(used[o.base]))
		cur.prog = binary.AppendUvarint(cur.prog, uint64(o.off))
		cur.prog = binary.AppendUvarint(cur.prog, uint64(o.n))
		cur.ops = append(cur.ops, xdOp{tpos: at, n: o.n, base: o.base, off: o.off})
		cur.span += o.n
		at += o.n
		if cur.span >= frameSpan || program > 0 && int64(len(cur.prog)) >= program {
			closeFrame()
		}
	}
	closeFrame()
	return out
}

// df16FrameHdr is the header bytes one frame adds to the envelope.
func df16FrameHdr(span int64, plen int) int {
	return len(binary.AppendUvarint(nil, uint64(span))) + 1 + len(binary.AppendUvarint(nil, uint64(plen)))
}

// df16DictBytes materializes a dictionary from segments over bases.
func df16DictBytes(bases [][]byte, segs []df16Seg) []byte {
	var d []byte
	for _, s := range segs {
		d = append(d, bases[s.base][s.off:s.off+s.len]...)
	}
	return d
}

// df16Desc encodes segment descriptors: count, then per segment base,
// offset (delta from the previous segment's end in the same base, else
// absolute) and length. Segments are kept in the order given.
func df16Desc(segs []df16Seg) []byte {
	b := binary.AppendUvarint(nil, uint64(len(segs)))
	prevBase, prevEnd := -1, int64(0)
	for _, s := range segs {
		b = binary.AppendUvarint(b, uint64(s.base))
		off := s.off
		if s.base == prevBase && s.off >= prevEnd {
			off = s.off - prevEnd
		}
		b = binary.AppendUvarint(b, uint64(off))
		b = binary.AppendUvarint(b, uint64(s.len))
		prevBase, prevEnd = s.base, s.off+s.len
	}
	return b
}

var df16Writers = sync.Pool{New: func() any { w, _ := flate.NewWriter(io.Discard, 6); return w }}

// df16Len is the exact DEFLATE level-6 length of b primed with dict (the
// last df16Win bytes are reachable).
func df16Len(dict, b []byte) int {
	if len(dict) > df16Win {
		dict = dict[len(dict)-df16Win:]
	}
	var c df15Count
	if len(dict) == 0 {
		w := df16Writers.Get().(*flate.Writer)
		w.Reset(&c)
		_, _ = w.Write(b)
		_ = w.Close()
		df16Writers.Put(w)
		return c.n
	}
	w, err := flate.NewWriterDict(&c, 6, dict)
	if err != nil {
		panic(err)
	}
	_, _ = w.Write(b)
	_ = w.Close()
	return c.n
}

// df16Deflate returns the stream itself (for decode checks).
func df16Deflate(dict, b []byte) []byte {
	var out bytes.Buffer
	w, _ := flate.NewWriterDict(&out, 6, dict)
	_, _ = w.Write(b)
	_ = w.Close()
	return out.Bytes()
}

// ---- literal grams ----------------------------------------------------------

// df16K is the gram length used to find where literal bytes recur. Grams of
// up to 8 bytes are packed exactly into a uint64 (no hash collisions).
var df16K = 6

func df16Gram(b []byte) uint64 {
	var g uint64
	for i := 0; i < df16K; i++ {
		g = g<<8 | uint64(b[i])
	}
	return g
}

// df16Grams indexes, for every gram that occurs in some frame literal, its
// positions in each candidate base (up to cap per gram; beyond it the gram
// is "common": nearly any dictionary holds it).
type df16Grams struct {
	pos    map[uint64][]uint32 // base<<28 | offset
	common map[uint64]bool
	cap    int
}

func df16BuildGrams(frames []df16Frame, bases [][]byte, capN int) *df16Grams {
	g := &df16Grams{pos: map[uint64][]uint32{}, common: map[uint64]bool{}, cap: capN}
	for _, f := range frames {
		for _, r := range f.lits {
			for p := r[0]; p+df16K <= r[1]; p++ {
				g.pos[df16Gram(f.prog[p:])] = nil
			}
		}
	}
	for bi, b := range bases {
		for p := 0; p+df16K <= len(b); p++ {
			k := df16Gram(b[p:])
			l, ok := g.pos[k]
			if !ok || g.common[k] {
				continue
			}
			if len(l) >= capN {
				g.common[k] = true
				g.pos[k] = nil
				continue
			}
			g.pos[k] = append(l, uint32(bi)<<28|uint32(p))
		}
	}
	return g
}

// df16Need lists the distinct literal grams of a frame that the program
// itself cannot supply (no earlier occurrence within the window), in order.
func df16Need(f df16Frame) []uint64 {
	seen := map[uint64]int{}
	var need []uint64
	for _, r := range f.lits {
		for p := r[0]; p+df16K <= r[1]; p++ {
			k := df16Gram(f.prog[p:])
			if q, ok := seen[k]; ok && p-q <= df16Win {
				seen[k] = p
				continue
			}
			if _, ok := seen[k]; !ok {
				need = append(need, k)
			}
			seen[k] = p
		}
	}
	return need
}

// ---- dictionary selectors ---------------------------------------------------

type df16Sel struct {
	name string
	segs []df16Seg
}

// df16Center is DF15's rule: one window of size dict around the weighted
// centre of the frame's copies in their base (projected from the previous
// copy when the frame has none). It uses the first copy base.
func df16Center(f df16Frame, bases [][]byte, size int64, shift *int64, cbase *int) []df16Seg {
	var center, weight int64
	for _, o := range f.ops {
		if o.base >= 0 {
			if weight == 0 {
				*cbase = o.base
			}
			if o.base == *cbase {
				center += (o.off + o.n/2) * o.n
				weight += o.n
			}
			*shift = o.off - o.tpos
		}
	}
	c := f.tpos + f.span/2 + *shift
	if weight > 0 {
		c = center / weight
	}
	if *cbase < 0 {
		return nil
	}
	b := bases[*cbase]
	lo := max(0, min(int64(len(b))-size, c-size/2))
	return []df16Seg{{*cbase, lo, min(int64(len(b))-lo, size)}}
}

// df16Mass counts, per block of the given size, how many needed grams it
// holds (distinct per block), restricted to allowed bases.
type df16BlockKey struct {
	base int
	blk  int64
}

func df16Blocks(g *df16Grams, need []uint64, block int64, allow func(int) bool) (map[df16BlockKey][]int, [][]df16BlockKey) {
	byBlock := map[df16BlockKey][]int{}
	byGram := make([][]df16BlockKey, len(need))
	for i, k := range need {
		l := g.pos[k]
		var last df16BlockKey
		have := false
		for _, v := range l {
			bk := df16BlockKey{int(v >> 28), int64(v&(1<<28-1)) / block}
			if !allow(bk.base) || have && bk == last {
				continue
			}
			last, have = bk, true
			byBlock[bk] = append(byBlock[bk], i)
			byGram[i] = append(byGram[i], bk)
		}
	}
	return byBlock, byGram
}

type df16HeapItem struct {
	k     df16BlockKey
	score int
}
type df16Heap []df16HeapItem

func (h df16Heap) Len() int { return len(h) }
func (h df16Heap) Less(i, j int) bool {
	return cmp.Or(cmp.Compare(h[j].score, h[i].score), cmp.Compare(h[i].k.base, h[j].k.base), cmp.Compare(h[i].k.blk, h[j].k.blk)) < 0
}
func (h df16Heap) Swap(i, j int) { h[i], h[j] = h[j], h[i] }
func (h *df16Heap) Push(x any)   { *h = append(*h, x.(df16HeapItem)) }
func (h *df16Heap) Pop() any {
	o := *h
	x := o[len(o)-1]
	*h = o[:len(o)-1]
	return x
}

// df16Greedy is lazy greedy maximum coverage of needed grams by blocks
// (submodular coverage proxy), up to budget bytes. Chosen blocks are merged
// into segments in base order; the most valuable come last (nearest).
func df16Greedy(g *df16Grams, need []uint64, bases [][]byte, block, budget int64, allow func(int) bool) []df16Seg {
	byBlock, byGram := df16Blocks(g, need, block, allow)
	covered := make([]bool, len(need))
	h := make(df16Heap, 0, len(byBlock))
	for k, l := range byBlock {
		h = append(h, df16HeapItem{k, len(l)})
	}
	heap.Init(&h)
	var chosen []df16BlockKey
	for int64(len(chosen))*block < budget && h.Len() > 0 {
		it := heap.Pop(&h).(df16HeapItem)
		s := 0
		for _, i := range byBlock[it.k] {
			if !covered[i] {
				s++
			}
		}
		if s != it.score {
			if s > 0 {
				heap.Push(&h, df16HeapItem{it.k, s})
			}
			continue
		}
		if s < 2 {
			break
		}
		chosen = append(chosen, it.k)
		for _, i := range byBlock[it.k] {
			covered[i] = true
		}
	}
	_ = byGram
	slices.SortFunc(chosen, func(a, b df16BlockKey) int { return cmp.Or(cmp.Compare(a.base, b.base), cmp.Compare(a.blk, b.blk)) })
	var segs []df16Seg
	for _, k := range chosen {
		off := k.blk * block
		n := min(block, int64(len(bases[k.base]))-off)
		if l := len(segs); l > 0 && segs[l-1].base == k.base && segs[l-1].off+segs[l-1].len == off {
			segs[l-1].len += n
			continue
		}
		segs = append(segs, df16Seg{k.base, off, n})
	}
	return segs
}

// df16BestWindow returns the window of size bytes (aligned to block) whose
// blocks hold the most needed grams (a sum over blocks, so a gram present in
// several blocks of the window is counted more than once).
func df16BestWindow(g *df16Grams, need []uint64, bases [][]byte, block, size int64, allow func(int) bool) []df16Seg {
	byBlock, _ := df16Blocks(g, need, block, allow)
	perBase := map[int]map[int64]int{}
	for k, l := range byBlock {
		if perBase[k.base] == nil {
			perBase[k.base] = map[int64]int{}
		}
		perBase[k.base][k.blk] = len(l)
	}
	nb := size / block
	best, bb, bs := -1, 0, int64(0)
	for base, m := range perBase {
		for blk := range m { // windows that start at a block holding needed grams, or end at one
			for _, s := range []int64{blk, blk - nb + 1} {
				if s < 0 {
					continue
				}
				sum := 0
				for j := s; j < s+nb; j++ {
					sum += m[j]
				}
				if sum > best || sum == best && (base < bb || base == bb && s < bs) {
					best, bb, bs = sum, base, s
				}
			}
		}
	}
	if best <= 0 {
		return nil
	}
	off := bs * block
	return []df16Seg{{bb, off, min(size, int64(len(bases[bb]))-off)}}
}

// ---- experiment driver -------------------------------------------------------

type df16Version struct {
	family string
	k      int
	bases  [][]byte // all earlier versions, nearest first
	target []byte
}

func df16LoadFamily(t *testing.T, dir string, names []string) [][]byte {
	var out [][]byte
	for _, n := range names {
		b, err := os.ReadFile(filepath.Join(dir, n))
		mustOK(t, err)
		out = append(out, b)
	}
	return out
}

// df16Ops matches target against the nearest base (index 0) like the native
// single-base candidate, and with multi, refines its literals against further
// bases like authMigrator.bestDelta (saved >= 2% of literal bytes).
func df16Ops(t *testing.T, bases [][]byte, target []byte, multi bool) []xdOp {
	x, err := dwDcoreBuildIndex([][]byte{bases[0]}, dwDcoreDefaultParams())
	mustOK(t, err)
	ops := x.Match(target)
	if multi {
		lit := dwDcoreEstimateProgram(ops, dwDcoreEstimateOpts{}).Stats.LitBytes
		for k := 1; k < len(bases) && k < xdMaxBases; k++ {
			xk, err := dwDcoreBuildIndex([][]byte{bases[k]}, dwDcoreDefaultParams())
			mustOK(t, err)
			if r, saved := authRefine(ops, xk, k); saved > 0 && saved*50 >= lit {
				ops, lit = r, lit-saved
			}
		}
	}
	return xdFromDw(ops)
}

var df16DevFamilies = []struct {
	dir   string
	name  string
	files []string
}{
	{"dev", "mdn-json", []string{"mdn-5.5.0.json", "mdn-5.6.0.json", "mdn-5.7.0.json"}},
	{"dev", "m4-tar", []string{"m4-1.4.18.tar", "m4-1.4.19.tar", "m4-1.4.20.tar"}},
	{"dev", "busybox", []string{"busybox-1.30.1.elf", "busybox-1.35.0.elf", "busybox-1.37.0.elf"}},
	{"dev", "m4-gzip", []string{"m4-1.4.18.tar.gz", "m4-1.4.19.tar.gz", "m4-1.4.20.tar.gz"}},
	{"df15", "emoji-json", []string{"emoji-16.0.3.json", "emoji-17.0.0.json", "emoji-18.0.0.json"}},
	{"df15", "grep-tar", []string{"grep-3.9.tar", "grep-3.10.tar", "grep-3.11.tar"}},
	{"df15", "sqlite-so", []string{"libsqlite3-3.34.1.so", "libsqlite3-3.40.1.so", "libsqlite3-3.46.1.so"}},
	{"df15", "emoji-db", []string{"emoji-16.0.3.db", "emoji-17.0.0.db", "emoji-18.0.0.db"}},
	{"df15", "rfc-docs", []string{"rfc9110.txt", "rfc9111.txt", "rfc9112.txt"}},
	{"df15", "pythia-ckpt", []string{"pythia-14m-step141000.safetensors", "pythia-14m-step142000.safetensors", "pythia-14m-step143000.safetensors"}},
	{"df15", "grep-xz", []string{"grep-3.9.tar.xz", "grep-3.10.tar.xz", "grep-3.11.tar.xz"}},
}

// df16Versions yields (bases, target) for every later version of the
// selected development families. Root is ZEROS3_DF16_ROOT (holding dev/ and
// df15/); ZEROS3_DF16_FAMILY filters by name.
func df16Versions(t *testing.T) []df16Version {
	root := os.Getenv("ZEROS3_DF16_ROOT")
	if root == "" {
		t.Skip("set ZEROS3_DF16_ROOT")
	}
	filter := os.Getenv("ZEROS3_DF16_FAMILY")
	var out []df16Version
	for _, f := range df16DevFamilies {
		if filter != "" && !slices.Contains(strings.Split(filter, ","), f.name) {
			continue
		}
		objs := df16LoadFamily(t, filepath.Join(root, f.dir), f.files)
		for k := 1; k < len(objs); k++ {
			var bases [][]byte
			for j := k - 1; j >= 0; j-- {
				bases = append(bases, objs[j])
			}
			out = append(out, df16Version{f.name, k, bases, objs[k]})
		}
	}
	return out
}

func df16Env(name string, def int64) int64 {
	if v := os.Getenv(name); v != "" {
		n, err := strconv.ParseInt(v, 10, 64)
		if err == nil {
			return n
		}
	}
	return def
}

// df16Parallel runs fn(i) for i in [0,n) on GOMAXPROCS workers.
func df16Parallel(n int, fn func(i int)) {
	var wg sync.WaitGroup
	next := make(chan int)
	for w := 0; w < runtime.GOMAXPROCS(0); w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range next {
				fn(i)
			}
		}()
	}
	for i := 0; i < n; i++ {
		next <- i
	}
	close(next)
	wg.Wait()
}

// TestDF16Anatomy classifies the literal bytes of every frame program by
// where a DEFLATE dictionary could find them, and reproduces DF15's
// centre-window dictionary with the native frame header accounting.
func TestDF16Anatomy(t *testing.T) {
	span := df16Env("ZEROS3_DF16_SPAN", 128<<10)
	program := df16Env("ZEROS3_DF16_PROGRAM", 0)
	for _, v := range df16Versions(t) {
		start := time.Now()
		ops := df16Ops(t, v.bases, v.target, false)
		matchNS := time.Since(start).Nanoseconds()
		frames := df16Framing(ops, span, program)
		g := df16BuildGrams(frames, v.bases, 64)
		var lit, progB, need, common, inCenter, inBase0, inOlder, nowhere, self int
		var plain, center int
		var shift int64
		cb := -1
		for _, f := range frames {
			progB += len(f.prog)
			for _, r := range f.lits {
				lit += r[1] - r[0]
				self += max(0, r[1]-r[0]-df16K+1)
			}
			nd := df16Need(f)
			self -= len(nd)
			need += len(nd)
			segs := df16Center(f, v.bases, df16Win, &shift, &cb)
			for _, k := range nd {
				if g.common[k] {
					common++
					continue
				}
				in0, inC, inO := false, false, false
				for _, p := range g.pos[k] {
					b, off := int(p>>28), int64(p&(1<<28-1))
					if b == 0 {
						in0 = true
						if len(segs) > 0 && off >= segs[0].off && off+int64(df16K) <= segs[0].off+segs[0].len {
							inC = true
						}
					} else {
						inO = true
					}
				}
				switch {
				case inC:
					inCenter++
				case in0:
					inBase0++
				case inO:
					inOlder++
				default:
					nowhere++
				}
			}
			p := min(len(f.prog), df16Len(nil, f.prog))
			plain += p + df16FrameHdr(f.span, p)
			if len(segs) > 0 {
				desc := len(binary.AppendUvarint(nil, uint64(segs[0].off)))
				d := df16Len(df16DictBytes(v.bases, segs), f.prog) + desc
				if d < p {
					p = d
				}
			}
			center += p + df16FrameHdr(f.span, p)
		}
		df0Log(t, "DF16_ANATOMY", map[string]any{"family": v.family, "k": v.k, "span": span, "program": program,
			"target": len(v.target), "frames": len(frames), "ops": len(ops), "prog": progB, "lit": lit,
			"gram": df16K, "self_grams": self, "need_grams": need, "common": common, "in_center": inCenter,
			"in_base0_elsewhere": inBase0, "in_older_only": inOlder, "nowhere": nowhere,
			"plain": plain, "center32": center, "match_ns": matchNS, "ns": time.Since(start).Nanoseconds()})
	}
}

// df16Eval is the stored payload of one frame under a dictionary: the
// descriptor plus the dictionary-primed stream (0 segments: plain frame,
// raw when DEFLATE does not shrink it).
func df16Eval(bases [][]byte, f df16Frame, segs []df16Seg) int {
	if len(segs) == 0 {
		return min(len(f.prog), df16Len(nil, f.prog))
	}
	return len(df16Desc(segs)) + df16Len(df16DictBytes(bases, segs), f.prog)
}

// df16Candidates proposes dictionaries for one frame. allow limits sources.
func df16Candidates(f df16Frame, g *df16Grams, bases [][]byte, shift *int64, cb *int, allow func(int) bool) []df16Sel {
	var out []df16Sel
	c := df16Center(f, bases, df16Win, shift, cb)
	out = append(out, df16Sel{"center32", c})
	need := df16Need(f)
	var useful []uint64
	for _, k := range need {
		if !g.common[k] && len(g.pos[k]) > 0 {
			useful = append(useful, k)
		}
	}
	for _, blk := range []int64{512, 1 << 10, 4 << 10, 8 << 10, 16 << 10} {
		out = append(out, df16Sel{fmt.Sprintf("greedy%d", blk), df16Greedy(g, useful, bases, blk, df16Win, allow)})
	}
	out = append(out, df16Sel{"window1k", df16BestWindow(g, useful, bases, 1<<10, df16Win, allow)})
	// centre half nearest the program, literal-greedy half before it
	var mixed []df16Seg
	if len(c) > 0 {
		mixed = df16Greedy(g, useful, bases, 4<<10, df16Win/2, allow)
		mid := c[0].off + c[0].len/2
		lo := max(0, mid-df16Win/4)
		mixed = append(mixed, df16Seg{c[0].base, lo, min(df16Win/2, int64(len(bases[c[0].base]))-lo)})
	}
	out = append(out, df16Sel{"greedy16+center16", mixed})
	return out
}

// TestDF16Select compares dictionary selectors frame by frame with exact
// evaluation. "best" picks the smallest candidate (or plain) per frame, as
// an encoder that evaluates every shortlisted candidate would.
func TestDF16Select(t *testing.T) {
	df16SetK()
	span := df16Env("ZEROS3_DF16_SPAN", 128<<10)
	program := df16Env("ZEROS3_DF16_PROGRAM", 0)
	multi := os.Getenv("ZEROS3_DF16_MULTI") != ""
	srcMode := os.Getenv("ZEROS3_DF16_SOURCES") // "" nearest base only, "all" every earlier version
	for _, v := range df16Versions(t) {
		start := time.Now()
		ops := df16Ops(t, v.bases, v.target, multi)
		frames := df16Framing(ops, span, program)
		copyBase := map[int]bool{}
		for _, o := range ops {
			if o.base >= 0 {
				copyBase[o.base] = true
			}
		}
		allow := func(b int) bool { return b == 0 || srcMode == "all" || copyBase[b] }
		t0 := time.Now()
		g := df16BuildGrams(frames, v.bases, 64)
		indexNS := time.Since(t0).Nanoseconds()
		type res struct {
			sizes   map[string]int
			best    string
			bestSz  int
			evals   int
			selNS   int64
			evalNS  int64
			nonCopy bool
		}
		rs := make([]res, len(frames))
		// centre projection carries state from frame to frame: precompute serially.
		shifts := make([]int64, len(frames))
		cbs := make([]int, len(frames))
		var sh int64
		cb := -1
		for i, f := range frames {
			shifts[i], cbs[i] = sh, cb
			df16Center(f, v.bases, df16Win, &sh, &cb)
		}
		df16Parallel(len(frames), func(i int) {
			f := frames[i]
			r := res{sizes: map[string]int{}}
			t1 := time.Now()
			sh, cb := shifts[i], cbs[i]
			cands := df16Candidates(f, g, v.bases, &sh, &cb, allow)
			r.selNS = time.Since(t1).Nanoseconds()
			t2 := time.Now()
			plain := df16Eval(v.bases, f, nil)
			r.sizes["plain"] = plain
			r.best, r.bestSz = "plain", plain
			for _, c := range cands {
				s := plain
				if len(c.segs) > 0 {
					s = min(plain, df16Eval(v.bases, f, c.segs))
					r.evals++
				}
				r.sizes[c.name] = s
				if s < r.bestSz {
					r.best, r.bestSz = c.name, s
					r.nonCopy = false
					for _, sg := range c.segs {
						if sg.base != 0 && !copyBase[sg.base] {
							r.nonCopy = true
						}
					}
				}
			}
			r.evalNS = time.Since(t2).Nanoseconds()
			rs[i] = r
		})
		row := map[string]any{"family": v.family, "k": v.k, "span": span, "program": program, "multi": multi, "sources": srcMode,
			"frames": len(frames), "target": len(v.target), "index_ns": indexNS}
		tot := map[string]int{}
		wins := map[string]int{}
		var evals int
		var selNS, evalNS int64
		hdr := 0
		nonCopy := 0
		for i, r := range rs {
			for k, s := range r.sizes {
				tot[k] += s + df16FrameHdr(frames[i].span, s)
			}
			tot["best"] += r.bestSz + df16FrameHdr(frames[i].span, r.bestSz)
			wins[r.best]++
			evals += r.evals
			selNS += r.selNS
			evalNS += r.evalNS
			hdr += df16FrameHdr(frames[i].span, r.bestSz)
			if r.nonCopy {
				nonCopy++
			}
		}
		row["sizes"], row["wins"], row["evals"], row["select_ns"], row["eval_ns"], row["frames_noncopy_source"] = tot, wins, evals, selNS, evalNS, nonCopy
		row["ns"] = time.Since(start).Nanoseconds()
		df0Log(t, "DF16_SELECT", row)
	}
}

// TestDF16Dump writes each later version's native frame programs (128 KiB
// spans) for the Python reference-codec decomposition (longwindow.py).
func TestDF16Dump(t *testing.T) {
	out := os.Getenv("ZEROS3_DF16_OUT")
	if out == "" {
		t.Skip("set ZEROS3_DF16_OUT")
	}
	for _, v := range df16Versions(t) {
		frames := df16Framing(df16Ops(t, v.bases, v.target, false), 128<<10, 0)
		var all []byte
		var lens []int
		var lits []byte
		for _, f := range frames {
			all = append(all, f.prog...)
			lens = append(lens, len(f.prog))
			for _, r := range f.lits {
				lits = append(lits, f.prog[r[0]:r[1]]...)
			}
		}
		name := fmt.Sprintf("%s.%d", v.family, v.k)
		mustOK(t, os.WriteFile(filepath.Join(out, name+".prog"), all, 0o644))
		mustOK(t, os.WriteFile(filepath.Join(out, name+".lits"), lits, 0o644))
		raw, _ := json.Marshal(lens)
		mustOK(t, os.WriteFile(filepath.Join(out, name+".frames.json"), raw, 0o644))
	}
}

func df16SetK() {
	if k := df16Env("ZEROS3_DF16_K", 0); k >= 3 && k <= 8 {
		df16K = int(k)
	}
}

// TestDF16Oracle measures, on sampled frames, how far the gram-coverage
// heuristic is from exact-evaluation references: (a) the best single 32 KiB
// window of the nearest base by exhaustive scan at a 4 KiB stride, and (b)
// exact greedy assembly of 4 KiB (and 1 KiB) blocks, each step adding the
// candidate block whose exact compressed size reduction is largest. Both are
// references, not optima: assembled-dictionary selection is a set function
// with no known additivity, so a global optimum is not computed.
func TestDF16Oracle(t *testing.T) {
	df16SetK()
	every := int(df16Env("ZEROS3_DF16_EVERY", 8))
	maxF := int(df16Env("ZEROS3_DF16_MAXF", 12))
	for _, v := range df16Versions(t) {
		ops := df16Ops(t, v.bases, v.target, false)
		frames := df16Framing(ops, 128<<10, 0)
		g := df16BuildGrams(frames, v.bases, 64)
		allow := func(b int) bool { return b == 0 }
		var pick []int
		for i := 0; i < len(frames) && len(pick) < maxF; i += every {
			if len(frames[i].lits) > 0 {
				pick = append(pick, i)
			}
		}
		var sh int64
		cb := -1
		shifts := make([]int64, len(frames))
		cbs := make([]int, len(frames))
		for i, f := range frames {
			shifts[i], cbs[i] = sh, cb
			df16Center(f, v.bases, df16Win, &sh, &cb)
		}
		type res struct{ plain, heur, best, window, greedy4, greedy1, evals int }
		rs := make([]res, len(pick))
		df16Parallel(len(pick), func(j int) {
			f := frames[pick[j]]
			sh, cb := shifts[pick[j]], cbs[pick[j]]
			r := res{plain: df16Eval(v.bases, f, nil)}
			r.best = r.plain
			cands := df16Candidates(f, g, v.bases, &sh, &cb, allow)
			for _, c := range cands {
				if len(c.segs) == 0 {
					continue
				}
				s := df16Eval(v.bases, f, c.segs)
				r.best = min(r.best, s)
				if c.name == "greedy4096" {
					r.heur = min(r.plain, s)
				}
			}
			b := v.bases[0]
			r.window = r.plain
			for off := int64(0); off < int64(len(b)); off += 4 << 10 {
				lo := min(off, max(0, int64(len(b))-df16Win))
				s := df16Eval(v.bases, f, []df16Seg{{0, lo, min(df16Win, int64(len(b))-lo)}})
				r.evals++
				r.window = min(r.window, s)
			}
			// exact greedy over a candidate pool: top blocks by gram coverage
			need := df16Need(f)
			exact := func(block int64, pool int) int {
				byBlock, _ := df16Blocks(g, need, block, allow)
				type kv struct {
					k df16BlockKey
					n int
				}
				var all []kv
				for k, l := range byBlock {
					all = append(all, kv{k, len(l)})
				}
				slices.SortFunc(all, func(a, b kv) int {
					return cmp.Or(b.n-a.n, cmp.Compare(a.k.base, b.k.base), cmp.Compare(a.k.blk, b.k.blk))
				})
				all = all[:min(pool, len(all))]
				var chosen []int64
				cur := r.plain
				segsOf := func(blks []int64) []df16Seg {
					s := slices.Clone(blks)
					slices.Sort(s)
					var segs []df16Seg
					for _, k := range s {
						off := k * block
						n := min(block, int64(len(b))-off)
						if l := len(segs); l > 0 && segs[l-1].off+segs[l-1].len == off {
							segs[l-1].len += n
							continue
						}
						segs = append(segs, df16Seg{0, off, n})
					}
					return segs
				}
				for int64(len(chosen)+1)*block <= df16Win {
					bestS, bestK := cur, int64(-1)
					for _, c := range all {
						if slices.Contains(chosen, c.k.blk) {
							continue
						}
						s := df16Eval(v.bases, f, segsOf(append(slices.Clone(chosen), c.k.blk)))
						r.evals++
						if s < bestS {
							bestS, bestK = s, c.k.blk
						}
					}
					if bestK < 0 {
						break
					}
					chosen, cur = append(chosen, bestK), bestS
				}
				return cur
			}
			r.greedy4 = exact(4<<10, 48)
			r.greedy1 = exact(1<<10, 64)
			rs[j] = r
		})
		var tot res
		for _, r := range rs {
			tot.plain += r.plain
			tot.heur += r.heur
			tot.best += r.best
			tot.window += r.window
			tot.greedy4 += r.greedy4
			tot.greedy1 += r.greedy1
			tot.evals += r.evals
		}
		df0Log(t, "DF16_ORACLE", map[string]any{"family": v.family, "k": v.k, "frames": len(pick), "plain": tot.plain,
			"heur_greedy4096": tot.heur, "heur_best": tot.best, "exhaustive_window": tot.window,
			"exact_greedy4k": tot.greedy4, "exact_greedy1k": tot.greedy1, "evals": tot.evals, "gram": df16K})
	}
}

// df16Recode re-serializes a frame's ops under a program variant:
//
//	0 native: tag 0 literal (len, bytes) | tag 1 copy (base, abs off, len)
//	1 shift:  as 0, copy offsets as zigzag(off - (tpos + shift of the previous copy of that base in the frame))
//	2 split:  uvarint(literal bytes), all literal bytes, then the op stream of 1 with literal ops carrying only lengths
//
//	3 hybrid: as 0, but a copy whose shift changes by at most df16Near uses tag 2 (zigzag shift change)
//	4 hybrid split: 2 with 3's copy coding
//
// It returns the program and its literal payload ranges. Each variant is
// invertible given the frame's tpos (the header knows it).
var df16Near int64 = 127

func df16Recode(f df16Frame, variant int) ([]byte, [][2]int) {
	if variant == 0 {
		return f.prog, f.lits
	}
	if variant == 5 { // field streams: literals | tags+lengths | bases+offsets (hybrid coding)
		var lits, tl, off []byte
		shift := map[int]int64{}
		zz := func(v int64) uint64 { return uint64(v<<1) ^ uint64(v>>63) }
		for _, o := range f.ops {
			if o.base < 0 {
				lits = append(lits, o.lit...)
				tl = binary.AppendUvarint(append(tl, 0), uint64(o.n))
				continue
			}
			d := o.off - (o.tpos + shift[o.base])
			if d < -df16Near || d > df16Near {
				tl = append(tl, 1)
				off = binary.AppendUvarint(append(off, byte(o.base)), uint64(o.off))
			} else {
				tl = append(tl, 2)
				off = binary.AppendUvarint(append(off, byte(o.base)), zz(d))
			}
			tl = binary.AppendUvarint(tl, uint64(o.n))
			shift[o.base] = o.off - o.tpos
		}
		p := binary.AppendUvarint(nil, uint64(len(lits)))
		p = binary.AppendUvarint(p, uint64(len(tl)))
		r := [][2]int{{len(p), len(p) + len(lits)}}
		return append(append(append(p, lits...), tl...), off...), r
	}
	used := map[int]int{}
	shift := map[int]int64{}
	var head, lits []byte
	var ranges [][2]int
	zz := func(v int64) uint64 { return uint64(v<<1) ^ uint64(v>>63) }
	for _, o := range f.ops {
		if o.base < 0 {
			head = binary.AppendUvarint(append(head, 0), uint64(o.n))
			if variant == 1 || variant == 3 {
				ranges = append(ranges, [2]int{len(head), len(head) + len(o.lit)})
				head = append(head, o.lit...)
			} else {
				lits = append(lits, o.lit...)
			}
			continue
		}
		if _, ok := used[o.base]; !ok {
			used[o.base] = len(used)
		}
		d := o.off - (o.tpos + shift[o.base])
		if variant >= 3 && (d < -df16Near || d > df16Near) { // hybrid: absolute when the shift jumps
			head = binary.AppendUvarint(append(head, 1), uint64(used[o.base]))
			head = binary.AppendUvarint(head, uint64(o.off))
		} else {
			head = binary.AppendUvarint(append(head, 2), uint64(used[o.base]))
			head = binary.AppendUvarint(head, zz(d))
		}
		head = binary.AppendUvarint(head, uint64(o.n))
		shift[o.base] = o.off - o.tpos
	}
	if variant == 1 || variant == 3 {
		return head, ranges
	}
	p := binary.AppendUvarint(nil, uint64(len(lits)))
	ranges = [][2]int{{len(p), len(p) + len(lits)}}
	return append(append(p, lits...), head...), ranges
}

// TestDF16Program compares program encodings, each plain and with the
// literal-driven dictionary (best of greedy 4/8 KiB and window candidates).
func TestDF16Program(t *testing.T) {
	df16SetK()
	span := df16Env("ZEROS3_DF16_SPAN", 128<<10)
	program := df16Env("ZEROS3_DF16_PROGRAM", 0)
	for _, v := range df16Versions(t) {
		ops := df16Ops(t, v.bases, v.target, false)
		frames := df16Framing(ops, span, program)
		row := map[string]any{"family": v.family, "k": v.k, "span": span, "program": program, "frames": len(frames)}
		allow := func(b int) bool { return b == 0 }
		for variant := 0; variant < 6; variant++ {
			fs := make([]df16Frame, len(frames))
			for i, f := range frames {
				fs[i] = f
				fs[i].prog, fs[i].lits = df16Recode(f, variant)
			}
			g := df16BuildGrams(fs, v.bases, 64)
			plain := make([]int, len(fs))
			dict := make([]int, len(fs))
			var progB int
			df16Parallel(len(fs), func(i int) {
				f := fs[i]
				plain[i] = df16Eval(v.bases, f, nil)
				dict[i] = plain[i]
				var useful []uint64
				for _, k := range df16Need(f) {
					if !g.common[k] && len(g.pos[k]) > 0 {
						useful = append(useful, k)
					}
				}
				for _, segs := range [][]df16Seg{df16Greedy(g, useful, v.bases, 4<<10, df16Win, allow),
					df16Greedy(g, useful, v.bases, 8<<10, df16Win, allow), df16BestWindow(g, useful, v.bases, 1<<10, df16Win, allow)} {
					if len(segs) > 0 {
						dict[i] = min(dict[i], df16Eval(v.bases, f, segs))
					}
				}
			})
			var p, d int
			for i, f := range fs {
				progB += len(f.prog)
				p += plain[i] + df16FrameHdr(f.span, plain[i])
				d += dict[i] + df16FrameHdr(f.span, dict[i])
			}
			row[fmt.Sprintf("v%d_prog", variant)] = progB
			row[fmt.Sprintf("v%d_plain", variant)] = p
			row[fmt.Sprintf("v%d_dict", variant)] = d
		}
		df0Log(t, "DF16_PROGRAM", row)
	}
}

// df16Useful filters a frame's needed grams to those a base can supply.
func df16Useful(g *df16Grams, need []uint64) []uint64 {
	var out []uint64
	for _, k := range need {
		if !g.common[k] && len(g.pos[k]) > 0 {
			out = append(out, k)
		}
	}
	return out
}

// TestDF16Shared compares per-frame dictionaries with dictionaries shared by
// groups of frames (borrowed from the base: one descriptor and one
// materialization per group) and with a stored dictionary built from the
// target's own literals (a separate record whose compressed bytes are paid).
// It also measures restartable chains: each frame primed with the previous
// frame's program, restarting every R frames.
func TestDF16Shared(t *testing.T) {
	df16SetK()
	allow := func(b int) bool { return b == 0 }
	for _, v := range df16Versions(t) {
		ops := df16Ops(t, v.bases, v.target, false)
		frames := df16Framing(ops, 128<<10, 0)
		g := df16BuildGrams(frames, v.bases, 64)
		needs := make([][]uint64, len(frames))
		for i, f := range frames {
			needs[i] = df16Useful(g, df16Need(f))
		}
		row := map[string]any{"family": v.family, "k": v.k, "frames": len(frames)}
		hdr := func(i, s int) int { return s + df16FrameHdr(frames[i].span, s) }
		sizes := make([]int, len(frames))
		total := func() int {
			n := 0
			for i, s := range sizes {
				n += hdr(i, s)
			}
			return n
		}
		df16Parallel(len(frames), func(i int) { sizes[i] = df16Eval(v.bases, frames[i], nil) })
		row["plain"] = total()
		df16Parallel(len(frames), func(i int) {
			s := df16Eval(v.bases, frames[i], nil)
			if segs := df16Greedy(g, needs[i], v.bases, 4<<10, df16Win, allow); len(segs) > 0 {
				s = min(s, df16Eval(v.bases, frames[i], segs))
			}
			sizes[i] = s
		})
		row["per_frame"] = total()
		// groups of G frames share one borrowed dictionary (descriptor once)
		for _, G := range []int{4, 16, 1 << 20} {
			ng := (len(frames) + G - 1) / G
			desc := 0
			df16Parallel(ng, func(j int) {
				lo, hi := j*G, min(len(frames), (j+1)*G)
				var u []uint64
				seen := map[uint64]bool{}
				for i := lo; i < hi; i++ {
					for _, k := range needs[i] {
						if !seen[k] {
							seen[k] = true
							u = append(u, k)
						}
					}
				}
				segs := df16Greedy(g, u, v.bases, 4<<10, df16Win, allow)
				dict := df16DictBytes(v.bases, segs)
				for i := lo; i < hi; i++ {
					s := df16Eval(v.bases, frames[i], nil)
					if len(segs) > 0 {
						s = min(s, df16Len(dict, frames[i].prog))
					}
					sizes[i] = s
				}
			})
			for j := 0; j < ng; j++ {
				desc += 12 // one descriptor of a few segments per group
			}
			row[fmt.Sprintf("group%d", min(G, len(frames)))] = total() + desc
		}
		// stored dictionary from the target's literals: 1 KiB literal pieces
		// chosen by greedy coverage of grams needed by several frames.
		for _, size := range []int{8 << 10, 32 << 10} {
			type piece struct {
				data  []byte
				grams []uint64
			}
			freq := map[uint64]int{}
			for i := range frames {
				for _, k := range df16Need(frames[i]) {
					freq[k]++
				}
			}
			var pieces []piece
			for _, f := range frames {
				for _, r := range f.lits {
					for p := r[0]; p < r[1]; p += 1 << 10 {
						d := f.prog[p:min(r[1], p+1<<10)]
						var gs []uint64
						for q := 0; q+df16K <= len(d); q++ {
							if k := df16Gram(d[q:]); freq[k] >= 2 {
								gs = append(gs, k)
							}
						}
						pieces = append(pieces, piece{d, gs})
					}
				}
			}
			covered := map[uint64]bool{}
			var dict []byte
			used := make([]bool, len(pieces))
			for len(dict) < size {
				best, bi := 0, -1
				for i, pc := range pieces {
					if used[i] {
						continue
					}
					s := 0
					for _, k := range pc.grams {
						if !covered[k] {
							s += freq[k] - 1
						}
					}
					if s > best {
						best, bi = s, i
					}
				}
				if bi < 0 {
					break
				}
				used[bi] = true
				dict = append(dict, pieces[bi].data...)
				for _, k := range pieces[bi].grams {
					covered[k] = true
				}
			}
			df16Parallel(len(frames), func(i int) {
				sizes[i] = min(df16Eval(v.bases, frames[i], nil), df16Len(dict, frames[i].prog)+1)
			})
			stored := df16Len(nil, dict) + 96 // record header and index entry, before 4 KiB placement
			row[fmt.Sprintf("stored%dk", size>>10)] = total() + stored
			row[fmt.Sprintf("stored%dk_dict", size>>10)] = stored
		}
		// restartable chains: prime with the previous frame's program
		for _, R := range []int{2, 4, 8} {
			df16Parallel(len(frames), func(i int) {
				s := df16Eval(v.bases, frames[i], nil)
				if i%R != 0 {
					s = min(s, df16Len(frames[i-1].prog, frames[i].prog))
				}
				sizes[i] = s
			})
			row[fmt.Sprintf("chain%d", R)] = total()
			row[fmt.Sprintf("chain%d_mean_inflate_frames", R)] = float64(R+1) / 2
		}
		df0Log(t, "DF16_SHARED", row)
	}
}

// TestDF16CDCContext measures native CDC records primed with their
// predecessor chunk (the record's original preceding context) against
// independent records, for the first version of each family (no dedup).
func TestDF16CDCContext(t *testing.T) {
	for _, v := range df16Versions(t) {
		if v.k != 1 {
			continue
		}
		raw := v.bases[0]
		spans := df15Spans(df15Gear(raw, 16))
		var indep, ctx, ctxDict32 int
		for i, s := range spans {
			f := raw[s[0]:s[1]]
			indep += int(packPriceLen(f))
			if i == 0 {
				ctx += int(packPriceLen(f))
				ctxDict32 += int(packPriceLen(f))
				continue
			}
			p := raw[spans[i-1][0]:spans[i-1][1]]
			ctx += df15Ruled(len(f), df16Len(p, f))
			ctxDict32 += df15Ruled(len(f), df16Len(raw[max(0, s[0]-df16Win):s[0]], f))
		}
		df0Log(t, "DF16_CDC_CONTEXT", map[string]any{"family": v.family, "bytes": len(raw), "chunks": len(spans),
			"independent": indep, "predecessor_chunk": ctx, "preceding_32k": ctxDict32, "one_stream": xdDeflateLen(raw, packPriceLevel)})
	}
}

// df16Best chooses, for one frame, the smallest of the program codings in
// codings, each plain and (with dict) under the literal-driven dictionary
// candidates. It returns the payload size (descriptor included), the chosen
// coding and whether a dictionary was used, and the inflated program length.
func df16Best(f df16Frame, g *df16Grams, bases [][]byte, codings []int, dict bool, allow func(int) bool) (size, coding int, usedDict bool, plen int, evals int) {
	size = 1 << 62
	var cands [][]df16Seg
	if dict {
		useful := df16Useful(g, df16Need(f))
		for _, segs := range [][]df16Seg{df16Greedy(g, useful, bases, 4<<10, df16Win, allow),
			df16Greedy(g, useful, bases, 8<<10, df16Win, allow), df16BestWindow(g, useful, bases, 1<<10, df16Win, allow)} {
			if len(segs) > 0 {
				cands = append(cands, segs)
			}
		}
	}
	for _, c := range codings {
		ff := f
		ff.prog, ff.lits = df16Recode(f, c)
		s := df16Eval(bases, ff, nil)
		evals++
		if s < size {
			size, coding, usedDict, plen = s, c, false, len(ff.prog)
		}
		for _, segs := range cands {
			s := df16Eval(bases, ff, segs)
			evals++
			if s < size {
				size, coding, usedDict, plen = s, c, true, len(ff.prog)
			}
		}
	}
	return
}

// TestDF16Combined sweeps framings with dictionaries and program codings
// ablated separately, reporting payload and the mean inflated program bytes
// of a uniform point read (span-weighted program length).
func TestDF16Combined(t *testing.T) {
	df16SetK()
	allow := func(b int) bool { return b == 0 }
	type fr struct{ span, program int64 }
	framings := []fr{{128 << 10, 0}, {128 << 10, 16 << 10}, {128 << 10, 32 << 10}, {512 << 10, 0}, {512 << 10, 32 << 10}, {512 << 10, 64 << 10}, {1 << 20, 0}, {1 << 20, 64 << 10}, {4 << 20, 64 << 10}}
	for _, v := range df16Versions(t) {
		ops := df16Ops(t, v.bases, v.target, false)
		for _, fm := range framings {
			frames := df16Framing(ops, fm.span, fm.program)
			g := df16BuildGrams(frames, v.bases, 64)
			row := map[string]any{"family": v.family, "k": v.k, "span": fm.span, "program": fm.program, "frames": len(frames), "target": len(v.target)}
			for _, lane := range []struct {
				name    string
				codings []int
				dict    bool
			}{{"native", []int{0}, false}, {"dict", []int{0}, true}, {"coding", []int{0, 3, 4}, false}, {"both", []int{0, 3, 4}, true}} {
				sizes := make([]int, len(frames))
				plens := make([]int, len(frames))
				nd := make([]bool, len(frames))
				ev := make([]int, len(frames))
				t0 := time.Now()
				df16Parallel(len(frames), func(i int) {
					sizes[i], _, nd[i], plens[i], ev[i] = df16Best(frames[i], g, v.bases, lane.codings, lane.dict, allow)
				})
				var tot, dicts, evals, maxP int
				var infl float64
				for i, f := range frames {
					tot += sizes[i] + df16FrameHdr(f.span, sizes[i])
					infl += float64(f.span) * float64(plens[i]) / float64(len(v.target))
					maxP = max(maxP, plens[i])
					evals += ev[i]
					if nd[i] {
						dicts++
					}
				}
				row[lane.name] = tot
				row[lane.name+"_dict_frames"] = dicts
				row[lane.name+"_mean_inflate"] = int(infl)
				row[lane.name+"_max_program"] = maxP
				row[lane.name+"_evals"] = evals
				row[lane.name+"_ns"] = time.Since(t0).Nanoseconds()
			}
			df0Log(t, "DF16_COMBINED", row)
		}
	}
}

// ---- native lanes ---------------------------------------------------------------

// df16LanePolicy maps a lane to the DF15 delta policy plus DF16 extensions.
// Lane grammar: delta[-dict][-coding][-alt][-sN][-pN] (N in KiB).
func df16LanePolicy(t *testing.T, lane string) OptimizePolicy {
	p := df15DeltaPolicy()
	for _, part := range strings.Split(lane, "-")[1:] {
		switch {
		case part == "dict":
			p.DeltaDict = true
		case part == "dictw":
			p.DeltaDictWindow = true
		case part == "coding":
			p.DeltaCoding = true
		case part == "alt":
			p.FrameAltSpan, p.FrameAltProgram = 512<<10, 32<<10
		case strings.HasPrefix(part, "s"):
			n, err := strconv.Atoi(part[1:])
			mustOK(t, err)
			p.FrameSpan = int64(n) << 10
		case strings.HasPrefix(part, "p"):
			n, err := strconv.Atoi(part[1:])
			mustOK(t, err)
			p.FrameProgram = int64(n) << 10
		default:
			t.Fatalf("unknown lane part %q", part)
		}
	}
	return p
}

// df16ReadWork reads the newest object through a fresh authority context
// (no shared caches) at seeded random offsets and reports the decode work a
// request of each size does: frames inflated, program payload, primed
// dictionaries rebuilt and their bytes, CAS pieces fetched, and CPU time.
func df16ReadWork(t *testing.T, l *authLab, family, lane, state string, obj df0Object) {
	sha := sha256.Sum256(obj.raw)
	rec, err := l.s.authLoad(sha)
	mustOK(t, err)
	if rec == nil {
		return
	}
	r := rand.New(rand.NewPCG(16, 4096))
	for _, size := range []int{4 << 10, 64 << 10} {
		var progs, progB, dicts, dictB, pieces, pieceB int64
		var lat []int64
		cpu := fb13CPU()
		for k := 0; k < 48; k++ {
			off := r.Int64N(max(1, int64(len(obj.raw)-size)))
			ctx := l.s.newAuthCtx()
			ctx.cc = nil
			start := time.Now()
			body, _, err := ctx.body(sha, 0, 1)
			mustOK(t, err)
			buf := make([]byte, min(size, len(obj.raw)))
			_, err = body.ReadAt(buf, off)
			if err != nil && err != io.EOF {
				t.Fatal(err)
			}
			lat = append(lat, time.Since(start).Nanoseconds())
			if !bytes.Equal(buf, obj.raw[off:off+int64(len(buf))]) {
				t.Fatalf("%s %s: read differs", family, lane)
			}
			progs += ctx.st.progs.Load()
			progB += ctx.st.progBytes.Load()
			dicts += ctx.st.dicts.Load()
			dictB += ctx.st.dictBytes.Load()
			pieces += ctx.st.pieceReads.Load()
			pieceB += ctx.st.pieceBytes.Load()
			ctx.close()
		}
		slices.Sort(lat)
		df0Log(t, "DF16_READWORK", map[string]any{"family": family, "lane": lane, "state": state, "size": size, "requests": len(lat),
			"cpu_ns_per_request": int64(fb13CPU()-cpu) / int64(len(lat)), "p50_ns": lat[len(lat)/2], "p95_ns": lat[len(lat)*95/100],
			"frames": progs, "program_payload_bytes": progB, "dicts": dicts, "dict_bytes": dictB, "pieces": pieces, "piece_bytes": pieceB})
	}
}

// df16EnvelopeStats summarizes the published envelopes of every object.
func df16EnvelopeStats(t *testing.T, l *authLab, family, lane string, objects []df0Object) {
	for _, o := range objects {
		rec, err := l.s.authLoad(sha256.Sum256(o.raw))
		mustOK(t, err)
		if rec == nil || rec.Form != authFormDelta {
			continue
		}
		blob, err := l.s.authRecordBlob(rec)
		mustOK(t, err)
		h, more, err := xdParseHeader(blob)
		if err != nil || more {
			continue // windowed or numeric codecs
		}
		modes := map[string]int{}
		var maxPlen, dictSegs int64
		for _, f := range h.frames {
			modes[strconv.Itoa(int(f.mode))]++
			maxPlen = max(maxPlen, f.plen)
		}
		df0Log(t, "DF16_ENVELOPE", map[string]any{"family": family, "lane": lane, "key": o.key, "version": h.ver, "bytes": len(blob),
			"header": h.hdrLen, "frames": len(h.frames), "modes": modes, "max_payload": maxPlen, "bases": len(h.bases), "depth": rec.Depth, "dict_segs": dictSegs})
	}
}

// df16Native runs each lane through DF8's lifecycle (visible, snapshot,
// pruned) with signed whole and range reads, then the DF16 read-work and
// envelope receipts, and finally DF15's replanning-after-retirement flow.
func df16Native(t *testing.T, family string, objects []df0Object, lanes []string) {
	t.Helper()
	for _, lane := range lanes {
		t.Run(lane, func(t *testing.T) {
			mode := "custom-detached"
			var install func(context.Context, *authLab)
			if lane == "cdc" {
				mode = "cdc"
			} else {
				p := df16LanePolicy(t, lane)
				install = func(ctx context.Context, l *authLab) {
					df3OptimizeWithin(t, l, family, lane, "visible", p, 20*time.Minute)
					df16EnvelopeStats(t, l, family, lane, objects)
					df16ReadWork(t, l, family, lane, "visible", objects[len(objects)-1])
				}
			}
			t.Setenv("ZEROS3_DF8_HEAP", "1")
			t.Setenv("ZEROS3_DF9_READ_TRACE", "1")
			if os.Getenv("ZEROS3_DF16_COLD") == "1" {
				t.Setenv("ZEROS3_DF8_ISOLATE_COLD", "1")
			}
			var m runtime.MemStats
			runtime.ReadMemStats(&m)
			stop, peak := make(chan struct{}), make(chan uint64, 1)
			go df4HeapPeak(stop, peak)
			start := time.Now()
			df8NativeHistoryWithMode(t, family, lane, mode, objects, install)
			close(stop)
			df0Log(t, "DF16_LANE", map[string]any{"family": family, "lane": lane, "elapsed_ns": time.Since(start).Nanoseconds(),
				"heap_start": m.HeapAlloc, "heap_peak": <-peak})
		})
	}
}

// df16Replan: visible, retained survivor (older versions deleted, history
// pruned), and the survivor after replanning with the same policy.
func df16Replan(t *testing.T, family string, objects []df0Object, lane string) {
	p := df16LanePolicy(t, lane)
	l := newAuthLab(t)
	l.s.writeBinaryManifests = true
	mustOK(t, l.s.ensureFeature(agFeature))
	for _, o := range objects {
		l.put(o.key, o.raw)
	}
	df3OptimizeWithin(t, l, family, lane, "visible", p, 20*time.Minute)
	ctx := t.Context()
	alloc := func(state string, cpu time.Duration) {
		l.offline(func() {})
		l.verifyOK("DF16 replan " + state)
		total, packs, _ := fb13Allocation(t, l.dir)
		rec, err := l.s.authLoad(sha256.Sum256(objects[len(objects)-1].raw))
		mustOK(t, err)
		form := "cdc"
		if rec != nil {
			form = authFormName(rec.Form)
		}
		df0Log(t, "DF16_REPLAN", map[string]any{"family": family, "lane": lane, "state": state, "alloc": total, "packs": packs, "form": form, "cpu_ns": cpu.Nanoseconds()})
	}
	alloc("visible", 0)
	for _, o := range objects[:len(objects)-1] {
		mustOK(t, l.s.DeleteObject("b", o.key))
		delete(l.want, o.key)
	}
	l.offline(func() {
		_, err := pruneHistoryStore(l.dir, historyPruneOptions{Bucket: "b", KeepLast: pruneKeep(0)}, true)
		mustOK(t, err)
	})
	_, err := l.s.finishAuthorityArchivePlacement(ctx, 0, true, 0)
	mustOK(t, err)
	alloc("retained", 0)
	start := fb13CPU()
	df3OptimizeWithin(t, l, family, lane, "replan", p, 20*time.Minute)
	alloc("replanned", fb13CPU()-start)
	l.exact("DF16 replanned survivor")
}

func df16NativeObjects(t *testing.T, root string, fam string) []df0Object {
	for _, f := range df16DevFamilies {
		if f.name == fam {
			return df15Objects(t, filepath.Join(root, f.dir), f.files)
		}
	}
	t.Fatalf("unknown family %s", fam)
	return nil
}

// TestDF16NativeDevelopment: ZEROS3_DF16_ROOT, ZEROS3_DF16_FAMILY and
// ZEROS3_DF16_LANES select the panel; ZEROS3_DF16_REPLAN=1 runs the replan
// flow instead of the lifecycle.
func TestDF16NativeDevelopment(t *testing.T) {
	root := os.Getenv("ZEROS3_DF16_ROOT")
	if root == "" {
		t.Skip("set ZEROS3_DF16_ROOT")
	}
	t.Setenv("ZEROS3_WINDOW_CACHE_MIB", "0")
	t.Setenv("ZEROS3_ARCHIVE_WORK_PRICE", "")
	lanes := []string{"cdc", "delta", "delta-dict", "delta-coding", "delta-dict-coding", "delta-dict-coding-alt"}
	if v := os.Getenv("ZEROS3_DF16_LANES"); v != "" {
		lanes = strings.Split(v, ",")
	}
	fams := []string{"mdn-json", "m4-tar", "busybox", "grep-tar", "sqlite-so", "emoji-db"}
	if f := os.Getenv("ZEROS3_DF16_FAMILY"); f != "" {
		fams = strings.Split(f, ",")
	}
	for _, fam := range fams {
		t.Run(fam, func(t *testing.T) {
			objects := df16NativeObjects(t, root, fam)
			if os.Getenv("ZEROS3_DF16_REPLAN") == "1" {
				for _, lane := range lanes {
					if lane != "cdc" {
						t.Run(lane, func(t *testing.T) { df16Replan(t, fam, objects, lane) })
					}
				}
				return
			}
			df16Native(t, fam, objects, lanes)
		})
	}
}

// TestDF16FramingEquivalence prints envelope digests of DF16's FrameProgram
// framing for comparison with DF15/framing.patch's xdEncodeOpsFramed on the
// same inputs (raw/framing-equivalence.txt).
func TestDF16FramingEquivalence(t *testing.T) {
	root := os.Getenv("ZEROS3_DF16_ROOT")
	if root == "" {
		t.Skip("set ZEROS3_DF16_ROOT")
	}
	for _, pair := range [][2]string{{"dev/mdn-5.5.0.json", "dev/mdn-5.6.0.json"}, {"dev/m4-1.4.18.tar", "dev/m4-1.4.19.tar"}, {"dev/busybox-1.30.1.elf", "dev/busybox-1.35.0.elf"}} {
		base, err := os.ReadFile(filepath.Join(root, pair[0]))
		mustOK(t, err)
		target, err := os.ReadFile(filepath.Join(root, pair[1]))
		mustOK(t, err)
		x, _ := dwDcoreBuildIndex([][]byte{base}, dwDcoreDefaultParams())
		ops := xdFromDw(x.Match(target))
		for _, c := range [][2]int64{{4 << 20, 64 << 10}, {1 << 20, 32 << 10}, {128 << 10, 16 << 10}, {512 << 10, 0}} {
			blob, _, err := xdEncodeOpsPol([]xdSrc{{sha256.Sum256(base), base}}, ops, target, sha256.Sum256(target), xdEncOpts{span: c[0], program: c[1]})
			mustOK(t, err)
			fmt.Printf("EQ %s %d %d %x %d\n", pair[1], c[0], c[1], sha256.Sum256(blob), len(blob))
		}
	}
}

// df16ConfFamilies groups the frozen confirmation registry by family, in file order.
func df16ConfFamilies(t *testing.T) ([]string, map[string][]string) {
	path := "testing-harnesses/deep-frontier/DF16/fixtures.tsv"
	if v := os.Getenv("ZEROS3_DF16_FIXTURES"); v != "" {
		path = v
	}
	raw, err := os.ReadFile(path)
	mustOK(t, err)
	var order []string
	by := map[string][]string{}
	for i, line := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
		f := strings.Split(line, "\t")
		if i == 0 || len(f) < 2 {
			continue
		}
		if by[f[1]] == nil {
			order = append(order, f[1])
		}
		by[f[1]] = append(by[f[1]], f[0])
	}
	return order, by
}

// TestDF16Confirmation runs the frozen protocol (FROZEN.md) on one
// acquisition: ZEROS3_DF16_CONFIRM names its directory, ZEROS3_DF16_REVERSE=1
// reverses family and lane order, ZEROS3_DF16_REPLAN=1 runs the replanning flow.
func TestDF16Confirmation(t *testing.T) {
	dir := os.Getenv("ZEROS3_DF16_CONFIRM")
	if dir == "" {
		t.Skip("set ZEROS3_DF16_CONFIRM")
	}
	t.Setenv("ZEROS3_WINDOW_CACHE_MIB", "0")
	t.Setenv("ZEROS3_ARCHIVE_WORK_PRICE", "")
	fams, by := df16ConfFamilies(t)
	lanes := slices.Clone(df16FrozenLanes)
	if v := os.Getenv("ZEROS3_DF16_LANES"); v != "" { // resume an interrupted run lane by lane
		lanes = strings.Split(v, ",")
	}
	if f := os.Getenv("ZEROS3_DF16_FAMILY"); f != "" {
		fams = strings.Split(f, ",")
	}
	if os.Getenv("ZEROS3_DF16_REVERSE") == "1" {
		slices.Reverse(fams)
		slices.Reverse(lanes)
	}
	for _, fam := range fams {
		t.Run(fam, func(t *testing.T) {
			objects := df15Objects(t, dir, by[fam])
			if os.Getenv("ZEROS3_DF16_REPLAN") == "1" {
				for _, lane := range lanes {
					if lane != "cdc" {
						t.Run(lane, func(t *testing.T) { df16Replan(t, fam, objects, lane) })
					}
				}
				return
			}
			df16Native(t, fam, objects, lanes)
		})
	}
}

// TestDF16PlanProfile time-boxes one optimize pass of a lane (for -cpuprofile).
func TestDF16PlanProfile(t *testing.T) {
	root := os.Getenv("ZEROS3_DF16_ROOT")
	if root == "" {
		t.Skip("set ZEROS3_DF16_ROOT")
	}
	fam, lane := os.Getenv("ZEROS3_DF16_FAMILY"), os.Getenv("ZEROS3_DF16_LANES")
	objects := df16NativeObjects(t, root, fam)
	l := newAuthLab(t)
	for _, o := range objects {
		l.put(o.key, o.raw)
	}
	ctx, cancel := context.WithTimeout(t.Context(), time.Duration(df16Env("ZEROS3_DF16_SECONDS", 120))*time.Second)
	defer cancel()
	start := time.Now()
	rep, err := l.s.AuthorityOptimize(ctx, df16LanePolicy(t, lane))
	t.Logf("optimize %s %s: %v err=%v applied=%d evals=%d options=%d", fam, lane, time.Since(start), err, rep.Applied, rep.Evals, rep.Options)
}

// df16FrozenLanes is the confirmation lane set (FROZEN.md fixes it before any held-out measurement).
var df16FrozenLanes = []string{"cdc", "delta", "delta-coding", "delta-dict", "delta-dictw-coding", "delta-dict-coding", "delta-dict-coding-alt"}

// TestDF16EncodeCost times one envelope encode per option set on the same
// matched ops (match time reported separately), with allocated bytes.
func TestDF16EncodeCost(t *testing.T) {
	for _, v := range df16Versions(t) {
		t0 := time.Now()
		ops := df16Ops(t, v.bases, v.target, false)
		matchNS := time.Since(t0).Nanoseconds()
		srcs := []xdSrc{{sha256.Sum256(v.bases[0]), v.bases[0]}}
		sum := sha256.Sum256(v.target)
		row := map[string]any{"family": v.family, "k": v.k, "target": len(v.target), "match_ns": matchNS}
		for _, o := range []struct {
			name string
			opt  xdEncOpts
		}{{"legacy", xdEncOpts{span: 128 << 10}}, {"dict", xdEncOpts{span: 128 << 10, dict: true}}, {"coding", xdEncOpts{span: 128 << 10, coding: true}},
			{"dict_coding", xdEncOpts{span: 128 << 10, dict: true, coding: true}}, {"dict_coding_alt", xdEncOpts{span: 128 << 10, dict: true, coding: true, altSpan: 512 << 10, altProgram: 32 << 10}}} {
			var m0, m1 runtime.MemStats
			runtime.GC()
			runtime.ReadMemStats(&m0)
			cpu := fb13CPU()
			start := time.Now()
			blob, _, err := xdEncodeOpsPol(srcs, ops, v.target, sum, o.opt)
			mustOK(t, err)
			row[o.name+"_ns"] = time.Since(start).Nanoseconds()
			row[o.name+"_cpu_ns"] = int64(fb13CPU() - cpu)
			runtime.ReadMemStats(&m1)
			row[o.name+"_alloc"] = m1.TotalAlloc - m0.TotalAlloc
			row[o.name+"_bytes"] = len(blob)
			t1 := time.Now()
			got, err := df16EngineDecode(blob, [][]byte{v.bases[0]})
			if err != nil || !bytes.Equal(got, v.target) {
				t.Fatalf("%s %d %s: decode", v.family, v.k, o.name)
			}
			row[o.name+"_decode_ns"] = time.Since(t1).Nanoseconds()
		}
		df0Log(t, "DF16_ENCODE_COST", row)
	}
}
