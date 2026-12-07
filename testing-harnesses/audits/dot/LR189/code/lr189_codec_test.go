package packmodel

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"math/rand/v2"
	"os"
	"testing"
)

const row = 52
const hdr = 16
const maxRows = 4096

var table = crc32.MakeTable(crc32.Castagnoli)

func frame(raw []byte, mode string) ([]byte, error) {
	if len(raw) == 0 || len(raw)%row != 0 || len(raw)/row > maxRows {
		return nil, errors.New("row shape")
	}
	n := len(raw) / row
	out := make([]byte, hdr, hdr+len(raw))
	binary.LittleEndian.PutUint64(out, binary.LittleEndian.Uint64(raw[32:40]))
	binary.LittleEndian.PutUint32(out[8:], uint32(n))
	if mode == "fixed" {
		out = append(out, raw...)
	} else {
		tail := make([]byte, 0, 6*n)
		pos := binary.LittleEndian.Uint64(raw[32:])
		for i := 0; i < n; i++ {
			a := raw[i*row:][:row]
			s, l, c := binary.LittleEndian.Uint32(a[40:]), binary.LittleEndian.Uint32(a[44:]), a[48]
			if binary.LittleEndian.Uint64(a[32:]) != pos || c >= 128 || a[49]|a[50]|a[51] != 0 {
				return nil, errors.New("row fields")
			}
			if s == l {
				c |= 128
			}
			tail = append(tail, c)
			tail = binary.AppendUvarint(tail, uint64(s))
			if s != l {
				tail = binary.AppendUvarint(tail, uint64(l))
			}
			out = append(out, a[:32]...)
			pos += uint64(s) + 44
		}
		if mode == "sidez" {
			var b bytes.Buffer
			w, e := zlib.NewWriterLevel(&b, 3)
			if e != nil {
				return nil, e
			}
			if _, e = w.Write(tail); e != nil {
				return nil, e
			}
			if e = w.Close(); e != nil {
				return nil, e
			}
			tail = b.Bytes()
		}
		out = append(out, tail...)
	}
	crc := crc32.Update(crc32.Checksum(out[:12], table), table, out[hdr:])
	binary.LittleEndian.PutUint32(out[12:], crc)
	return out, nil
}
func unvar(b []byte) (uint32, int, error) {
	x, n := binary.Uvarint(b)
	if n <= 0 || n > 5 || x > 0xffffffff || n > 1 && b[n-1] == 0 {
		return 0, 0, errors.New("bad varint")
	}
	return uint32(x), n, nil
}

type sideScratch struct {
	file   bytes.Reader
	stream io.ReadCloser
	buf    []byte
}

