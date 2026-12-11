package main

import (
	"encoding/binary"
	"math/bits"
	"sync"
)

// DF74 prototype decoder (i2*). Entry format (uint32):
//
//	bits 0-4   bits to consume: codeword length plus extra bits (link: main bits)
//	bits 8-11  codeword length (link: subtable bits)
//	bit 12     two literals (literal entries) / bad (exceptional entries)
//	bit 13     end of block (exceptional entries)
//	bit 14     exceptional: link, end of block or bad
//	bit 15     literal
//	bits 16-31 literal byte(s) (2nd in 24-31), base value or subtable start
const (
	i2Lit    = 1 << 15
	i2Exc    = 1 << 14
	i2EOB    = i2Exc | 1<<13
	i2Bad    = i2Exc | 1<<12
	i2Double = 1 << 12

	i2LitBits  = 11
	i2DistBits = 8
	i2CLBits   = 7
	i2LitSize  = 2342 // enough.py 288 11 15
	i2DistSize = 402  // enough.py 32 8 15
)

var (
	i2LitRes  [288]uint32
	i2DistRes [32]uint32
	i2CLRes   [19]uint32
)

func init() {
	for s := range 288 {
		switch {
		case s < 256:
			i2LitRes[s] = i2Lit | uint32(s)<<16
		case s == 256:
			i2LitRes[s] = i2EOB
		case s < 286:
			i2LitRes[s] = uint32(infLenExtra[s-257]) | uint32(infLenBase[s-257])<<16
		default:
			i2LitRes[s] = i2Bad
		}
	}
	for s := range 32 {
		if s < 30 {
			i2DistRes[s] = uint32(infDistExtra[s]) | uint32(infDistBase[s])<<16
		} else {
			i2DistRes[s] = i2Bad
		}
	}
	for s := range 19 {
		i2CLRes[s] = uint32(s) << 16
	}
}

type i2State struct {
	lit    [i2LitSize]uint32
	dist   [i2DistSize]uint32
	cl     [1 << i2CLBits]uint32
	lens   [286 + 30]uint8
	sorted [288]uint16
}

var (
	i2Pool      = sync.Pool{New: func() any { return new(i2State) }}
	i2FixedOnce sync.Once
	i2FixedLit  *[i2LitSize]uint32
	i2FixedDist *[i2DistSize]uint32
)

func i2Fixed() (*[i2LitSize]uint32, *[i2DistSize]uint32) {
	i2FixedOnce.Do(func() {
		var l [288]uint8
		for i := range l {
			switch {
			case i < 144:
				l[i] = 8
			case i < 256:
				l[i] = 9
			case i < 280:
				l[i] = 7
			default:
				l[i] = 8
			}
		}
		var sorted [288]uint16
		i2FixedLit = new([i2LitSize]uint32)
		i2Build(i2FixedLit[:], l[:], i2LitBits, i2LitRes[:], sorted[:])
		var d [32]uint8
		for i := range d {
			d[i] = 5
		}
		i2FixedDist = new([i2DistSize]uint32)
		i2Build(i2FixedDist[:], d[:], i2DistBits, i2DistRes[:], sorted[:])
	})
	return i2FixedLit, i2FixedDist
}

// i2Build fills table (main table of 1<<tb entries, then subtables) from
// canonical code lengths. It accepts exactly what infBuild accepts: a complete
// code, an empty code (every entry bad) and a single one-bit code (the other
// half bad).
func i2Build(table []uint32, lens []uint8, tb uint, res []uint32, sorted []uint16) bool {
	var count [16]uint16
	for _, l := range lens {
		count[l&15]++
	}
	return i2BuildCounted(table, lens, &count, tb, res, sorted)
}

