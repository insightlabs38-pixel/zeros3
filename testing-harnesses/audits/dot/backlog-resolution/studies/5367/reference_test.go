package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

var sink5367 []byte

func TestDenseVectorCapacity5367(t *testing.T) {
	src := os.Getenv("ZS_SIFT5315")
	raw, d := readFvec5315(t, filepath.Join(src, "siftsmall_base.fvecs"))
	if d != 128 || len(raw) != 10000 {
		t.Fatal("actual")
	}
	r := rand.New(rand.NewSource(5367))
	for _, mode := range []string{"f32-u8", "f32-mixed", "f32-full", "f64-u8", "f64-f32", "f64-full"} {
		typ := TypedType{Kind: TypedVector, Elem: TypedFloat32, Dim: uint32(d)}
		if mode[:3] == "f64" {
			typ.Elem = TypedFloat64
		}
		for _, n := range []int{16, 64, 128, 256} {
			keys := make([]string, n)
			vals := make([][]byte, n)
			for i := range n {
				keys[i] = fmt.Sprintf("%08d", i)
				v := floats5315(raw[(i+123)%len(raw)], d)
				for j, x := range v {
					if mode == "f32-full" || mode == "f64-f32" || mode == "f64-full" || mode == "f32-mixed" && i%17 == 0 {
						x = float64(float32(x / 7.25))
					}
					if mode == "f64-full" {
						x = x / 1.0000000000000002
					}
					if mode == "f32-mixed" && i == 0 && j == 0 {
						x = math.Copysign(0, -1)
					}
					if typ.Elem == TypedFloat32 {
						vals[i] = binary.LittleEndian.AppendUint32(vals[i], math.Float32bits(float32(x)))
					} else {
						vals[i] = binary.LittleEndian.AppendUint64(vals[i], math.Float64bits(x))
					}
				}
			}
			a, b := typ.vecEncode(keys, vals), vecEncode5367(typ, keys, vals)
			if !bytes.Equal(a, b) {
				t.Fatal("wire", mode, n)
			}
			v, e := typ.vecParseBlock(b)
			if e != nil {
				t.Fatal(e)
			}
			for _, i := range r.Perm(n) {
				if !bytes.Equal(v.bytes(i), vals[i]) {
					t.Fatal("source row", mode, i)
				}
			}
			type metric struct {
				alloc   uint64
				elapsed time.Duration
			}
			var m [2]metric
			for repeat := 0; repeat < 4; repeat++ {
				for _, k := range []int{repeat % 2, 1 - repeat%2} {
					var before, after runtime.MemStats
					runtime.ReadMemStats(&before)
					start := time.Now()
					for i := 0; i < 128; i++ {
						if k == 0 {
							sink5367 = typ.vecEncode(keys, vals)
						} else {
							sink5367 = vecEncode5367(typ, keys, vals)
						}
					}
					elapsed := time.Since(start)
					runtime.ReadMemStats(&after)
					m[k].alloc += after.TotalAlloc - before.TotalAlloc
					m[k].elapsed += elapsed
				}
			}
			t.Logf("%s n%d code%d bytes%d cap%d/%d alloc%d/%d elapsed%s/%s", mode, n, b[4], len(b), cap(a), cap(b), m[0].alloc/512, m[1].alloc/512, m[0].elapsed/512, m[1].elapsed/512)
		}
	}
}