func (w *sideScratch) unpack(data []byte, bound int) ([]byte, error) {
	w.file.Reset(data)
	var err error
	if w.stream == nil {
		w.stream, err = zlib.NewReader(&w.file)
	} else {
		err = w.stream.(zlib.Resetter).Reset(&w.file, nil)
	}
	if err != nil {
		return nil, err
	}
	if cap(w.buf) < bound+1 {
		w.buf = make([]byte, bound+1)
	}
	out := w.buf[:bound+1]
	n, e := io.ReadFull(w.stream, out)
	cerr := w.stream.Close()
	if n > bound || cerr != nil || e != io.EOF && e != io.ErrUnexpectedEOF {
		return nil, errors.New("side bounds or checksum")
	}
	return out[:n], nil
}
func decode(dest, f []byte, mode string) ([]byte, error) { return decodeReusable(dest, f, mode, nil) }
func decodeReusable(dest, f []byte, mode string, w *sideScratch) ([]byte, error) {
	if len(f) < hdr {
		return nil, errors.New("short frame")
	}
	n := int(binary.LittleEndian.Uint32(f[8:]))
	if n < 1 || n > maxRows {
		return nil, errors.New("row count")
	}
	crc := crc32.Update(crc32.Checksum(f[:12], table), table, f[hdr:])
	if binary.LittleEndian.Uint32(f[12:]) != crc {
		return nil, errors.New("crc")
	}
	body := f[hdr:]
	if mode == "fixed" {
		if len(body) != n*row {
			return nil, errors.New("fixed length")
		}
		return append(dest, body...), nil
	}
	if len(body) < n*32 {
		return nil, errors.New("short hashes")
	}
	hashes, tail := body[:32*n], body[32*n:]
	if mode == "sidez" && w != nil {
		var e error
		tail, e = w.unpack(tail, 11*n)
		if e != nil {
			return nil, e
		}
	} else if mode == "sidez" {
		r, e := zlib.NewReader(bytes.NewReader(tail))
		if e != nil {
			return nil, e
		}
		tail, e = io.ReadAll(io.LimitReader(r, int64(11*n+1)))
		ce := r.Close()
		if e != nil || ce != nil || len(tail) > 11*n {
			return nil, errors.New("side bounds")
		}
	}
	pos := binary.LittleEndian.Uint64(f[:8])
	for i := 0; i < n; i++ {
		if len(tail) == 0 {
			return nil, errors.New("short codec")
		}
		c := tail[0]
		tail = tail[1:]
		s, used, e := unvar(tail)
		if e != nil {
			return nil, e
		}
		tail = tail[used:]
		l := s
		if c&128 == 0 {
			l, used, e = unvar(tail)
			if e != nil {
				return nil, e
			}
			tail = tail[used:]
		}
		if pos > ^uint64(0)-uint64(s)-44 {
			return nil, errors.New("offset overflow")
		}
		dest = append(dest, hashes[i*32:][:32]...)
		dest = binary.LittleEndian.AppendUint64(dest, pos)
		dest = binary.LittleEndian.AppendUint32(dest, s)
		dest = binary.LittleEndian.AppendUint32(dest, l)
		dest = append(dest, c&127, 0, 0, 0)
		pos += uint64(s) + 44
	}
	if len(tail) != 0 {
		return nil, errors.New("trailing side")
	}
	return dest, nil
}
func native(path string) ([]byte, error) {
	b, e := os.ReadFile(path)
	if e != nil {
		return nil, e
	}
	if len(b) < 80 {
		return nil, errors.New("short pack")
	}
	f := b[len(b)-64:]
	start, n := binary.LittleEndian.Uint64(f[16:]), binary.LittleEndian.Uint64(f[8:])
	if start >= uint64(len(b)-64) || uint64(len(b)-64)-start != n*row {
		return nil, errors.New("bad native footer")
	}
	return b[start : len(b)-64], nil
}
func TestLR189ExactAdvanced(t *testing.T) {
	p := os.Getenv("LR189_NATIVE")
	if p == "" {
		t.Skip("native fixture")
	}
	a, e := native(p)
	if e != nil {
		t.Fatal(e)
	}
	rng := rand.New(rand.NewPCG(412, 32))
	var scratch sideScratch
	for i := range 1000 {
		pos := rng.IntN(len(a) / row)
		n := min(1+rng.IntN(256), len(a)/row-pos)
		raw := a[pos*row:][:n*row]
		for _, m := range []string{"fixed", "elide", "sidez"} {
			fr, e := frame(raw, m)
			if e != nil {
				t.Fatal(e)
			}
			out, e := decode(nil, fr, m)
			if m == "sidez" {
				again, err := decodeReusable(nil, fr, m, &scratch)
				if err != nil || !bytes.Equal(again, raw) {
					t.Fatal("reusable", err)
				}
			}
			if e != nil || !bytes.Equal(out, raw) {
				t.Fatal(i, m, e)
			}
			fr[rng.IntN(len(fr))] ^= 1
			if out, e = decode(nil, fr, m); e == nil || out != nil {
				t.Fatal("damaged model page accepted")
			}
		}
	}
}

var sink []byte

func BenchmarkLR189BlockDecode(b *testing.B) {
	for _, key := range []string{"LR189_NATIVE", "LR189_HOLDOUT"} {
		if os.Getenv(key) == "" {
			continue
		}
		a, e := native(os.Getenv(key))
		if e != nil {
			b.Fatal(e)
		}
		for _, n := range []int{64, 256, 1024} {
			for _, variant := range []string{"fixed", "elide", "sidez", "side-reuse"} {
				m := variant
				var w *sideScratch
				if variant == "side-reuse" {
					m = "sidez"
					w = &sideScratch{}
				}
				var pages [][]byte
				total := 0
				for k := 0; k < len(a); k += n * row {
					f, e := frame(a[k:min(len(a), k+n*row)], m)
					if e != nil {
						b.Fatal(e)
					}
					pages = append(pages, f)
					total += len(f)
				}
				b.Run(fmt.Sprintf("%s/%d/%s", key, n, variant), func(b *testing.B) {
					b.SetBytes(int64(len(a)))
					b.ReportAllocs()

					out := make([]byte, 0, len(a))
					for b.Loop() {
						out = out[:0]
						for _, f := range pages {
							out, e = decodeReusable(out, f, m, w)
							if e != nil {
								b.Fatal(e)
							}
						}
						sink = out
					}
					b.ReportMetric(float64(total+8*(len(pages)+1)), "stored_B")
					if !bytes.Equal(a, out) {
						b.Fatal("exact")
					}
				})
			}
		}
	}
}

