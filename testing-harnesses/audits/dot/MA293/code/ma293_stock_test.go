package main

import (
	"bytes"
	"crypto/sha256"
	"sync"
	"sync/atomic"
)

type ma293OldCover struct {
	ctx      []byte
	w        int
	pow      uint64 // ma293OldCoverBase^(w-1)
	pos      map[uint64][]int32
	repeated map[uint64][]*ma293OldCoverRepeat291
	filt     []uint64 // 1<<ma293OldCoverFilterLog bit filter of window hashes
	mu       sync.Mutex
	hit      []bool // window start i is covered
	left     int    // context bytes not yet covered
	byte     []bool
	// ends holds every fed record's first and last w-1 bytes (record joints).
	heads, tails [][]byte
}

const (
	ma293OldCoverWindow    = 16
	ma293OldCoverBase      = 0x100000001b3
	ma293OldCoverFilterLog = 20
)

// ma293OldCoverRepeat291 keeps all positions of one exact repeated word. Hash
// bucket membership is only a filter; distinct colliding words stay separate.
type ma293OldCoverRepeat291 struct {
	key       [ma293OldCoverWindow]byte
	positions []int32
	claimed   atomic.Bool
}

func newMa293OldCover(ctx []byte) *ma293OldCover {
	if len(ctx) == 0 {
		return nil
	}
	w := min(ma293OldCoverWindow, len(ctx))
	c := &ma293OldCover{ctx: ctx, w: w, pos: map[uint64][]int32{}, filt: make([]uint64, 1<<ma293OldCoverFilterLog/64),
		hit: make([]bool, len(ctx)-w+1), left: len(ctx), byte: make([]bool, len(ctx))}
	c.pow = 1
	for range w - 1 {
		c.pow *= ma293OldCoverBase
	}
	var h uint64
	var repeated []uint64
	for i, b := range ctx {
		if i >= w {
			h -= uint64(ctx[i-w]) * c.pow
		}
		h = h*ma293OldCoverBase + uint64(b)
		if i >= w-1 {
			ps := c.pos[h]
			if len(ps) == 1 {
				repeated = append(repeated, h)
			}
			c.pos[h] = append(ps, int32(i-w+1))
			f := h >> (64 - ma293OldCoverFilterLog)
			c.filt[f/64] |= 1 << (f % 64)
		}
	}
	if len(repeated) > 0 {
		c.repeated = make(map[uint64][]*ma293OldCoverRepeat291, len(repeated))
		for _, h := range repeated {
			distinct := map[[ma293OldCoverWindow]byte]*ma293OldCoverRepeat291{}
			for _, p := range c.pos[h] {
				var key [ma293OldCoverWindow]byte
				copy(key[:], ctx[p:int(p)+w])
				g := distinct[key]
				if g == nil {
					g = &ma293OldCoverRepeat291{key: key}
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
func (c *ma293OldCover) feed(data []byte) {
	if c == nil || len(data) == 0 {
		return
	}
	e := min(len(data), c.w-1)
	head, tail := bytes.Clone(data[:e]), bytes.Clone(data[len(data)-e:])
	var found []int32
	if c.repeated == nil {
		found = c.coverFlat293Old(data)
	} else {
		found = c.coverRepeated293Old(data)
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

// coverFlat293Old retains the original loop when no window bucket repeats.
func (c *ma293OldCover) coverFlat293Old(data []byte) []int32 {
	var found []int32
	var h uint64
	w := c.w
	for i, b := range data {
		if i >= w {
			h -= uint64(data[i-w]) * c.pow
		}
		h = h*ma293OldCoverBase + uint64(b)
		if i < w-1 {
			continue
		}
		f := h >> (64 - ma293OldCoverFilterLog)
		if c.filt[f/64]&(1<<(f%64)) == 0 {
			continue
		}
		for _, p := range c.pos[h] {
			if bytes.Equal(c.ctx[p:int(p)+w], data[i-w+1:i+1]) {
				found = append(found, p)
			}
		}
	}
	return found
}

// coverRepeated293Old coordinates exactly one mark for each repeated word.
func (c *ma293OldCover) coverRepeated293Old(data []byte) []int32 {
	var found []int32
	var h uint64
	w := c.w
	for i, b := range data {
		if i >= w {
			h -= uint64(data[i-w]) * c.pow
		}
		h = h*ma293OldCoverBase + uint64(b)
		if i < w-1 {
			continue
		}
		f := h >> (64 - ma293OldCoverFilterLog)
		if c.filt[f/64]&(1<<(f%64)) == 0 {
			continue
		}
		ps := c.pos[h]
		if len(ps) > 1 {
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
		for _, p := range ps {
			if bytes.Equal(c.ctx[p:int(p)+w], data[i-w+1:i+1]) {
				found = append(found, p)
			}
		}
	}
	return found
}

// hits reports whether any context window occurs in data.
func (c *ma293OldCover) hits(data []byte) bool {
	if c == nil || len(data) < c.w {
		return false
	}
	var h uint64
	w := c.w
	for i, b := range data {
		if i >= w {
			h -= uint64(data[i-w]) * c.pow
		}
		h = h*ma293OldCoverBase + uint64(b)
		if i < w-1 {
			continue
		}
		f := h >> (64 - ma293OldCoverFilterLog)
		if c.filt[f/64]&(1<<(f%64)) == 0 {
			continue
		}
		for _, p := range c.pos[h] {
			if bytes.Equal(c.ctx[p:int(p)+w], data[i-w+1:i+1]) {
				return true
			}
		}
	}
	return false
}

// complete reports whether every context byte is accounted for by fed records:
// covered by a live window, or each run of uncovered bytes splitting into a
// live record's suffix followed by a live record's prefix (a joint).
func (c *ma293OldCover) complete() bool {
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

func (cc *coldCarry) liveCovered293Old(ctx []byte, recs map[[32]byte]coldCarryRec, key [32]byte, batch []compactCandidate, v packDictValue) bool {
	var todo []coldCarryRec
	for _, c := range batch {
		if r, ok := recs[c.sum]; ok && r.dict == key {
			todo = append(todo, r)
		}
	}
	if !liveCoverCheck {
		return true
	}
	cov := newMa293OldCover(ctx)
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
