package main

type bitmapCounts2416 struct{ calls, firstEmpty int64 }

func (x *dwDcoreIndex) bestNearBitmap2416(t []byte, i, lo int, h uint64, hint int64, loc int, dc *dwDcore_diags, occupied []uint64) (n, back, bi int, off int64) {
	m := dwDcore_mix64(h)
	slot := m >> x.tshift
	if occupied[slot>>6]&(1<<(slot&63)) == 0 {
		return
	}
	tag := (m >> 8) & 0xffffff
	score := 0
	for probe := 0; probe < x.p.MaxProbe; probe++ {
		e := x.table[slot]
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
func (x *dwDcoreIndex) bestNearCount2416(t []byte, i, lo int, h uint64, hint int64, loc int, dc *dwDcore_diags, counts *bitmapCounts2416) (n, back, bi int, off int64) {
	m := dwDcore_mix64(h)
	slot := m >> x.tshift
	counts.calls++
	if x.table[slot] == 0 {
		counts.firstEmpty++
	}
	tag := (m >> 8) & 0xffffff
	score := 0
	for probe := 0; probe < x.p.MaxProbe; probe++ {
		e := x.table[slot]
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
func (x *dwDcoreIndex) MatchBitmap2416(t []byte, loc int, occupied []uint64) []dwDcoreOp {
	if x.step > 0 {
		return x.matchStep(t, loc)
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
	if len(t) >= w && len(x.table) > 0 {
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
				if fn, fback, fbi, foff := x.bestNearBitmap2416(t, i, start, h, hint, loc, &dc, occupied); fn > n+loc && (loc == 0 || fn >= loc) {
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
func (x *dwDcoreIndex) MatchCount2416(t []byte, loc int, counts *bitmapCounts2416) []dwDcoreOp {
	if x.step > 0 {
		return x.matchStep(t, loc)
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
	if len(t) >= w && len(x.table) > 0 {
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
				if fn, fback, fbi, foff := x.bestNearCount2416(t, i, start, h, hint, loc, &dc, counts); fn > n+loc && (loc == 0 || fn >= loc) {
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
