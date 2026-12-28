package main

import (
	"bytes"
	"compress/zlib"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"runtime"
	"sort"
	"strconv"
	"testing"
	"time"
)

var errB2Unsupported2508 = errors.New("unsupported regular Blosc2 block representation")

func b2DecodeBlock2508(h, p []byte, ordinal, want int) ([]byte, int, error) {
	bad := func() ([]byte, int, error) { return nil, 0, fmt.Errorf("invalid observed Blosc2 block geometry") }
	if len(h) != 32 || h[0] != 5 || h[1] != 1 || h[2]&5 != 5 || h[3] == 0 || h[31]&0x8f != 0 || h[30]&1 != 0 {
		return nil, 0, errB2Unsupported2508
	}
	ts := int(h[3])
	n, bs, cb := int(binary.LittleEndian.Uint32(h[4:])), int(binary.LittleEndian.Uint32(h[8:])), int(binary.LittleEndian.Uint32(h[12:]))
	if n <= 0 || bs <= 0 || bs > n || cb < 32 || ordinal < 0 || ordinal >= (n+bs-1)/bs || want != min(bs, n-ordinal*bs) || want <= 0 || want%ts != 0 {
		return bad()
	}
	sp := int((h[31] >> 4) & 7)
	if sp != 0 {
		out := make([]byte, want)
		switch sp {
		case 1:
			if len(p) != 0 {
				return bad()
			}
		case 3:
			if len(p) != ts {
				return bad()
			}
			for i := 0; i < len(out); i += ts {
				copy(out[i:], p)
			}
		default:
			return nil, 0, errB2Unsupported2508
		}
		return out, 0, nil
	}
	if h[2]&2 != 0 {
		if cb != 32+n || len(p) != want {
			return bad()
		}
		return bytes.Clone(p), 0, nil
	}
	if h[2]&8 != 0 {
		return nil, 0, errB2Unsupported2508
	}
	for i := 16; i < 22; i++ {
		if h[i] > 2 || h[i+8] != 0 {
			return nil, 0, errB2Unsupported2508
		}
	}
	splits := 1
	if h[2]&16 == 0 && want == bs {
		splits = ts
	}
	if want%splits != 0 {
		return bad()
	}
	each := want / splits
	out := make([]byte, want)
	at := 0
	for i := 0; i < splits; i++ {
		if len(p)-at < 4 {
			return bad()
		}
		z := int64(int32(binary.LittleEndian.Uint32(p[at:])))
		at += 4
		dst := out[i*each : (i+1)*each]
		switch {
		case z == 0:
			continue
		case z < 0:
			if -z > 255 || at >= len(p) || p[at] != 1 {
				return nil, 0, errB2Unsupported2508
			}
			at++
			for j := range dst {
				dst[j] = byte(-z)
			}
			continue
		}
		if z > int64(len(p)-at) {
			return bad()
		}
		raw := p[at : at+int(z)]
		at += int(z)
		if int(z) == each {
			copy(dst, raw)
			continue
		}
		var dec []byte
		var e error
		switch h[2] >> 5 {
		case 0:
			dec = make([]byte, each)
			e = decodeBloscLZ2532(dec, raw)
		case 1:
			dec, _, e = hcLz4z3Decode(raw, each, hcLz4z3Limits{MaxDecoded: each})
		case 3:
			r := bytes.NewReader(raw)
			var z io.ReadCloser
			z, e = zlib.NewReader(r)
			if e == nil {
				dec, e = io.ReadAll(io.LimitReader(z, int64(each)+1))
				e = errors.Join(e, z.Close())
				if e == nil && r.Len() != 0 {
					e = fmt.Errorf("zlib stream tail")
				}
			}
		case 4:
			dec, e = arrayUnzstd(raw, int64(each))
		default:
			return nil, 0, errB2Unsupported2508
		}
		if e != nil || len(dec) != each {
			return nil, 0, fmt.Errorf("native codec %d: %v, exact length %d/%d", h[2]>>5, e, len(dec), each)
		}
		copy(dst, dec)
	}
	if at != len(p) {
		return bad()
	}
	for i := 21; i >= 16; i-- {
		switch h[i] {
		case 0:
			continue
		case 1:
			if ts == 1 {
				continue
			}
			b := make([]byte, len(out))
			elems := len(out) / ts
			for j := 0; j < ts; j++ {
				for k := 0; k < elems; k++ {
					b[k*ts+j] = out[j*elems+k]
				}
			}
			copy(b[elems*ts:], out[elems*ts:])
			out = b
		case 2:
			b := make([]byte, len(out))
			g := len(out) / ts / 8
			for j := 0; j < ts; j++ {
				for bit := 0; bit < 8; bit++ {
					for q := 0; q < g; q++ {
						v := out[(j*8+bit)*g+q]
						for k := 0; k < 8; k++ {
							b[(q*8+k)*ts+j] |= (v >> k & 1) << bit
						}
					}
				}
			}
			copy(b[g*8*ts:], out[g*8*ts:])
			out = b
		}
	}
	return out, splits, nil
}

