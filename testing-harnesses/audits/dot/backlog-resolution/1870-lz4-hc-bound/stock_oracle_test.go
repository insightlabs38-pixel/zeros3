package main

import "encoding/binary"

func (h *hcLz4z3_hcState) stockWider1870(ip, lowLimit, highLimit, longest int) (best, matchPos, startPos int) {
	src := h.src
	ipIndex := uint32(ip) + hcLz4z3_hcStart
	lowest := uint32(h.dlow) + hcLz4z3_hcStart
	if lowest+hcLz4z3_maxOff+1 <= ipIndex {
		lowest = ipIndex - hcLz4z3_maxOff
	}
	lookBack := ip - lowLimit
	attempts := h.attempts
	pattern := binary.LittleEndian.Uint32(src[ip:])
	repeat, srcPatLen := hcLz4z3_repUntested, 0
	h.insert(ip)
	mi := h.head(h.hashAt(ip))
	matchPos, startPos = -1, -1
	chainPos := uint32(0)
	for mi >= lowest && attempts > 0 {
		attempts--
		mp := int(mi - hcLz4z3_hcStart)
		ml := 0
		if mp >= h.pfx {
			if binary.LittleEndian.Uint16(src[lowLimit+longest-1:]) == binary.LittleEndian.Uint16(src[mp-lookBack+longest-1:]) &&
				binary.LittleEndian.Uint32(src[mp:]) == pattern {
				back := 0
				if lookBack != 0 {
					lim := max(lowLimit-ip, h.pfx-mp)
					for back > lim && src[ip+back-1] == src[mp+back-1] {
						back--
					}
				}
				ml = hcLz4z3_minMatch + hcLz4z3_count(src, ip+hcLz4z3_minMatch, mp+hcLz4z3_minMatch, highLimit) - back
				if ml > longest {
					longest, matchPos, startPos = ml, mp+back, ip+back
				}
			}
		} else if mp <= h.pfx-4 && binary.LittleEndian.Uint32(src[mp:]) == pattern {
			// dictionary candidate: no 2-byte pre-filter; the dictionary is the content right
			// before the prefix, so counting across its end is a contiguous count
			back := 0
			if lookBack != 0 {
				lim := max(lowLimit-ip, h.dlow-mp)
				for back > lim && src[ip+back-1] == src[mp+back-1] {
					back--
				}
			}
			ml = hcLz4z3_minMatch + hcLz4z3_count(src, ip+hcLz4z3_minMatch, mp+hcLz4z3_minMatch, highLimit) - back
			if ml > longest {
				longest, matchPos, startPos = ml, mp+back, ip+back
			}
		}
		if h.swap && ml == longest && mi+uint32(longest) <= ipIndex { // better match: select a better chain
			distNext := uint32(1)
			end := longest - hcLz4z3_minMatch + 1
			step, accel := 1, 1<<4
			for pos := 0; pos < end; pos += step {
				cd := uint32(h.chain[uint16(mi+uint32(pos))])
				step = accel >> 4
				accel++
				if cd > distNext {
					distNext, chainPos, accel = cd, uint32(pos), 1<<4
				}
			}
			if distNext > 1 {
				if distNext > mi {
					break
				}
				mi -= distNext
				continue
			}
		}
		// repeated-pattern shortcut of the reference
		if h.pa && chainPos == 0 && h.chain[uint16(mi)] == 1 {
			cand := mi - 1
			if repeat == hcLz4z3_repUntested {
				if pattern&0xFFFF == pattern>>16 && pattern&0xFF == pattern>>24 {
					repeat = hcLz4z3_repConfirmed
					srcPatLen = hcLz4z3_countPattern(src, ip+4, highLimit, pattern) + 4
				} else {
					repeat = hcLz4z3_repNot
				}
			}
			if repeat == hcLz4z3_repConfirmed && cand >= lowest && h.protect(cand) {
				cp := int(cand - hcLz4z3_hcStart)
				if binary.LittleEndian.Uint32(src[cp:]) == pattern {
					fwd := hcLz4z3_countPattern(src, cp+4, highLimit, pattern) + 4
					// counting stops at the lowest admissible index: the reference clamps to it anyway
					back := hcLz4z3_reverseCountPattern(src, cp, int(lowest-hcLz4z3_hcStart), pattern)
					cur := back + fwd
					if cur >= srcPatLen && fwd <= srcPatLen {
						if mi = cand + uint32(fwd) - uint32(srcPatLen); !h.protect(mi) {
							mi = uint32(h.pfx) + hcLz4z3_hcStart
						}
					} else if mi = cand - uint32(back); !h.protect(mi) {
						mi = uint32(h.pfx) + hcLz4z3_hcStart
					} else if lookBack == 0 {
						maxML := min(cur, srcPatLen)
						if longest < maxML {
							if ip-int(mi-hcLz4z3_hcStart) > hcLz4z3_maxOff {
								break
							}
							longest, matchPos, startPos = maxML, int(mi-hcLz4z3_hcStart), ip
						}
						d := uint32(h.chain[uint16(mi)])
						if d > mi {
							break
						}
						mi -= d
					}
					continue
				}
			}
		}
		mi -= uint32(h.chain[uint16(mi+chainPos)])
	}
	return longest, matchPos, startPos
}

