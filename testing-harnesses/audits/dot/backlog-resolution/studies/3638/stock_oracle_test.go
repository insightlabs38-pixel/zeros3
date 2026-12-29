package main
import("bytes";"compress/flate";"encoding/binary";"errors";"io";"sort";"sync")
func lr51Fields(dst, src []byte, w int, decode bool) {
	n := len(src) / w
	if w == 2 {
		for i := 0; i < n; i++ {
			if decode {
				e, r := src[i], src[n+i]
				dst[2*i], dst[2*i+1] = e<<7|r&127, e>>1|r&128
			} else {
				a, b := src[2*i], src[2*i+1]
				dst[i], dst[n+i] = b<<1|a>>7, a&127|b&128
			}
		}
		return
	}
	for i := 0; i < n; i++ {
		if decode {
			e := src[i]
			dst[4*i], dst[4*i+1], dst[4*i+2], dst[4*i+3] = src[n+i], src[2*n+i], e<<7|src[3*n+i]&127, e>>1|src[3*n+i]&128
		} else {
			a, b, c, d := src[4*i], src[4*i+1], src[4*i+2], src[4*i+3]
			dst[i], dst[n+i], dst[2*n+i], dst[3*n+i] = d<<1|c>>7, a, b, c&127|d&128
		}
	}
}

// Bitshuffle keeps ragged groups of <8 elements as a literal tail.
func lr51Bits(dst, src []byte, w int, decode bool) {
	n := len(src) / w
	groups := n / 8
	for byteNo := 0; byteNo < w; byteNo++ {
		for group := 0; group < groups; group++ {
			if decode {
				for j := 0; j < 8; j++ {
					var val byte
					for b := 0; b < 8; b++ {
						val |= (src[(8*byteNo+b)*groups+group] >> j & 1) << b
					}
					dst[(8*group+j)*w+byteNo] = val
				}
			} else {
				for b := 0; b < 8; b++ {
					var val byte
					for j := 0; j < 8; j++ {
						val |= (src[(8*group+j)*w+byteNo] >> b & 1) << j
					}
					dst[(8*byteNo+b)*groups+group] = val
				}
			}
		}
	}
	copy(dst[groups*8*w:], src[groups*8*w:])
}

// Exp15 is a standalone price trial, not an engine format. Symbols 0..14
// store a codebook index; symbol 15 adds its full exponent to the tail.
func lr51Exp15(src []byte) []byte {
	n := len(src) / 2
	var counts [256]int
	data := make([]byte, len(src))
	lr51Fields(data, src, 2, false)
	for _, e := range data[:n] {
		counts[e]++
	}
	order := make([]int, 256)
	for i := range order {
		order[i] = i
	}
	sort.Slice(order, func(i, j int) bool {
		a, b := order[i], order[j]
		if counts[a] != counts[b] {
			return counts[a] > counts[b]
		}
		return a < b
	})
	dst := binary.AppendUvarint(nil, uint64(n))
	var ids [256]byte
	for i := range ids {
		ids[i] = 15
	}
	for i, e := range order[:15] {
		dst = append(dst, byte(e))
		ids[e] = byte(i)
	}
	at := len(dst)
	dst = append(dst, make([]byte, (n+1)/2)...)
	dst = append(dst, data[n:]...)
	for i, e := range data[:n] {
		id := ids[e]
		dst[at+i/2] |= id << (4 * (i % 2))
		if id == 15 {
			dst = append(dst, e)
		}
	}
	return dst
}
func lr51Unexp15(dst, data []byte) error {
	n, r := binary.Uvarint(data)
	if r <= 0 || n != uint64(len(dst)/2) {
		return errors.New("exp15 length")
	}
	start := r + 15
	half := (int(n) + 1) / 2
	end := start + half + int(n)
	if end > len(data) {
		return io.ErrUnexpectedEOF
	}
	var seen [256]bool
	for _, e := range data[r:start] {
		if seen[e] {
			return errors.New("duplicate exponent")
		}
		seen[e] = true
	}
	tail := data[end:]
	for i := 0; i < int(n); i++ {
		id := data[start+i/2] >> (4 * (i % 2)) & 15
		var e byte
		if id == 15 {
			if len(tail) == 0 {
				return io.ErrUnexpectedEOF
			}
			e = tail[0]
			tail = tail[1:]
		} else {
			e = data[r+int(id)]
		}
		b := data[start+half+i]
		dst[2*i], dst[2*i+1] = e<<7|b&127, e>>1|b&128
	}
	if len(tail) != 0 {
		return errors.New("trailing exponent escapes")
	}
	return nil
}

