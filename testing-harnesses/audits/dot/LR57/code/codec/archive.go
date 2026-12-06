package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"io"
	"sort"
)

type entry struct {
	wire, body, off, comp, plain, count int
	sum                                 [32]byte
}

const headSize = 24
const entrySize = 56

var modes = []string{"row", "split", "delta", "rep4", "rank", "len63", "ctxdelta", "cond", "cond-dist"}
var codecs = []string{"raw", "z3", "z9", "d1", "d9"}

func index(a []string, s string) int {
	for i, v := range a {
		if v == s {
			return i
		}
	}
	panic(s)
}

type span struct{ from, to, wire, body int }

func partition(cs []cmd, target, decoded int) []span {
	g := []span{{from: 0, wire: max(1, (bitsLen(uint64(decoded))+6)/7)}}
	var wire, body, start int
	wire = g[0].wire
	for i, v := range cs {
		if target > 0 && wire-start >= target && i > g[len(g)-1].from {
			g[len(g)-1].to = i
			g = append(g, span{from: i, wire: wire, body: body})
			start = wire
		}
		n, w := dims(v)
		wire += w
		body += n
	}
	g[len(g)-1].to = len(cs)
	if body != decoded {
		panic("decoded length mismatch")
	}
	return g
}
func bitsLen(v uint64) int {
	// This helper runs at the archive boundary, not per command.
	k := 0
	for v != 0 {
		k++
		v >>= 1
	}
	return k
}
func appendNative(dst, body []byte, v cmd, pos int) ([]byte, int, error) {
	left, w := dims(v)
	if pos < 0 || left < 0 || left > len(body)-pos {
		return nil, 0, bad
	}
	if isCopy(v.k) {
		o := int(v.o)
		if o <= 0 || o > pos || !bytes.Equal(body[pos:pos+left], body[pos-o:pos-o+left]) {
			return nil, 0, bad
		}
		switch v.k {
		case 1:
			dst = append(dst, byte(v.o>>8)<<5|byte(v.l-4)<<2|1, byte(v.o))
		case 2:
			dst = binary.LittleEndian.AppendUint16(append(dst, byte(v.l-1)<<2|2), uint16(v.o))
		case 3:
			dst = binary.LittleEndian.AppendUint32(append(dst, byte(v.l-1)<<2|3), v.o)
		}
		return dst, pos + left, nil
	}
	f := form(v)
	l := v.l - 1
	if f == 0 {
		dst = append(dst, byte(l)<<2)
	} else {
		dst = append(dst, byte(59+f)<<2)
		for i := uint8(0); i < f; i++ {
			dst = append(dst, byte(l>>(8*i)))
		}
	}
	dst = append(dst, body[pos:pos+left]...)
	_ = w
	return dst, pos + left, nil
}
func build(cs []cmd, groups []span, decoded, wire int, m, c string) ([]byte, int) {
	out := make([]byte, headSize+entrySize*len(groups))
	copy(out, "LR57")
	out[4] = byte(index(modes, m))
	out[5] = byte(index(codecs, c))
	binary.LittleEndian.PutUint32(out[8:], uint32(len(groups)))
	binary.LittleEndian.PutUint32(out[12:], uint32(decoded))
	binary.LittleEndian.PutUint32(out[16:], uint32(wire))
	binary.LittleEndian.PutUint32(out[20:], uint32(len(cs)))
	for i, g := range groups {
		x := enc(cs[g.from:g.to], m)
		z := pack(x, c)
		at := headSize + i*entrySize
		for j, v := range []int{g.wire, g.body, len(out), len(z), len(x), g.to - g.from} {
			binary.LittleEndian.PutUint32(out[at+4*j:], uint32(v))
		}
		h := sha256.Sum256(z)
		copy(out[at+24:], h[:])
		out = append(out, z...)
	}
	return out, headSize + entrySize*len(groups)
}

type counter struct {
	rd       io.ReaderAt
	reads, n int
}

func (r *counter) read(n, at int) ([]byte, error) {
	if n < 0 || n > 1<<24 || at < 0 {
		return nil, bad
	}
	buf := make([]byte, n)
	k, e := r.rd.ReadAt(buf, int64(at))
	r.reads++
	r.n += k
	if k != n {
		return nil, bad
	}
	if e != nil && e != io.EOF {
		return nil, e
	}
	return buf, nil
}

