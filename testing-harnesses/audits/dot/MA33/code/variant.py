#!/usr/bin/env python3
"""Construct isolated MA33 alternatives from an unchanged DF37 source."""
from pathlib import Path
import hashlib
import sys

source, variant, dest = sys.argv[1:]
data = Path(source).read_bytes()
assert hashlib.sha256(data).hexdigest() == '24a0756aa5f1af7bba90a06d34e568363ca84052a280a5da12542ac1ceabdad1'
s = data.decode()
opts = set(variant.split('+'))
assert opts <= {'stock','ring','contiguous','tables','bulk','leftover','fuse'}
def replace(a,b):
    global s
    assert s.count(a) == 1, a
    s = s.replace(a,b)
def insert_function(fn,next_comment,body):
    global s
    lo=s.index(fn)
    hi=s.index(next_comment,lo+len(fn))
    s=s[:lo]+body+'\n\n'+s[hi:]
if 'ring' in opts:
    insert_function('func (w *repDFWindow) Copy(', '// Port source:', '''func (w *repDFWindow) Copy(d, length int) {
	// Tiny matches are cheaper without constructing copy spans.
	if length < 16 || d <= 0 || d > len(w.buf) {
		n := w.n
		for i := 0; i < length; i++ {
			w.buf[n&w.mask] = w.buf[(n-int64(d))&w.mask]
			n++
		}
		w.n = n
		return
	}
	if d == len(w.buf) {
		// Source and destination occupy exactly the same ring coordinates.
		w.n += int64(length)
		return
	}
	for length > 0 {
		dst := int(w.n & w.mask)
		src := int((w.n - int64(d)) & w.mask)
		n := min(length, len(w.buf)-dst)
		p := w.buf[dst : dst+n]
		// Seed the period from the preceding dictionary. If it wraps,
		// the low source fragment ends at or before dst because its
		// total seed length is at most d. Copy never overwrites it.
		seed := min(d, n)
		k := copy(p[:seed], w.buf[src:])
		if k < seed {
			copy(p[k:seed], w.buf[:seed-k])
		}
		// Bytes just constructed are the same period, even for d == 1.
		for m := seed; m < n; {
			m += copy(p[m:], p[:m])
		}
		length -= n
		w.n += int64(n)
	}
}''')
if 'contiguous' in opts:
    insert_function('func repDFappendMatch(', '// Port source:', '''func repDFappendMatch(plain []byte, d, length int) []byte {
	from := len(plain) - d
	if d >= length {
		return append(plain, plain[from:from+length]...)
	}
	if length < 16 {
		for i := 0; i < length; i++ {
			plain = append(plain, plain[from+i])
		}
		return plain
	}
	start := len(plain)
	// The already-admitted distance and length bound the seed and
	// extension. Doubling the filled prefix preserves LZ overlap.
	plain = slices.Grow(plain, length)
	plain = plain[:start+length]
	out := plain[start:]
	n := copy(out, plain[from:start])
	for n < length {
		n += copy(out[n:], out[:n])
	}
	return plain
}''')
if 'tables' in opts:
    replace('''func repDFbuildDecoder(lens []uint8) (*repDFdecoder, bool) {
	d := &repDFdecoder{}
	n := 0''','''func repDFbuildDecoder(lens []uint8) (*repDFdecoder, bool) {
	d := &repDFdecoder{}
	if !d.build(lens) {
		return nil, false
	}
	return d, true
}

// build reuses only parser-owned table storage. Fixed tables and callers
// that keep a table still obtain independent state via repDFbuildDecoder.
func (d *repDFdecoder) build(lens []uint8) bool {
	sym := d.sym
	*d = repDFdecoder{sym: sym[:0]}
	n := 0''')
    lo=s.index('func (d *repDFdecoder) build(');hi=s.index('\n}\n',lo)
    mid=s[lo:hi].replace('return nil, false','return false').replace('return d, true','return true').replace('d.sym = make([]uint16, n)','d.sym = slices.Grow(d.sym, n)[:n]')
    s=s[:lo]+mid+s[hi:]
    replace('''	tokens int
}

// Port source: zeros3-z3/deflate/parse.go
func (p *repDFparser) run()''','''	tokens int
	dyn    *[3]repDFdecoder // allocated only on the first dynamic block
}

// Port source: zeros3-z3/deflate/parse.go
func (p *repDFparser) run()''')
    replace('''	cl, ok := repDFbuildDecoder(b.CLLens[:])
	if !ok || cl.empty {''','''	if p.dyn == nil {
		p.dyn = new([3]repDFdecoder)
	}
	cl := &p.dyn[0]
	if !cl.build(b.CLLens[:]) || cl.empty {''')
    replace('''	var ok1, ok2 bool
	if lit, ok1 = repDFbuildDecoder(b.LitLens); !ok1 || lit.empty {
		return nil, nil, repDFcorrupt(hs, "invalid literal/length code")
	}
	if dist, ok2 = repDFbuildDecoder(b.DistLens); !ok2 {''','''	lit, dist = &p.dyn[1], &p.dyn[2]
	if !lit.build(b.LitLens) || lit.empty {
		return nil, nil, repDFcorrupt(hs, "invalid literal/length code")
	}
	if !dist.build(b.DistLens) {''')
