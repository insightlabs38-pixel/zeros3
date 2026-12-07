package main

import (
	"bytes"
	"crypto/sha256"
	"sync"
	"sync/atomic"
)

type ma294OldCover struct {
	ctx []byte
	w   int
	pow uint64 // ma294OldCoverBase^(w-1)
	// Bucket heads and next links store position+1; zero marks chain end.
	pos      map[uint64]int32
	next     []int32
	repeated map[uint64][]*ma294OldCoverRepeat291
	filt     []uint64 // 1<<ma294OldCoverFilterLog bit filter of window hashes
	mu       sync.Mutex
	hit      []bool // window start i is covered
	left     int    // context bytes not yet covered
	byte     []bool
	// ends holds every fed record's first and last w-1 bytes (record joints).
	heads, tails [][]byte
}

const (
	ma294OldCoverWindow    = 16
	ma294OldCoverBase      = 0x100000001b3
	ma294OldCoverFilterLog = 20
)

// ma294OldCoverRepeat291 keeps all positions of one exact repeated word. Hash
// bucket membership is only a filter; distinct colliding words stay separate.
type ma294OldCoverRepeat291 struct {
	key       [ma294OldCoverWindow]byte
	positions []int32
	claimed   atomic.Bool
}

func newMa294OldCover(ctx []byte) *ma294OldCover {
	if len(ctx) == 0 {
		return nil
	}
	w := min(ma294OldCoverWindow, len(ctx))
	c := &ma294OldCover{ctx: ctx, w: w, pos: make(map[uint64]int32, min(len(ctx)-w+1, 128)), filt: make([]uint64, 1<<ma294OldCoverFilterLog/64),
		hit: make([]bool, len(ctx)-w+1), left: len(ctx), byte: make([]bool, len(ctx))}
	c.pow = 1
	for range w - 1 {
		c.pow *= ma294OldCoverBase
	}
	var h uint64
	var repeated []uint64
	for i, b := range ctx {
		if i >= w {
			h -= uint64(ctx[i-w]) * c.pow
		}
		h = h*ma294OldCoverBase + uint64(b)
		if i >= w-1 {
			at := int32(i - w + 1)
			first := c.pos[h]
			if first != 0 {
				if c.next == nil {
					c.next = make([]int32, len(ctx)-w+1)
				}
				if c.next[first-1] == 0 {
					repeated = append(repeated, h)
				}
				c.next[at] = first
			}
			c.pos[h] = at + 1
			f := h >> (64 - ma294OldCoverFilterLog)
			c.filt[f/64] |= 1 << (f % 64)
		}
	}
	if len(repeated) > 0 {
		c.repeated = make(map[uint64][]*ma294OldCoverRepeat291, len(repeated))
		for _, h := range repeated {
			distinct := map[[ma294OldCoverWindow]byte]*ma294OldCoverRepeat291{}
			for ix := c.pos[h]; ix != 0; ix = c.next[ix-1] {
				p := ix - 1
				var key [ma294OldCoverWindow]byte
				copy(key[:], ctx[p:int(p)+w])
				g := distinct[key]
				if g == nil {
					g = &ma294OldCoverRepeat291{key: key}
					distinct[key] = g
					c.repeated[h] = append(c.repeated[h], g)
				}
				g.positions = append(g.positions, p)
			}
		}
	}
	return c
}