// locateElide is a point read on an already validated page. Recheck the
// page checksum, but avoid materializing rows after the requested one.
func locateElide(f []byte, index int) ([row]byte, error) {
	var out [row]byte
	if len(f) < hdr {
		return out, errors.New("short frame")
	}
	n := int(binary.LittleEndian.Uint32(f[8:]))
	if n < 1 || n > maxRows || index < 0 || index >= n || len(f) < hdr+n*32 {
		return out, errors.New("row count")
	}
	crc := crc32.Update(crc32.Checksum(f[:12], table), table, f[hdr:])
	if binary.LittleEndian.Uint32(f[12:]) != crc {
		return out, errors.New("crc")
	}
	pos := binary.LittleEndian.Uint64(f)
	h, d := f[hdr:hdr+n*32], f[hdr+n*32:]
	for i := 0; i <= index; i++ {
		if len(d) == 0 {
			return out, errors.New("short")
		}
		c := d[0]
		d = d[1:]
		s, u, e := unvar(d)
		if e != nil {
			return out, e
		}
		d = d[u:]
		l := s
		if c&128 == 0 {
			l, u, e = unvar(d)
			if e != nil {
				return out, e
			}
			d = d[u:]
		}
		if pos > ^uint64(0)-uint64(s)-44 {
			return out, errors.New("offset")
		}
		if i == index {
			copy(out[:32], h[i*32:][:32])
			binary.LittleEndian.PutUint64(out[32:], pos)
			binary.LittleEndian.PutUint32(out[40:], s)
			binary.LittleEndian.PutUint32(out[44:], l)
			out[48] = c & 127
			return out, nil
		}
		pos += uint64(s) + 44
	}
	return out, errors.New("row")
}

var pointSink [row]byte

func BenchmarkLR189Point(b *testing.B) {
	key := "LR189_NATIVE"
	if os.Getenv(key) == "" {
		return
	}
	a, e := native(os.Getenv(key))
	if e != nil {
		b.Fatal(e)
	}
	for _, n := range []int{64, 256, 1024} {
		var pages, side [][]byte
		for k := 0; k < len(a); k += n * row {
			raw := a[k:min(len(a), k+n*row)]
			f, e := frame(raw, "elide")
			if e != nil {
				b.Fatal(e)
			}
			pages = append(pages, f)
			f, e = frame(raw, "sidez")
			if e != nil {
				b.Fatal(e)
			}
			side = append(side, f)
		}
		r := rand.New(rand.NewPCG(97, 82))
		var order [2048]int
		for i := range order {
			k := r.IntN(len(a) / row)
			order[i] = k
			got, e := locateElide(pages[k/n], k%n)
			if e != nil || !bytes.Equal(got[:], a[k*row:][:row]) {
				b.Fatal("point exact", e)
			}
		}
		for _, mode := range []string{"fixed-cached", "elide-page", "sidez-full-page", "sidez-reuse-page"} {
			b.Run(fmt.Sprintf("%d/%s", n, mode), func(b *testing.B) {
				i := 0
				out := make([]byte, 0, n*row)
				var w sideScratch
				b.ReportAllocs()
				for b.Loop() {
					k := order[i%len(order)]
					i++
					switch mode {
					case "fixed-cached":
						copy(pointSink[:], a[k*row:][:row])
					case "elide-page":
						pointSink, e = locateElide(pages[k/n], k%n)
						if e != nil {
							b.Fatal(e)
						}
					case "sidez-full-page", "sidez-reuse-page":
						var use *sideScratch
						if mode == "sidez-reuse-page" {
							use = &w
						}
						out, e = decodeReusable(out[:0], side[k/n], "sidez", use)
						if e != nil {
							b.Fatal(e)
						}
						copy(pointSink[:], out[k%n*row:][:row])
					}
				}
			})
		}
	}
}
