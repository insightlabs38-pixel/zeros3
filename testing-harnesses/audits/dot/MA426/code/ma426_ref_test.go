package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"math"
	"sort"
)

func ma426OldReplay(data []byte, f translateFrame, tables []translateSourceBlock, load func(int, int) ([]byte, error), mode byte) ([]byte, error) {
	if f.Start < 0 || f.End <= f.Start || f.End-f.Start > translateMaxFrameBits || len(data) > translateMaxFramePacket {
		return nil, errDeflateTranslate
	}
	if f.Raw {
		if len(data) != (f.End+7)/8-f.Start/8 || data[0]&byte((1<<(f.Start%8))-1) != 0 ||
			f.End%8 != 0 && data[len(data)-1]&^byte((1<<(f.End%8))-1) != 0 {
			return nil, errDeflateTranslate
		}
		return data, nil
	}
	relative := false
	if mode == translateRelativeMode {
		if len(data) < 2 || data[0] > 1 {
			return nil, errDeflateTranslate
		}
		relative = data[0] == 1
		data = data[1:]
	}
	var out bytes.Buffer
	start := f.Start % 8
	w := repDFNewStreamWriterAt(&out, int64(start))
	b, metaErr := translateHeader(f.Header)
	if metaErr != nil {
		return nil, metaErr
	}
	if err := w.Begin(&b); err != nil {
		return nil, err
	}
	c := repWireReader{b: data}
	tokens := f.Header.NTokens
	if tokens < 1 || tokens > 1<<20 {
		return nil, errDeflateTranslate
	}
	type tablePair struct{ l, d *repDFdecoder }
	cached := map[int]tablePair{}
	emit := func(t repDFToken) error {
		sym := t.Sym()
		if sym == 256 || sym > 285 || sym < 256 && uint32(t) != uint32(sym) {
			return errDeflateTranslate
		}
		if sym >= 257 {
			dc := t.DistCode()
			if dc > 29 || t.LenExtra() >= 1<<repDFlenExtra[sym-257] || t.DistExtra() >= 1<<repDFdistExtr[dc] {
				return errDeflateTranslate
			}
		}
		if err := translateWriteToken(w, t); err != nil {
			return err
		}
		if w.BitPos() > int64(start+f.End-f.Start) {
			return errDeflateTranslate
		}
		return nil
	}
	for tokens > 0 {
		val := int(c.uv(uint64(tokens*2 + 1)))
		count := val >> 1
		if c.err != nil || count < 1 || count > tokens {
			return nil, errDeflateTranslate
		}
		tokens -= count
		if val&1 == 0 {
			for range count {
				token := c.uv(math.MaxUint32)
				if c.err != nil {
					return nil, errDeflateTranslate
				}
				if err := emit(repDFToken(token)); err != nil {
					return nil, err
				}
			}
			continue
		}
		if len(tables) == 0 {
			return nil, errDeflateTranslate
		}
		index := int(c.uv(uint64(len(tables) - 1)))
		offset := int(c.uv(bitPatchMaxObject * 8))
		bits := int(c.uv(4 << 20))
		if c.err != nil || bits < 1 {
			return nil, errDeflateTranslate
		}
		pair, ok := cached[index]
		if !ok {
			table := tables[index]
			l, litOK := repDFbuildDecoder(table.Lit)
			d, distOK := repDFbuildDecoder(table.Dist)
			if !litOK || !distOK {
				return nil, errDeflateTranslate
			}
			pair = tablePair{l, d}
			cached[index] = pair
		}
		lo, hi := offset/8, (offset+bits+7)/8
		raw, err := load(lo, hi-lo)
		if err != nil {
			return nil, err
		}
		r := repDFbitReader{data: raw}
		if _, err := r.bits(uint(offset % 8)); err != nil {
			return nil, err
		}
		var events, next, priorDelta int
		if relative {
			events = int(c.uv(uint64(count)))
			if events > 0 {
				next = int(c.uv(uint64(count - events)))
			}
			if c.err != nil {
				return nil, errDeflateTranslate
			}
		}
		for i := range count {
			token, err := translateNext(&r, pair.l, pair.d)
			if err != nil {
				return nil, err
			}
			if relative {
				if events > 0 && i == next {
					v := c.uv(4 * 32767)
					priorDelta += int(v>>1) ^ -int(v&1)
					if c.err != nil || token.IsLiteral() || priorDelta == 0 {
						return nil, errDeflateTranslate
					}
					distance := token.Distance() + priorDelta
					if distance < 1 || distance > 32768 {
						return nil, errDeflateTranslate
					}
					token = translateMatchAtDistance(token, distance)
					events--
					if events > 0 {
						next += 1 + int(c.uv(uint64(count-1-i-events)))
						if c.err != nil {
							return nil, errDeflateTranslate
						}
					}
				}
			} else if mode != 0 {
				delta := c.uv((1 << 18) - 1)
				if c.err != nil {
					return nil, errDeflateTranslate
				}
				token ^= repDFToken(delta << 14)
			}
			if err := emit(token); err != nil {
				return nil, err
			}
		}
		if r.bitPos() != int64(offset%8+bits) {
			return nil, errDeflateTranslate
		}
	}
	if c.pos != len(c.b) {
		return nil, errDeflateTranslate
	}
	if err := w.End(); err != nil {
		return nil, err
	}
	if w.BitPos() != int64(start+f.End-f.Start) {
		return nil, errDeflateTranslate
	}
	if err := w.Finish(0, uint8((8-(f.End%8))%8)); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

func (p *deflateTranslatePlan) ma426OldRead(ctx context.Context, start, length, wireSize int, fetch func([32]byte) ([]byte, error)) ([]byte, int64, error) {
	m, baseOffset := &p.index, p.baseOffset
	if start < 0 || length < 0 || start > m.Size || length > m.Size-start {
		return nil, 0, errDeflateTranslate
	}
	out := make([]byte, length)
	offsetBytes := func(pos int, bs []byte, combine bool) {
		lo, hi := max(pos, start), min(pos+len(bs), start+length)
		if lo >= hi {
			return
		}
		if combine {
			for i := lo; i < hi; i++ {
				out[i-start] |= bs[i-pos]
			}
		} else {
			copy(out[lo-start:hi-start], bs[lo-pos:hi-pos])
		}
	}
	offsetBytes(0, m.Header, false)
	offsetBytes(m.HeaderLen+m.DeflateLen, m.Trailer, false)
	cache := map[int][]byte{}
	work := int64(wireSize)
	load := func(off, n int) ([]byte, error) {
		if off < 0 || n < 1 || off > m.BaseSize-baseOffset-8 || n > m.BaseSize-baseOffset-8-off {
			return nil, errDeflateTranslate
		}
		open := func(k int) ([]byte, error) {
			if p := cache[k]; p != nil {
				return p, nil
			}
			p, err := fetch(m.Sources[k])
			if err != nil {
				return nil, err
			}
			if len(p) != m.SourceSizes[k] {
				return nil, errDeflateTranslate
			}
			work += int64(len(p))
			cache[k] = p
			return p, nil
		}
		at := off + baseOffset
		first := sort.SearchInts(m.sourceEnds, at+1)
		last := sort.SearchInts(m.sourceEnds, at+n)
		if first == last {
			p, err := open(first)
			if err != nil {
				return nil, err
			}
			x := at - (m.sourceEnds[first] - m.SourceSizes[first])
			return p[x : x+n], nil
		}
		result := make([]byte, 0, n)
		for k := first; k <= last; k++ {
			p, err := open(k)
			if err != nil {
				return nil, err
			}
			origin := m.sourceEnds[k] - m.SourceSizes[k]
			x, y := max(0, at-origin), min(len(p), at+n-origin)
			result = append(result, p[x:y]...)
		}
		return result, nil
	}
	prior := 0
	for _, f := range m.Frames {
		if f.Start != prior || f.End <= f.Start || f.End > m.DeflateLen*8 {
			return nil, work, errDeflateTranslate
		}
		prior = f.End
		from, to := m.HeaderLen+f.Start/8, m.HeaderLen+(f.End+7)/8
		if from >= start+length || to <= start {
			continue
		}
		if ctx != nil && ctx.Err() != nil {
			return nil, work, ctx.Err()
		}
		program, err := fetch(f.Program)
		if err != nil {
			return nil, work, err
		}
		work += int64(len(program))
		output, err := ma426OldReplay(program, f, m.SourceTables, load, p.mode)
		if err != nil {
			return nil, work, err
		}
		if sha256.Sum256(output) != f.Sum {
			return nil, work, errDeflateTranslate
		}
		offsetBytes(from, output, true)
	}
	if prior+int(m.Pad) != m.DeflateLen*8 {
		return nil, work, errDeflateTranslate
	}
	if m.Pad > 0 {
		offsetBytes(m.HeaderLen+m.DeflateLen-1, []byte{m.Tail << uint(prior%8)}, true)
	}
	if start == 0 && length == m.Size && sha256.Sum256(out) != m.Root {
		return nil, work, errDeflateTranslate
	}
	return out, work, nil
}
