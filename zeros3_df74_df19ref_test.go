package main

// The DF19 inflate decoder that DF74 replaced, kept verbatim (renamed) as an
// independent reference for differential tests and A/B measurement.

import (
	"encoding/binary"
	"math/bits"
	"sync"
)

// =============================================================================
// 4b. Exact in-memory inflate
//
// Every read of a DEFLATE pack record (codecs 1, 2 and 4) and of a delta frame
// has the whole compressed payload in memory and knows its exact decoded
// length (or a bound on it). inflateExactDF19 decodes such a payload in one pass
// without compress/flate's io.Reader layering: a 64-bit bit buffer refilled
// eight bytes at a time, one table lookup per symbol (a 10-bit primary
// table for literal/length codes and an 8-bit one for distances, with
// second-level tables for longer codes) and matches copied eight bytes at a
// time when the distance allows it.
//
// It accepts exactly what the compress/flate path it replaces accepted for
// these callers (TestDF19InflateCorruptAgrees, FuzzDF19Inflate): complete
// codes, or as compress/flate an empty code (an error if used) or a single
// one-bit code; HLIT <= 286 and HDIST <= 30; a stream that ends with a
// final block at exactly the end of its input (only the pad bits of its last
// byte unused); and exactly the expected number of output bytes, or at most
// the bound. Integrity is still decided by the SHA-256 the caller checks: a
// decoder fault can refuse a record, never change the bytes a verified read
// returns. Memory is the output (a bounded decode grows it by doubling) and
// a pooled 57 KiB table state.
// =============================================================================

const (
	o19LitBits  = 10 // primary literal/length table bits
	o19DistBits = 8  // primary distance table bits
	o19CLBits   = 7  // code-length code table bits (its codes are at most 7 bits)
	// Table capacity: the primary table plus one second-level table per
	// distinct primary prefix of a long code, each sized for the longest code.
	o19LitTable  = 1<<o19LitBits + 288<<(15-o19LitBits)
	o19DistTable = 1<<o19DistBits + 32<<(15-o19DistBits)
)

// An inflate table entry packs: bits 0-3 the code bits to consume (for a
// link, the primary table bits), bits 4-7 extra bits to read after it (for a
// link, the second-level table bits), bits 8-10 the kind and bits 16-31 the
// value (literal byte, length or distance base, or second-level offset).
const (
	o19KindLit  = 0 << 8
	o19KindBase = 1 << 8
	o19KindEOB  = 2 << 8
	o19KindLink = 3 << 8
	o19KindBad  = 4 << 8
	o19KindMask = 7 << 8
)

type o19State struct {
	lit  [o19LitTable]uint32
	dist [o19DistTable]uint32
	cl   [1 << o19CLBits]uint32
	lens [286 + 30]uint8
}

var (
	o19Pool      = sync.Pool{New: func() any { return new(o19State) }}
	o19FixedOnce sync.Once
	o19FixedLit  *[o19LitTable]uint32
	o19FixedDs   *[o19DistTable]uint32
)

func o19LitEntry(sym int) uint32 {
	switch {
	case sym < 256:
		return o19KindLit | uint32(sym)<<16
	case sym == 256:
		return o19KindEOB
	case sym < 286:
		return o19KindBase | uint32(infLenExtra[sym-257])<<4 | uint32(infLenBase[sym-257])<<16
	}
	return o19KindBad
}

func o19DistEntry(sym int) uint32 {
	if sym < 30 {
		return o19KindBase | uint32(infDistExtra[sym])<<4 | uint32(infDistBase[sym])<<16
	}
	return o19KindBad
}