// feed marks the context windows that occur in data, a live record.
func (c *ma294OldCover) feed(data []byte) {
	if c == nil || len(data) == 0 {
		return
	}
	e := min(len(data), c.w-1)
	head, tail := bytes.Clone(data[:e]), bytes.Clone(data[len(data)-e:])
	var found []int32
	if c.repeated == nil {
		found = c.coverFlat294Old(data)
	} else {
		found = c.coverRepeated294Old(data)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.heads, c.tails = append(c.heads, head), append(c.tails, tail)
	for _, p := range found {
		if c.hit[p] {
			continue
		}
		c.hit[p] = true
		for j := int(p); j < int(p)+c.w; j++ {
			if !c.byte[j] {
				c.byte[j] = true
				c.left--
			}
		}
	}
}

// coverFlat294Old retains the original loop when no window bucket repeats.
func (c *ma294OldCover) coverFlat294Old(data []byte) []int32 {
	var found []int32
	var h uint64
	w := c.w
	for i, b := range data {
		if i >= w {
			h -= uint64(data[i-w]) * c.pow
		}
		h = h*ma294OldCoverBase + uint64(b)
		if i < w-1 {
			continue
		}
		f := h >> (64 - ma294OldCoverFilterLog)
		if c.filt[f/64]&(1<<(f%64)) == 0 {
			continue
		}
		if ix := c.pos[h]; ix != 0 {
			p := ix - 1
			if bytes.Equal(c.ctx[p:int(p)+w], data[i-w+1:i+1]) {
				found = append(found, p)
			}
		}
	}
	return found
}

// coverRepeated294Old coordinates exactly one mark for each repeated word.
func (c *ma294OldCover) coverRepeated294Old(data []byte) []int32 {
	var found []int32
	var h uint64
	w := c.w
	for i, b := range data {
		if i >= w {
			h -= uint64(data[i-w]) * c.pow
		}
		h = h*ma294OldCoverBase + uint64(b)
		if i < w-1 {
			continue
		}
		f := h >> (64 - ma294OldCoverFilterLog)
		if c.filt[f/64]&(1<<(f%64)) == 0 {
			continue
		}
		first := c.pos[h]
		if first != 0 && c.next[first-1] != 0 {
			for _, g := range c.repeated[h] {
				if !g.claimed.Load() && bytes.Equal(g.key[:w], data[i-w+1:i+1]) &&
					g.claimed.CompareAndSwap(false, true) {
					// This worker commits every exact position before feed
					// returns; complete runs only after the joined feeds.
					found = append(found, g.positions...)
				}
			}
			continue
		}
		for ix := first; ix != 0; ix = c.next[ix-1] {
			p := ix - 1
			if bytes.Equal(c.ctx[p:int(p)+w], data[i-w+1:i+1]) {
				found = append(found, p)
			}
		}
	}
	return found
}

// hits reports whether any context window occurs in data.
func (c *ma294OldCover) hits(data []byte) bool {
	if c == nil || len(data) < c.w {
		return false
	}
	var h uint64
	w := c.w
	for i, b := range data {
		if i >= w {
			h -= uint64(data[i-w]) * c.pow
		}
		h = h*ma294OldCoverBase + uint64(b)
		if i < w-1 {
			continue
		}
		f := h >> (64 - ma294OldCoverFilterLog)
		if c.filt[f/64]&(1<<(f%64)) == 0 {
			continue
		}
		for ix := c.pos[h]; ix != 0; {
			p := ix - 1
			if bytes.Equal(c.ctx[p:int(p)+w], data[i-w+1:i+1]) {
				return true
			}
			if c.next == nil {
				break
			}
			ix = c.next[ix-1]
		}
	}
	return false
}

// complete reports whether every context byte is accounted for by fed records:
// covered by a live window, or each run of uncovered bytes splitting into a
// live record's suffix followed by a live record's prefix (a joint).
func (c *ma294OldCover) complete() bool {
	if c == nil {
		return true
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.left == 0 {
		return true
	}
	isEnd := func(ends [][]byte, piece []byte, suffix bool) bool {
		if len(piece) == 0 {
			return true
		}
		for _, e := range ends {
			if suffix && bytes.HasSuffix(e, piece) || !suffix && bytes.HasPrefix(e, piece) {
				return true
			}
		}
		return false
	}
	for a := 0; a < len(c.ctx); {
		if c.byte[a] {
			a++
			continue
		}
		b := a
		for b < len(c.ctx) && !c.byte[b] {
			b++
		}
		if b-a > 2*(c.w-1) {
			return false
		}
		ok := false
		for s := a; s <= b && !ok; s++ {
			ok = s-a < c.w && b-s < c.w && isEnd(c.tails, c.ctx[a:s], true) && isEnd(c.heads, c.ctx[s:b], false)
		}
		if !ok {
			return false
		}
		a = b
	}
	return true
}

func (cc *coldCarry) liveCovered294Old(ctx []byte, recs map[[32]byte]coldCarryRec, key [32]byte, batch []compactCandidate, v packDictValue) bool {
	var todo []coldCarryRec
	for _, c := range batch {
		if r, ok := recs[c.sum]; ok && r.dict == key {
			todo = append(todo, r)
		}
	}
	if !liveCoverCheck {
		return true
	}
	cov := newMa294OldCover(ctx)
	// Dead-first screen (DF47 h47): a context window that a dead record of its
	// source packs holds is refused at once -- usually the context sampled that
	// record -- without decoding the live family. A false refusal only costs the
	// keep; acceptance below still needs the full live check.
	if dead := cc.dead[key]; len(dead) > 0 {
		var hit atomic.Bool
		parallelFor(len(dead), maintWorkers(), 8, func(i int) {
			if hit.Load() {
				return
			}
			payload, _, err := cc.readCarried(dead[i])
			if err != nil {
				return
			}
			if data, err := cc.decodeCarried(dead[i], payload, v); err == nil && cov.hits(data) {
				hit.Store(true)
			}
		})
		if hit.Load() {
			cc.refused.Add(1)
			cc.screened.Add(1)
			return false
		}
	}
	sums := make([][32]byte, len(todo))
	good := make([]bool, len(todo))
	parallelFor(len(todo), maintWorkers(), 8, func(i int) {
		payload, _, err := cc.readCarried(todo[i])
		if err != nil {
			return
		}
		data, err := cc.decodeCarried(todo[i], payload, v)
		if err != nil {
			return
		}
		cov.feed(data)
		sums[i], good[i] = sha256.Sum256(payload), true
	})
	if !cov.complete() {
		cc.refused.Add(1)
		return false
	}
	for i, r := range todo {
		if good[i] {
			cc.verified[r.e.sha] = sums[i]
		}
	}
	return true
}
