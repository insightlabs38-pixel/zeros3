package main

import (
	"bytes"
	"compress/flate"
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"math"
	"math/bits"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"time"
)

var le = binary.LittleEndian
var bad = errors.New("invalid float block")
var powers = [10]float64{1, 10, 100, 1000, 10000, 100000, 1000000, 10000000, 100000000, 1000000000}

const (
	raw = iota
	deflate
	shuffle
	adjacent
	repeatXOR
	forOne
	forRoutes
	xorStride
)

var names = []string{"raw", "deflate", "shuffle-deflate", "xor-shuffle-deflate", "rle-xor-deflate", "decimal-for", "decimal-routes", "stride-xor-deflate", "adaptive-oracle", "adaptive-sampled"}

func word(b []byte, w int) uint64 {
	if w == 4 {
		return uint64(le.Uint32(b))
	}
	return le.Uint64(b)
}
func put(b []byte, w int, v uint64) {
	if w == 4 {
		le.PutUint32(b, uint32(v))
	} else {
		le.PutUint64(b, v)
	}
}
func inflate(body []byte, lim int) ([]byte, error) {
	r := flate.NewReader(bytes.NewReader(body))
	b, e := io.ReadAll(io.LimitReader(r, int64(lim+1)))
	r.Close()
	if e != nil || len(b) > lim {
		return nil, bad
	}
	return b, nil
}

type Compressor struct {
	b bytes.Buffer
	c *flate.Writer
}

func (c *Compressor) press(body []byte) []byte {
	c.b.Reset()
	if c.c == nil {
		c.c, _ = flate.NewWriter(&c.b, flate.BestSpeed)
	} else {
		c.c.Reset(&c.b)
	}
	c.c.Write(body)
	c.c.Close()
	return c.b.Bytes()
}
func dance(b []byte, w, stride int, backward bool) []byte {
	out := make([]byte, len(b))
	n := len(b) / w
	if backward {
		for i := 0; i < n; i++ {
			for k := 0; k < w; k++ {
				v := b[k*n+i]
				if stride > 0 && i >= stride {
					v ^= out[(i-stride)*w+k]
				}
				out[i*w+k] = v
			}
		}
	} else {
		for i := 0; i < n; i++ {
			for k := 0; k < w; k++ {
				v := b[i*w+k]
				if stride > 0 && i >= stride {
					v ^= b[(i-stride)*w+k]
				}
				out[k*n+i] = v
			}
		}
	}
	return out
}
func rle(b []byte, w int) []byte {
	out := make([]byte, 0, len(b))
	n := len(b) / w
	prev := uint64(0)
	for i := 0; i < n; {
		v := word(b[i*w:], w)
		j := i + 1
		for j < n && word(b[j*w:], w) == v {
			j++
		}
		out = binary.AppendUvarint(out, uint64(j-i))
		out = binary.AppendUvarint(out, v^prev)
		prev = v
		i = j
	}
	return out
}
func unrle(b []byte, w, n int) ([]byte, error) {
	out := make([]byte, w*n)
	var prev uint64
	i := 0
	for len(b) > 0 && i < n {
		run, k := binary.Uvarint(b)
		if k <= 0 || run == 0 || run > uint64(n-i) {
			return nil, bad
		}
		b = b[k:]
		v, k := binary.Uvarint(b)
		if k <= 0 || w == 4 && v > math.MaxUint32 {
			return nil, bad
		}
		b = b[k:]
		prev ^= v
		for end := i + int(run); i < end; i++ {
			put(out[i*w:], w, prev)
		}
	}
	if i != n || len(b) != 0 {
		return nil, bad
	}
	return out, nil
}
func decodeNum(v int64, w, s int) uint64 {
	x := float64(v) / powers[s]
	if w == 4 {
		return uint64(math.Float32bits(float32(x)))
	}
	return math.Float64bits(x)
}
func number(u uint64, w, s int) (int64, bool) {
	f := math.Float64frombits(u)
	if w == 4 {
		f = float64(math.Float32frombits(uint32(u)))
	}
	z := math.Round(f * powers[s])
	if math.IsNaN(z) || z < -(1<<52) || z > (1<<52) {
		return 0, false
	}
	v := int64(z)
	return v, decodeNum(v, w, s) == u
}