// decodeBloscLZ2532 decodes the ordinary legacy BloscLZ stream into the
// caller's already sized destination. No extended Blizz stream is admitted.
func decodeBloscLZ2532(dst, src []byte) error {
	if len(src) == 0 || src[0]>>5 != 1 {
		return fmt.Errorf("unsupported BloscLZ stream marker")
	}
	i, j := 0, 0
	for i < len(src) {
		tag := int(src[i])
		i++
		if i == 1 {
			tag &= 31
		}
		if tag < 32 {
			n := tag + 1
			if n > len(src)-i || n > len(dst)-j {
				return fmt.Errorf("BloscLZ literal geometry")
			}
			copy(dst[j:j+n], src[i:i+n])
			i += n
			j += n
			continue
		}
		n := (tag >> 5) + 2
		if n == 9 {
			for {
				if i == len(src) {
					return fmt.Errorf("BloscLZ length")
				}
				v := int(src[i])
				i++
				if v > len(dst)-j-n {
					return fmt.Errorf("BloscLZ extent")
				}
				n += v
				if v != 255 {
					break
				}
			}
		}
		if i == len(src) {
			return fmt.Errorf("BloscLZ distance")
		}
		d := 1 + (tag&31)*256 + int(src[i])
		i++
		if d == 8192 {
			if len(src)-i < 2 {
				return fmt.Errorf("BloscLZ extended distance")
			}
			d += int(src[i])*256 + int(src[i+1])
			i += 2
		}
		if d > j || n > len(dst)-j {
			return fmt.Errorf("BloscLZ match geometry")
		}
		// Seed, then double the initialized region using overlapping-safe copy.
		copied := copy(dst[j:j+n], dst[j-d:j])
		for copied < n {
			copied += copy(dst[j+copied:j+n], dst[j:j+copied])
		}
		j += n
	}
	if j != len(dst) {
		return fmt.Errorf("BloscLZ output length")
	}
	return nil
}

// Observed regular fixed-dimensional CFrame subset. These experimental memory
// limits are harness bounds, not proposed production array limits.
type b2Source2537 struct {
	r          io.ReaderAt
	size, read int64
	calls      int
}

func (r *b2Source2537) at(off int64, n int) ([]byte, error) {
	if off < 0 || off > r.size || n < 0 || int64(n) > r.size-off || n > 128<<20 {
		return nil, fmt.Errorf("observed source range")
	}
	b := make([]byte, n)
	if n > 0 {
		x, e := r.r.ReadAt(b, off)
		if x != n || e != nil {
			return nil, fmt.Errorf("observed source read: %v", e)
		}
	}
	r.read += int64(n)
	r.calls++
	return b, nil
}

type b2Chunk2537 struct {
	r             *b2Source2537
	off           int64
	h             []byte
	n, bs, cb, nb int
	starts, ends  []int
}

