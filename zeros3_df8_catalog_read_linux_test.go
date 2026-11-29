//go:build linux

package main

import (
	"bytes"
	"crypto/sha256"
	"math"
	"testing"
)

func df8DecodeTokens(raw []byte, count int, mask uint64) ([]repDFToken, error) {
	if count < 1 || count > len(raw) || count > 1<<20 {
		return nil, errDeflateTranslate
	}
	r := repWireReader{b: raw}
	out := make([]repDFToken, 0, count)
	for range count {
		t := repDFToken(r.uv(mask))
		sym := t.Sym()
		if r.err != nil || sym == 256 || sym > 285 || sym < 256 && uint32(t) != uint32(sym) {
			return nil, errDeflateTranslate
		}
		if sym >= 257 {
			dc := t.DistCode()
			if dc > 29 || t.LenExtra() >= 1<<repDFlenExtra[sym-257] || t.DistExtra() >= 1<<repDFdistExtr[dc] {
				return nil, errDeflateTranslate
			}
		}
		out = append(out, t)
	}
	if r.pos != len(raw) {
		return nil, errDeflateTranslate
	}
	return out, nil
}

type df8Replay struct {
	directory df8Directory
	fetch     func([32]byte) ([]byte, error)
	cache     map[int][]byte
	work      df8ReadWork
}

func (r *df8Replay) definition(id uint32) ([]byte, error) {
	loc, ok := r.directory.Locators[id]
	if !ok || loc.Page < 0 || loc.Page >= len(r.directory.Pages) || loc.Start < 0 || loc.Size < 2 {
		return nil, errDeflateTranslate
	}
	part := r.cache[loc.Page]
	if part == nil {
		var err error
		part, err = r.fetch(r.directory.Pages[loc.Page])
		if err != nil {
			return nil, err
		}
		if len(part) > 32<<10 || sha256.Sum256(part) != r.directory.Pages[loc.Page] {
			return nil, errDeflateTranslate
		}
		r.cache[loc.Page] = part
		r.work.definitionBytes += len(part)
	}
	if loc.Start > len(part) || loc.Size > len(part)-loc.Start {
		return nil, errDeflateTranslate
	}
	return part[loc.Start : loc.Start+loc.Size], nil
}

func df8Private(c *repWireReader) []byte {
	n := c.uv(uint64(len(c.b) - c.pos))
	return c.take(int(n))
}

func (r *df8Replay) expand(id uint32, program *repWireReader, remaining, depth int, write func(repDFToken) error) (int, error) {
	if id == 0 || remaining < 1 || depth > 2 {
		return 0, errDeflateTranslate
	}
	raw, err := r.definition(id)
	if err != nil {
		return 0, err
	}
	c := repWireReader{b: raw[1:]}
	count := int(c.uv(uint64(remaining)))
	if c.err != nil || count < 1 {
		return 0, errDeflateTranslate
	}
	r.work.maxDepth = max(r.work.maxDepth, depth)
	if raw[0] == df8RecordRule {
		r.work.rules++
		covered := 0
		for c.pos < len(c.b) {
			child := uint32(c.uv(uint64(id - 1)))
			if c.err != nil || child == 0 {
				return 0, errDeflateTranslate
			}
			terms, err := r.expand(child, program, count-covered, depth+1, write)
			if err != nil {
				return 0, err
			}
			covered += terms
		}
		if covered != count {
			return 0, errDeflateTranslate
		}
		return count, nil
	}

	kind := raw[0]
	var bound uint64
	switch kind {
	case df8RecordExact:
		bound = math.MaxUint32
	case df8RecordShape:
		bound = df8ShapeMask
	default:
		return 0, errDeflateTranslate
	}
	terms, err := df8DecodeTokens(c.b[c.pos:], count, bound)
	if err != nil {
		return 0, err
	}
	local := df8Private(program)
	if program.err != nil {
		return 0, errDeflateTranslate
	}
	switch {
	case kind == df8RecordShape:
		d := repWireReader{b: local}
		for i, term := range terms {
			if term.IsLiteral() {
				continue
			}
			dist := d.uv(32768)
			if d.err != nil || dist == 0 {
				return 0, errDeflateTranslate
			}
			terms[i] = translateMatchAtDistance(term, int(dist))
		}
		if d.pos != len(local) {
			return 0, errDeflateTranslate
		}
	case len(local) > 0:
		distances, err := df8RestoreDistances(df8Distances(terms), local)
		if err != nil {
			return 0, err
		}
		at := 0
		for i, term := range terms {
			if !term.IsLiteral() {
				terms[i] = translateMatchAtDistance(term, int(distances[at]))
				at++
			}
		}
	}
	for _, term := range terms {
		if err := write(term); err != nil {
			return 0, err
		}
	}
	return count, nil
}

