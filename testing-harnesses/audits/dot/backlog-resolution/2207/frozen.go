// Derived from Go compress/flate/deflatefast.go and level6.go (Go1.27.0).
// Copyright 2016, 2026 The Go Authors. All rights reserved.
// Use governed by the BSD-style license in LICENSE-go.txt.
// Test-only frozen matcher. No dependency on compress/flate internals.
// Token adapter retains exact actual length/distance decisions but not
// upstream Huffman histograms; the native recipe layer owns bit encoding.
package flate

import (
	"encoding/binary"
	"math/bits"
)

const (
	f27TableBits         = 15
	f27TableSize         = 1 << f27TableBits
	f27HashLongBytes     = 7
	f27BaseMatchOffset   = 1
	f27BaseMatchLength   = 3
	f27MaxMatchOffset    = 1 << 15
	f27MaxStoreBlockSize = 65535
	f27MaxMatchLength    = 258
	f27AllocHistory      = f27MaxStoreBlockSize * 5
	f27BufferReset       = (1 << 31) - f27AllocHistory - f27MaxStoreBlockSize - 1
)

type f27Index interface{ ~int | ~int32 }

func f27LoadLE32[I f27Index](b []byte, i I) uint32 { return binary.LittleEndian.Uint32(b[i:]) }
func f27LoadLE64[I f27Index](b []byte, i I) uint64 { return binary.LittleEndian.Uint64(b[i:]) }

type f27Token uint32
type f27Tokens struct {
	n       uint16
	tokens  [65536]f27Token
	litHist [256]uint16
}

func (t *f27Tokens) reset() { t.n = 0; clear(t.litHist[:]) }
func (t *f27Tokens) AddMatchLong(length int32, offset uint32) {
	for length > 0 {
		n := length
		if n > 258 {
			if n > 258+f27BaseMatchLength {
				n = 258
			} else {
				n = 258 - f27BaseMatchLength
			}
		}
		length -= n
		t.tokens[t.n] = f27Token(1<<31 | uint32(n)<<16 | offset)
		t.n++
	}
}
func f27EmitLiterals(t *f27Tokens, b []byte) {
	for _, v := range b {
		t.tokens[t.n] = f27Token(v)
		t.litHist[v]++
		t.n++
	}
}

type f27FastGen struct {
	hist []byte
	cur  int32
}

// addBlock appends src to the history and returns the offset where src starts in e.hist.
func (e *f27FastGen) addBlock(src []byte) int32 {
	// check if we have space already
	if len(e.hist)+len(src) > cap(e.hist) {
		if cap(e.hist) == 0 {
			e.hist = make([]byte, 0, f27AllocHistory)
		} else {
			if cap(e.hist) < f27MaxMatchOffset*2 {
				panic("unexpected buffer size")
			}
			// Move down
			offset := int32(len(e.hist)) - f27MaxMatchOffset
			copy(e.hist[0:f27MaxMatchOffset], e.hist[offset:offset+f27MaxMatchOffset])
			e.cur += offset
			e.hist = e.hist[:f27MaxMatchOffset]
		}
	}
	s := int32(len(e.hist))
	e.hist = append(e.hist, src...)
	return s
}

// matchLenLimited returns the match length between offsets s and t in src.
// The maximum length returned is f27MaxMatchLength - 4.
// It is assumed that s > t, that t >= 0 and s < len(src).
func (e *f27FastGen) matchLenLimited(s, t int, src []byte) int32 {
	a := src[s:min(s+f27MaxMatchLength-4, len(src))]
	b := src[t:]
	return int32(f27MatchLen(a, b))
}

// matchLenLong returns the match length between offsets s and t in src.
// It is assumed that s > t, that t >= 0 and s < len(src).
func (e *f27FastGen) matchLenLong(s, t int, src []byte) int32 {
	return int32(f27MatchLen(src[s:], src[t:]))
}

// reset resets the encoding table to prepare for a new compression stream.
func (e *f27FastGen) reset() {
	if cap(e.hist) < f27AllocHistory {
		e.hist = make([]byte, 0, f27AllocHistory)
	}
	// We offset current position so everything will be out of reach.
	// If we are above the buffer reset it will be cleared anyway since len(hist) == 0.
	if e.cur <= f27BufferReset {
		e.cur += f27MaxMatchOffset + int32(len(e.hist))
	}
	e.hist = e.hist[:0]
}