func b2OpenChunk2537(r *b2Source2537, off, limit int64) (*b2Chunk2537, error) {
	h, e := r.at(off, 32)
	if e != nil {
		return nil, e
	}
	n, bs, cb := int(binary.LittleEndian.Uint32(h[4:])), int(binary.LittleEndian.Uint32(h[8:])), int(binary.LittleEndian.Uint32(h[12:]))
	if n < 1 || n > 128<<20 || bs < 1 || bs > n || cb < 32 || int64(cb) > limit-off {
		return nil, fmt.Errorf("observed chunk size")
	}
	c := &b2Chunk2537{r: r, off: off, h: h, n: n, bs: bs, cb: cb, nb: 1 + (n-1)/bs}
	if h[31]>>4&7 != 0 || h[2]&2 != 0 {
		return c, nil
	}
	if c.nb > (cb-32)/4 {
		return nil, fmt.Errorf("observed block table")
	}
	b, e := r.at(off+32, 4*c.nb)
	if e != nil {
		return nil, e
	}
	c.starts = make([]int, c.nb)
	c.ends = make([]int, c.nb)
	order := make([]int, c.nb)
	for i := range order {
		c.starts[i] = int(binary.LittleEndian.Uint32(b[i*4:]))
		order[i] = i
	}
	sort.Slice(order, func(i, j int) bool { return c.starts[order[i]] < c.starts[order[j]] })
	for i, k := range order {
		a, z := c.starts[k], cb
		if i+1 < len(order) {
			z = c.starts[order[i+1]]
		}
		if a < 32+4*c.nb || a >= z || z > cb {
			return nil, fmt.Errorf("observed ordered block bounds")
		}
		c.ends[k] = z
	}
	return c, nil
}
func (c *b2Chunk2537) block(k int) ([]byte, error) {
	if k < 0 || k >= c.nb {
		return nil, fmt.Errorf("observed block ordinal")
	}
	want := min(c.bs, c.n-k*c.bs)
	a, z := 32, c.cb
	if c.h[31]>>4&7 == 0 {
		if c.h[2]&2 != 0 {
			a = 32 + k*c.bs
			z = a + want
		} else {
			a, z = c.starts[k], c.ends[k]
		}
	}
	p, e := c.r.at(c.off+int64(a), z-a)
	if e != nil {
		return nil, e
	}
	b, _, e := b2DecodeBlock2508(c.h, p, k, want)
	return b, e
}
func b2Product2537(a []int) (int, error) {
	n := 1
	for _, v := range a {
		if v < 1 || v > (128<<20)/n {
			return 0, fmt.Errorf("observed shape cap")
		}
		n *= v
	}
	return n, nil
}
func b2Ordinal2537(at, shape []int) int {
	n := 0
	for i, v := range at {
		n = n*shape[i] + v
	}
	return n
}

type b2View2537 struct {
	r                                *b2Source2537
	h, end                           int64
	shape, chunk, block, grid, bgrid []int
	ts, chunkBytes, blockBytes       int
	offsets                          []uint64
	limits                           map[uint64]int64
	meta                             int64
}

