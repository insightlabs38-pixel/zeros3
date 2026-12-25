package main

// Exact owner test helper declarations extracted from zs-mtcursor996-owner-df133.go.
import (
	"encoding/binary"
	"bytes"
	"path/filepath"
	"fmt"
	"encoding/json"
	"math"
	"os"
	"math/rand/v2"
	"crypto/sha256"
	"slices"
	"testing"
)

type df133Producer struct {
	Size   int64
	SHA256 string
	Source SourceSpec
}

func df133Producers(t testing.TB) map[string]df133Producer {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", "df133", "producers.json"))
	df133OK(t, err)
	var out map[string]df133Producer
	df133OK(t, json.Unmarshal(b, &out))
	if len(out) < 26 {
		t.Fatalf("%d producers", len(out))
	}
	return out
}

func df133SHA(t testing.TB, s string) [32]byte {
	t.Helper()
	sum, err := decodeHexSHA256(s)
	df133OK(t, err)
	return sum
}

func df133Memory(t testing.TB, sp *SourceSpec) (*srcRecipe, srcStates, []byte) {
	t.Helper()
	r, err := sp.recipe()
	df133OK(t, err)
	var parts [][]byte
	df133OK(t, r.checkpoints(func() error { return nil }, func(b []byte) error { parts = append(parts, bytes.Clone(b)); return nil }))
	if len(parts) != r.parts {
		t.Fatalf("%d checkpoint parts, recipe says %d", len(parts), r.parts)
	}
	for i, p := range parts {
		if int64(len(p)) != r.partSize(i) {
			t.Fatalf("part %d is %d bytes, recipe says %d", i, len(p), r.partSize(i))
		}
	}
	states := func(first int, k int64, st *[srcMTWords]uint32) error {
		return srcLoadState(parts[first+int(k/srcMTPerPart)], k%srcMTPerPart, st)
	}
	out := make([]byte, r.size)
	df133OK(t, r.read(out, 0, states))
	return r, states, out
}

func TestDF133Producers(t *testing.T) {
	for name, p := range df133Producers(t) {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r, states, all := df133Memory(t, &p.Source)
			if r.size != p.Size || sha256.Sum256(all) != df133SHA(t, p.SHA256) {
				t.Fatalf("%d bytes differ from the producer's %d", r.size, p.Size)
			}
			enc := r.marshal()
			back, err := srcUnmarshal(enc)
			df133OK(t, err)
			rnd := rand.New(rand.NewPCG(133, uint64(len(name))))
			for i := range 200 {
				off := rnd.Int64N(r.size)
				n := min(1+rnd.Int64N(1<<(1+i%17)), r.size-off)
				got := make([]byte, n)
				df133OK(t, back.read(got, off, states))
				if !bytes.Equal(got, all[off:off+n]) {
					t.Fatalf("range %d+%d differs", off, n)
				}
			}
			for i := range enc { // no truncation parses
				if _, err := srcUnmarshal(enc[:i]); err == nil {
					t.Fatalf("recipe cut to %d of %d bytes accepted", i, len(enc))
				}
			}
		})
	}
}

func TestDF133KnownAnswers(t *testing.T) {
	philox := func(c [4]uint64, k0, k1 uint64) (o [4]uint64) {
		var b [32]byte
		srcPhiloxBlock(b[:], &c, k0, k1)
		for i := range o {
			o[i] = binary.LittleEndian.Uint64(b[8*i:])
		}
		return o
	}
	ones := uint64(math.MaxUint64)
	for _, x := range []struct {
		c      [4]uint64
		k0, k1 uint64
		want   [4]uint64
	}{
		{want: [4]uint64{0x16554d9eca36314c, 0xdb20fe9d672d0fdc, 0xd7e772cee186176b, 0x7e68b68aec7ba23b}},
		{[4]uint64{ones, ones, ones, ones}, ones, ones, [4]uint64{0x87b092c3013fe90b, 0x438c3c67be8d0224, 0x9cc7d7c69cd777b6, 0xa09caebf594f0ba0}},
		{[4]uint64{0x243f6a8885a308d3, 0x13198a2e03707344, 0xa4093822299f31d0, 0x082efa98ec4e6c89}, 0x452821e638d01377, 0xbe5466cf34e90c6c,
			[4]uint64{0xa528f45403e61d95, 0x38c72dbd566e9788, 0xa5a1610e72fd18b5, 0x57bd43b5e52b7fe6}},
	} {
		if got := philox(x.c, x.k0, x.k1); got != x.want {
			t.Fatalf("philox4x64-10 %x: %x", x.c, got)
		}
	}
	g := srcSeg{kind: srcRandom, gen: srcMT19937, n: 40000, mt: new([srcMTWords]uint32), mtPos: srcMTWords}
	g.mt[0] = 5489
	for i := uint32(1); i < srcMTWords; i++ {
		g.mt[i] = 1812433253*(g.mt[i-1]^g.mt[i-1]>>30) + i
	}
	out := make([]byte, 40000)
	df133OK(t, g.read(out, 0, nil))
	if v := binary.LittleEndian.Uint32(out[39996:]); v != 4123659995 {
		t.Fatalf("mt19937 draw 10000 is %d", v)
	}
	// Go's own math/rand/v2 PCG, by jumps of every length.
	pcg := rand.NewPCG(11, 22)
	want := make([]byte, 8*1000)
	for i := range 1000 {
		binary.LittleEndian.PutUint64(want[8*i:], pcg.Uint64())
	}
	r, states, got := df133Memory(t, &SourceSpec{Segments: []SourceSegment{{Bytes: 8000, Random: &SourceRandom{Generator: "gopcg", State: []sourceNum{"0x000000000000000b0000000000000016"}}}}})
	if !bytes.Equal(got, want) {
		t.Fatal("gopcg differs from math/rand/v2")
	}
	for i := range int64(1000) {
		df133OK(t, r.read(got[:8], 8*i, states))
		if !bytes.Equal(got[:8], want[8*i:8*i+8]) {
			t.Fatalf("gopcg jump %d", i)
		}
	}
}