type table struct {
	v    []int64
	ex   []uint16
	base int64
	k, s int
}

func collect(xs []uint64, w, s int) table {
	t := table{v: make([]int64, len(xs)), s: s}
	lo, hi := int64(1<<62), int64(-1<<62)
	for i, u := range xs {
		if v, ok := number(u, w, s); ok {
			t.v[i] = v
			lo = min(lo, v)
			hi = max(hi, v)
		} else {
			t.ex = append(t.ex, uint16(i))
		}
	}
	if lo <= hi {
		t.base = lo
		t.k = bits.Len64(uint64(hi - lo))
	}
	return t
}

// The least-cost bitmap representation is deliberately not used: sorted u16 ordinals
// permit direct binary search with zero bitmap rank metadata at low exception density.
func pack(dst []byte, xs []int64, t table) {
	ei := 0
	for i, v := range xs {
		if ei < len(t.ex) && int(t.ex[ei]) == i {
			ei++
			continue
		}
		d := uint64(v - t.base)
		offset := i * t.k
		for j := 0; j < t.k; {
			q := offset % 8
			h := min(t.k-j, 8-q)
			dst[offset/8] |= byte(d << q)
			d >>= h
			offset += h
			j += h
		}
	}
}

// Fields up to 54 bits span no more than eight bytes, even off byte boundaries.
func unpack(p []byte, k, i int) uint64 {
	if k == 0 {
		return 0
	}
	at := k * i
	off, shift := at/8, at%8
	tail := p[off:]
	var d uint64
	if len(tail) >= 8 {
		d = le.Uint64(tail)
	} else {
		for j, v := range tail {
			d |= uint64(v) << uint(8*j)
		}
	}
	return (d >> shift) & (uint64(1)<<k - 1)
}

func measure(t table, n, w int) int { return (t.k*n+7)/8 + (w+2)*len(t.ex) }
func pick(xs []uint64, w int) table {
	var best table
	cost := math.MaxInt
	// Score 64 spread samples before doing a full pass on the best two scales.
	a := make([]uint64, min(64, len(xs)))
	for j := range a {
		a[j] = xs[j*len(xs)/len(a)]
	}
	type rank struct{ cost, s int }
	rr := make([]rank, len(powers))
	for s := range powers {
		rr[s] = rank{measure(collect(a, w, s), len(a), w), s}
	}
	sort.SliceStable(rr, func(i, j int) bool { return rr[i].cost < rr[j].cost })
	for _, r := range rr[:2] {
		t := collect(xs, w, r.s)
		z := measure(t, len(xs), w)
		if z < cost {
			cost = z
			best = t
		}
	}
	return best
}
func toTable(xs []uint64, w int) []byte {
	t := pick(xs, w)
	n := len(xs)
	packed := (t.k*n + 7) / 8
	b := []byte{byte(t.s), byte(t.k)}
	b = le.AppendUint64(b, uint64(t.base))
	b = le.AppendUint16(b, uint16(len(t.ex)))
	b = append(b, make([]byte, packed)...)
	pack(b[12:], t.v, t)
	for _, i := range t.ex {
		b = le.AppendUint16(b, i)
		var a [8]byte
		put(a[:], w, xs[i])
		b = append(b, a[:w]...)
	}
	return b
}

type direct struct {
	scale, width, wordN, count, n int
	base                          int64
	packed, ex                    []byte
}