func b2ViewOpen2537(r *b2Source2537) (*b2View2537, error) {
	h, e := r.at(0, 112)
	if e != nil {
		return nil, e
	}
	if !bytes.Equal(h[:11], []byte{0x9e, 0xa8, 'b', '2', 'f', 'r', 'a', 'm', 'e', 0, 0xd2}) || h[15] != 0xcf || binary.BigEndian.Uint64(h[16:]) != uint64(r.size) || h[38] != 0xd3 || h[47] != 0xd2 || h[52] != 0xd2 || h[57] != 0xd2 {
		return nil, fmt.Errorf("observed fixed frame header")
	}
	hlen, data := int64(binary.BigEndian.Uint32(h[11:])), binary.BigEndian.Uint64(h[39:])
	if hlen < 112 || hlen > 4096 || data > uint64(r.size-hlen) {
		return nil, fmt.Errorf("observed frame extent")
	}
	fixed := []byte{0x93, 0xcd, 0, 0x11, 0xde, 0, 1, 0xa4, 'b', '2', 'n', 'd', 0xd2, 0, 0, 0, 107, 0xdc, 0, 1, 0xc6}
	if !bytes.Equal(h[87:108], fixed) || int64(binary.BigEndian.Uint32(h[108:])) != hlen-112 {
		return nil, fmt.Errorf("observed single metalayer")
	}
	m, e := r.at(112, int(hlen)-112)
	if e != nil {
		return nil, e
	}
	if len(m) < 4 || m[0] != 0x97 || m[1] != 0 || m[2] < 1 || m[2] > 8 {
		return nil, fmt.Errorf("observed metadata version")
	}
	dims := int(m[2])
	at := 3
	readshape := func(tag byte, width int) ([]int, error) {
		if at >= len(m) || m[at] != 0x90+byte(dims) {
			return nil, fmt.Errorf("observed dimensionality")
		}
		at++
		a := make([]int, dims)
		for i := range a {
			if len(m)-at < width+1 || m[at] != tag {
				return nil, fmt.Errorf("observed geometry field")
			}
			at++
			var v uint64
			if width == 8 {
				v = binary.BigEndian.Uint64(m[at:])
			} else {
				v = uint64(binary.BigEndian.Uint32(m[at:]))
			}
			at += width
			if v < 1 || v > 128<<20 {
				return nil, fmt.Errorf("observed geometry bound")
			}
			a[i] = int(v)
		}
		return a, nil
	}
	shape, e := readshape(0xd3, 8)
	if e != nil {
		return nil, e
	}
	chunk, e := readshape(0xd2, 4)
	if e != nil {
		return nil, e
	}
	block, e := readshape(0xd2, 4)
	if e != nil {
		return nil, e
	}
	if len(m)-at < 6 || m[at] != 0 || m[at+1] != 0xdb || int(binary.BigEndian.Uint32(m[at+2:])) != len(m)-at-6 {
		return nil, fmt.Errorf("observed dtype")
	}
	dt := string(m[at+6:])
	if len(dt) < 3 || !bytes.ContainsRune([]byte("<|>"), rune(dt[0])) || !bytes.ContainsRune([]byte("uif"), rune(dt[1])) {
		return nil, fmt.Errorf("observed numeric dtype")
	}
	ts, e := strconv.Atoi(dt[2:])
	if e != nil || (ts != 1 && ts != 2 && ts != 4 && ts != 8) || ts != int(binary.BigEndian.Uint32(h[48:])) {
		return nil, fmt.Errorf("observed dtype width")
	}
	v := &b2View2537{r: r, h: hlen, end: hlen + int64(data), shape: shape, chunk: chunk, block: block, grid: make([]int, dims), bgrid: make([]int, dims), ts: ts, limits: map[uint64]int64{}}
	for i := range shape {
		v.grid[i] = 1 + (shape[i]-1)/chunk[i]
		v.bgrid[i] = 1 + (chunk[i]-1)/block[i]
	}
	n, e := b2Product2537(v.grid)
	if e != nil || n > (128<<20)/8 {
		return nil, fmt.Errorf("observed logical grid")
	}
	bn, e := b2Product2537(v.bgrid)
	if e != nil {
		return nil, e
	}
	b, e := b2Product2537(block)
	if e != nil || b > (128<<20)/ts || bn > (128<<20)/(b*ts) {
		return nil, fmt.Errorf("observed block geometry")
	}
	v.blockBytes = b * ts
	v.chunkBytes = v.blockBytes * bn
	if v.blockBytes != int(binary.BigEndian.Uint32(h[53:])) || v.chunkBytes != int(binary.BigEndian.Uint32(h[58:])) {
		return nil, fmt.Errorf("observed chunk geometry mismatch")
	}
	trailer, e := r.at(r.size-23, 23)
	if e != nil {
		return nil, e
	}
	if trailer[0] != 0xce || trailer[5] != 0xd8 {
		return nil, fmt.Errorf("observed trailer")
	}
	tr := int64(binary.BigEndian.Uint32(trailer[1:]))
	if tr < 23 || tr > r.size-v.end {
		return nil, fmt.Errorf("observed trailer extent")
	}
	idx, e := b2OpenChunk2537(r, v.end, r.size-tr)
	if e != nil {
		return nil, e
	}
	if idx.n != 8*n || v.end+int64(idx.cb) != r.size-tr {
		return nil, fmt.Errorf("observed offset directory")
	}
	raw := make([]byte, 0, idx.n)
	for k := 0; k < idx.nb; k++ {
		b, e := idx.block(k)
		if e != nil {
			return nil, e
		}
		raw = append(raw, b...)
	}
	v.offsets = make([]uint64, n)
	var phys []uint64
	for i := range v.offsets {
		off := binary.LittleEndian.Uint64(raw[i*8:])
		v.offsets[i] = off
		if off == 0x8100000000000000 {
			continue
		}
		if off >= data {
			return nil, fmt.Errorf("observed unsupported virtual/physical offset")
		}
		if _, ok := v.limits[off]; !ok {
			phys = append(phys, off)
			v.limits[off] = 0
		}
	}
	sort.Slice(phys, func(i, j int) bool { return phys[i] < phys[j] })
	for i, off := range phys {
		lim := v.end
		if i+1 < len(phys) {
			lim = hlen + int64(phys[i+1])
		}
		v.limits[off] = lim
	}
	v.meta = r.read
	return v, nil
}
func (v *b2View2537) query(q [][]int) ([]byte, error) {
	dims := len(v.shape)
	if len(q) != dims {
		return nil, fmt.Errorf("observed selection rank")
	}
	at, lo, shape, ci, bi, in := make([]int, dims), make([]int, dims), make([]int, dims), make([]int, dims), make([]int, dims), make([]int, dims)
	for i := range q {
		if len(q[i]) != 2 || q[i][0] < 0 || q[i][0] >= q[i][1] || q[i][1] > v.shape[i] {
			return nil, fmt.Errorf("observed selection")
		}
		at[i] = q[i][0]
		lo[i] = at[i]
		shape[i] = q[i][1] - at[i]
	}
	n, e := b2Product2537(shape)
	if e != nil || n > (128<<20)/v.ts {
		return nil, fmt.Errorf("observed selection size")
	}
	out := make([]byte, n*v.ts)
	chunks := map[uint64]*b2Chunk2537{}
	blocks := map[[2]uint64][]byte{}
	last := dims - 1
	for dst := 0; dst < len(out); {
		for j, x := range at {
			ci[j] = x / v.chunk[j]
			local := x % v.chunk[j]
			bi[j] = local / v.block[j]
			in[j] = local % v.block[j]
		}
		off := v.offsets[b2Ordinal2537(ci, v.grid)]
		k := b2Ordinal2537(bi, v.bgrid)
		run := min(q[last][1]-at[last], v.chunk[last]-at[last]%v.chunk[last], v.block[last]-in[last])
		nb := run * v.ts
		if off != 0x8100000000000000 {
			key := [2]uint64{off, uint64(k)}
			buf := blocks[key]
			if buf == nil {
				c := chunks[off]
				if c == nil {
					c, e = b2OpenChunk2537(v.r, v.h+int64(off), v.limits[off])
					if e != nil {
						return nil, e
					}
					if c.n != v.chunkBytes || c.bs != v.blockBytes || int(c.h[3]) != v.ts {
						return nil, fmt.Errorf("observed physical chunk geometry")
					}
					chunks[off] = c
				}
				buf, e = c.block(k)
				if e != nil {
					return nil, e
				}
				blocks[key] = buf
			}
			start := b2Ordinal2537(in, v.block) * v.ts
			if start > len(buf) || nb > len(buf)-start {
				return nil, fmt.Errorf("observed block selection range")
			}
			copy(out[dst:dst+nb], buf[start:start+nb])
		}
		dst += nb
		at[last] += run
		for j := last; j > 0 && at[j] == q[j][1]; j-- {
			at[j] = lo[j]
			at[j-1]++
		}
	}
	return out, nil
}
func b2Iter2545(lo, hi []int, fn func([]int) error) error {
	if len(lo) != len(hi) {
		return fmt.Errorf("rank mismatch")
	}
	at := append([]int(nil), lo...)
	for i := range at {
		if lo[i] >= hi[i] {
			return nil
		}
	}
	if len(at) == 0 {
		return fn(at)
	}
	for {
		if e := fn(at); e != nil {
			return e
		}
		for i := len(at) - 1; i >= 0; i-- {
			at[i]++
			if at[i] < hi[i] {
				break
			}
			if i == 0 {
				return nil
			}
			at[i] = lo[i]
		}
	}
}