// Compact codebook trial: the top type descriptor is one 15-value
// contiguous exponent interval. All other bit patterns use exact escapes.
func lr51ExpWindow(src []byte) []byte {
	n := len(src) / 2
	var count [256]int
	p := make([]byte, len(src))
	lr51Fields(p, src, 2, false)
	for _, e := range p[:n] {
		count[e]++
	}
	sum := 0
	for i := 0; i < 15; i++ {
		sum += count[i]
	}
	low, best := 0, sum
	for i := 1; i+14 < 256; i++ {
		sum += count[i+14] - count[i-1]
		if sum > best {
			low, best = i, sum
		}
	}
	f := binary.AppendUvarint([]byte{6}, uint64(n))
	f = append(f, byte(low))
	at := len(f)
	f = append(f, make([]byte, (n+1)/2)...)
	f = append(f, p[n:]...)
	for i, q := range p[:n] {
		e := int(q)
		id := 15
		if e >= low && e < low+15 {
			id = e - low
		} else {
			f = append(f, q)
		}
		f[at+i/2] |= byte(id) << (4 * (i % 2))
	}
	return f
}
func lr51UndoWindow(out, p []byte) error {
	n, k := binary.Uvarint(p)
	if k <= 0 || n != uint64(len(out)/2) || len(p) <= k {
		return errors.New("window header")
	}
	lo := p[k]
	start := k + 1
	half := (int(n) + 1) / 2
	end := start + half + int(n)
	if lo > 241 || end > len(p) {
		return errors.New("window frame")
	}
	tail := p[end:]
	for i := 0; i < int(n); i++ {
		x := p[start+i/2] >> (4 * (i % 2)) & 15
		var e byte
		if x == 15 {
			if len(tail) == 0 {
				return io.ErrUnexpectedEOF
			}
			e = tail[0]
			tail = tail[1:]
		} else {
			e = lo + x
		}
		q := p[start+half+i]
		out[2*i], out[2*i+1] = e<<7|q&127, e>>1|q&128
	}
	if len(tail) != 0 {
		return errors.New("trailing window escapes")
	}
	return nil
}

type lr51HuffWork struct {
	b bytes.Buffer
	w *flate.Writer
}

var lr51HuffPool = sync.Pool{New: func() any {
	v := &lr51HuffWork{}
	var e error
	v.w, e = flate.NewWriter(&v.b, flate.HuffmanOnly)
	if e != nil {
		panic(e)
	}
	return v
}}

func lr51ExpH(src []byte) []byte {
	n := len(src) / 2
	p := make([]byte, len(src))
	lr51Fields(p, src, 2, false)
	work := lr51HuffPool.Get().(*lr51HuffWork)
	defer lr51HuffPool.Put(work)
	work.b.Reset()
	work.w.Reset(&work.b)
	if _, e := work.w.Write(p[:n]); e != nil {
		panic(e)
	}
	if e := work.w.Close(); e != nil {
		panic(e)
	}
	l := work.b.Len()
	out := []byte{5}
	out = binary.AppendUvarint(out, uint64(n))
	out = binary.AppendUvarint(out, uint64(l))
	out = append(out, work.b.Bytes()...)
	out = append(out, p[n:]...)
	return out
}
func lr51UndoH(out, frame []byte) error {
	n, j := binary.Uvarint(frame)
	if j <= 0 || n != uint64(len(out)/2) {
		return errors.New("exponent length")
	}
	f := frame[j:]
	l, k := binary.Uvarint(f)
	if k <= 0 || l > uint64(len(f)-k) || uint64(len(f)-k)-l != n {
		return errors.New("exponent frame")
	}
	buf := make([]byte, len(out))
	raw := bytes.NewReader(f[k : k+int(l)])
	r := flate.NewReader(raw)
	defer r.Close()
	if _, e := io.ReadFull(r, buf[:n]); e != nil {
		return e
	}
	var one [1]byte
	if i, e := r.Read(one[:]); i != 0 || e != io.EOF || raw.Len() != 0 {
		return errors.New("exponent stream length")
	}
	copy(buf[n:], f[k+int(l):])
	lr51Fields(out, buf, 2, true)
	return nil
}