func getTable(b []byte, w, n int) (direct, error) {
	if len(b) < 12 || b[0] >= byte(len(powers)) || b[1] > 54 {
		return direct{}, bad
	}
	c := int(le.Uint16(b[10:]))
	k := int(b[1])
	s := int(b[0])
	span := (k*n + 7) / 8
	base := int64(le.Uint64(b[2:]))
	if c > n || len(b) != 12+span+c*(w+2) || base < -(1<<52) || base > 1<<52 {
		return direct{}, bad
	}
	p := direct{s, k, w, c, n, base, b[12 : 12+span], b[12+span:]}
	prev := -1
	for i := 0; i < c; i++ {
		j := int(le.Uint16(p.ex[i*(w+2):]))
		if j <= prev || j >= n {
			return direct{}, bad
		}
		prev = j
	}
	return p, nil
}
func (t direct) normal(i int) (uint64, error) {
	v := t.base + int64(unpack(t.packed, t.width, i))
	if v < -(1<<52) || v > 1<<52 {
		return 0, bad
	}
	return decodeNum(v, t.wordN, t.scale), nil
}
func (t direct) point(i int) (uint64, error) {
	if i < 0 || i >= t.n {
		return 0, bad
	}
	stride := t.wordN + 2
	at := sort.Search(t.count, func(j int) bool { return int(le.Uint16(t.ex[j*stride:])) >= i }) * stride
	if at < len(t.ex) && int(le.Uint16(t.ex[at:])) == i {
		return word(t.ex[at+2:], t.wordN), nil
	}
	return t.normal(i)
}

// This routing experiment separates least-decimal scales and stores signed deltas
// with independent histories. The tags are compressed together with the payload,
// so no point-fast claim applies to this mode.
func routes(xs []uint64, w int) []byte {
	tag := make([]byte, len(xs))
	var prev [len(powers)]int64
	var tail []byte
	for i, u := range xs {
		for s := range powers {
			if v, ok := number(u, w, s); ok {
				tag[i] = byte(s + 1)
				tail = binary.AppendVarint(tail, v-prev[s])
				prev[s] = v
				break
			}
		}
		if tag[i] == 0 {
			var a [8]byte
			put(a[:], w, u)
			tail = append(tail, a[:w]...)
		}
	}
	return append(tag, tail...)
}
func unroutes(b []byte, w, n int) ([]byte, error) {
	if len(b) < n {
		return nil, bad
	}
	tag := b[:n]
	b = b[n:]
	out := make([]byte, n*w)
	var prev [len(powers)]int64
	for i, k := range tag {
		if k == 0 {
			if len(b) < w {
				return nil, bad
			}
			copy(out[i*w:], b[:w])
			b = b[w:]
			continue
		}
		if int(k) > len(powers) {
			return nil, bad
		}
		d, h := binary.Varint(b)
		if h <= 0 || d < -(1<<53) || d > 1<<53 {
			return nil, bad
		}
		b = b[h:]
		s := k - 1
		v := prev[s] + d
		if v < -(1<<52) || v > 1<<52 {
			return nil, bad
		}
		prev[s] = v
		put(out[i*w:], w, decodeNum(v, w, int(s)))
	}
	if len(b) != 0 {
		return nil, bad
	}
	return out, nil
}
func words(src []byte, w int) []uint64 {
	xs := make([]uint64, len(src)/w)
	for i := range xs {
		xs[i] = word(src[i*w:], w)
	}
	return xs
}
func (c *Compressor) encode(src []byte, w, mode int) []byte {
	var payload []byte
	switch mode {
	case raw:
		payload = src
	case deflate:
		payload = c.press(src)
	case shuffle:
		payload = c.press(dance(src, w, 0, false))
	case adjacent:
		payload = c.press(dance(src, w, 1, false))
	case repeatXOR:
		payload = c.press(rle(src, w))
	case forOne:
		payload = toTable(words(src, w), w)
	case forRoutes:
		payload = c.press(routes(words(src, w), w))
	case xorStride:
		// Choose fixed lag cheaply on a spread sample via shared XOR byte counts.
		stride := 1
		win := -1
		n := len(src) / w
		for _, s := range []int{1, 2, 4, 8, 16, 32} {
			if s >= n {
				break
			}
			score := 0
			for i := s; i < n; i += max(1, n/256) {
				score += bits.LeadingZeros64(word(src[i*w:], w)^word(src[(i-s)*w:], w)) + bits.TrailingZeros64(word(src[i*w:], w)^word(src[(i-s)*w:], w))
			}
			if score > win {
				win = score
				stride = s
			}
		}
		payload = append([]byte{byte(stride)}, c.press(dance(src, w, stride, false))...)
	}
	out := make([]byte, 1, len(payload)+5)
	out[0] = byte(mode)
	out = append(out, payload...)
	return le.AppendUint32(out, crc32.ChecksumIEEE(out))
}
func (c *Compressor) sampled(src []byte, w int) []byte {
	n := len(src) / w
	sampleN := min(256, n)
	ss := make([]byte, sampleN*w)
	// Four contiguous windows preserve most local repetitions in the method probe.
	for i := 0; i < sampleN; i++ {
		q := i
		if sampleN >= 4 {
			seg := sampleN / 4
			k := i / seg
			if k > 3 {
				k = 3
			}
			q = (n-sampleN)*k/3 + i
		}
		copy(ss[i*w:], src[q*w:q*w+w])
	}
	winner := raw
	low := math.MaxInt
	for j := raw; j <= xorStride; j++ {
		p := c.encode(ss, w, j)
		score := len(p)
		if score < low {
			low = score
			winner = j
		}
	}
	comp := c.encode(src, w, winner)
	plain := c.encode(src, w, raw)
	if len(plain) < len(comp) {
		return plain
	}
	return comp
}
func payload(p []byte) (int, []byte, error) {
	if len(p) < 5 {
		return 0, nil, bad
	}
	k := len(p) - 4
	if crc32.ChecksumIEEE(p[:k]) != le.Uint32(p[k:]) {
		return 0, nil, bad
	}
	return int(p[0]), p[1:k], nil
}
func decode(p []byte, w, n int) ([]byte, error) {
	if w != 4 && w != 8 || n < 1 || n > 16384 {
		return nil, bad
	}
	m, b, e := payload(p)
	if e != nil {
		return nil, e
	}
	switch m {
	case raw:
		if len(b) == w*n {
			return b, nil
		}
	case deflate, shuffle, adjacent, xorStride:
		stride := 0
		if m == adjacent {
			stride = 1
		}
		if m == xorStride {
			if len(b) == 0 || b[0] == 0 || b[0] > 32 {
				return nil, bad
			}
			stride = int(b[0])
			b = b[1:]
		}
		t, e := inflate(b, w*n)
		if e != nil || len(t) != w*n {
			return nil, bad
		}
		if m == deflate {
			return t, nil
		}
		return dance(t, w, stride, true), nil
	case repeatXOR:
		t, e := inflate(b, 11*n)
		if e != nil {
			return nil, e
		}
		return unrle(t, w, n)
	case forOne:
		t, e := getTable(b, w, n)
		if e != nil {
			return nil, e
		}
		out := make([]byte, n*w)
		stride := w + 2
		at := 0
		for i := 0; i < n; i++ {
			var v uint64
			if at < len(t.ex) && int(le.Uint16(t.ex[at:])) == i {
				v = word(t.ex[at+2:], w)
				at += stride
			} else {
				v, e = t.normal(i)
				if e != nil {
					return nil, e
				}
			}
			put(out[i*w:], w, v)
		}
		return out, nil
	case forRoutes:
		t, e := inflate(b, 11*n)
		if e != nil {
			return nil, e
		}
		return unroutes(t, w, n)
	}
	return nil, bad
}