// o19Build fills table from canonical code lengths. Unused slots decode as
// o19KindBad. Like compress/flate it accepts a complete code, an empty one
// (which fails when used) and a single one-bit code, and nothing else.
func o19Build(table []uint32, lens []uint8, tb uint, entry func(int) uint32) bool {
	var count [16]int
	maxLen := 0
	for _, l := range lens {
		count[l]++
		maxLen = max(maxLen, int(l))
	}
	count[0] = 0
	left := 1
	for l := 1; l <= 15; l++ {
		left = left<<1 - count[l]
		if left < 0 {
			return false
		}
	}
	if maxLen == 0 {
		for i := range table[:1<<tb] {
			table[i] = o19KindBad
		}
		return true
	}
	if left > 0 && !(maxLen == 1 && count[1] == 1) {
		return false
	}
	var next [16]int
	code := 0
	for l := 1; l <= 15; l++ {
		code = (code + count[l-1]) << 1
		next[l] = code
	}
	for i := range table[:1<<tb] {
		table[i] = o19KindBad
	}
	sub := uint(max(0, maxLen-int(tb))) // second-level table bits
	end := 1 << tb                      // next free second-level slot
	for sym, l := range lens {
		if l == 0 {
			continue
		}
		c := next[l]
		next[l]++
		r := int(bits.Reverse16(uint16(c)) >> (16 - uint(l)))
		e := entry(sym)
		if uint(l) <= tb {
			for k := r; k < 1<<tb; k += 1 << l {
				table[k] = e | uint32(l)
			}
			continue
		}
		p := r & (1<<tb - 1)
		link := table[p]
		if link&o19KindMask != o19KindLink {
			link = o19KindLink | uint32(sub)<<4 | uint32(tb) | uint32(end)<<16
			for k := range 1 << sub {
				table[end+k] = o19KindBad
			}
			table[p] = link
			end += 1 << sub
		}
		base, n := int(link>>16), uint(l)-tb
		for k := r >> tb; k < 1<<sub; k += 1 << n {
			table[base+k] = e | uint32(n)
		}
	}
	return true
}

func o19Fixed() (*[o19LitTable]uint32, *[o19DistTable]uint32) {
	o19FixedOnce.Do(func() {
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
		o19FixedLit = new([o19LitTable]uint32)
		o19Build(o19FixedLit[:], l[:], o19LitBits, o19LitEntry)
		var d [32]uint8 // codes 30 and 31 complete the fixed code and decode as errors
		for i := range d {
			d[i] = 5
		}
		o19FixedDs = new([o19DistTable]uint32)
		o19Build(o19FixedDs[:], d[:], o19DistBits, o19DistEntry)
	})
	return o19FixedLit, o19FixedDs
}

// inflateExactDF19 decodes the raw DEFLATE stream src into all of dst, primed
// with dict (at most the 32 KiB window; nil for none). It fails unless the
// stream produces exactly len(dst) bytes and ends at the end of src.
func inflateExactDF19(dst, src, dict []byte) error {
	out, err := inflateIntoDF19(dst, src, dict, len(dst))
	if err == nil && len(out) != len(dst) {
		err = errInflate
	}
	return err
}

// inflateBoundedDF19 decodes src into a new slice of at most limit bytes. The
// output starts at a guess and doubles (never past limit) as the stream needs.
func inflateBoundedDF19(src, dict []byte, limit int) ([]byte, error) {
	return inflateIntoDF19(make([]byte, min(limit, max(4*len(src), 4096))), src, dict, limit)
}

// o19Bits is the decoder's bit input: buf holds n valid bits, src[ip:] is not
// yet buffered and over counts zero bits supplied past the end of src. Bits
// of buf above n are either zero or the true next input bits, so refilling
// with OR is exact.
type o19Bits struct {
	src  []byte
	buf  uint64
	n    uint
	ip   int
	over uint
}

// refill tops buf up to more than 56 bits, past the end of src with zeros
// it counts so a stream that consumes them fails.
func (b *o19Bits) refill() {
	if b.ip+8 <= len(b.src) {
		b.buf |= binary.LittleEndian.Uint64(b.src[b.ip:]) << b.n
		b.ip += int(63-b.n) >> 3
		b.n |= 56
		return
	}
	for b.n <= 56 {
		if b.ip < len(b.src) {
			b.buf |= uint64(b.src[b.ip]) << b.n
			b.ip++
		} else {
			b.over += 8
		}
		b.n += 8
	}
}

func (b *o19Bits) take(k uint) uint32 {
	v := uint32(b.buf & (1<<k - 1))
	b.buf >>= k
	b.n -= k
	return v
}

// sym decodes one table entry; the caller has buffered at least 15 bits.
func (b *o19Bits) sym(table []uint32, tb uint) uint32 {
	e := table[b.buf&(1<<tb-1)]
	if e&o19KindMask == o19KindLink {
		b.buf >>= tb
		b.n -= tb
		e = table[int(e>>16)+int(b.buf&(1<<((e>>4)&15)-1))]
	}
	b.buf >>= e & 15
	b.n -= uint(e & 15)
	return e
}

