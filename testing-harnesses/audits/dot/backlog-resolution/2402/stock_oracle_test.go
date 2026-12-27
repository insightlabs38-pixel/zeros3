package main

type probeCount2402 struct{ probes, empty, tags, cached, verified uint64 }

func (x *dwDcoreIndex) bestNearSpan2402(t []byte, i, lo int, h uint64, hint int64, loc int, dc *dwDcore_diags) (n, back, bi int, off int64) {
	m := dwDcore_mix64(h)
	slot := m >> x.tshift
	tag := (m >> 8) & 0xffffff
	score := 0
	for remaining := x.p.MaxProbe; remaining > 0; {
		count := min(remaining, len(x.table)-int(slot))
		for _, e := range x.table[int(slot) : int(slot)+count] {
			if e == 0 {
				return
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
		}
		remaining -= count
		slot = 0
	}
	return
}
func (x *dwDcoreIndex) bestNearDeferred2402(t []byte, i, lo int, h uint64, hint int64, loc int, dc *dwDcore_diags) (n, back, bi int, off int64) {
	m := dwDcore_mix64(h)
	slot := m >> x.tshift
	tag := (m >> 8) & 0xffffff
	score := 0
	for probe := 0; probe < x.p.MaxProbe; probe++ {
		e := x.table[slot]
		if e == 0 {
			break
		}
		if e>>dwDcore_posBits == tag {
			v := int64(e&dwDcore_posMask) - 1
			var b int
			var o int64
			f, bk, ok := dc.get(v-int64(i), i)
			if !ok {
				b, o = x.locate(v)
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
					if ok {
						b, o = x.locate(v)
					}
					score, n, back, bi, off = sc, f+bk, bk, b, o-int64(bk)
				}
			}
		}
		slot = (slot + 1) & x.tmask
	}
	return
}
func (x *dwDcoreIndex) bestNearCount2402(t []byte, i, lo int, h uint64, hint int64, loc int, dc *dwDcore_diags, metrics *probeCount2402) (n, back, bi int, off int64) {
	m := dwDcore_mix64(h)
	slot := m >> x.tshift
	tag := (m >> 8) & 0xffffff
	score := 0
	for probe := 0; probe < x.p.MaxProbe; probe++ {
		e := x.table[slot]
		metrics.probes++
		if e == 0 {
			metrics.empty++
			break
		}
		if e>>dwDcore_posBits == tag {
			metrics.tags++
			v := int64(e&dwDcore_posMask) - 1
			b, o := x.locate(v)
			f, bk, ok := dc.get(v-int64(i), i)
			if ok {
				metrics.cached++
			}
			if !ok {
				src := x.bases[b]
				f = dwDcore_commonPrefix(src[o:], t[i:])
				if f >= x.p.Window {
					metrics.verified++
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
func (x *dwDcoreIndex) MatchSpan2402(t []byte, loc int) []dwDcoreOp {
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
				if fn, fback, fbi, foff := x.bestNearSpan2402(t, i, start, h, hint, loc, &dc); fn > n+loc && (loc == 0 || fn >= loc) {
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
func (x *dwDcoreIndex) MatchDeferred2402(t []byte, loc int) []dwDcoreOp {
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
				if fn, fback, fbi, foff := x.bestNearDeferred2402(t, i, start, h, hint, loc, &dc); fn > n+loc && (loc == 0 || fn >= loc) {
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
func (x *dwDcoreIndex) MatchCount2402(t []byte, loc int, metrics *probeCount2402) []dwDcoreOp {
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
				if fn, fback, fbi, foff := x.bestNearCount2402(t, i, start, h, hint, loc, &dc, metrics); fn > n+loc && (loc == 0 || fn >= loc) {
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
