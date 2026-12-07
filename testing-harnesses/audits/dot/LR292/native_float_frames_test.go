package floatprobe

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

type arenaFrame struct {
	raw          []byte
	wire         [5][]byte
	best, chosen byte
}

func prep(t testing.TB, p string, w int) []arenaFrame {
	t.Helper()
	b, e := os.ReadFile(p)
	if e != nil {
		t.Fatal(e)
	}
	if len(b)%8 != 0 || len(b) == 0 {
		t.Fatal("bad typed corpus")
	}
	enc, dec := new(Encoder), new(Decoder)
	out := make([]arenaFrame, 0, (len(b)+8*w-1)/(8*w))
	for off := 0; off < len(b); off += w * 8 {
		f := arenaFrame{raw: b[off:min(len(b), off+w*8)]}
		for mode := range 5 {
			f.wire[mode], e = enc.Encode(f.raw, byte(mode))
			if e != nil {
				t.Fatal(e)
			}
			d, e := dec.Decode(f.wire[mode])
			if e != nil || !bytes.Equal(d, f.raw) {
				t.Fatalf("mode %d off %d exact reconstruction err=%v", mode, off, e)
			}
			if mode < 3 && len(f.wire[mode]) < len(f.wire[f.best]) {
				f.best = byte(mode)
			}
			if len(f.wire[mode]) < len(f.wire[f.chosen]) {
				f.chosen = byte(mode)
			}
		}
		out = append(out, f)
	}
	return out
}

func TestExactFrameBoundaries(t *testing.T) {
	for _, n := range []int{1, 127, 128, 511, 512} {
		raw := make([]byte, n*8)
		v := []uint64{0, 1, 1 << 63, 0x7ff0000000000000, 0x7ff8000000000001, 0xfff0000000000000, math.Float64bits(8.1), math.Float64bits(-10.20), math.Float64bits(float64(1<<53) / 100)}
		for i := range n {
			binary.LittleEndian.PutUint64(raw[8*i:], v[i%len(v)])
		}
		ec, dc := new(Encoder), new(Decoder)
		for i := range 5 {
			b, e := ec.Encode(raw, byte(i))
			if e != nil {
				t.Fatal(e)
			}
			got, e := dc.Decode(b)
			if e != nil || !bytes.Equal(got, raw) {
				t.Fatalf("size=%d mode=%d err=%v", n, i, e)
			}
			if _, e = dc.Decode(b[:len(b)-1]); e == nil {
				t.Fatal("short frame was accepted")
			}
		}
	}
}

func TestTypedFrameRate(t *testing.T) {
	dir := os.Getenv("LR292_DATA")
	if dir == "" {
		t.Fatal("required data")
	}
	for _, name := range []string{"m4-training", "m4-held-out", "noaa-mlo"} {
		for _, w := range []int{128, 512} {
			f := prep(t, filepath.Join(dir, name+".f64"), w)
			var base, got, selected, items int
			for _, x := range f {
				base += len(x.wire[x.best]) + 8 // exact u64 frame offset
				got += len(x.wire[x.chosen]) + 8
				items += len(x.raw) / 8
				if x.chosen >= 3 {
					selected++
				}
			}
			t.Logf("LR292 family=%s width=%d frames=%d items=%d baseB=%d chosenB=%d selectedDecimal=%d", name, w, len(f), items, base, got, selected)
		}
	}
}

var sink []byte

func BenchmarkTypedFrame(b *testing.B) {
	dir := os.Getenv("LR292_DATA")
	if dir == "" {
		b.Fatal("required data")
	}
	for _, name := range []string{"m4-training", "m4-held-out", "noaa-mlo"} {
		for _, w := range []int{128, 512} {
			f := prep(b, filepath.Join(dir, name+".f64"), w)
			modes := []string{"baseline-decode", "decimal-or-base-decode", "baseline-encode", "decimal-or-base-encode"}
			if os.Getenv("LR292_REVERSE") == "1" {
				slices.Reverse(modes)
			}
			for _, mode := range modes {
				b.Run(fmt.Sprintf("%s/%d/%s", name, w, mode), func(b *testing.B) {
					enc, dec := new(Encoder), new(Decoder)
					b.ReportAllocs()
					for i := 0; b.Loop(); i++ {
						x := f[(i*17)%len(f)]
						index := x.best
						if mode == "decimal-or-base-decode" || mode == "decimal-or-base-encode" {
							index = x.chosen
						}
						var e error
						if mode == "baseline-encode" || mode == "decimal-or-base-encode" {
							sink, e = enc.Encode(x.raw, index)
						} else {
							sink, e = dec.Decode(x.wire[index])
						}
						if e != nil {
							b.Fatal(e)
						}
					}
				})
			}
		}
	}
}