// i2BuildCounted is i2Build given count, the number of codes of each length.
func i2BuildCounted(table []uint32, lens []uint8, count *[16]uint16, tb uint, res []uint32, sorted []uint16) bool {
	maxLen := uint(15)
	for maxLen > 0 && count[maxLen] == 0 {
		maxLen--
	}
	used := uint32(0)
	for l := uint(1); l <= 15; l++ {
		used = used<<1 + uint32(count[l])
	}
	if used > 1<<15 {
		return false // oversubscribed
	}
	if used < 1<<15 {
		// Incomplete: only empty or a single one-bit code.
		bad := uint32(i2Bad)
		if maxLen == 0 {
			for i := range table[:1<<tb] {
				table[i] = bad
			}
			return true
		}
		if maxLen != 1 || count[1] != 1 {
			return false
		}
		sym := 0
		for lens[sym] == 0 {
			sym++
		}
		e := res[sym] + 1<<8 + 1
		for i := 0; i < 1<<tb; i += 2 {
			table[i], table[i+1] = e, bad
		}
		return true
	}
	var o uint16
	if i2Sort4 {
		o = i2SortFour(lens, sorted)
	} else {
		var offs [16]uint16
		for l := 1; l <= 15; l++ {
			offs[l] = o
			o += count[l]
		}
		for s, l := range lens {
			if l != 0 {
				sorted[offs[l]] = uint16(s)
				offs[l]++
			}
		}
	}
	syms := sorted[:o]
	// Codes of length <= tb: fill a table of 1<<len entries, doubling it as
	// len grows; the codeword is kept bit-reversed and incremented as such.
	codeword := uint(0)
	l := uint(1)
	for count[l] == 0 {
		l++
	}
	end := uint(1) << l
	cnt := uint(count[l])
	for l <= tb {
		for ; cnt > 0; cnt-- {
			table[codeword] = res[syms[0]] + uint32(l)<<8 + uint32(l)
			syms = syms[1:]
			if codeword == end-1 {
				// Last codeword: the code is done; finish doubling.
				for ; l < tb; l++ {
					copy(table[end:end<<1], table[:end])
					end <<= 1
				}
				return true
			}
			bit := uint(1) << (bits.Len(codeword^(end-1)) - 1)
			codeword = codeword&(bit-1) | bit
		}
		for {
			l++
			if l <= tb {
				copy(table[end:end<<1], table[:end])
				end <<= 1
			}
			cnt = uint(count[l])
			if cnt != 0 {
				break
			}
		}
	}
	// Longer codes: subtables after the main table, each sized to fill.
	end = 1 << tb
	prefix, start, sub := ^uint(0), uint(0), uint(0)
	mask := uint(1)<<tb - 1
	for {
		if codeword&mask != prefix {
			prefix, start = codeword&mask, end
			sub = l - tb
			space := cnt
			for space < 1<<sub {
				sub++
				space = space<<1 + uint(count[tb+sub])
			}
			end = start + 1<<sub
			table[prefix] = i2Exc | uint32(start)<<16 | uint32(sub)<<8 | uint32(tb)
		}
		e := res[syms[0]] + uint32(l-tb)<<8 + uint32(l-tb)
		syms = syms[1:]
		stride := uint(1) << (l - tb)
		for i := start + codeword>>tb; i < end; i += stride {
			table[i] = e
		}
		if codeword == 1<<l-1 {
			return true
		}
		bit := uint(1) << (bits.Len(codeword^(1<<l-1)) - 1)
		codeword = codeword&(bit-1) | bit
		cnt--
		for cnt == 0 {
			l++
			cnt = uint(count[l])
		}
	}
}

func i2SortFour(lens []uint8, sorted []uint16) uint16 {
	// Sort symbols by (length, symbol): four interleaved parts of lens, each
	// with its own counts and offsets, so no store-to-load chain runs through
	// one counter.
	q := len(lens) / 4
	var pc [16][4]uint16
	for i := range q {
		pc[lens[i]&15][0]++
		pc[lens[q+i]&15][1]++
		pc[lens[2*q+i]&15][2]++
		pc[lens[3*q+i]&15][3]++
	}
	for i := 4 * q; i < len(lens); i++ {
		pc[lens[i]&15][3]++
	}
	o := uint16(0)
	for l := 1; l <= 15; l++ {
		a, b, c, d := pc[l][0], pc[l][1], pc[l][2], pc[l][3]
		pc[l] = [4]uint16{o, o + a, o + a + b, o + a + b + c}
		o += a + b + c + d
	}
	pc[0] = [4]uint16{o, o, o, o} // zero lengths land past the codes (sorted has room)
	for i := range q {
		l0, l1, l2, l3 := lens[i]&15, lens[q+i]&15, lens[2*q+i]&15, lens[3*q+i]&15
		sorted[pc[l0][0]] = uint16(i)
		pc[l0][0]++
		sorted[pc[l1][1]] = uint16(q + i)
		pc[l1][1]++
		sorted[pc[l2][2]] = uint16(2*q + i)
		pc[l2][2]++
		sorted[pc[l3][3]] = uint16(3*q + i)
		pc[l3][3]++
	}
	for i := 4 * q; i < len(lens); i++ {
		l := lens[i] & 15
		sorted[pc[l][3]] = uint16(i)
		pc[l][3]++
	}
	return o
}

