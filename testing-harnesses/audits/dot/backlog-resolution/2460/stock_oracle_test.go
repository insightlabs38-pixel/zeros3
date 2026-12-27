package main

import (
	"encoding/binary"
)

type compact2460Index struct {
	p      dwDcoreParams
	bases  [][]byte
	starts []int64 // virtual start of each base
	total  int64
	nbits  uint // sampling: an anchor is kept when the top nbits of h*sampleK are zero
	slots6 [][6]byte
	table  []uint64 // tag<<posBits | (virtual offset + 1); 0 = empty
	tmask  uint64
	tshift uint
	step   int      // Params.Step in effect (0: every sampled position)
	bloom  []uint64 // step > 0: two bits per anchor hash in one word, at least 8 bits per anchor
	bshift uint
	// Stats from the build (not used for correctness).
	Anchors, Dropped int
	touch            uint64 // insertMixed's prefetch loads land here (unused)
}

func (x *compact2460Index) tableBits() uint {
	est := int(x.total>>x.nbits) + len(x.bases) + 64
	if x.step > 0 {
		est = (int(x.total/int64(x.step)) + len(x.bases)) * 3 / 4 // load up to 2/3, as the windowed index had
	}
	tbits := uint(4)
	for 1<<tbits < 2*est {
		tbits++
	}
	return tbits
}

func (x *compact2460Index) density() {
	if x.step = x.p.Step; x.step > 0 {
		for x.total/int64(x.step) > int64(x.p.MaxAnchors) {
			x.step *= 2
		}
		return
	}
	for x.nbits = uint(x.p.MinSampleBits); x.total>>x.nbits > int64(x.p.MaxAnchors); x.nbits++ {
	}
}

func (x *compact2460Index) sampled(h uint64) bool {
	return x.nbits == 0 || (h*dwDcore_sampleK)>>(64-x.nbits) == 0
}

func (x *compact2460Index) hash0(b []byte) uint64 { return dwDcore_rollInit(b[:x.p.Window]) }

func (x *compact2460Index) indexBase(bi int, b []byte) {
	w := x.p.Window
	if len(b) < w {
		return
	}
	h := x.hash0(b)
	vs := x.starts[bi]
	// The anchors of a batch are hashed first and inserted afterwards, in position order: the table is the same
	// as inserting each as it is found, but the batch's table probes (random over a table of up to 2^22 words)
	// no longer wait behind the rolling hash, so their cache misses overlap (DF39: insert was 57% of the
	// integrated profile's CPU).
	const batch = 64
	var hs [batch]uint64
	var offs [batch]int64
	n := 0
	for i := 0; ; i++ {
		if x.sampled(h) {
			hs[n], offs[n] = dwDcore_mix64(h), vs+int64(i)
			if n++; n == batch {
				x.insertMixed(hs[:], offs[:])
				n = 0
			}
		}
		if i+w >= len(b) {
			x.insertMixed(hs[:n], offs[:n])
			return
		}
		h = dwDcore_rollNext(h, b[i], b[i+w], w)
	}
}

func (x *compact2460Index) insertMixed(ms []uint64, offs []int64) {
	var touch uint64
	for _, m := range ms {
		touch += x.slot6(m >> x.tshift)
	}
	x.touch += touch
	for j, m := range ms {
		x.insertM(m, offs[j])
	}
}

func (x *compact2460Index) insertM(m uint64, voff int64) {
	slot := m >> x.tshift
	tag := (m >> 8) & 0xffffff
	n := 0
	for probe := 0; probe < x.p.MaxProbe; probe++ {
		e := x.slot6(slot)
		if e == 0 {
			if n >= x.p.Slots {
				break
			}
			x.put6(slot, tag, uint64(voff+1))
			x.Anchors++
			return
		}
		if e>>dwDcore_posBits == tag {
			n++
			if n >= x.p.Slots {
				break
			}
		}
		slot = (slot + 1) & x.tmask
	}
	x.Dropped++
}

func (x *compact2460Index) locate(v int64) (int, int64) {
	bi := 0
	for lo, hi := 0, len(x.starts); lo < hi; {
		m := (lo + hi) / 2
		if x.starts[m] <= v {
			bi, lo = m, m+1
		} else {
			hi = m
		}
	}
	return bi, v - x.starts[bi]
}

func (x *compact2460Index) Match(t []byte) []dwDcoreOp { return x.MatchLocal(t, 0) }

