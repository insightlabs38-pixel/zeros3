package packmodel

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
	"math/rand/v2"
	"os"
	"testing"
)

const rankStrideBytes = 2
const rankEntryBytes = 10 // exact uint64 physical delta + uint16 metadata cursor

func makeRanked(raw []byte, stride int) ([]byte, error) {
	if stride < 1 || stride > maxRows {
		return nil, errors.New("stride")
	}
	p, e := frame(raw, "elide")
	if e != nil {
		return nil, e
	}
	n := len(raw) / row
	at := hdr + n*32
	t := make([]byte, rankStrideBytes, rankStrideBytes+rankEntryBytes*((n+stride-1)/stride))
	binary.LittleEndian.PutUint16(t, uint16(stride))
	base := binary.LittleEndian.Uint64(raw[32:])
	cursor := 0
	for i := 0; i < n; i++ {
		a := raw[i*row:][:row]
		if i%stride == 0 {
			delta := binary.LittleEndian.Uint64(a[32:]) - base
			if cursor > 65535 {
				return nil, errors.New("cursor")
			}
			t = binary.LittleEndian.AppendUint64(t, delta)
			t = binary.LittleEndian.AppendUint16(t, uint16(cursor))
		}
		s, l := binary.LittleEndian.Uint32(a[40:]), binary.LittleEndian.Uint32(a[44:])
		cursor += 1 + uvarSize(s)
		if s != l {
			cursor += uvarSize(l)
		}
	}
	out := make([]byte, 0, len(p)+len(t))
	out = append(out, p[:at]...)
	out = append(out, t...)
	out = append(out, p[at:]...)
	binary.LittleEndian.PutUint32(out[12:], crc32.Update(crc32.Checksum(out[:12], table), table, out[hdr:]))
	return out, nil
}
func uvarSize(x uint32) int {
	n := 1
	for x >= 128 {
		x >>= 7
		n++
	}
	return n
}
func countPoint(f []byte, k int) (int, error) {
	if len(f) < hdr {
		return 0, errors.New("frame")
	}
	n := int(binary.LittleEndian.Uint32(f[8:]))
	if n < 1 || n > maxRows || k < 0 || k >= n {
		return 0, errors.New("position")
	}
	crc := crc32.Update(crc32.Checksum(f[:12], table), table, f[hdr:])
	if binary.LittleEndian.Uint32(f[12:]) != crc {
		return 0, errors.New("crc")
	}
	return n, nil
}
func fixedFramePoint(f []byte, k int) ([row]byte, error) {
	n, e := countPoint(f, k)
	if e != nil {
		return [row]byte{}, e
	}
	if len(f) != hdr+n*row {
		return [row]byte{}, errors.New("fixed frame")
	}
	return [row]byte(f[hdr+k*row:]), nil
}
func rankedPoint(f []byte, k int) ([row]byte, error) {
	var out [row]byte
	n, e := countPoint(f, k)
	if e != nil {
		return out, e
	}
	pos := binary.LittleEndian.Uint64(f[:8])
	at := hdr + 32*n
	if len(f) < at+rankStrideBytes {
		return out, errors.New("rank frame")
	}
	h := f[hdr:at]
	stride := int(binary.LittleEndian.Uint16(f[at:]))
	if stride < 1 || stride > maxRows {
		return out, errors.New("stride")
	}
	at += rankStrideBytes
	end := at + rankEntryBytes*((n+stride-1)/stride)
	if end > len(f) {
		return out, errors.New("rank directory")
	}
	ent := f[at+rankEntryBytes*(k/stride):][:rankEntryBytes]
	delta, cursor := binary.LittleEndian.Uint64(ent), int(binary.LittleEndian.Uint16(ent[8:]))
	if pos > ^uint64(0)-delta || cursor >= len(f)-end {
		return out, errors.New("anchor")
	}
	pos += delta
	d := f[end+cursor:]
	for i := k / stride * stride; i <= k; i++ {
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
		if i == k {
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
func TestLR190RankExact(t *testing.T) {
	p := os.Getenv("LR189_NATIVE")
	if p == "" {
		t.Skip("fixture")
	}
	raw, e := native(p)
	if e != nil {
		t.Fatal(e)
	}
	r := rand.New(rand.NewPCG(91, 456))
	for z := range 512 {
		k := r.IntN(len(raw) / row)
		n := min(1+r.IntN(1024), len(raw)/row-k)
		a := raw[k*row:][:n*row]
		for _, s := range []int{1, 8, 16, 32, 128} {
			f, e := makeRanked(a, s)
			if e != nil {
				t.Fatal(e)
			}
			for _, i := range []int{0, n - 1, r.IntN(n)} {
				got, e := rankedPoint(f, i)
				if e != nil || !bytes.Equal(got[:], a[i*row:][:row]) {
					t.Fatal(z, s, i, e)
				}
			}
			f[r.IntN(len(f))] ^= 1
			if _, e = rankedPoint(f, 0); e == nil {
				t.Fatal("CRC unexpectedly accepted")
			}
		}
	}
}
func BenchmarkLR190RankPoint(b *testing.B) {
	p := os.Getenv("LR189_NATIVE")
	if p == "" {
		return
	}
	raw, e := native(p)
	if e != nil {
		b.Fatal(e)
	}
	for _, n := range []int{64, 256, 1024} {
		for _, a := range []struct {
			name  string
			s     int
			point func([]byte, int) ([row]byte, error)
		}{
			{"fixed-frame", 0, fixedFramePoint}, {"plain", -1, locateElide}, {"stride8", 8, rankedPoint}, {"stride16", 16, rankedPoint}, {"stride32", 32, rankedPoint},
		} {
			var frames [][]byte
			total := 0
			for k := 0; k < len(raw); k += n * row {
				block := raw[k:min(k+n*row, len(raw))]
				var f []byte
				if a.s > 0 {
					f, e = makeRanked(block, a.s)
				} else {
					m := "fixed"
					if a.s < 0 {
						m = "elide"
					}
					f, e = frame(block, m)
				}
				if e != nil {
					b.Fatal(e)
				}
				frames = append(frames, f)
				total += len(f)
			}
			rng := rand.New(rand.NewPCG(99, 14))
			order := make([]int, 2048)
			for i := range order {
				order[i] = rng.IntN(len(raw) / row)
			}
			b.Run(fmt.Sprintf("%d/%s", n, a.name), func(b *testing.B) {
				i := 0
				b.ReportAllocs()
				for b.Loop() {
					k := order[i%len(order)]
					i++
					got, e := a.point(frames[k/n], k%n)
					if e != nil {
						b.Fatal(e)
					}
					pointSink = got
				}
				b.ReportMetric(float64(total+8*(len(frames)+1)), "stored_B")
			})
		}
	}
}

func TestLR190WidePhysicalOffsets(t *testing.T) {
	const n = 1024
	a := make([]byte, n*row)
	x := uint64(1) << 43
	r := rand.New(rand.NewPCG(1345, 90))
	for i := 0; i < n; i++ {
		s, l := uint32(1+r.IntN(4<<20)), uint32(1+r.IntN(4<<20))
		if i%3 == 0 {
			l = s
		}
		p := a[i*row:][:row]
		for j := range p[:32] {
			p[j] = byte(r.Uint32())
		}
		binary.LittleEndian.PutUint64(p[32:], x)
		binary.LittleEndian.PutUint32(p[40:], s)
		binary.LittleEndian.PutUint32(p[44:], l)
		p[48] = byte(i % 8)
		x += uint64(s) + 44
	}
	for _, s := range []int{1, 8, 16, 32, 64, 1024} {
		f, e := makeRanked(a, s)
		if e != nil {
			t.Fatal(e)
		}
		for i := 0; i < n; i++ {
			got, e := rankedPoint(f, i)
			if e != nil || !bytes.Equal(got[:], a[i*row:][:row]) {
				t.Fatal(s, i, e)
			}
		}
	}
}

func BenchmarkLR190FilePoint(b *testing.B) {
	p := os.Getenv("LR189_NATIVE")
	if p == "" {
		return
	}
	raw, e := native(p)
	if e != nil {
		b.Fatal(e)
	}
	for _, n := range []int{64, 256} {
		for _, a := range []string{"bare-52", "fixed-frame", "stride16"} {
			f, e := os.CreateTemp(b.TempDir(), "index-")
			if e != nil {
				b.Fatal(e)
			}
			var ends []int64
			var off int64
			var maxBlock int
			if a == "bare-52" {
				if _, e = f.Write(raw); e != nil {
					b.Fatal(e)
				}
			} else {
				for k := 0; k < len(raw); k += n * row {
					block := raw[k:min(k+n*row, len(raw))]
					var page []byte
					if a == "fixed-frame" {
						page, e = frame(block, "fixed")
					} else {
						page, e = makeRanked(block, 16)
					}
					if e != nil {
						b.Fatal(e)
					}
					ends = append(ends, off)
					off += int64(len(page))
					maxBlock = max(maxBlock, len(page))
					if _, e = f.Write(page); e != nil {
						b.Fatal(e)
					}
				}
				ends = append(ends, off)
			}
			if e = f.Sync(); e != nil {
				b.Fatal(e)
			}
			b.Run(fmt.Sprintf("%d/%s", n, a), func(b *testing.B) {
				r := rand.New(rand.NewPCG(99, 14))
				var order [2048]int
				var read int64
				for i := range order {
					k := r.IntN(len(raw) / row)
					order[i] = k
					if a == "bare-52" {
						read += row
					} else {
						read += ends[k/n+1] - ends[k/n]
					}
				}
				buf := make([]byte, maxBlock)
				i := 0
				b.ReportAllocs()
				for b.Loop() {
					k := order[i%len(order)]
					i++
					if a == "bare-52" {
						if _, e = f.ReadAt(pointSink[:], int64(k*row)); e != nil {
							b.Fatal(e)
						}
						continue
					}
					lo, hi := ends[k/n], ends[k/n+1]
					page := buf[:hi-lo]
					if _, e = f.ReadAt(page, lo); e != nil {
						b.Fatal(e)
					}
					if a == "fixed-frame" {
						pointSink, e = fixedFramePoint(page, k%n)
					} else {
						pointSink, e = rankedPoint(page, k%n)
					}
					if e != nil {
						b.Fatal(e)
					}
				}
				if i > 0 {
					k := order[(i-1)%len(order)]
					if !bytes.Equal(pointSink[:], raw[k*row:][:row]) {
						b.Fatal("file point not exact")
					}
				}
				b.ReportMetric(float64(read)/float64(len(order)), "read_B/op")
			})
			if e = f.Close(); e != nil {
				b.Fatal(e)
			}
		}
	}
}
