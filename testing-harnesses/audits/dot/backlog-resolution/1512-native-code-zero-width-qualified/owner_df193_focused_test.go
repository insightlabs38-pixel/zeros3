package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"math/rand/v2"
	"os"
	"testing"
)

func mustOK(t testing.TB, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}
func df193X86(seed uint64, n int) []byte {
	r := rand.New(rand.NewPCG(seed, 193))
	u32 := func(b []byte, v int) []byte { return binary.LittleEndian.AppendUint32(b, uint32(v)) }
	var b []byte
	for len(b) < n {
		if r.IntN(24) == 0 {
			b = append(b, "\x48\x83\xc4\x28\x5b\x5d\xc3\x66\x2e\x0f\x1f\x84\x00\x00\x00\x00\x00\x55\x48\x89\xe5\x53\x48\x83\xec\x28"...)
		}
		reg := byte(r.IntN(4))
		switch r.IntN(14) {
		case 0, 1:
			b = append(b, 0x48, 0x8b, 0x44|reg<<3, 0x24, byte(r.IntN(8)*8))
		case 2:
			b = append(b, 0x48, 0x89, 0x45|reg<<3, -byte(r.IntN(8)*8))
		case 3, 4:
			b = u32(append(b, 0xe8), r.IntN(60)*4096-len(b)-5)
		case 5:
			b = u32(append(b, 0x48, 0x8d, 0x05|reg<<3), 1<<20+r.IntN(90)*48-len(b)-7)
		case 6:
			b = append(b, 0x48, 0x85, 0xc0, 0x74, byte(r.IntN(100)))
		case 7:
			b = u32(append(b, 0x0f, 0x84+byte(r.IntN(2))), r.IntN(3000)-800)
		case 8:
			b = u32(append(b, 0x41, 0xb8|reg), r.IntN(40))
		case 9:
			b = u32(append(b, 0x4c, 0x8b, 0x80|reg<<3|7), 0x100+8*r.IntN(20))
		case 10:
			b = append(b, 0xf2, 0x0f, 0x10, 0x04|reg<<3, 0xc8|reg)
		case 11:
			b = append(b, 0xc5, 0xfd, 0x6f, 0x46|reg<<3, 0x20)
		case 12:
			b = append(b, 0x48, 0x31, 0xc0|reg<<3|reg, 0x48, 0x01, 0xc8)
		case 13:
			b = append(b, 0x66, 0x81, 0x3f, byte(r.IntN(9)), 0, 0x48, 0xb8, 1, 2, 3, byte(r.IntN(256)), 5, 6, 7, 8)
		}
	}
	return b
}

func df193A64(seed uint64, n int) []byte {
	r := rand.New(rand.NewPCG(seed, 194))
	var b []byte
	for len(b) < n {
		pc, reg, off := len(b)/4, uint32(r.IntN(9)), uint32(r.IntN(16))
		w := []uint32{
			0xf9400000 | off<<10 | 31<<5 | reg, 0xf9000000 | off<<10 | 19<<5 | reg, 0xaa0003e0 | reg<<16 | reg>>1,
			0x94000000 | uint32(r.IntN(70)*512-pc)&0x3ffffff, 0x90000000 | uint32(300+r.IntN(9)-pc>>10)<<5&0xffffe0 | reg,
			0x91000000 | off<<14 | reg<<5 | reg, 0xb4000000 | off<<7 | reg, 0x54000001 | off<<8, 0xa9410000 | off<<15 | 31<<5 | reg, 0xd65f03c0,
			0x94000000 | uint32(r.IntN(70)*512-pc)&0x3ffffff, 0x52800000 | off<<5 | reg, 0xf100001f | reg<<5 | off<<10,
		}[r.IntN(13)]
		b = binary.LittleEndian.AppendUint32(b, w)
	}
	return b
}

func df193Exact(t testing.TB, p []byte, form byte, runs []int) int {
	t.Helper()
	e := mcEncoders.Get().(*mcEncoder)
	defer mcEncoders.Put(e)
	e.runs = append(e.runs[:0], runs...)
	z := e.encode([]byte("ab"), p, form)[2:]
	out := bytes.Repeat([]byte{0xa5}, len(p)+40)
	if !mcDecode(out[:len(p):len(p)], z) || !bytes.Equal(out[:len(p)], p) {
		t.Fatalf("form %d of %d bytes comes back wrong", form, len(p))
	}
	if !bytes.Equal(out[len(p):], bytes.Repeat([]byte{0xa5}, 40)) {
		t.Fatal("written past the record")
	}
	return len(z)
}