var i2Sort4 = false

// i2Pair turns main-table literal entries whose remaining index bits hold a
// complete second literal code into two-literal entries. Indices run downward
// so table[x>>l1] (x>>l1 < x for x > 0) is still a single-symbol entry.
func i2Pair(t *[i2LitSize]uint32) {
	for x := uint(1<<i2LitBits - 1); x < 1<<i2LitBits; x-- {
		e := t[x]
		if e&i2Lit == 0 {
			continue
		}
		l1 := uint(e & 31)
		f := t[x>>l1]
		if f&i2Lit == 0 || uint(f&31)+l1 > i2LitBits {
			continue
		}
		t[x] = e + f&31 | i2Double | (f>>16&0xff)<<24
	}
}

var i2PairOn = false

// i2Dynamic reads a dynamic block's code lengths and builds its tables. The
// bit state stays in locals and code lengths are counted as they are read.
func i2Dynamic(br *infBits, st *i2State, pair bool) bool {
	nlit, ndist, ncl := int(br.take(5))+257, int(br.take(5))+1, int(br.take(4))+4
	if nlit > 286 || ndist > 30 {
		return false
	}
	var cl [19]uint8
	for i := range ncl {
		if br.n < 3 {
			br.refill()
		}
		cl[infCLOrder[i]] = uint8(br.take(3))
	}
	if !i2Build(st.cl[:], cl[:], i2CLBits, i2CLRes[:], st.sorted[:]) {
		return false
	}
	var cnt [2][16]uint16 // literal/length and distance code length counts
	lens := st.lens[:nlit+ndist]
	src := br.src
	buf, n, ip := br.buf, br.n, br.ip
	for i := 0; i < len(lens); {
		if n < 14 {
			if ip+8 <= len(src) {
				buf |= binary.LittleEndian.Uint64(src[ip:]) << (n & 63)
				ip += int(63-n) >> 3
				n |= 56
			} else {
				br.buf, br.n, br.ip = buf, n, ip
				br.refill()
				buf, n, ip = br.buf, br.n, br.ip
			}
		}
		e := st.cl[buf&(1<<i2CLBits-1)]
		if e&i2Exc != 0 {
			return false
		}
		buf >>= e & 15
		n -= uint(e & 15)
		sym := int(e >> 16)
		if sym < 16 {
			lens[i] = uint8(sym)
			cnt[(nlit-1-i)>>63&1][sym]++
			i++
			continue
		}
		var rep int
		var v uint8
		switch sym {
		case 16:
			if i == 0 {
				return false
			}
			rep, v = 3+int(buf&3), lens[i-1]
			buf >>= 2
			n -= 2
		case 17:
			rep = 3 + int(buf&7)
			buf >>= 3
			n -= 3
		default:
			rep = 11 + int(buf&127)
			buf >>= 7
			n -= 7
		}
		if i+rep > len(lens) {
			return false
		}
		run := lens[i : i+rep]
		for k := range run {
			run[k] = v
		}
		inLit := min(max(nlit-i, 0), rep)
		cnt[0][v] += uint16(inLit)
		cnt[1][v] += uint16(rep - inLit)
		i += rep
	}
	br.buf, br.n, br.ip = buf, n, ip
	if lens[256] == 0 || !i2BuildCounted(st.lit[:], lens[:nlit], &cnt[0], i2LitBits, i2LitRes[:], st.sorted[:]) ||
		!i2BuildCounted(st.dist[:], lens[nlit:], &cnt[1], i2DistBits, i2DistRes[:], st.sorted[:]) {
		return false
	}
	if pair {
		i2Pair(&st.lit)
	}
	return true
}

// i2Sym decodes one symbol in the careful path; at least 15 bits buffered.
func (b *infBits) i2Sym(table []uint32, tb uint) uint32 {
	e := table[b.buf&(1<<tb-1)]
	if e&(i2Exc|i2Bad|i2EOB) == i2Exc {
		b.buf >>= tb
		b.n -= tb
		e = table[int(e>>16)+int(b.buf&(1<<((e>>8)&15)-1))]
	}
	return e
}