func TestDF133Tables(t *testing.T) {
	r := rand.New(rand.NewPCG(133, 1))
	types := []string{"|u1", "<i2", ">u2", "<u4", ">i4", "<i8", ">u8", "<f4", ">f4", "<f8", ">f8", "<f4d", ">f4d"}
	for i := range 400 {
		row := 1 + r.IntN(40)
		tb := &SourceTable{Row: row, Template: make([]byte, row)}
		for j := range tb.Template {
			tb.Template[j] = byte(r.Uint32())
		}
		var puts []func(b []byte, i int64)
		for range r.IntN(4) {
			ty := types[r.IntN(len(types))]
			f := SourceField{Type: ty[:3], Repeat: 1 + int64(r.IntN(5))*int64(r.IntN(2)), Cycle: int64(r.IntN(2) * r.IntN(9))}
			w := int(ty[2] - '0')
			if w > row {
				continue
			}
			f.At = r.IntN(row - w + 1)
			if ty[1] == 'f' {
				a, s := r.NormFloat64()*100, r.NormFloat64()
				if len(ty) == 4 {
					f.Compute = "f8"
				} else if w == 4 {
					a, s = float64(float32(a)), float64(float32(s))
				}
				f.Start, f.Step = sourceNum(fmt.Sprint(a)), sourceNum(fmt.Sprint(s))
				puts = append(puts, func(b []byte, i int64) {
					q := i / max(f.Repeat, 1)
					if f.Cycle > 0 {
						q %= f.Cycle
					}
					v := math.Float64bits(float64(float64(q)*s) + a)
					switch {
					case len(ty) == 4:
						v = uint64(math.Float32bits(float32(float64(float64(q)*s) + a)))
					case w == 4:
						v = uint64(math.Float32bits(float32(float32(q)*float32(s)) + float32(a)))
					}
					df133Put(b[f.At:], v, w, ty[0] == '>')
				})
			} else {
				a, s := int64(r.Uint64()), int64(r.IntN(9)-4)
				if w < 8 {
					a >>= 64 - 8*w + 1
				}
				f.Start, f.Step = sourceNum(fmt.Sprint(a)), sourceNum(fmt.Sprint(s))
				puts = append(puts, func(b []byte, i int64) {
					q := i / max(f.Repeat, 1)
					if f.Cycle > 0 {
						q %= f.Cycle
					}
					df133Put(b[f.At:], uint64(a+q*s), w, ty[0] == '>')
				})
			}
			tb.Fields = append(tb.Fields, f)
		}
		skip, n := r.Int64N(5000), 1+r.Int64N(3000)
		if i%10 == 0 {
			n = 300_000 // past a two-byte counter's wrap
		}
		var want []byte
		for i := skip / int64(row); int64(len(want)) < n+int64(row); i++ {
			b := slices.Clone(tb.Template)
			for _, put := range puts {
				put(b, i)
			}
			want = append(want, b...)
		}
		want = want[skip%int64(row):][:n]
		_, _, got := df133Memory(t, &SourceSpec{Segments: []SourceSegment{{Bytes: n, Skip: skip, Table: tb}}})
		if !bytes.Equal(got, want) {
			t.Fatalf("table %d differs: %+v skip %d bytes %d", i, tb, skip, n)
		}
	}
}

func df133Put(b []byte, v uint64, w int, big bool) {
	for i := range w {
		k := i
		if big {
			k = w - 1 - i
		}
		b[i] = byte(v >> (8 * k))
	}
}

func df133OK(t testing.TB, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
