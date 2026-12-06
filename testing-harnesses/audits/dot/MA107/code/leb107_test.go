package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"hash"
	"os"
	"path/filepath"
	"testing"
)

type ma107ProbeReader struct {
	b     *bytes.Reader
	trace hash.Hash
	off   int64
	fault bool
	count int
}

func (r *ma107ProbeReader) ReadAt(dst []byte, pos int64) (int, error) {
	var row [16]byte
	binary.LittleEndian.PutUint64(row[:8], uint64(pos))
	binary.LittleEndian.PutUint64(row[8:], uint64(len(dst)))
	r.count++
	r.trace.Write(row[:])
	if r.fault && pos <= r.off && pos+int64(len(dst)) > r.off {
		return 0, fmt.Errorf("test source unavailable")
	}
	return r.b.ReadAt(dst, pos)
}

func TestMA107LEBInputs(t *testing.T) {
	raw := make([]byte, 2*(64<<10)+32)
	scratch := make([]byte, 64<<10)
	rr := &ma107ProbeReader{b: bytes.NewReader(raw), trace: sha256.New()}
	h := sha256.New()
	var x uint64 = 9
	cases := 0
	for _, maxLeb := range []int{1, 2, 4, 5, 6} {
		for _, start := range []int64{2, 65532, 65534, 65535, 65536, 65537, int64(len(raw) - 8)} {
			for width := 0; width <= 6; width++ {
				for j := 0; j < 96; j++ {
					for k := int64(0); k < 8; k++ {
						x ^= x << 13
						x ^= x >> 7
						x ^= x << 17
						raw[start+k] = byte(x)
					}
					if j%3 == 1 {
						raw[start] = byte(x & 127)
					}
					if j%3 == 2 {
						for n := int64(0); n < 5; n++ {
							raw[start+n] |= 128
						}
					}
					for _, kind := range []string{"u", "s"} {
						for mul := 0; mul < 4; mul++ {
							r := &repDXwalkSource{r: rr, size: int64(len(raw)), lo: -1, buf: scratch[:0]}
							rr.fault = mul == 3
							rr.off = start
							rr.count = 0
							rr.trace.Reset()
							if mul == 1 {
								_ = r.span(start-1, 1)
							}
							if mul == 2 {
								r = repDXownedWalkSource(raw)
							}
							cur := repDXcur{b: r, p: start, end: start + int64(width), lim: &repDXLimits{MaxLEB: maxLeb}}
							var u uint32
							var n int
							if kind == "u" {
								u, n = cur.leb()
							} else {
								u = uint32(cur.sleb())
								n = int(cur.p - start)
							}
							fmt.Fprintf(h, "%d/%d/%d/%d/%s/%d/%d/%08x/%v/%v/%d/%x\n", maxLeb, start, width, j, kind, mul, n, u, cur.err, r.err, rr.count, rr.trace.Sum(nil))
							cases++
						}
					}
				}
			}
		}
	}
	t.Logf("leb107 cases %d digest %x", cases, h.Sum(nil))
}

var ma107Out *repDXWalked

func BenchmarkMA107Walk(b *testing.B) {
	for _, path := range ma100Files(b) {
		name := filepath.Base(path)
		raw, e := os.ReadFile(path)
		if e != nil {
			b.Fatal(e)
		}
		f, e := repDXParse(bytes.NewReader(raw), int64(len(raw)), repDXLimits{})
		if e != nil {
			b.Fatal(e)
		}
		f.Lim.MaxSlots = 4 << 20
		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				w, e := repDXWalkAtVisit(f, bytes.NewReader(raw), repDXWalkOpts{Offsets: true, Debug: true}, func(repDXSlot) error { return nil })
				if e != nil {
					b.Fatal(e)
				}
				ma107Out = w
			}
		})
	}
}