func stockHCRun1870(h *hcLz4z3_hcState, src []byte, start, level int, target []hcLz4z3Seq, cont bool) (seqs []hcLz4z3Seq, aborted, ok bool) {
	att := hcLz4z3HCAttempts(level)
	if att == 0 {
		return nil, false, false
	}
	n := len(src)
	anchor := start
	if !cont {
		h.gen++
		if h.gen == 0 {
			*h = hcLz4z3_hcState{gen: 1}
		}
		h.next, h.pfx, h.dlow = hcLz4z3_hcStart, 0, 0
	}
	h.src = src
	if n-start >= hcLz4z3_mfLimit+1 {
		if level >= 10 {
			return stockHCOpt1870(h, src, start, level, att, target)
		}
		h.attempts, h.pa, h.swap = att, att > hcLz4z3_hcMaxAttempt, false
		mflimit := n - hcLz4z3_mfLimit
		matchlimit := n - hcLz4z3_lastLiterals
		ip := start
		var ml, ml0, ml2, ml3, start0, ref0, ref, start2, ref2, start3, ref3 int
		emit := func(mlen, r int) bool {
			seqs = append(seqs, hcLz4z3Seq{Lit: ip - anchor, Match: mlen, Off: ip - r})
			ip += mlen
			anchor = ip
			return target != nil && (len(seqs) > len(target) || seqs[len(seqs)-1] != target[len(seqs)-1])
		}
		for ip <= mflimit {
			ml, ref, _ = h.stockWider1870(ip, ip, matchlimit, hcLz4z3_minMatch-1)
			if ml < hcLz4z3_minMatch {
				ip++
				continue
			}
			start0, ref0, ml0 = ip, ref, ml
		search2:
			if ip+ml <= mflimit {
				ml2, ref2, start2 = h.stockWider1870(ip+ml-2, ip, matchlimit, ml)
			} else {
				ml2 = ml
			}
			if ml2 == ml { // no better match: encode ML1
				if emit(ml, ref) {
					return seqs[:len(seqs)-1], true, true
				}
				continue
			}
			if start0 < ip && start2 < ip+ml0 { // ML1 was skipped and ML2 squeezes it: restore
				ip, ref, ml = start0, ref0, ml0
			}
			if start2-ip < 3 { // first match too small: removed
				ml, ip, ref = ml2, start2, ref2
				goto search2
			}
		search3:
			if start2-ip < hcLz4z3_hcOptimalML {
				newML := ml
				if newML > hcLz4z3_hcOptimalML {
					newML = hcLz4z3_hcOptimalML
				}
				if ip+newML > start2+ml2-hcLz4z3_minMatch {
					newML = start2 - ip + ml2 - hcLz4z3_minMatch
				}
				if corr := newML - (start2 - ip); corr > 0 {
					start2 += corr
					ref2 += corr
					ml2 -= corr
				}
			}
			if start2+ml2 <= mflimit {
				ml3, ref3, start3 = h.stockWider1870(start2+ml2-3, start2, matchlimit, ml2)
			} else {
				ml3 = ml2
			}
			if ml3 == ml2 { // encode ML1 and ML2
				if start2 < ip+ml {
					ml = start2 - ip
				}
				if emit(ml, ref) {
					return seqs[:len(seqs)-1], true, true
				}
				ip = start2
				if emit(ml2, ref2) {
					return seqs[:len(seqs)-1], true, true
				}
				continue
			}
			if start3 < ip+ml+3 { // not enough space for match 2: remove it
				if start3 >= ip+ml { // seq1 can be written now; seq3 becomes seq1
					if start2 < ip+ml {
						corr := ip + ml - start2
						start2 += corr
						ref2 += corr
						ml2 -= corr
						if ml2 < hcLz4z3_minMatch {
							start2, ref2, ml2 = start3, ref3, ml3
						}
					}
					if emit(ml, ref) {
						return seqs[:len(seqs)-1], true, true
					}
					ip, ref, ml = start3, ref3, ml3
					start0, ref0, ml0 = start2, ref2, ml2
					goto search2
				}
				start2, ref2, ml2 = start3, ref3, ml3
				goto search3
			}
			// three ascending matches: write the first one
			if start2 < ip+ml {
				if start2-ip < hcLz4z3_hcOptimalML {
					if ml > hcLz4z3_hcOptimalML {
						ml = hcLz4z3_hcOptimalML
					}
					if ip+ml > start2+ml2-hcLz4z3_minMatch {
						ml = start2 - ip + ml2 - hcLz4z3_minMatch
					}
					if corr := ml - (start2 - ip); corr > 0 {
						start2 += corr
						ref2 += corr
						ml2 -= corr
					}
				} else {
					ml = start2 - ip
				}
			}
			if emit(ml, ref) {
				return seqs[:len(seqs)-1], true, true
			}
			ip, ref, ml = start2, ref2, ml2
			start2, ref2, ml2 = start3, ref3, ml3
			goto search3
		}
	}
	return append(seqs, hcLz4z3Seq{Lit: n - anchor}), false, true
}