func (r *df8Replay) frame(frame translateFrame) ([]byte, error) {
	program, err := r.fetch(frame.Program)
	if err != nil {
		return nil, err
	}
	r.work.programBytes += len(program)
	if frame.Raw {
		return translateReplayFrameMode(program, frame, nil, nil, 0)
	}
	block, err := translateHeader(frame.Header)
	if err != nil {
		return nil, err
	}
	var out bytes.Buffer
	w := repDFNewStreamWriterAt(&out, int64(frame.Start%8))
	if err := w.Begin(&block); err != nil {
		return nil, err
	}
	remaining := frame.Header.NTokens
	if remaining < 1 || remaining > 1<<20 {
		return nil, errDeflateTranslate
	}
	write := func(t repDFToken) error {
		if err := translateWriteToken(w, t); err != nil {
			return err
		}
		if w.BitPos() > int64(frame.Start%8+frame.End-frame.Start) {
			return errDeflateTranslate
		}
		return nil
	}
	c := repWireReader{b: program}
	for remaining > 0 {
		id := uint32(c.uv(math.MaxUint32))
		if c.err != nil {
			return nil, errDeflateTranslate
		}
		if id == 0 {
			form := c.uv(uint64(remaining*2 + 1))
			n := int(form >> 1)
			if c.err != nil || n == 0 {
				return nil, errDeflateTranslate
			}
			if form&1 != 0 {
				width := int(c.uv(uint64(frame.End - frame.Start)))
				data := df8Private(&c)
				if c.err != nil || width < 1 || len(data) != (width+7)/8 ||
					width%8 != 0 && data[len(data)-1]>>uint(width%8) != 0 {
					return nil, errDeflateTranslate
				}
				src := repDFbitReader{data: data}
				for bitsLeft := width; bitsLeft > 0; {
					take := min(24, bitsLeft)
					v, err := src.bits(uint(take))
					if err != nil {
						return nil, err
					}
					w.bw.put(v, uint(take))
					bitsLeft -= take
				}
				if w.bw.err != nil || w.BitPos() > int64(frame.Start%8+frame.End-frame.Start) {
					return nil, errDeflateTranslate
				}
			} else {
				run, err := df8DecodeTokens(df8Private(&c), n, math.MaxUint32)
				if c.err != nil || err != nil {
					return nil, errDeflateTranslate
				}
				for _, term := range run {
					if err := write(term); err != nil {
						return nil, err
					}
				}
			}
			remaining -= n
			continue
		}
		n, err := r.expand(id, &c, remaining, 0, write)
		if err != nil {
			return nil, err
		}
		remaining -= n
	}
	if c.pos != len(c.b) {
		return nil, errDeflateTranslate
	}
	if err := w.End(); err != nil {
		return nil, err
	}
	if w.BitPos() != int64(frame.Start%8+frame.End-frame.Start) {
		return nil, errDeflateTranslate
	}
	if err := w.Finish(0, uint8((8-frame.End%8)%8)); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

type df8ReadWork struct {
	frames, pages, rules, maxDepth int
	definitionBytes, programBytes  int
}

func df8ReplayCatalog(d df8Directory, fetch func([32]byte) ([]byte, error)) ([]byte, error) {
	if len(d.Frames) < 1 {
		return nil, errDeflateTranslate
	}
	last := d.Frames[len(d.Frames)-1].End
	full := len(d.Header) + len(d.End) + (last+int(d.Padding))/8
	out, _, err := df8ReplayCatalogRange(d, 0, full, fetch)
	if err == nil && sha256.Sum256(out) != d.WireSHA {
		err = errDeflateTranslate
	}
	return out, err
}

func df8ReplayCatalogRange(d df8Directory, start, n int, fetch func([32]byte) ([]byte, error)) ([]byte, df8ReadWork, error) {
	var work df8ReadWork
	if len(d.Frames) < 1 || len(d.Frames) > 4096 || len(d.End) != 8 || d.Padding > 7 || d.Tail >= 1<<d.Padding {
		return nil, work, errDeflateTranslate
	}
	bits := d.Frames[len(d.Frames)-1].End
	if bits < 1 || bits > bitPatchMaxObject*8 || (bits+int(d.Padding))%8 != 0 {
		return nil, work, errDeflateTranslate
	}
	deflateLen := (bits + int(d.Padding)) / 8
	full := len(d.Header) + deflateLen + len(d.End)
	if full > bitPatchMaxObject || start < 0 || n < 0 || start > full || n > full-start {
		return nil, work, errDeflateTranslate
	}
	out := make([]byte, n)
	place := func(pos int, data []byte, merge bool) {
		lo, hi := max(start, pos), min(start+n, pos+len(data))
		if lo >= hi {
			return
		}
		if !merge {
			copy(out[lo-start:hi-start], data[lo-pos:hi-pos])
			return
		}
		for j := lo; j < hi; j++ {
			out[j-start] |= data[j-pos]
		}
	}
	place(0, d.Header, false)
	place(len(d.Header)+deflateLen, d.End, false)
	rep := &df8Replay{directory: d, fetch: fetch, cache: make(map[int][]byte)}
	previous := 0
	for _, f := range d.Frames {
		if f.Start != previous || f.End <= f.Start || f.End > bits || f.End-f.Start > translateMaxFrameBits {
			return nil, work, errDeflateTranslate
		}
		previous = f.End
		from, to := len(d.Header)+f.Start/8, len(d.Header)+(f.End+7)/8
		if to <= start || from >= start+n {
			continue
		}
		work.frames++
		output, err := rep.frame(f)
		if err != nil {
			return nil, work, err
		}
		if sha256.Sum256(output) != f.Sum || len(output) != (f.End+7)/8-f.Start/8 {
			return nil, work, errDeflateTranslate
		}
		place(from, output, true)
	}
	work.pages = len(rep.cache)
	work.rules, work.maxDepth = rep.work.rules, rep.work.maxDepth
	work.definitionBytes, work.programBytes = rep.work.definitionBytes, rep.work.programBytes
	if d.Padding != 0 {
		place(len(d.Header)+deflateLen-1, []byte{d.Tail << (bits % 8)}, true)
	}
	return out, work, nil
}

func TestDF8CatalogRejectsMalformedRecords(t *testing.T) {
	failures := [][]byte{{0x80, 0}, {0x80}, {0xff, 0xff, 0xff, 0xff, 0xff}, {0x80, 0x02}, {0x9e, 0x02}}
	for _, wire := range failures {
		if _, err := df8DecodeTokens(wire, 1, math.MaxUint32); err == nil {
			t.Fatalf("accepted malformed token %x", wire)
		}
	}
	for _, raw := range [][]byte{
		{df8RecordRule, 1, 1}, // cycle
		{df8RecordRule, 1, 0}, // missing child
		{df8RecordRule, 2},    // missing expansion
		{df8RecordShape, 1, 0x80, 0},
	} {
		sum := sha256.Sum256(raw)
		r := df8Replay{
			directory: df8Directory{Pages: [][32]byte{sum}, Locators: map[uint32]df8Locator{1: {Page: 0, Start: 0, Size: len(raw)}}},
			fetch:     func([32]byte) ([]byte, error) { return raw, nil },
			cache:     make(map[int][]byte),
		}
		packet := repWireReader{}
		if _, err := r.expand(1, &packet, 3, 0, func(repDFToken) error { return nil }); err == nil {
			t.Fatalf("accepted malformed definition %x", raw)
		}
	}
}
