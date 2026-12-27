package main

import "encoding/binary"

type step2470Index struct {
	p      dwDcoreParams
	bases  [][]byte
	starts []int64 // virtual start of each base
	total  int64
	nbits  uint // sampling: an anchor is kept when the top nbits of h*sampleK are zero
	low    []uint32
	high   [][3]byte // tag<<posBits | (virtual offset + 1); 0 = empty
	tmask  uint64
	tshift uint
	step   int      // Params.Step in effect (0: every sampled position)
	bloom  []uint64 // step > 0: two bits per anchor hash in one word, at least 8 bits per anchor
	bshift uint
	// Stats from the build (not used for correctness).
	Anchors, Dropped int
	touch            uint64 // insertMixed's prefetch loads land here (unused)
}

func (x *step2470Index) tableBits() uint {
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

func (x *step2470Index) density() {
	if x.step = x.p.Step; x.step > 0 {
		for x.total/int64(x.step) > int64(x.p.MaxAnchors) {
			x.step *= 2
		}
		return
	}
	for x.nbits = uint(x.p.MinSampleBits); x.total>>x.nbits > int64(x.p.MaxAnchors); x.nbits++ {
	}
}

func (x *step2470Index) locate(v int64) (int, int64) {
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

func (x *step2470Index) insertStep(m uint64, voff int64, sides uint64) {
	slot, tag, n := m>>x.tshift, m>>8&0xffff, 0
	for probe := 0; probe < x.p.MaxProbe; probe++ {
		e := x.low[slot]
		if e == 0 {
			x.put(slot, tag, uint64(voff+1), sides)
			x.Anchors++
			return
		}
		if uint64(e>>24) == tag&0xff && uint64(x.high[slot][0]) == tag>>8 {
			if n++; n >= x.p.Slots {
				break
			}
		}
		slot = (slot + 1) & x.tmask
	}
	x.Dropped++
}

func (x *step2470Index) bestStep(t []byte, i, lo int, m uint64, hint int64, loc int, dc *dwDcore_diags) (n, back, bi int, off int64) {
	slot, tag, score := m>>x.tshift, m>>8&0xffff, 0
	var sides uint64
	checked := i >= 8 && i+24 <= len(t)
	if checked {
		sides = dwDcore_stepSides(t[i-8:])
	}
	for probe := 0; probe < x.p.MaxProbe; probe++ {
		at := slot
		e := x.low[at]
		if e == 0 {
			break
		}
		slot = (slot + 1) & x.tmask
		if uint64(e>>24) != tag&0xff || uint64(x.high[at][0]) != tag>>8 {
			continue
		}
		v := int64(e&0xffffff) - 1
		b, o := x.locate(v)
		src := x.bases[b]
		if d := (uint64(x.high[at][1]) | uint64(x.high[at][2])<<8) ^ sides; checked && d&0xff != 0 && d>>8 != 0 && o >= 8 && o+24 <= int64(len(src)) {
			continue
		}
		f, bk, ok := dc.get(v-int64(i), i)
		if !ok {
			f = dwDcore_commonPrefix(src[o:], t[i:])
			if f >= dwDcoreStepWindow {
				bk = min(i-lo, int(o))
				bk = dwDcore_commonSuffix(src[int(o)-bk:o], t[i-bk:i])
				dc.put(v-int64(i), i-bk, i+f)
			}
		}
		if f < dwDcoreStepWindow {
			continue
		}
		sc := f + bk
		if hint < 0 || v-hint > dwDcoreNearRadius || hint-v > dwDcoreNearRadius {
			sc -= loc
		}
		if sc > score {
			score, n, back, bi, off = sc, f+bk, bk, b, o-int64(bk)
		}
	}
	return
}

func (x *step2470Index) indexStep(bi int, b []byte, workers int) {
	n, vs := (len(b)-dwDcoreStepWindow)/x.step+1, x.starts[bi]
	if len(b) < dwDcoreStepWindow {
		return
	}
	const batch = 64
	insert := func(hs []uint64, k int) { // the anchors of positions k*step..
		for len(hs) > 0 {
			m := min(len(hs), batch)
			var touch uint64
			for _, h := range hs[:m] { // as insertMixed: the batch's cache misses overlap
				x.bloom[h>>x.bshift] |= dwDcore_stepBits(h)
				touch += uint64(x.low[h>>x.tshift])
			}
			x.touch += touch
			for j, h := range hs[:m] {
				o := (k + j) * x.step
				var sides uint64
				if o >= 8 && o+24 <= len(b) {
					sides = dwDcore_stepSides(b[o-8:])
				}
				x.insertStep(h, vs+int64(o), sides)
			}
			hs, k = hs[m:], k+m
		}
	}
	const run = 1 << 14 // anchors hashed per turn
	if workers <= 1 || n <= run {
		var hs [batch]uint64
		for k := 0; k < n; k += batch {
			m := min(n-k, batch)
			for j := range m {
				hs[j] = dwDcore_stepHash(b[(k+j)*x.step:])
			}
			insert(hs[:m], k)
		}
		return
	}
	bufs := make([][]uint64, workers)
	for k := 0; k < n; k += run * workers {
		rgParallel(min(workers, (n-k+run-1)/run), workers, func(i int) {
			from := k + i*run
			hs := bufs[i][:0]
			if hs == nil {
				hs = make([]uint64, 0, run)
			}
			for j := from; j < min(from+run, n); j++ {
				hs = append(hs, dwDcore_stepHash(b[j*x.step:]))
			}
			bufs[i] = hs
		})
		for i := range min(workers, (n-k+run-1)/run) {
			insert(bufs[i], k+i*run)
		}
	}
}

func (x *step2470Index) matchStep(t []byte, loc int) []dwDcoreOp {
	const w = dwDcoreStepWindow
	var ops []dwDcoreOp
	start := 0
	var dc dwDcore_diags
	emitLit := func(end int) {
		if end > start {
			ops = append(ops, dwDcoreOp{TPos: int64(start), N: int64(end - start), Base: -1, Lit: t[start:end]})
		}
	}
	hb, hoff, hend := -1, int64(0), 0 // previous COPY: base, base end, target end
	var src []byte
	for i := 0; ; {
		var ahead []byte // the base after the previous COPY's diagonal at i
		a := hoff + int64(i-hend)
		if a < int64(len(src)) {
			ahead = src[a:]
		}
		j, nearby, anchor := x.nextStep(t[i:], ahead, src[min(hoff, int64(len(src))):])
		if j < 0 {
			break
		}
		i, a = i+j, a+int64(j)
		h := dwDcore_stepHash(t[i:])
		n, back, bi, off := 0, 0, 0, int64(0)
		if nearby {
			n, back, off = x.near(t, i, start, hb, a, hoff)
			bi = hb
		}
		if anchor {
			hint := int64(-1)
			if hb >= 0 {
				hint = x.starts[hb] + a
			}
			if fn, fback, fbi, foff := x.bestStep(t, i, start, h, hint, loc, &dc); fn > n+loc && fn >= loc {
				if hb >= 0 {
					if j := x.resumes(t, i, i-fback+fn, src, a, hoff); j > 0 {
						i += j
						continue
					}
				}
				n, back, bi, off = fn, fback, fbi, foff
			}
		}
		if n < x.p.MinCopy {
			i++
			continue
		}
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
		hb, hoff, hend, src = bi, off+int64(n), i, x.bases[bi]
	}
	emitLit(len(t))
	return ops
}

func (x *step2470Index) nextStep(t, ahead, resume []byte) (i int, nearby, anchor bool) {
	bloom, shift := x.bloom, x.bshift
	var rv uint64
	resumable := len(resume) >= 8
	if resumable {
		rv = binary.LittleEndian.Uint64(resume)
	}
	for ; i+dwDcoreStepWindow <= len(t); i++ {
		w := t[i : i+dwDcoreStepWindow]
		v := binary.LittleEndian.Uint64(w)
		nearby = resumable && rv == v || i+8 <= len(ahead) && binary.LittleEndian.Uint64(ahead[i:i+8]) == v
		h := dwDcore_stepHash(w)
		m := dwDcore_stepBits(h)
		if anchor = bloom[h>>shift]&m == m; nearby || anchor {
			return i, nearby, anchor
		}
	}
	return -1, false, false
}

func (x *step2470Index) resumes(t []byte, i, end int, src []byte, a, r int64) int {
	for j := 1; j <= dwDcoreLazy && i+j < end && i+j+8 <= len(t); j++ {
		v := binary.LittleEndian.Uint64(t[i+j:])
		for _, o := range [2]int64{a + int64(j), r} {
			if o+8 <= int64(len(src)) && binary.LittleEndian.Uint64(src[o:]) == v && i+j+dwDcore_commonPrefix(src[o:], t[i+j:]) >= end {
				return j
			}
		}
	}
	return 0
}

func (x *step2470Index) near(t []byte, i, lo, bi int, a, r int64) (n, back int, off int64) {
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

func newStep2470(b []byte, p dwDcoreParams) (*step2470Index, error) {
	if len(b) >= 1<<24 || !p.valid() || p.Step <= 0 {
		return nil, dwDcoreErrParams
	}
	starts, total, e := dwDcore_layout([]int64{int64(len(b))})
	if e != nil {
		return nil, e
	}
	x := &step2470Index{p: p, bases: [][]byte{b}, starts: starts, total: total}
	x.density()
	n := x.tableBits()
	x.low = make([]uint32, 1<<n)
	x.high = make([][3]byte, 1<<n)
	x.tmask = 1<<n - 1
	x.tshift = 64 - n
	x.bloom, x.bshift = make([]uint64, 1<<(n+2-6)), 64-(n+2-6)
	x.indexStep(0, b, 1)
	return x, nil
}
func (x *step2470Index) put(i, tag, pos, sides uint64) {
	if pos == 0 || pos > 0xffffff || tag > 0xffff || sides > 0xffff {
		panic("slot range")
	}
	x.low[i] = uint32(pos | tag<<24)
	x.high[i] = [3]byte{byte(tag >> 8), byte(sides), byte(sides >> 8)}
}
func (x *step2470Index) full(i int) uint64 {
	lo := uint64(x.low[i])
	hi := x.high[i]
	tag := lo>>24 | uint64(hi[0])<<8
	sides := uint64(hi[1]) | uint64(hi[2])<<8
	return sides<<48 | tag<<dwDcore_stepPosBits | lo&0xffffff
}