func (f *f27FastGen) getFastGen() *f27FastGen { return f }

// f27TableEntry stores the offset of a hash match in the input history.
type f27TableEntry struct {
	offset int32
}

// f27TableEntryPrev stores the current and previous offsets for a hash entry.
type f27TableEntryPrev struct {
	cur  f27TableEntry
	prev f27TableEntry
}

const (
	f27Prime3bytes = 506832829
	f27Prime4bytes = 2654435761
	f27Prime5bytes = 889523592379
	f27Prime6bytes = 227718039650203
	f27Prime7bytes = 58295818150454627
	f27Prime8bytes = 0xcf1bbcdcb7a56463
)

// f27HashLen returns a hash of the first n bytes of u, using b output bits.
// It expects 3 <= n <= 8; other values are treated as n == 4.
// The bit length b must be <= 32.
// b and n should be constants in speed-critical use.
func f27HashLen(u uint64, b, n uint8) uint32 {
	switch n {
	case 3:
		return (uint32(u<<8) * f27Prime3bytes) >> (32 - b)
	case 5:
		return uint32(((u << (64 - 40)) * f27Prime5bytes) >> (64 - b))
	case 6:
		return uint32(((u << (64 - 48)) * f27Prime6bytes) >> (64 - b))
	case 7:
		return uint32(((u << (64 - 56)) * f27Prime7bytes) >> (64 - b))
	case 8:
		return uint32((u * f27Prime8bytes) >> (64 - b))
	default:
		return (uint32(u) * f27Prime4bytes) >> (32 - b)
	}
}

// f27MatchLen returns the maximum common prefix length of a and b.
// a must be the shortest of the two.
func f27MatchLen(a, b []byte) (n int) {
	left := len(a)
	for left >= 8 {
		diff := f27LoadLE64(a, n) ^ f27LoadLE64(b, n)
		if diff != 0 {
			return n + bits.TrailingZeros64(diff)>>3
		}
		n += 8
		left -= 8
	}

	a = a[n:]
	b = b[n:]
	b = b[:len(a)]
	for i := range a {
		if a[i] != b[i] {
			break
		}
		n++
	}
	return n
}

type f27FastEncL6 struct {
	f27FastGen
	table  [f27TableSize]f27TableEntry
	bTable [f27TableSize]f27TableEntryPrev
}

