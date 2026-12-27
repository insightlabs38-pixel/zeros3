package main

import "encoding/binary"

func (l *hcLz4z3Linked) nextWindow2166(content []byte, base, end int) (seqs []hcLz4z3Seq, ok bool) {
	start := l.pos
	if base != max(0, start-hcLz4z3_maxOff) || base > end || len(content) != end-base || end < start {
		return nil, false
	}
	n := end - start
	budget := n - 1
	dictLow, idxLow := 0, 0 // lowest history position reachable by catch-up; lowest valid index
	if l.Ext {
		d := min(l.prev, 1<<16)
		dictLow = start - d
		if d < 1<<16 && d < start { // dictSmall
			idxLow = dictLow
		}
	}
	l.pos, l.prev = end, n
	src := content[:end-base]
	accel := max(l.Accel, 1)
	op, anchor := 0, start
	if n >= hcLz4z3_mfLimit+1 {
		mflimitPlusOne := end - hcLz4z3_mfLimit + 1
		matchlimit := end - hcLz4z3_lastLiterals
		hashAt := func(p int) uint32 { return hcLz4z3_hash5(binary.LittleEndian.Uint64(src[p-base:]), hcLz4z3_hashLog) }
		r32 := func(p int) uint32 { return binary.LittleEndian.Uint32(src[p-base:]) }
		ip := start
		l.tab[hashAt(ip)] = uint32(ip)
		ip++
		forwardH := hashAt(ip)
	outer:
		for {
			var match int
			forwardIp, step, search := ip, 1, accel<<hcLz4z3_skipTrigger
			for {
				h := forwardH
				cur := forwardIp
				mi := int(l.tab[h])
				ip = forwardIp
				forwardIp += step
				step = search >> hcLz4z3_skipTrigger
				search++
				if forwardIp > mflimitPlusOne {
					break outer
				}
				forwardH = hashAt(forwardIp)
				l.tab[h] = uint32(cur)
				if mi < idxLow || mi+hcLz4z3_maxOff < cur {
					continue
				}
				if r32(mi) == r32(ip) {
					match = mi
					break
				}
			}
			low := 0
			if l.Ext {
				low = start
				if match < start {
					low = dictLow
				}
			}
			for ip > anchor && match > low && src[ip-1-base] == src[match-1-base] {
				ip--
				match--
			}
			lit := ip - anchor
			op++
			if op+lit+8+lit/255 > budget {
				return nil, false
			}
			if lit >= 15 {
				op += (lit-15)/255 + 1
			}
			op += lit
			for {
				op += 2
				ml := hcLz4z3_count(src, ip+hcLz4z3_minMatch-base, match+hcLz4z3_minMatch-base, matchlimit-base)
				seqs = append(seqs, hcLz4z3Seq{Lit: lit, Match: ml + hcLz4z3_minMatch, Off: ip - match})
				ip += ml + hcLz4z3_minMatch
				if op+6+(ml+240)/255 > budget {
					return nil, false
				}
				if ml >= 15 {
					op += (ml-15)/255 + 1
				}
				anchor = ip
				if ip >= mflimitPlusOne {
					break outer
				}
				l.tab[hashAt(ip-2)] = uint32(ip - 2)
				h := hashAt(ip)
				mi := int(l.tab[h])
				l.tab[h] = uint32(ip)
				if mi >= idxLow && mi+hcLz4z3_maxOff >= ip && r32(mi) == r32(ip) {
					op++
					match, lit = mi, 0
					continue
				}
				break
			}
			ip++
			forwardH = hashAt(ip)
		}
	}
	last := end - anchor
	if op+last+1+(last+255-15)/255 > budget {
		return nil, false
	}
	return append(seqs, hcLz4z3Seq{Lit: last}), true
}