type arc struct {
	entries          []entry
	wire, body, cmds int
	m, c             string
}

func openArc(r *counter, size int) (arc, error) {
	h, e := r.read(headSize, 0)
	if e != nil || !bytes.Equal(h[:4], []byte("LR57")) || int(h[4]) >= len(modes) || int(h[5]) >= len(codecs) {
		return arc{}, bad
	}
	le := binary.LittleEndian.Uint32
	g := int(le(h[8:]))
	d := int(le(h[12:]))
	w := int(le(h[16:]))
	total := int(le(h[20:]))
	if g == 0 || g > (size-headSize)/entrySize || d < 0 || d > 1<<26 || w < 1 || w > 1<<27 || total < 0 || total > 1<<23 {
		return arc{}, bad
	}
	tab, e := r.read(g*entrySize, headSize)
	if e != nil {
		return arc{}, e
	}
	out := arc{entries: make([]entry, g), wire: w, body: d, cmds: total, m: modes[h[4]], c: codecs[h[5]]}
	prev := headSize + g*entrySize
	var count int
	for i := 0; i < g; i++ {
		f := tab[i*entrySize:]
		v := entry{wire: int(le(f)), body: int(le(f[4:])), off: int(le(f[8:])), comp: int(le(f[12:])), plain: int(le(f[16:])), count: int(le(f[20:]))}
		copy(v.sum[:], f[24:56])
		if v.wire < 1 || v.wire > w || v.body < 0 || v.body > d || v.off != prev || v.comp < 0 || v.comp > size-prev || v.plain < 0 || v.plain > 1<<24 || v.count < 0 || v.count > total-count {
			return arc{}, bad
		}
		if i == 0 && (v.body != 0 || v.wire != len(uv(nil, uint64(d)))) {
			return arc{}, bad
		}
		if i != 0 && (v.wire <= out.entries[i-1].wire || v.body <= out.entries[i-1].body) {
			return arc{}, bad
		}
		if v.count == 0 && (total != 0 || g != 1) {
			return arc{}, bad
		}
		prev += v.comp
		count += v.count
		out.entries[i] = v
	}
	if prev != size || count != total {
		return arc{}, bad
	}
	return out, nil
}
func (a arc) part(r *counter, i int, body []byte) ([]byte, []cmd, error) {
	x := a.entries[i]
	z, e := r.read(x.comp, x.off)
	if e != nil || sha256.Sum256(z) != x.sum {
		return nil, nil, bad
	}
	plain, e := unpack(z, a.c, x.plain)
	if e != nil {
		return nil, nil, e
	}
	cs, e := dec(plain, a.m, x.count)
	if e != nil {
		return nil, nil, e
	}
	pos := x.body
	endW, endB := a.wire, a.body
	if i+1 < len(a.entries) {
		endW = a.entries[i+1].wire
		endB = a.entries[i+1].body
	}
	out := make([]byte, 0, endW-x.wire)
	for _, v := range cs {
		out, pos, e = appendNative(out, body, v, pos)
		if e != nil {
			return nil, nil, e
		}
	}
	if pos != endB || len(out) != endW-x.wire {
		return nil, nil, bad
	}
	return out, cs, nil
}
func (a arc) readRange(r *counter, body []byte, start, n int) ([]byte, error) {
	if len(body) != a.body || start < 0 || n < 0 || start > a.wire || n > a.wire-start {
		return nil, bad
	}
	end := start + n
	if n == 0 {
		return []byte{}, nil
	}
	o := make([]byte, 0, n)
	prefix := uv(nil, uint64(a.body))
	if start < len(prefix) {
		k := min(len(prefix), end)
		o = append(o, prefix[start:k]...)
		start = k
	}
	if start == end {
		return o, nil
	}
	base := sort.Search(len(a.entries), func(i int) bool { return a.entries[i].wire > start }) - 1
	if base < 0 {
		return nil, bad
	}
	for i := base; i < len(a.entries) && a.entries[i].wire < end; i++ {
		b, _, e := a.part(r, i, body)
		if e != nil {
			return nil, e
		}
		at := a.entries[i].wire
		o = append(o, b[max(0, start-at):min(len(b), end-at)]...)
	}
	if len(o) != n {
		return nil, bad
	}
	return o, nil
}