// overrun reports that the stream has consumed bits past the end of src.
func (b *o19Bits) overrun() bool { return b.over > b.n }

// o19Copy copies a match of length bytes from dist back, reaching into dict
// when the distance precedes the output; false for an impossible distance.
func o19Copy(out, dict []byte, op, dist, length int) bool {
	if dist > op+len(dict) || op+length > len(out) {
		return false
	}
	if dist > op {
		k := dist - op // bytes that start in dict
		c := copy(out[op:op+min(k, length)], dict[len(dict)-k:])
		op += c
		length -= c
		if length == 0 {
			return true
		}
	}
	s := op - dist
	if dist >= length {
		copy(out[op:op+length], out[s:s+length])
	} else {
		for i := range length {
			out[op+i] = out[s+i]
		}
	}
	return true
}

// o19Room returns out able to hold need bytes: out itself, or a copy of its
// first op bytes grown to at most limit; false when need exceeds limit.
func o19Room(out []byte, op, need, limit int) ([]byte, bool) {
	if need <= len(out) {
		return out, true
	}
	if need > limit {
		return out, false
	}
	grown := make([]byte, min(limit, max(need, 2*len(out))))
	copy(grown, out[:op])
	return grown, true
}

// inflateIntoDF19 is the decoder. It writes into dst, which it replaces with a
// larger copy (at most limit bytes) when the stream needs more room, and
// returns the decoded bytes.
func inflateIntoDF19(dst, src, dict []byte, limit int) ([]byte, error) {
	st := o19Pool.Get().(*o19State)
	defer o19Pool.Put(st)
	if len(dict) > 32<<10 {
		dict = dict[len(dict)-32<<10:]
	}
	br := o19Bits{src: src}
	out, op := dst, 0
	var ok bool
	var lt *[o19LitTable]uint32
	var dt *[o19DistTable]uint32
	for final := false; !final; {
		br.refill()
		final = br.take(1) == 1
		switch br.take(2) {
		case 0: // stored: byte-align, then return the whole buffered bytes to src
			br.take(br.n & 7)
			if br.overrun() {
				return nil, errInflate
			}
			ip := br.ip - int(br.n-br.over)>>3
			br = o19Bits{src: src, ip: ip}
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
			if out, ok = o19Room(out, op, op+n, limit); !ok {
				return nil, errInflate
			}
			op += copy(out[op:], src[ip:ip+n])
			br.ip = ip + n
			continue
		case 1:
			lt, dt = o19Fixed()
		case 2:
			if !o19Dynamic(&br, st) {
				return nil, errInflate
			}
			lt, dt = &st.lit, &st.dist
		default:
			return nil, errInflate
		}
		for {
			// Fast loop: src has 8 readable bytes and out has room for a
			// whole match plus the 8-byte overrun of the wide copy. The bit
			// state lives in locals so it stays in registers; one refill
			// covers the 48 bits a match can need.
			buf, n, ip := br.buf, br.n, br.ip
			eob := false
			for ip+8 <= len(src) && op+258+8 <= len(out) {
				buf |= binary.LittleEndian.Uint64(src[ip:]) << n
				ip += int(63-n) >> 3
				n |= 56
				e := lt[buf&(1<<o19LitBits-1)]
				if e&o19KindMask == o19KindLink {
					buf >>= o19LitBits
					n -= o19LitBits
					e = lt[int(e>>16)+int(buf&(1<<((e>>4)&15)-1))]
				}
				buf >>= e & 15
				n -= uint(e & 15)
				if e&o19KindMask == o19KindLit {
					// Up to two more literals with primary-table codes fit in
					// the same refill (15 + 10 + 10 of at least 56 bits).
					out[op] = byte(e >> 16)
					op++
					if e = lt[buf&(1<<o19LitBits-1)]; e&o19KindMask == o19KindLit {
						buf >>= e & 15
						n -= uint(e & 15)
						out[op] = byte(e >> 16)
						op++
						if e = lt[buf&(1<<o19LitBits-1)]; e&o19KindMask == o19KindLit {
							buf >>= e & 15
							n -= uint(e & 15)
							out[op] = byte(e >> 16)
							op++
						}
					}
					continue
				}
				if e&o19KindMask != o19KindBase {
					if e&o19KindMask == o19KindEOB {
						eob = true
						break
					}
					return nil, errInflate
				}
				x := (e >> 4) & 15
				length := int(e>>16) + int(buf&(1<<x-1))
				buf >>= x
				n -= uint(x)
				d := dt[buf&(1<<o19DistBits-1)]
				if d&o19KindMask == o19KindLink {
					buf >>= o19DistBits
					n -= o19DistBits
					d = dt[int(d>>16)+int(buf&(1<<((d>>4)&15)-1))]
				}
				buf >>= d & 15
				n -= uint(d & 15)
				if d&o19KindMask != o19KindBase {
					return nil, errInflate
				}
				x = (d >> 4) & 15
				dist := int(d>>16) + int(buf&(1<<x-1))
				buf >>= x
				n -= uint(x)
				if dist < 8 || dist > op {
					if !o19Copy(out, dict, op, dist, length) {
						return nil, errInflate
					}
					op += length
					continue
				}
				// dist >= 8: each 8-byte load reads only bytes already written.
				if s := op - dist; length <= 16 {
					binary.LittleEndian.PutUint64(out[op:], binary.LittleEndian.Uint64(out[s:]))
					binary.LittleEndian.PutUint64(out[op+8:], binary.LittleEndian.Uint64(out[s+8:]))
				} else if dist >= length {
					copy(out[op:op+length], out[s:s+length])
				} else {
					for k := 0; k < length; k += 8 {
						binary.LittleEndian.PutUint64(out[op+k:], binary.LittleEndian.Uint64(out[s+k:]))
					}
				}
				op += length
			}
			br.buf, br.n, br.ip = buf, n, ip
			if eob {
				break
			}
			// Careful path near the end of src or out.
			if br.overrun() {
				return nil, errInflate
			}
			br.refill()
			e := br.sym(lt[:], o19LitBits)
			k := e & o19KindMask
			if k == o19KindEOB {
				break
			}
			if k == o19KindLit {
				if out, ok = o19Room(out, op, op+1, limit); !ok {
					return nil, errInflate
				}
				out[op] = byte(e >> 16)
				op++
				continue
			}
			if k != o19KindBase {
				return nil, errInflate
			}
			length := int(e>>16) + int(br.take(uint(e>>4)&15))
			d := br.sym(dt[:], o19DistBits)
			if d&o19KindMask != o19KindBase {
				return nil, errInflate
			}
			dist := int(d>>16) + int(br.take(uint(d>>4)&15))
			if out, ok = o19Room(out, op, op+length, limit); !ok || !o19Copy(out, dict, op, dist, length) {
				return nil, errInflate
			}
			op += length
		}
		if br.overrun() {
			return nil, errInflate // the stream needed bits past its end
		}
	}
	// The final block must end in the last byte of src: only that byte's pad
	// bits may remain unused.
	if used := 8*br.ip + int(br.over) - int(br.n); used > 8*len(src) || used <= 8*(len(src)-1) {
		return nil, errInflate
	}
	return out[:op], nil
}

// o19Dynamic reads a dynamic block's code lengths and builds its tables.
func o19Dynamic(br *o19Bits, st *o19State) bool {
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
	if !o19Build(st.cl[:], cl[:], o19CLBits, func(s int) uint32 { return uint32(s) << 16 }) {
		return false
	}
	lens := st.lens[:nlit+ndist]
	for i := 0; i < len(lens); {
		if br.n < 14 {
			br.refill()
		}
		e := br.sym(st.cl[:], o19CLBits)
		if e&o19KindMask == o19KindBad {
			return false
		}
		sym := int(e >> 16)
		if sym < 16 {
			lens[i] = uint8(sym)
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
			rep, v = 3+int(br.take(2)), lens[i-1]
		case 17:
			rep = 3 + int(br.take(3))
		default:
			rep = 11 + int(br.take(7))
		}
		if i+rep > len(lens) {
			return false
		}
		for k := range rep {
			lens[i+k] = v
		}
		i += rep
	}
	return lens[256] != 0 &&
		o19Build(st.lit[:], lens[:nlit], o19LitBits, o19LitEntry) &&
		o19Build(st.dist[:], lens[nlit:], o19DistBits, o19DistEntry)
}