func stockHCOpt1870(h *hcLz4z3_hcState, src []byte, start, level, attempts int, target []hcLz4z3Seq) (seqs []hcLz4z3Seq, aborted, ok bool) {
	const optNum, trailing = 1 << 12, 3
	type optT struct{ price, off, mlen, litlen int }
	sufficient := map[int]int{10: 64, 11: 128, 12: optNum - 1}[level]
	full := level == 12
	h.attempts, h.pa, h.swap = attempts, true, true
	n := len(src)
	mflimit, matchlimit := n-hcLz4z3_mfLimit, n-hcLz4z3_lastLiterals
	litPrice := func(l int) int {
		if l >= 15 {
			return l + 1 + (l-15)/255
		}
		return l
	}
	seqPrice := func(l, m int) int {
		p := 3 + litPrice(l)
		if m >= 19 {
			p += 1 + (m-19)/255
		}
		return p
	}
	find := func(ip, minLen int) (length, off int) {
		ml, mp, _ := h.stockWider1870(ip, ip, matchlimit, minLen)
		if ml <= minLen {
			return 0, 0
		}
		return ml, ip - mp
	}
	var opt [optNum + trailing]optT
	ip, anchor := start, start
	emit := func(ml, off int) bool {
		seqs = append(seqs, hcLz4z3Seq{Lit: ip - anchor, Match: ml, Off: off})
		ip += ml
		anchor = ip
		return target != nil && (len(seqs) > len(target) || seqs[len(seqs)-1] != target[len(seqs)-1])
	}
	for ip <= mflimit {
		llen := ip - anchor
		fl, foff := find(ip, hcLz4z3_minMatch-1)
		if fl == 0 {
			ip++
			continue
		}
		if fl > sufficient {
			if emit(fl, foff) {
				return seqs[:len(seqs)-1], true, true
			}
			continue
		}
		for r := 0; r < hcLz4z3_minMatch; r++ {
			opt[r] = optT{price: litPrice(llen + r), mlen: 1, litlen: llen + r}
		}
		for m := hcLz4z3_minMatch; m <= fl; m++ {
			opt[m] = optT{price: seqPrice(llen, m), off: foff, mlen: m, litlen: llen}
		}
		last := fl
		for a := 1; a <= trailing; a++ {
			opt[last+a] = optT{price: opt[last].price + litPrice(a), mlen: 1, litlen: a}
		}
		var bestM, bestOff, cur int
		direct := false
		for cur = 1; cur < last; cur++ {
			cp := ip + cur
			if cp > mflimit {
				break
			}
			if full {
				if opt[cur+1].price <= opt[cur].price && opt[cur+hcLz4z3_minMatch].price < opt[cur].price+3 {
					continue
				}
			} else if opt[cur+1].price <= opt[cur].price {
				continue
			}
			var nl, noff int
			if full {
				nl, noff = find(cp, hcLz4z3_minMatch-1)
			} else {
				nl, noff = find(cp, last-cur)
			}
			if nl == 0 {
				continue
			}
			if nl > sufficient || nl+cur >= optNum {
				bestM, bestOff, last, direct = nl, noff, cur+1, true
				break
			}
			base := opt[cur].litlen
			for l := 1; l < hcLz4z3_minMatch; l++ {
				price := opt[cur].price - litPrice(base) + litPrice(base+l)
				if pos := cur + l; price < opt[pos].price {
					opt[pos] = optT{price: price, mlen: 1, litlen: base + l}
				}
			}
			for ml := hcLz4z3_minMatch; ml <= nl; ml++ {
				pos := cur + ml
				var price, ll int
				if opt[cur].mlen == 1 {
					ll = opt[cur].litlen
					if cur > ll {
						price = opt[cur-ll].price
					}
					price += seqPrice(ll, ml)
				} else {
					price = opt[cur].price + seqPrice(0, ml)
				}
				if pos > last+trailing || price <= opt[pos].price {
					if ml == nl && last < pos {
						last = pos
					}
					opt[pos] = optT{price: price, off: noff, mlen: ml, litlen: ll}
				}
			}
			for a := 1; a <= trailing; a++ {
				opt[last+a] = optT{price: opt[last].price + litPrice(a), mlen: 1, litlen: a}
			}
		}
		if !direct {
			bestM, bestOff = opt[last].mlen, opt[last].off
			cur = last - bestM
		}
		// reverse traversal: record the chosen path forwards
		cand, selM, selOff := cur, bestM, bestOff
		for {
			nm, no := opt[cand].mlen, opt[cand].off
			opt[cand].mlen, opt[cand].off = selM, selOff
			selM, selOff = nm, no
			if nm > cand {
				break
			}
			cand -= nm
		}
		for r := 0; r < last; {
			ml, off := opt[r].mlen, opt[r].off
			if ml == 1 {
				ip++
				r++
				continue
			}
			r += ml
			if emit(ml, off) {
				return seqs[:len(seqs)-1], true, true
			}
		}
	}
	return append(seqs, hcLz4z3Seq{Lit: n - anchor}), false, true
}