// i2Take consumes entry e (code and extra bits) and returns its value plus
// extra bits. The caller has buffered the entry's bits.
func (b *infBits) i2Take(e uint32) int {
	saved := b.buf
	b.buf >>= e & 31
	b.n -= uint(e & 31)
	return int(e>>16) + int((saved&(1<<(e&31)-1))>>((e>>8)&15))
}

// i2Fast is the fast loop, a function of its own so its state stays in
// registers. src must have 16 readable bytes past ip (two refills) and out room
// for one iteration's literals plus a whole match and the 16-byte overrun of
// the wide copy. After a refill buf holds 64 true input bits (n counts at least
// 56 of them). It returns the new state and 0 (near the end of src or out), 1
// (end of block, consumed) or 2 (malformed).
func i2Fast(out []byte, op int, src []byte, ip int, buf uint64, n uint, lt *[i2LitSize]uint32, dt *[i2DistSize]uint32, dict []byte) (int, int, uint64, uint, int) {
	if ip+16 <= len(src) && op+280 <= len(out) {
		buf |= binary.LittleEndian.Uint64(src[ip:]) << (n & 63)
		ip += int(63-n) >> 3
		n |= 56
		e := lt[buf&(1<<i2LitBits-1)]
		for {
			saved := buf
			buf >>= e & 63
			n -= uint(e & 31)
			if e&i2Lit != 0 {
				// Up to two more main-table literals (3 x 11 bits),
				// then the next entry is preloaded.
				binary.LittleEndian.PutUint16(out[op:], uint16(e>>16))
				op += 1 + int(e>>12&1)
				e = lt[buf&(1<<i2LitBits-1)]
				saved = buf
				buf >>= e & 63
				n -= uint(e & 31)
				if e&i2Lit != 0 {
					binary.LittleEndian.PutUint16(out[op:], uint16(e>>16))
					op += 1 + int(e>>12&1)
					e = lt[buf&(1<<i2LitBits-1)]
					saved = buf
					buf >>= e & 63
					n -= uint(e & 31)
					if e&i2Lit != 0 {
						binary.LittleEndian.PutUint16(out[op:], uint16(e>>16))
						op += 1 + int(e>>12&1)
						e = lt[buf&(1<<i2LitBits-1)]
						goto next
					}
				}
			}
			if e&i2Exc != 0 {
				if e&(3<<12) != 0 {
					if e&i2EOB == i2EOB {
						return op, ip, buf, n, 1
					}
					return op, ip, buf, n, 2
				}
				// Subtable: consumed the main bits (in e) already.
				e = lt[int(e>>16)+int(buf&(1<<((e>>8)&15)-1))]
				saved = buf
				buf >>= e & 63
				n -= uint(e & 31)
				if e&i2Lit != 0 {
					out[op] = byte(e >> 16)
					op++
					e = lt[buf&(1<<i2LitBits-1)]
					goto next
				}
				if e&i2Exc != 0 {
					if e&i2EOB == i2EOB {
						return op, ip, buf, n, 1
					}
					return op, ip, buf, n, 2
				}
			}
			{
				length := int(e>>16) + int((saved&(1<<(e&31)-1))>>((e>>8)&15))
				// A distance needs up to 28 bits and the preload 11.
				if n < 28+i2LitBits {
					buf |= binary.LittleEndian.Uint64(src[ip:]) << (n & 63)
					ip += int(63-n) >> 3
					n |= 56
				}
				d := dt[buf&(1<<i2DistBits-1)]
				if d&i2Exc != 0 {
					if d&(3<<12) != 0 {
						return op, ip, buf, n, 2
					}
					buf >>= i2DistBits
					n -= i2DistBits
					d = dt[int(d>>16)+int(buf&(1<<((d>>8)&15)-1))]
					if d&i2Exc != 0 {
						return op, ip, buf, n, 2
					}
				}
				saved = buf
				buf >>= d & 63
				n -= uint(d & 31)
				dist := int(d>>16) + int((saved&(1<<(d&31)-1))>>((d>>8)&15))
				e = lt[buf&(1<<i2LitBits-1)]
				if dist < 8 || dist > op {
					if !infCopy(out, dict, op, dist, length) {
						return op, ip, buf, n, 2
					}
					op += length
					goto next
				}
				// dist >= 8: each 8-byte load reads only bytes already written.
				s := op - dist
				binary.LittleEndian.PutUint64(out[op:], binary.LittleEndian.Uint64(out[s:]))
				binary.LittleEndian.PutUint64(out[op+8:], binary.LittleEndian.Uint64(out[s+8:]))
				for k := 16; k < length; k += 16 {
					binary.LittleEndian.PutUint64(out[op+k:], binary.LittleEndian.Uint64(out[s+k:]))
					binary.LittleEndian.PutUint64(out[op+k+8:], binary.LittleEndian.Uint64(out[s+k+8:]))
				}
				op += length
			}
		next:
			if ip+16 > len(src) || op+280 > len(out) {
				return op, ip, buf, n, 0
			}
			buf |= binary.LittleEndian.Uint64(src[ip:]) << (n & 63)
			ip += int(63-n) >> 3
			n |= 56
		}
	}
	return op, ip, buf, n, 0
}

