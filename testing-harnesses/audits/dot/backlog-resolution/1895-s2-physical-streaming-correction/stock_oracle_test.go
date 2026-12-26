package main

import (
	"encoding/binary"
	"fmt"
)

func lr57Aligned(a, z []repSNCmd) []bool {
	flags := make([]bool, len(a))
	var pos, other, j uint64
	for i, c := range a {
		for j < uint64(len(z)) && other < pos {
			other += uint64(z[j].Len)
			j++
		}
		flags[i] = j < uint64(len(z)) && other == pos && z[j] == c
		pos += uint64(c.Len)
	}
	return flags
}
func lr57CorrectEncode(real, guess []repSNCmd, id uint8) ([]byte, int) {
	f := lr57Aligned(real, guess)
	p := []byte{id}
	p = binary.AppendUvarint(p, uint64(len(real)))
	matched := 0
	for i := 0; i < len(real); {
		j := i + 1
		for j < len(real) && f[j] == f[i] {
			j++
		}
		n := uint64(j-i) << 1
		if f[i] {
			n++
			matched += j - i
		}
		p = binary.AppendUvarint(p, n)
		if !f[i] {
			x := repSNMarshal(real[i:j])
			p = binary.AppendUvarint(p, uint64(len(x)))
			p = append(p, x...)
		}
		i = j
	}
	return p, matched
}
func lr57CorrectDecode(p []byte, guess []repSNCmd, total int) ([]repSNCmd, error) {
	return lr57CorrectDecodeMode(p, guess, total, false)
}
func lr57CorrectDecodeMode(p []byte, guess []repSNCmd, total int, direct bool) ([]repSNCmd, error) {
	e := fmt.Errorf("invalid LR57 correction")
	if len(p) == 0 {
		return nil, e
	}
	p = p[1:]
	n, k := binary.Uvarint(p)
	if k <= 0 || n > 1<<22 || n > uint64(total) {
		return nil, e
	}
	p = p[k:]
	cs := make([]repSNCmd, 0, n)
	var pos, other, j uint64
	for len(p) > 0 && uint64(len(cs)) < n {
		h, z := binary.Uvarint(p)
		if z <= 0 || h>>1 == 0 || h>>1 > n-uint64(len(cs)) {
			return nil, e
		}
		p = p[z:]
		if h&1 == 1 {
			for i := uint64(0); i < h>>1; i++ {
				for j < uint64(len(guess)) && other < pos {
					other += uint64(guess[j].Len)
					j++
				}
				if j >= uint64(len(guess)) || other != pos {
					return nil, e
				}
				c := guess[j]
				cs = append(cs, c)
				pos += uint64(c.Len)
			}
		} else {
			m, w := binary.Uvarint(p)
			if w <= 0 || m > uint64(len(p)-w) {
				return nil, e
			}
			p = p[w:]
			q := p[:m]
			raw := q
			p = p[m:]
			if direct {
				x, add, err := lr57AppendChecked(cs, raw, h>>1, uint64(total)-pos)
				if err != nil {
					return nil, err
				}
				cs = x
				pos += add
				continue
			}
			// Sum the canonical command spans before the strict native parser.
			var sum uint64
			for len(q) > 0 {
				l, k := binary.Uvarint(q)
				if k <= 0 || l>>3 == 0 {
					return nil, e
				}
				q = q[k:]
				sum += l >> 3
				code := l & 7
				if sum > uint64(total)-pos {
					return nil, e
				}
				if code >= 1 && code <= 3 {
					_, k = binary.Uvarint(q)
					if k <= 0 {
						return nil, e
					}
					q = q[k:]
				}
			}
			a, err := repSNUnmarshal(raw, int64(sum), repSNLimits{})
			if err != nil || uint64(len(a)) != h>>1 {
				return nil, e
			}
			cs = append(cs, a...)
			pos += sum
		}
	}
	if len(p) != 0 || uint64(len(cs)) != n || pos != uint64(total) {
		return nil, e
	}
	return cs, nil
}
func lr57CommandsOnly(src []byte, lim repSNLimits) (cmds []repSNCmd, err error) {
	lim = lim.norm()
	ulen, n := binary.Uvarint(src)
	if n <= 0 || n > 5 || ulen > 1<<32-1 {
		return nil, repSNcorrupt("length prefix")
	}
	if n != repSNuvLen(ulen) {
		return nil, fmt.Errorf("%w: length prefix is not minimal", repSNErrNoncanon)
	}
	if int64(ulen) > lim.MaxDecoded {
		return nil, fmt.Errorf("%w: declared length %d", repSNErrLimit, ulen)
	}
	// every input byte can produce at most 64 output bytes (a 2-byte copy1 yields 11, a
	// 3-byte copy2 yields 64): this rejects absurd declared lengths before allocating.
	if ulen > uint64(len(src)-n)*64 {
		return nil, repSNcorrupt("declared length %d cannot come from %d input bytes", ulen, len(src)-n)
	}
	out := 0
	s := n
	for s < len(src) {
		if len(cmds) >= lim.MaxCommands {
			return nil, fmt.Errorf("%w: commands", repSNErrLimit)
		}
		tag := src[s]
		s++
		var c repSNCmd
		switch tag & 3 {
		case 0:
			ln := uint32(tag >> 2)
			form := uint8(0)
			if ln >= 60 {
				form = uint8(ln - 59)
				if s+int(form) > len(src) {
					return nil, repSNcorrupt("truncated literal length")
				}
				ln = 0
				for i := 0; i < int(form); i++ {
					ln |= uint32(src[s+i]) << (8 * i)
				}
				s += int(form)
			}
			if ln == 1<<32-1 {
				return nil, repSNcorrupt("literal length overflow")
			}
			ln++
			if uint64(ln) > uint64(len(src)-s) {
				return nil, repSNcorrupt("literal of %d bytes with %d input left", ln, len(src)-s)
			}
			if uint64(out)+uint64(ln) > ulen {
				return nil, repSNcorrupt("literal overruns the declared length")
			}
			out += int(ln)
			s += int(ln)
			c = repSNCmd{Kind: repSNLiteral, Form: form, Len: ln}
		case 1:
			if s >= len(src) {
				return nil, repSNcorrupt("truncated copy1")
			}
			c = repSNCmd{Kind: repSNCopy1, Len: 4 + uint32(tag>>2)&7, Off: uint32(tag>>5)<<8 | uint32(src[s])}
			s++
		case 2:
			if s+2 > len(src) {
				return nil, repSNcorrupt("truncated copy2")
			}
			c = repSNCmd{Kind: repSNCopy2, Len: 1 + uint32(tag>>2), Off: uint32(binary.LittleEndian.Uint16(src[s:]))}
			s += 2
		default:
			if s+4 > len(src) {
				return nil, repSNcorrupt("truncated copy4")
			}
			c = repSNCmd{Kind: repSNCopy4, Len: 1 + uint32(tag>>2), Off: binary.LittleEndian.Uint32(src[s:])}
			s += 4
		}
		if c.Kind != repSNLiteral {
			if c.Off == 0 || uint64(c.Off) > uint64(out) {
				return nil, repSNcorrupt("copy offset %d with %d bytes produced", c.Off, out)
			}
			if uint64(out)+uint64(c.Len) > ulen {
				return nil, repSNcorrupt("copy overruns the declared length")
			}
			out += int(c.Len)
		}
		cmds = append(cmds, c)
	}
	if uint64(out) != ulen {
		return nil, repSNcorrupt("decoded %d bytes, declared %d", out, ulen)
	}
	return cmds, nil
}