type b2ScatterStats2545 struct {
	writes     int64
	blocks     int
	maxDecoded int
}

func (v *b2View2537) scatter(q [][]int, out io.WriterAt) (st b2ScatterStats2545, err error) {
	dims := len(v.shape)
	if len(q) != dims || dims == 0 {
		return st, fmt.Errorf("reference rank")
	}
	cl, ch, sel := make([]int, dims), make([]int, dims), make([]int, dims)
	for i := range q {
		if len(q[i]) != 2 || q[i][0] < 0 || q[i][0] >= q[i][1] || q[i][1] > v.shape[i] {
			return st, fmt.Errorf("selection bounds")
		}
		cl[i] = q[i][0] / v.chunk[i]
		ch[i] = 1 + (q[i][1]-1)/v.chunk[i]
		sel[i] = q[i][1] - q[i][0]
	}
	total, e := b2Product2537(sel)
	if e != nil {
		return st, e
	}
	var written int64
	err = b2Iter2545(cl, ch, func(c []int) error {
		off := v.offsets[b2Ordinal2537(c, v.grid)]
		var chunk *b2Chunk2537
		if off != 0x8100000000000000 {
			var e error
			chunk, e = b2OpenChunk2537(v.r, v.h+int64(off), v.limits[off])
			if e != nil {
				return e
			}
			if chunk.n != v.chunkBytes || chunk.bs != v.blockBytes || int(chunk.h[3]) != v.ts {
				return fmt.Errorf("observed chunk geometry")
			}
		}
		base, upper, bl, bh := make([]int, dims), make([]int, dims), make([]int, dims), make([]int, dims)
		for i := range c {
			base[i] = c[i] * v.chunk[i]
			upper[i] = min(base[i]+v.chunk[i], q[i][1], v.shape[i])
			bl[i] = (max(base[i], q[i][0]) - base[i]) / v.block[i]
			bh[i] = 1 + (upper[i]-1-base[i])/v.block[i]
		}
		return b2Iter2545(bl, bh, func(k []int) error {
			var data []byte
			if chunk != nil {
				var e error
				data, e = chunk.block(b2Ordinal2537(k, v.bgrid))
				if e != nil {
					return e
				}
				st.blocks++
				st.maxDecoded = max(st.maxDecoded, len(data))
			}
			origin, lo, hi, src, dst := make([]int, dims), make([]int, dims), make([]int, dims), make([]int, dims), make([]int, dims)
			for i := range k {
				origin[i] = base[i] + k[i]*v.block[i]
				lo[i] = max(q[i][0], origin[i])
				hi[i] = min(upper[i], origin[i]+v.block[i])
				if lo[i] >= hi[i] {
					return nil
				}
			}
			last := dims - 1
			run := hi[last] - lo[last]
			hi[last] = lo[last] + 1
			// One block live at a time; discontiguous selection runs scatter directly
			// to exact C-order destinations. A zero virtual block has no payload reads.
			zero := []byte(nil)
			if data == nil {
				zero = make([]byte, run*v.ts)
			}
			return b2Iter2545(lo, hi, func(at []int) error {
				for i, x := range at {
					src[i] = x - origin[i]
					dst[i] = x - q[i][0]
				}
				off := int64(b2Ordinal2537(dst, sel)) * int64(v.ts)
				n := run * v.ts
				buf := zero
				if data != nil {
					start := b2Ordinal2537(src, v.block) * v.ts
					if start > len(data) || n > len(data)-start {
						return fmt.Errorf("block run")
					}
					buf = data[start : start+n]
				}
				nn, e := out.WriteAt(buf, off)
				if nn != len(buf) || e != nil {
					return fmt.Errorf("scatter output: %v", e)
				}
				written += int64(nn)
				st.writes++
				return nil
			})
		})
	})
	if err == nil && written != int64(total)*int64(v.ts) {
		err = fmt.Errorf("scatter coverage differs")
	}
	return st, err
}