type Frame struct {
	start, n int
	p        []byte
	parsed   direct
}

var sink uint64

func percentile(xs []int64, q int) int64 {
	sort.Slice(xs, func(i, j int) bool { return xs[i] < xs[j] })
	return xs[(len(xs)-1)*q/100]
}
func run(path string, w, g int) {
	src, e := os.ReadFile(path)
	if e != nil || len(src)%w != 0 || len(src) == 0 {
		panic(path)
	}
	const runs = 256
	all := make([][]Frame, len(names))
	var c Compressor
	for pos := 0; pos < len(src); pos += g {
		plain := src[pos:min(pos+g, len(src))]
		n := len(plain) / w
		best := Frame{}
		rawBest := Frame{}
		for j := raw; j <= xorStride; j++ {
			p := c.encode(plain, w, j)
			decoded, e := decode(p, w, n)
			if e != nil || !bytes.Equal(plain, decoded) {
				panic(fmt.Sprintf("%s %d n=%d g=%d e=%v", path, j, n, g, e))
			}
			f := Frame{pos, n, p, direct{}}
			if j == forOne {
				f.parsed, e = getTable(p[1:len(p)-4], w, n)
				if e != nil {
					panic(e)
				}
				for i := 0; i < n; i++ {
					v, e := f.parsed.point(i)
					if e != nil || v != word(plain[i*w:], w) {
						panic("direct")
					}
				}
			}
			all[j] = append(all[j], f)
			if j == raw || len(p) < len(best.p) {
				best = f
			}
			if j == raw {
				rawBest = f
			}
		}
		all[len(names)-2] = append(all[len(names)-2], best)
		p := c.sampled(plain, w)
		decoded, e := decode(p, w, n)
		if e != nil || !bytes.Equal(plain, decoded) {
			panic("adaptive")
		}
		f := Frame{pos, n, p, direct{}}
		if p[0] == forOne {
			f.parsed, e = getTable(p[1:len(p)-4], w, n)
			if e != nil {
				panic(e)
			}
		}
		if len(p) > len(rawBest.p) {
			panic("raw cap")
		}
		all[len(names)-1] = append(all[len(names)-1], f)
	}
	rng := rand.New(rand.NewSource(54))
	type Q struct{ b, i int }
	qs := make([]Q, runs)
	for k := range qs {
		b := rng.Intn(len(all[0]))
		qs[k] = Q{b, rng.Intn(all[0][b].n)}
	}
	for j, ff := range all {
		// Directory model: 16-byte global header plus 8-byte offset per block plus end.
		stored := 24 + 8*len(ff)
		counts := [8]int{}
		exc := 0
		for _, f := range ff {
			stored += len(f.p)
			counts[f.p[0]]++
			exc += f.parsed.count
		}
		var tRead, tDecode []int64
		var fetched int
		for _, q := range qs {
			f := ff[q.b]
			expected := word(src[f.start+q.i*w:], w)
			at := time.Now()
			var v uint64
			switch f.p[0] {
			case forOne:
				m, b, e := payload(f.p)
				if m != forOne || e != nil {
					panic("frame")
				}
				t, e := getTable(b, w, f.n)
				if e != nil {
					panic(e)
				}
				v, e = t.point(q.i)
				if e != nil {
					panic(e)
				}
			case raw:
				_, b, e := payload(f.p)
				if e != nil {
					panic(e)
				}
				v = word(b[q.i*w:], w)
			default:
				b, e := decode(f.p, w, f.n)
				if e != nil {
					panic(e)
				}
				v = word(b[q.i*w:], w)
			}
			tRead = append(tRead, time.Since(at).Nanoseconds())
			fetched += len(f.p)
			if v != expected {
				panic("point")
			}
			at = time.Now()
			b, e := decode(f.p, w, f.n)
			tDecode = append(tDecode, time.Since(at).Nanoseconds())
			if e != nil {
				panic(e)
			}
			sink ^= word(b[q.i*w:], w)
		}
		avg := 0
		if counts[raw]+counts[forOne] == len(ff) {
			at := time.Now()
			for range 32 {
				for _, q := range qs {
					f := ff[q.b]
					if f.p[0] == raw {
						sink ^= word(f.p[1+q.i*w:], w)
					} else {
						v, e := f.parsed.point(q.i)
						if e != nil {
							panic(e)
						}
						sink ^= v
					}
				}
			}
			avg = int(time.Since(at).Nanoseconds()) / (32 * runs)
		}
		fmt.Printf("%s\t%d\t%d\t%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%v\n", filepath.Base(path), g, w, names[j], len(src), len(ff), stored, fetched/runs, percentile(tRead, 50), percentile(tRead, 95), percentile(tDecode, 50), avg, counts)
		_ = exc
	}
}
func main() {
	if len(os.Args) < 2 {
		panic("directory of LE .f32/.f64 slices required")
	}
	files, e := filepath.Glob(filepath.Join(os.Args[1], "*.f[36][24]"))
	if e != nil || len(files) == 0 {
		panic("no corpus")
	}
	fmt.Println("file\tblock\tword\tmode\toriginal_B\tblocks\tstored_B\tpoint_fetched_avg_B\tpoint_p50_ns\tpoint_p95_ns\tdecode_p50_ns\tverified_cached_point_ns\tmode_counts")
	for _, p := range files {
		w := 8
		if filepath.Ext(p) == ".f32" {
			w = 4
		}
		for _, g := range []int{4096, 16384, 65536} {
			run(p, w, g)
		}
	}
}