func (e *f27FastEncL6) encode(dst *f27Tokens, src []byte) {
	const (
		inputMargin            = 12 - 1
		minNonLiteralBlockSize = 1 + 1 + inputMargin
		hashShortBytes         = 4
	)

	// Protect against e.cur wraparound.
	for e.cur >= f27BufferReset {
		if len(e.hist) == 0 {
			clear(e.table[:])
			clear(e.bTable[:])
			e.cur = f27MaxMatchOffset
			break
		}
		// Shift down everything in the table that isn't already too far away.
		minOff := e.cur + int32(len(e.hist)) - f27MaxMatchOffset
		for i := range e.table[:] {
			v := e.table[i].offset
			if v <= minOff {
				v = 0
			} else {
				v = v - e.cur + f27MaxMatchOffset
			}
			e.table[i].offset = v
		}
		for i := range e.bTable[:] {
			v := e.bTable[i]
			if v.cur.offset <= minOff {
				v.cur.offset = 0
				v.prev.offset = 0
			} else {
				v.cur.offset = v.cur.offset - e.cur + f27MaxMatchOffset
				if v.prev.offset <= minOff {
					v.prev.offset = 0
				} else {
					v.prev.offset = v.prev.offset - e.cur + f27MaxMatchOffset
				}
			}
			e.bTable[i] = v
		}
		e.cur = f27MaxMatchOffset
	}

	s := e.addBlock(src)

	if len(src) < minNonLiteralBlockSize {
		// We do not fill the token table.
		// This will be picked up by caller.
		dst.n = uint16(len(src))
		return
	}

	// Override src
	src = e.hist

	// nextEmit is where in src the next f27EmitLiterals should start from.
	nextEmit := s

	// sLimit is when to stop looking for offset/length copies. The inputMargin
	// lets us use a fast path for f27EmitLiterals in the main loop, while we are
	// looking for copies.
	sLimit := int32(len(src) - inputMargin)

	cv := f27LoadLE64(src, s)
	// Repeat MUST be > 1 and within range
	repeat := int32(1)
	for {
		const skipLog = 7
		const doEvery = 1

		nextS := s
		var l int32
		var t int32
		for {
			nextHashS := f27HashLen(cv, f27TableBits, hashShortBytes)
			nextHashL := f27HashLen(cv, f27TableBits, f27HashLongBytes)
			s = nextS
			nextS = s + doEvery + (s-nextEmit)>>skipLog
			if nextS > sLimit {
				goto emitRemainder
			}
			// Fetch a short+long candidate
			sCandidate := e.table[nextHashS]
			lCandidate := e.bTable[nextHashL]
			next := f27LoadLE64(src, nextS)
			entry := f27TableEntry{offset: s + e.cur}
			e.table[nextHashS] = entry
			eLong := &e.bTable[nextHashL]
			eLong.cur, eLong.prev = entry, eLong.cur

			// Calculate hashes of 'next'
			nextHashS = f27HashLen(next, f27TableBits, hashShortBytes)
			nextHashL = f27HashLen(next, f27TableBits, f27HashLongBytes)

			t = lCandidate.cur.offset - e.cur
			if s-t < f27MaxMatchOffset {
				if uint32(cv) == f27LoadLE32(src, t) {
					// Long candidate matches at least 4 bytes.

					// Store the next match
					e.table[nextHashS] = f27TableEntry{offset: nextS + e.cur}
					eLong := &e.bTable[nextHashL]
					eLong.cur, eLong.prev = f27TableEntry{offset: nextS + e.cur}, eLong.cur

					// Check the previous long candidate as well.
					t2 := lCandidate.prev.offset - e.cur
					if s-t2 < f27MaxMatchOffset && uint32(cv) == f27LoadLE32(src, t2) {
						l = e.matchLenLimited(int(s+4), int(t+4), src) + 4
						ml1 := e.matchLenLimited(int(s+4), int(t2+4), src) + 4
						if ml1 > l {
							t = t2
							l = ml1
							break
						}
					}
					break
				}
				// Current value did not match, but check if previous long value does.
				t = lCandidate.prev.offset - e.cur
				if s-t < f27MaxMatchOffset && uint32(cv) == f27LoadLE32(src, t) {
					// Store the next match
					e.table[nextHashS] = f27TableEntry{offset: nextS + e.cur}
					eLong := &e.bTable[nextHashL]
					eLong.cur, eLong.prev = f27TableEntry{offset: nextS + e.cur}, eLong.cur
					break
				}
			}

			t = sCandidate.offset - e.cur
			if s-t < f27MaxMatchOffset && uint32(cv) == f27LoadLE32(src, t) {
				// Found a 4 match...
				l = e.matchLenLimited(int(s+4), int(t+4), src) + 4

				// Look up next long candidate (at nextS)
				lCandidate = e.bTable[nextHashL]

				// Store the next match
				e.table[nextHashS] = f27TableEntry{offset: nextS + e.cur}
				eLong := &e.bTable[nextHashL]
				eLong.cur, eLong.prev = f27TableEntry{offset: nextS + e.cur}, eLong.cur

				// Check repeat at s + repOff
				const repOff = 1
				t2 := s - repeat + repOff
				if f27LoadLE32(src, t2) == uint32(cv>>(8*repOff)) {
					ml := e.matchLenLimited(int(s+4+repOff), int(t2+4), src) + 4
					if ml > l {
						t = t2
						l = ml
						s += repOff
						// Not worth checking more.
						break
					}
				}

				// If the next long is a candidate, use that...
				t2 = lCandidate.cur.offset - e.cur
				if nextS-t2 < f27MaxMatchOffset {
					if f27LoadLE32(src, t2) == uint32(next) {
						ml := e.matchLenLimited(int(nextS+4), int(t2+4), src) + 4
						if ml > l {
							t = t2
							s = nextS
							l = ml
							// This is ok, but check previous as well.
						}
					}
					// If the previous long is a candidate, use that...
					t2 = lCandidate.prev.offset - e.cur
					if nextS-t2 < f27MaxMatchOffset && f27LoadLE32(src, t2) == uint32(next) {
						ml := e.matchLenLimited(int(nextS+4), int(t2+4), src) + 4
						if ml > l {
							t = t2
							s = nextS
							l = ml
							break
						}
					}
				}
				break
			}
			cv = next
		}

		// Extend the 4-byte match as long as possible.
		if l == 0 {
			l = e.matchLenLong(int(s+4), int(t+4), src) + 4
		} else if l == f27MaxMatchLength {
			l += e.matchLenLong(int(s+l), int(t+l), src)
		}

		// Try to locate a better match by checking the end-of-match...
		if sAt := s + l; sAt < sLimit {
			// Allow some bytes at the beginning to mismatch.
			// Sweet spot is 2/3 bytes depending on input.
			// 3 is only a little better when it is but sometimes a lot worse.
			// The skipped bytes are tested in extend backwards,
			// and still picked up as part of the match if they do.
			const skipBeginning = 2
			eLong := &e.bTable[f27HashLen(f27LoadLE64(src, sAt), f27TableBits, f27HashLongBytes)]
			// Test current
			t2 := eLong.cur.offset - e.cur - l + skipBeginning
			s2 := s + skipBeginning
			off := s2 - t2
			if off < f27MaxMatchOffset {
				if off > 0 && t2 >= 0 {
					if l2 := e.matchLenLong(int(s2), int(t2), src); l2 > l {
						t = t2
						l = l2
						s = s2
					}
				}
				// Test previous entry:
				t2 = eLong.prev.offset - e.cur - l + skipBeginning
				off := s2 - t2
				if off > 0 && off < f27MaxMatchOffset && t2 >= 0 {
					if l2 := e.matchLenLong(int(s2), int(t2), src); l2 > l {
						t = t2
						l = l2
						s = s2
					}
				}
			}
		}

		// Extend backwards
		for t > 0 && s > nextEmit && src[t-1] == src[s-1] {
			s--
			t--
			l++
		}
		if nextEmit < s {
			for _, v := range src[nextEmit:s] {
				dst.tokens[dst.n] = f27Token(v)
				dst.litHist[v]++
				dst.n++
			}
		}

		dst.AddMatchLong(l, uint32(s-t-f27BaseMatchOffset))
		repeat = s - t
		s += l
		nextEmit = s
		if nextS >= s {
			s = nextS + 1
		}

		if s >= sLimit {
			// Index after match end.
			for i := nextS + 1; i < int32(len(src))-8; i += 2 {
				cv := f27LoadLE64(src, i)
				e.table[f27HashLen(cv, f27TableBits, hashShortBytes)] = f27TableEntry{offset: i + e.cur}
				eLong := &e.bTable[f27HashLen(cv, f27TableBits, f27HashLongBytes)]
				eLong.cur, eLong.prev = f27TableEntry{offset: i + e.cur}, eLong.cur
			}
			goto emitRemainder
		}

		// Store every long hash in-between and every second short.
		for i := nextS + 1; i < s-1; i += 2 {
			cv := f27LoadLE64(src, i)
			t := f27TableEntry{offset: i + e.cur}
			t2 := f27TableEntry{offset: t.offset + 1}
			eLong := &e.bTable[f27HashLen(cv, f27TableBits, f27HashLongBytes)]
			eLong2 := &e.bTable[f27HashLen(cv>>8, f27TableBits, f27HashLongBytes)]
			e.table[f27HashLen(cv, f27TableBits, hashShortBytes)] = t
			eLong.cur, eLong.prev = t, eLong.cur
			eLong2.cur, eLong2.prev = t2, eLong2.cur
		}
		cv = f27LoadLE64(src, s)
	}

emitRemainder:
	if int(nextEmit) < len(src) {
		// If nothing was added, don't encode literals.
		if dst.n == 0 {
			return
		}

		f27EmitLiterals(dst, src[nextEmit:])
	}
}