func (x *compact2460Index) MatchLocal(t []byte, loc int) []dwDcoreOp {
	if x.step > 0 {
		panic("dense only")
	}
	w := x.p.Window
	var ops []dwDcoreOp
	start := 0
	stride := dwDcoreLocStride(loc)
	var dc dwDcore_diags
	emitLit := func(end int) {
		if end > start {
			ops = append(ops, dwDcoreOp{TPos: int64(start), N: int64(end - start), Base: -1, Lit: t[start:end]})
		}
	}
	hb, hoff, hend := -1, int64(0), 0 // previous COPY: base, base end, target end
	if len(t) >= w && len(x.slots6) > 0 {
		h := x.hash0(t)
		for i := 0; i+w <= len(t); {
			n, back, bi, off := 0, 0, 0, int64(0)
			if loc > 0 && hb >= 0 {
				n, back, off = x.near(t, i, start, hb, hoff+int64(i-hend), hoff)
				bi = hb
			}
			if x.sampled(h) && (stride == 1 || (i-start)%stride == 0) {
				hint := int64(-1)
				if hb >= 0 {
					hint = x.starts[hb] + hoff + int64(i-hend)
				}
				if fn, fback, fbi, foff := x.bestNear(t, i, start, h, hint, loc, &dc); fn > n+loc && (loc == 0 || fn >= loc) {
					n, back, bi, off = fn, fback, fbi, foff
				}
			}
			if n >= x.p.MinCopy && (n >= w || loc > 0) {
				s := i - back
				emitLit(s)
				if k := len(ops); k > 0 && ops[k-1].Base == bi && ops[k-1].Off+ops[k-1].N == off && start == s {
					ops[k-1].N += int64(n)
				} else {
					ops = append(ops, dwDcoreOp{TPos: int64(s), N: int64(n), Base: bi, Off: off})
				}
				i = s + n
				start = i
				dc = dwDcore_diags{} // backward extents were bounded by the old start
				hb, hoff, hend = bi, off+int64(n), i
				if i+w <= len(t) {
					h = x.hash0(t[i:])
				}
				continue
			}
			if i+w >= len(t) {
				break
			}
			h = dwDcore_rollNext(h, t[i], t[i+w], w)
			i++
		}
	}
	emitLit(len(t))
	return ops
}

func (x *compact2460Index) near(t []byte, i, lo, bi int, a, r int64) (n, back int, off int64) {
	src := x.bases[bi]
	for _, o := range [2]int64{a, r} {
		if o < 0 || o >= int64(len(src)) || o == off && n > 0 {
			continue
		}
		f := dwDcore_commonPrefix(src[o:], t[i:])
		if f < x.p.MinCopy {
			continue
		}
		bk := min(i-lo, int(o))
		bk = dwDcore_commonSuffix(src[int(o)-bk:o], t[i-bk:i])
		if f+bk > n {
			n, back, off = f+bk, bk, o-int64(bk)
		}
	}
	return
}

func (x *compact2460Index) bestNear(t []byte, i, lo int, h uint64, hint int64, loc int, dc *dwDcore_diags) (n, back, bi int, off int64) {
	m := dwDcore_mix64(h)
	slot := m >> x.tshift
	tag := (m >> 8) & 0xffffff
	score := 0
	for probe := 0; probe < x.p.MaxProbe; probe++ {
		e := x.slot6(slot)
		if e == 0 {
			break
		}
		if e>>dwDcore_posBits == tag {
			v := int64(e&dwDcore_posMask) - 1
			b, o := x.locate(v)
			f, bk, ok := dc.get(v-int64(i), i)
			if !ok {
				src := x.bases[b]
				f = dwDcore_commonPrefix(src[o:], t[i:])
				if f >= x.p.Window {
					bk = min(i-lo, int(o))
					bk = dwDcore_commonSuffix(src[int(o)-bk:o], t[i-bk:i])
					dc.put(v-int64(i), i-bk, i+f)
				}
			}
			if f >= x.p.Window {
				sc := f + bk
				if loc > 0 && (hint < 0 || v-hint > dwDcoreNearRadius || hint-v > dwDcoreNearRadius) {
					sc -= loc
				}
				if sc > score {
					score, n, back, bi, off = sc, f+bk, bk, b, o-int64(bk)
				}
			}
		}
		slot = (slot + 1) & x.tmask
	}
	return
}

func newCompact2460(b []byte, p dwDcoreParams) (*compact2460Index, error) {
	if len(b) >= 1<<24 || !p.valid() || p.Step != 0 {
		return nil, dwDcoreErrParams
	}
	starts, total, e := dwDcore_layout([]int64{int64(len(b))})
	if e != nil {
		return nil, e
	}
	x := &compact2460Index{p: p, bases: [][]byte{b}, starts: starts, total: total}
	x.density()
	n := x.tableBits()
	x.slots6 = make([][6]byte, 1<<n)
	x.tmask = 1<<n - 1
	x.tshift = 64 - n
	x.indexBase(0, b)
	return x, nil
}
func (x *compact2460Index) slot6(i uint64) uint64 {
	e := x.slots6[i]
	lo := uint64(binary.LittleEndian.Uint32(e[:4]))
	hi := uint64(binary.LittleEndian.Uint16(e[4:]))
	return ((hi<<8)|(lo>>24))<<dwDcore_posBits | (lo & 0xffffff)
}
func (x *compact2460Index) put6(i, tag, pos uint64) {
	if pos == 0 || pos > 0xffffff || tag > 0xffffff {
		panic("compact range")
	}
	e := &x.slots6[i]
	binary.LittleEndian.PutUint32(e[:4], uint32(pos|tag<<24))
	binary.LittleEndian.PutUint16(e[4:], uint16(tag>>8))
}
