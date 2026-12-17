package digits

import (
	"bytes"
	"encoding/hex"
	"math"
	"math/bits"
	"math/rand/v2"
	"strconv"
	"testing"
)

var powers = [...]uint64{1, 10, 100, 1000, 10000, 100000, 1000000, 10000000, 100000000, 1000000000, 10000000000,
	100000000000, 1000000000000, 10000000000000, 100000000000000, 1000000000000000, 10000000000000000,
	100000000000000000, 1000000000000000000, 10000000000000000000}

func logarithmic(n int64) int {
	u := uint64(n)
	k := (bits.Len64(u) * 1233) >> 12
	if u < powers[k] && k > 0 {
		k--
	}
	return k + 1
}
func ladder(n int64) int {
	if n < 10000 {
		if n < 100 {
			if n < 10 {
				return 1
			}
			return 2
		}
		if n < 1000 {
			return 3
		}
		return 4
	}
	if n < 1000000 {
		if n < 100000 {
			return 5
		}
		return 6
	}
	return logarithmic(n)
}
func appendLen(n int64) int {
	var tmp [24]byte
	return len(strconv.AppendInt(tmp[:0], n, 10))
}

func TestLR1184Digits(t *testing.T) {
	for i, p := range powers {
		for o := -2; o <= 2; o++ {
			q := int64(p) + int64(o)
			if i >= 19 || q < 0 {
				continue
			}
			for _, f := range []func(int64) int{logarithmic, ladder} {
				if f(q) != appendLen(q) {
					t.Fatalf("wrong at %d", q)
				}
			}
		}
	}
	r := rand.New(rand.NewPCG(641, 791))
	for i := 0; i < 120000; i++ {
		q := r.Int64N(math.MaxInt64)
		if logarithmic(q) != appendLen(q) || ladder(q) != appendLen(q) {
			t.Fatalf("wrong sample %d", q)
		}
	}
}
func render(dst []byte, lengths []int64, raw []byte, digits func(int64) int) []byte {
	const pre = `{"sha256":"`
	const mid = `","length":`
	const record = len(pre) + 64 + len(mid) + 1
	n := len("[]")
	for i, x := range lengths {
		n += record + digits(x)
		if i > 0 {
			n++
		}
	}
	dst = append(dst, '[')
	for i, x := range lengths {
		if i > 0 {
			dst = append(dst, ',')
		}
		dst = append(dst, pre...)
		dst = hex.AppendEncode(dst, raw[i*32:i*32+32])
		dst = append(dst, mid...)
		dst = strconv.AppendInt(dst, x, 10)
		dst = append(dst, '}')
	}
	dst = append(dst, ']')
	if len(dst) != n {
		panic("exact declared length mismatch")
	}
	return dst
}

var result []byte

func BenchmarkLR1184(b *testing.B) {
	const count = 8193
	r := rand.New(rand.NewPCG(711, 397))
	raw := make([]byte, 32*count)
	for i := range raw {
		raw[i] = byte(r.Uint32())
	}
	for _, kind := range []string{"cdc", "wide", "zeros"} {
		lengths := make([]int64, count)
		for i := range lengths {
			switch kind {
			case "cdc":
				lengths[i] = int64(16384 + r.Uint32N(245761))
			case "wide":
				lengths[i] = r.Int64N(math.MaxInt64)
			case "zeros":
				if i%16 == 0 {
					lengths[i] = r.Int64N(262145)
				}
			}
		}
		control := render(nil, lengths, raw, appendLen)
		for _, m := range []struct {
			name  string
			count func(int64) int
		}{{"append", appendLen}, {"ladder", ladder}, {"log", logarithmic}, {"append-repeat", appendLen}} {
			b.Run(kind+"/"+m.name, func(b *testing.B) {
				dst := make([]byte, 0, len(control))
				if !bytes.Equal(render(dst, lengths, raw, m.count), control) {
					b.Fatal("serialization differs")
				}
				b.ReportAllocs()
				b.SetBytes(int64(len(control)))
				for b.Loop() {
					result = render(dst, lengths, raw, m.count)
				}
			})
		}
	}
}