func inflateExact2(dst, src, dict []byte) error {
	out, err := inflateInto2(dst, src, dict, len(dst))
	if err == nil && len(out) != len(dst) {
		err = errInflate
	}
	return err
}

func inflateInto2(dst, src, dict []byte, limit int) ([]byte, error) {
	st := i2Pool.Get().(*i2State)
	defer i2Pool.Put(st)
	if len(dict) > 32<<10 {
		dict = dict[len(dict)-32<<10:]
	}
	br := infBits{src: src}
	out, op := dst, 0
	var ok bool
	var lt *[i2LitSize]uint32
	var dt *[i2DistSize]uint32
	for final := false; !final; {
		br.refill()
		final = br.take(1) == 1
		switch br.take(2) {
		case 0:
			br.take(br.n & 7)
			if br.overrun() {
				return nil, errInflate
			}
			ip := br.ip - int(br.n-br.over)>>3
			br = infBits{src: src, ip: ip}
			if ip+4 > len(src) {
				return nil, errInflate
			}
			n := int(binary.LittleEndian.Uint16(src[ip:]))
			if uint16(n) != ^binary.LittleEndian.Uint16(src[ip+2:]) {
				return nil, errInflate
			}
			ip += 4
			if ip+n > len(src) {
				return nil, errInflate
			}
			if out, ok = infRoom(out, op, op+n, limit); !ok {
				return nil, errInflate
			}
			op += copy(out[op:], src[ip:ip+n])
			br.ip = ip + n
			continue
		case 1:
			lt, dt = i2Fixed()
		case 2:
			if !i2Dynamic(&br, st, i2PairOn && limit-op >= 8192) {
				return nil, errInflate
			}
			lt, dt = &st.lit, &st.dist
		default:
			return nil, errInflate
		}
		for {
			// Fast loop: src has 16 readable bytes (two refills) and out has
			// room for the literals of one iteration and a whole match plus
			// the 16-byte overrun of the wide copy. After a refill buf holds
			// 64 true input bits (n counts at least 56 of them).
			var status int
			op, br.ip, br.buf, br.n, status = i2Fast(out, op, src, br.ip, br.buf, br.n, lt, dt, dict)
			if status == 2 {
				return nil, errInflate
			}
			if status == 1 {
				break
			}
			// Careful path near the end of src or out.
			if br.overrun() {
				return nil, errInflate
			}
			br.refill()
			e := br.i2Sym(lt[:], i2LitBits)
			if e&i2Lit != 0 {
				br.buf >>= e & 31
				br.n -= uint(e & 31)
				if out, ok = infRoom(out, op, op+1+int(e>>12&1), limit); !ok {
					return nil, errInflate
				}
				out[op] = byte(e >> 16)
				op++
				if e&i2Double != 0 {
					out[op] = byte(e >> 24)
					op++
				}
				continue
			}
			if e&i2Exc != 0 {
				br.buf >>= e & 31
				br.n -= uint(e & 31)
				if e&i2EOB == i2EOB {
					break
				}
				return nil, errInflate
			}
			length := br.i2Take(e)
			br.refill()
			d := br.i2Sym(dt[:], i2DistBits)
			if d&i2Exc != 0 {
				return nil, errInflate
			}
			dist := br.i2Take(d)
			if out, ok = infRoom(out, op, op+length, limit); !ok || !infCopy(out, dict, op, dist, length) {
				return nil, errInflate
			}
			op += length
		}
		if br.overrun() {
			return nil, errInflate
		}
	}
	if used := 8*br.ip + int(br.over) - int(br.n); used > 8*len(src) || used <= 8*(len(src)-1) {
		return nil, errInflate
	}
	return out[:op], nil
}