func TestDF193Instructions(t *testing.T) {
	r := rand.New(rand.NewPCG(2, 193))
	tail := df193X86(3, 64)
	lead := [][]byte{{}, {0x66}, {0x48}, {0x66, 0x48}, {0xf2, 0x41}, {0x2e, 0x66, 0xf0, 0x65}, {0x66, 0x66, 0x66, 0x66, 0x66}, {0x66, 0x66, 0x66, 0x66, 0x4f}}
	maps := [][]byte{{}, {0x0f}, {0x0f, 0x38}, {0x0f, 0x3a}, {0xc5, 0xf9}, {0xc4, 0xe1, 0x7d}, {0xc4, 0xe2, 0x7d}, {0xc4, 0xe3, 0x7d}, {0xc4, 0, 0}, {0x62, 0xf1, 0x7c, 0x48}, {0x62, 0xf3, 0xfd, 0x48}, {0x62, 0xf6, 0, 0}}
	for _, m := range maps {
		var p []byte
		for _, l := range lead {
			for op := range 256 {
				for range 6 {
					p = append(append(append(p, l...), m...), byte(op), byte(r.Uint32()), byte(r.Uint32()))
					p = binary.LittleEndian.AppendUint64(p, r.Uint64())[:len(p)+r.IntN(9)]
				}
			}
		}
		for mod := range 256 {
			p = append(append(append(p, m...), 0x8b, byte(mod), byte(r.Uint32())), tail[:r.IntN(12)]...)
			p = append(append(append(p, m...), 0xf7, byte(mod), byte(r.Uint32())), tail[:r.IntN(12)]...)
		}
		df193Exact(t, append(p, tail...), mcX86, []int{0, len(p) + len(tail)})
	}
}

func TestDF193Golden(t *testing.T) {
	for _, v := range []struct{ file, sum string }{
		{"x86", "f196ee85b8e90103"}, {"a64", "d7cad61ffd6809bc"},
	} {
		z, err := os.ReadFile("testdata/df193/" + v.file + ".rec")
		mustOK(t, err)
		n := binary.LittleEndian.Uint32(z)
		out := make([]byte, n)
		if !mcDecode(out, z[4:]) {
			t.Fatalf("%s does not decode", v.file)
		}
		if sum := sha256.Sum256(out); hex.EncodeToString(sum[:8]) != v.sum {
			t.Fatalf("%s decodes to other bytes", v.file)
		}
	}
}

func TestDF193Columns(t *testing.T) {
	p := df193X86(11, 5000)
	e := new(mcEncoder)
	make1 := func(change func(c *[mcCols][]byte)) []byte {
		e.s.split(p, []int{0, len(p)})
		change(&e.s.col)
		z := binary.AppendUvarint([]byte{mcX86, 2, 0}, uint64(len(p)))
		return bytes.Clone(e.fields(z))
	}
	out := make([]byte, len(p))
	if !mcDecode(out, make1(func(*[mcCols][]byte) {})) || !bytes.Equal(out, p) {
		t.Fatal("the record itself")
	}
	move := func(from, to, n int) func(c *[mcCols][]byte) {
		return func(c *[mcCols][]byte) {
			k := len(c[from]) - n
			c[to] = append(c[to], c[from][k:]...)
			c[from] = c[from][:k]
		}
	}
	for from := range mcCols {
		for to := range mcCols {
			n := 1
			if from >= mcWide && from <= mcImm32 || to >= mcWide && to <= mcImm32 {
				n = 4
			}
			if from != to && mcDecode(out, make1(move(from, to, n))) {
				t.Errorf("%d bytes of column %d in column %d decode", n, from, to)
			}
		}
	}
}

func FuzzDF193Exact(f *testing.F) {
	f.Add(df193X86(1, 3000), byte(4), uint16(100), uint16(2000))
	f.Add(df193A64(1, 3000), byte(1), uint16(0), uint16(0))
	f.Fuzz(func(t *testing.T, p []byte, form byte, a, b uint16) {
		if form %= 5; form < mcX86 && len(p) < 4 {
			return
		}
		x, y := min(int(a), len(p)), min(int(b), len(p))
		df193Exact(t, p, form, []int{min(x, y), max(x, y), len(p)})
	})
}