// lr57AppendChecked parses an explicit correction run directly into the
// already-owned command slice. It preserves the original complete-token
// checks without making a temporary slice for each alternating run.
func lr57AppendChecked(dst []repSNCmd, b []byte, count, budget uint64) ([]repSNCmd, uint64, error) {
	var used uint64
	for i := uint64(0); i < count; i++ {
		h, n := binary.Uvarint(b)
		if n <= 0 || n != repSNuvLen(h) {
			return nil, 0, repSNErrRecipe
		}
		b = b[n:]
		code := uint8(h & 7)
		l := h >> 3
		if l == 0 || l > 1<<32-1 || l > budget-used {
			return nil, 0, repSNErrRecipe
		}
		c := repSNCmd{Len: uint32(l)}
		switch {
		case code == 0:
			c.Kind, c.Form = repSNLiteral, repSNminForm(c.Len)
		case code <= 3:
			c.Kind = code
		default:
			c.Kind, c.Form = repSNLiteral, code-3
			if c.Form <= repSNminForm(c.Len) {
				return nil, 0, repSNErrRecipe
			}
		}
		if c.Kind != repSNLiteral {
			o, n := binary.Uvarint(b)
			if n <= 0 || n != repSNuvLen(o) || o == 0 || o > 1<<32-1 {
				return nil, 0, repSNErrRecipe
			}
			b = b[n:]
			c.Off = uint32(o)
			if e := repSNcheckCopyForm(c); e != nil {
				return nil, 0, e
			}
		}
		dst = append(dst, c)
		used += l
	}
	if len(b) != 0 {
		return nil, 0, repSNErrRecipe
	}
	return dst, used, nil
}
func tokenCPP1895(src []byte, top uint, hf func(u, mask uint32) uint32, emit func(repSNCmd)) {
	n := len(src)
	if n == 0 {
		return
	}
	if n < 15 {
		tokenLiteral1895(emit, len(src))
		return
	}
	tableSize := 256
	for tableSize < 1<<top && tableSize < n {
		tableSize *= 2
	}
	mask := uint32(tableSize - 1)
	sc := repSNscratchPool.Get().(*repSNscratch) // DF113: the table and padded copy are reused, not reallocated per fragment
	defer repSNscratchPool.Put(sc)
	if cap(sc.table) < tableSize {
		sc.table = make([]uint16, tableSize)
	}
	table := sc.table[:tableSize]
	clear(table)
	sc.buf = append(append(sc.buf[:0], src...), make([]byte, 16)...) // loads may run 15 bytes past ip_limit
	buf := sc.buf
	ipLimit := n - 15
	ip, nextEmit := 0, 0
	preload := repSNload32(buf, 1)
	for {
		nextEmit = ip
		ip++
		data := repSNload64(buf, ip)
		skip := uint32(32)
		cand := 0
		found := false
		if ipLimit-ip >= 16 {
			delta := ip
		scan:
			for j := 0; j < 4; j++ {
				for k := 0; k < 4; k++ {
					i := 4*j + k
					dword := uint32(data)
					if i == 0 {
						dword = preload
					}
					h := hf(dword, mask)
					cand = int(table[h])
					table[h] = uint16(delta + i)
					if repSNload32(buf, cand) == dword {
						tokenLiteral1895(emit, ip+i-nextEmit)
						ip += i
						found = true
						break scan
					}
					data >>= 8
				}
				data = repSNload64(buf, ip+4*j+4)
			}
			if !found {
				ip += 16
				skip += 16
			}
		}
		if !found {
			for {
				data = repSNload64(buf, ip)
				h := hf(uint32(data), mask)
				step := skip >> 5
				skip += step
				nextIP := ip + int(step)
				if nextIP > ipLimit {
					ip = nextEmit
					goto remainder
				}
				cand = int(table[h])
				table[h] = uint16(ip)
				if uint32(data) == repSNload32(buf, cand) {
					break
				}
				ip = nextIP
			}
			tokenLiteral1895(emit, ip-nextEmit)
		}
		for {
			base := ip
			l := 4
			for ip+l < n && src[cand+l] == src[ip+l] {
				l++
			}
			ip += l
			tokenCopy1895(emit, base-cand, l)
			if ip >= ipLimit {
				goto remainder
			}
			data = repSNload64(buf, ip)
			table[hf(repSNload32(buf, ip-1), mask)] = uint16(ip - 1)
			h := hf(uint32(data), mask)
			cand = int(table[h])
			table[h] = uint16(ip)
			if uint32(data) != repSNload32(buf, cand) {
				break
			}
		}
		preload = uint32(data >> 8)
	}
remainder:
	if ip < n {
		tokenLiteral1895(emit, len(src)-ip)
	}
	return
}

