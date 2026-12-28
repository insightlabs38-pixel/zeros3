package main

import (
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"math/big"
	"math/rand"
	"os"
	"slices"
	"strconv"
	"testing"
	"time"
)

func rat3327(a *exactDyad3327) *big.Rat {
	x := a.mantissa()
	if a.exp >= 0 {
		return new(big.Rat).SetInt(x.Lsh(x, uint(a.exp)))
	}
	return new(big.Rat).SetFrac(x, new(big.Int).Lsh(big.NewInt(1), uint(-a.exp)))
}
func TestExactDyadic3327(t *testing.T) {
	r := rand.New(rand.NewSource(3327))
	for g := 0; g < 1200; g++ {
		var a, b exactDyad3327
		var wantA, wantB big.Rat
		for j := 0; j < 1+r.Intn(24); j++ {
			u, v, w := r.Uint64(), r.Uint64(), r.Uint64()
			x, xok := decodeDyad3327(u, 52, 11, 1023)
			y, yok := decodeDyad3327(v, 52, 11, 1023)
			z, zok := decodeDyad3327(w, 52, 11, 1023)
			if !xok || !yok || !zok {
				continue
			}
			a.addDiff(x, y)
			b.addDiff(x, z)
			xx := new(big.Rat).SetFloat64(math.Float64frombits(u))
			yy := new(big.Rat).SetFloat64(math.Float64frombits(v))
			zz := new(big.Rat).SetFloat64(math.Float64frombits(w))
			yy.Sub(xx, yy)
			zz.Sub(xx, zz)
			yy.Mul(yy, yy)
			zz.Mul(zz, zz)
			wantA.Add(&wantA, yy)
			wantB.Add(&wantB, zz)
		}
		if rat3327(&a).Cmp(&wantA) != 0 || rat3327(&b).Cmp(&wantB) != 0 || a.cmp(&b) != wantA.Cmp(&wantB) {
			t.Fatal("dyadic reference mismatch", g)
		}
	}
	var a, b exactDyad3327
	a.addUnsigned(0, ^uint64(0))
	a.addUnsigned(0, ^uint64(0))
	b.addSigned(math.MinInt64, math.MaxInt64)
	b.addSigned(math.MinInt64, math.MaxInt64)
	if a.large == nil || b.large == nil || a.cmp(&b) != 0 || a.bitlen() != 129 {
		t.Fatal("128 promotion")
	}
	t.Log("1200 real-bit-pattern randomized exact rational comparisons and integer promotions passed")
}
func TestFashionExactDyadic3327(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	b, e := os.ReadFile("/workspace/scratch/59970b1bf780/zs-fashion3319/t10k-images-idx3-ubyte.gz")
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(b)) != "346e55b948d973a97e58d2351dde16a484bd415d4595297633bb08f03db6a073" {
		t.Fatal("pin")
	}
	gz, e := gzip.NewReader(slicesReader3327(b))
	must(e)
	raw, e := io.ReadAll(gz)
	must(e)
	must(gz.Close())
	if binary.BigEndian.Uint32(raw[:4]) != 2051 || len(raw) != 16+10000*784 {
		t.Fatal("IDX")
	}
	data := raw[16:]
	var lut struct {
		F16 []uint64
		F32 []uint64
		F64 []string
	}
	b, e = os.ReadFile("pixel-bits.json")
	must(e)
	must(json.Unmarshal(b, &lut))
	var expected struct {
		Modes []struct {
			Mode         string
			ExactTopRows [][]int `json:"exact_top_rows"`
		}
	}
	b, e = os.ReadFile("../3325/out/result.json")
	must(e)
	must(json.Unmarshal(b, &expected))
	type hit struct {
		row int
		d   exactDyad3327
	}
	for _, m := range expected.Modes {
		var table [256]sourceDyad3327
		for i := 0; i < 256; i++ {
			var v uint64
			var f, h, b uint
			switch m.Mode {
			case "u8":
				continue
			case "f16":
				v = lut.F16[i]
				f, h, b = 10, 5, 15
			case "f32":
				v = lut.F32[i]
				if v != uint64(math.Float32bits(float32(i)/float32(255))) {
					t.Fatal("actual independent f32 bits")
				}
				f, h, b = 23, 8, 127
			case "f64":
				v, e = strconv.ParseUint(lut.F64[i], 10, 64)
				must(e)
				if v != math.Float64bits(float64(i)/255) {
					t.Fatal("actual independent f64 bits")
				}
				f, h, b = 52, 11, 1023
			}
			x, ok := decodeDyad3327(v, f, h, b)
			if !ok {
				t.Fatal("finite table")
			}
			table[i] = x
		}
		start := time.Now()
		var count, promoted int
		for q := 0; q < 8; q++ {
			ref := data[(512+q)*784 : (513+q)*784]
			var top []hit
			for i := 0; i < 512; i++ {
				if i%31 == 30 {
					continue
				}
				v := data[i*784 : (i+1)*784]
				var d exactDyad3327
				for j, x := range v {
					y := ref[j]
					if m.Mode == "u8" {
						d.addUnsigned(uint64(x), uint64(y))
					} else {
						d.addDiff(table[x], table[y])
					}
				}
				count++
				if d.large != nil {
					promoted++
				}
				top = append(top, hit{i, d})
				slices.SortFunc(top, func(a, b hit) int {
					if c := a.d.cmp(&b.d); c != 0 {
						return c
					}
					return a.row - b.row
				})
				if len(top) > 10 {
					top = top[:10]
				}
			}
			var rows []int
			for _, h := range top {
				rows = append(rows, h.row)
			}
			if !slices.Equal(rows, m.ExactTopRows[q]) {
				t.Fatal("exact independent top10", m.Mode, q, rows, m.ExactTopRows[q])
			}
		}
		t.Logf("actual %s exact distances=%d promotions=%d wall=%v", m.Mode, count, promoted, time.Since(start))
		if promoted != 0 {
			t.Fatal("unexpected promotion on actual normalized corpus", m.Mode, promoted)
		}
	}
}

type reader3327 struct{ b []byte }

func (r *reader3327) Read(b []byte) (int, error) {
	if len(r.b) == 0 {
		return 0, io.EOF
	}
	n := copy(b, r.b)
	r.b = r.b[n:]
	return n, nil
}
func slicesReader3327(b []byte) io.Reader { return &reader3327{b} }