if 'bulk' in opts:
    replace('''func (b *repDFbitReader) fill() {
	for b.nacc <= 56 {''','''func (b *repDFbitReader) fill() {
	// Only load within the current buffer. Preserve the exact eager
	// refill and unread suffix, including streaming reader call order.
	if b.nacc < 16 && len(b.data)-b.pos >= 8 {
		k := (64 - b.nacc) / 8
		raw := binary.LittleEndian.Uint64(b.data[b.pos:])
		raw &= ^uint64(0) >> (64 - 8*k)
		b.acc |= raw << b.nacc
		b.pos += int(k)
		b.nacc += 8 * k
		return
	}
	for b.nacc <= 56 {''')
if 'leftover' in opts:
    insert_function('func (b *repDFbitReader) leftover(', '// Port source:', '''func (b *repDFbitReader) leftover() []byte {
	n := int(b.nacc / 8)
	m := len(b.data) - b.pos
	if n+m == 0 {
		return nil
	}
	out := make([]byte, n+m)
	for i := range n {
		out[i] = byte(b.acc)
		b.acc >>= 8
		b.nacc -= 8
	}
	copy(out[n:], b.data[b.pos:])
	return out
}''')
if 'fuse' in opts:
    replace('''		bw.put(uint32(le.code[sym]), uint(le.len[sym]))
		if sym < 256 {''','''		if sym >= 257 && repDFFusedMatch(bw, t, sym, le, de) {
			continue
		}
		bw.put(uint32(le.code[sym]), uint(le.len[sym]))
		if sym < 256 {''')
    replace('''	s.bw.put(uint32(le.code[sym]), uint(le.len[sym]))
	if sym >= 256 {''','''	if sym >= 257 && repDFFusedMatch(s.bw, t, sym, le, de) {
		return s.bw.err
	}
	s.bw.put(uint32(le.code[sym]), uint(le.len[sym]))
	if sym >= 256 {''')
    replace('''// Port source: zeros3-z3/deflate/stats.go
// Stats are structural counters''','''// repDFFusedMatch joins the four fields only when there can be no flush
// inside this token. The caller checked the literal/length symbol already;
// invalid or unusual supplied fields fall through to the original path.
func repDFFusedMatch(w *repDFbitWriter, t repDFToken, sym int, le, de *repDFencoder) bool {
	if len(w.buf) >= repDFflushAt-6 {
		return false
	}
	d := t.DistCode()
	if d > 29 || d >= len(de.len) || de.len[d] == 0 {
		return false
	}
	lWidth, dWidth := uint(repDFlenExtra[sym-257]), uint(repDFdistExtr[d])
	lExtra, dExtra := uint64(t.LenExtra()), uint64(t.DistExtra())
	if lExtra >= 1<<lWidth || dExtra >= 1<<dWidth {
		return false
	}
	width := uint(le.len[sym])
	word := uint64(le.code[sym]) | lExtra<<width
	width += lWidth
	word |= uint64(de.code[d]) << width
	width += uint(de.len[d])
	word |= dExtra << width
	w.putWord(word, width+dWidth)
	return true
}

// Port source: zeros3-z3/deflate/stats.go
// Stats are structural counters''')
Path(dest).write_text(s)