func tokenLiteral1895(emit func(repSNCmd), n int) {
	emit(repSNCmd{Kind: repSNLiteral, Form: repSNminForm(uint32(n)), Len: uint32(n)})
}
func tokenCopy1895(emit func(repSNCmd), offset, n int) {
	for n >= 68 {
		emit(repSNCmd{Kind: repSNCopy2, Len: 64, Off: uint32(offset)})
		n -= 64
	}
	if n > 64 {
		emit(repSNCmd{Kind: repSNCopy2, Len: 60, Off: uint32(offset)})
		n -= 60
	}
	kind := repSNCopy1
	if n >= 12 || offset >= 2048 {
		kind = repSNCopy2
	}
	emit(repSNCmd{Kind: kind, Len: uint32(n), Off: uint32(offset)})
}

// Decoder consumes ordinary LR57 research correction runs as the exact
// predictor traverses decoded-byte frontiers; no guessed command vector.
func streamCorrection1895(p, body []byte) ([]repSNCmd, error) {
	bad := fmt.Errorf("invalid correction reference")
	total := uint64(len(body))
	if len(p) == 0 || p[0] != 4 {
		return nil, bad
	}
	p = p[1:]
	n, k := binary.Uvarint(p)
	if k <= 0 || n > 1<<22 || n > total {
		return nil, bad
	}
	p = p[k:]
	out := make([]repSNCmd, 0, n)
	var pos, guessPos, remaining uint64
	var err error
	load := func() {
		for err == nil && remaining == 0 && uint64(len(out)) < n {
			h, z := binary.Uvarint(p)
			if z <= 0 || h>>1 == 0 || h>>1 > n-uint64(len(out)) {
				err = bad
				return
			}
			p = p[z:]
			if h&1 != 0 {
				remaining = h >> 1
				return
			}
			m, w := binary.Uvarint(p)
			if w <= 0 || m > uint64(len(p)-w) {
				err = bad
				return
			}
			p = p[w:]
			var add uint64
			out, add, err = lr57AppendChecked(out, p[:m], h>>1, total-pos)
			if err != nil {
				return
			}
			pos += add
			p = p[m:]
		}
	}
	load()
	emit := func(c repSNCmd) {
		at := guessPos
		guessPos += uint64(c.Len)
		if err != nil || remaining == 0 {
			return
		}
		if at < pos {
			return
		}
		if at != pos || uint64(c.Len) > total-pos {
			err = bad
			return
		}
		out = append(out, c)
		pos += uint64(c.Len)
		remaining--
		if remaining == 0 {
			load()
		}
	}
	for off := 0; off < len(body) && err == nil && remaining > 0; off += repSNMaxPredict {
		end := min(len(body), off+repSNMaxPredict)
		tokenCPP1895(body[off:end], 15, func(u, mask uint32) uint32 { return repSNhashMask(u, mask, 15) }, emit)
	}
	if err != nil {
		return nil, err
	}
	if remaining != 0 || uint64(len(out)) != n || pos != total || len(p) != 0 {
		return nil, bad
	}
	return out, nil
}