type b2MemWrite2551 []byte

func (b b2MemWrite2551) WriteAt(p []byte, off int64) (int, error) {
	if off < 0 || off > int64(len(b)) || int64(len(p)) > int64(len(b))-off {
		return 0, io.ErrShortWrite
	}
	return copy(b[off:], p), nil
}

type b2StripeStats2551 struct{ stripes, blocks, writes, maxOutput, maxBlock int }

func (v *b2View2537) streamStrips(q [][]int, budget int, align bool, dst io.Writer) (st b2StripeStats2551, err error) {
	if budget < v.ts || len(q) != len(v.shape) {
		return st, fmt.Errorf("stripe budget/rank")
	}
	box := make([][]int, len(q))
	for i, r := range q {
		if len(r) != 2 || r[0] < 0 || r[0] >= r[1] || r[1] > v.shape[i] {
			return st, fmt.Errorf("stripe selection")
		}
		box[i] = append([]int(nil), r...)
	}
	var partition func(axis int) error
	partition = func(axis int) error {
		n := v.ts
		for _, r := range box {
			if r[1]-r[0] > budget/n {
				n = budget + 1
				break
			}
			n *= r[1] - r[0]
		}
		if n <= budget {
			buf := make(b2MemWrite2551, n)
			x, e := v.scatter(box, buf)
			if e != nil {
				return e
			}
			nn, e := dst.Write(buf)
			if nn != len(buf) || e != nil {
				return fmt.Errorf("stripe destination: %v", e)
			}
			st.stripes++
			st.blocks += x.blocks
			st.writes++
			st.maxOutput = max(st.maxOutput, n)
			st.maxBlock = max(st.maxBlock, x.maxDecoded)
			return nil
		}
		if axis >= len(box) {
			return fmt.Errorf("stripe partition")
		}
		low, high := box[axis][0], box[axis][1]
		trailing := v.ts
		for j := axis + 1; j < len(box); j++ {
			n := box[j][1] - box[j][0]
			if n > budget/trailing {
				trailing = budget + 1
				break
			}
			trailing *= n
		}
		step := 1
		if trailing <= budget {
			step = max(1, budget/trailing)
		}
		for at := low; at < high; {
			end := min(high, at+step)
			if align && end < high && step > 1 {
				// Prefer a whole chunk boundary, then block boundary in the same chunk;
				// never round backwards past the stripe start.
				b := end / v.chunk[axis] * v.chunk[axis]
				if b <= at {
					base := end / v.chunk[axis] * v.chunk[axis]
					b = base + (end-base)/v.block[axis]*v.block[axis]
				}
				if b > at {
					end = b
				}
			}
			box[axis][0], box[axis][1] = at, end
			if e := partition(axis + 1); e != nil {
				return e
			}
			at = end
		}
		box[axis][0], box[axis][1] = low, high
		return nil
	}
	err = partition(0)
	return st, err
}
func TestBacklogB2NDStripe2551(t *testing.T) {
	type query struct {
		Kind, SHA string
		Slices    [][]int
	}
	type frame struct {
		Name, Path, SHA string
		Queries         []query
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/2537/fixtures.json")
	if e != nil {
		t.Fatal(e)
	}
	var frames []frame
	if e = json.Unmarshal(b, &frames); e != nil {
		t.Fatal(e)
	}
	for _, f := range frames {
		t.Run(f.Name, func(t *testing.T) {
			src, e := os.Open(f.Path)
			if e != nil {
				t.Fatal(e)
			}
			defer src.Close()
			h := sha256.New()
			size, e := io.Copy(h, src)
			if e != nil || fmt.Sprintf("%x", h.Sum(nil)) != f.SHA {
				t.Fatal("source pin")
			}
			for i, q := range f.Queries {
				if i >= 7 {
					break
				}
				for _, m := range []struct {
					budget int
					align  bool
				}{{1 << 20, false}, {1 << 20, true}, {4 << 20, true}} {
					r := &b2Source2537{r: src, size: size}
					v, e := b2ViewOpen2537(r)
					if e != nil {
						t.Fatal(e)
					}
					path, e := os.CreateTemp(t.TempDir(), "stripes")
					if e != nil {
						t.Fatal(e)
					}
					before := r.read
					var a, z runtime.MemStats
					runtime.ReadMemStats(&a)
					start := time.Now()
					st, e := v.streamStrips(q.Slices, m.budget, m.align, path)
					if e != nil {
						t.Fatal(e)
					}
					wall := time.Since(start)
					runtime.ReadMemStats(&z)
					h := sha256.New()
					if _, e = path.Seek(0, io.SeekStart); e != nil {
						t.Fatal(e)
					}
					if _, e = io.Copy(h, path); e != nil || fmt.Sprintf("%x", h.Sum(nil)) != q.SHA {
						t.Fatal("exact stripe output")
					}
					if e = path.Close(); e != nil {
						t.Fatal(e)
					}
					if e = os.Remove(path.Name()); e != nil {
						t.Fatal(e)
					}
					if st.maxOutput > m.budget {
						t.Fatal("stripe budget")
					}
					t.Logf("query=%s budget=%d align=%v sourceBytes=%d stripes=%d blocks=%d maxOutput=%d maxBlock=%d totalAlloc=%d time=%v", q.Kind, m.budget, m.align, r.read-before, st.stripes, st.blocks, st.maxOutput, st.maxBlock, z.TotalAlloc-a.TotalAlloc, wall)
				}
			}
		})
	}
}
