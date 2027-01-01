package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"testing"
	"time"
)

var sink5380 []byte

func TestDenseVectorCapacity5380(t *testing.T) {
	src := os.Getenv("ZS_SIFT5315")
	raw, d := readFvec5315(t, filepath.Join(src, "siftsmall_base.fvecs"))
	if d != 128 || len(raw) != 10000 {
		t.Fatal("actual")
	}
	r := rand.New(rand.NewSource(5380))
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
			a, b := vecEncodeStock5380(typ, keys, vals), typ.vecEncode(keys, vals)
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
			if info, ok := debug.ReadBuildInfo(); ok {
				race := false
				for _, v := range info.Settings {
					if v.Key == "-race" && v.Value == "true" {
						race = true
					}
				}
				if race {
					continue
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
							sink5380 = vecEncodeStock5380(typ, keys, vals)
						} else {
							sink5380 = typ.vecEncode(keys, vals)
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

func TestSparseAndTypedCapacity5380(t *testing.T) {
	ctx := context.Background()
	src := os.Getenv("ZS_SIFT5315")
	raw, d := readFvec5315(t, filepath.Join(src, "siftsmall_base.fvecs"))
	if d != 128 {
		t.Fatal("source")
	}
	for _, elem := range []TypedKind{TypedFloat32, TypedFloat64} {
		typ := TypedType{Kind: TypedSparse, Elem: elem, Dim: uint32(d)}
		var keys []string
		var vals [][]byte
		for i := 0; i < 64; i++ {
			v, e := VectorValue(typ, floats5315(raw[i], d))
			if e != nil {
				t.Fatal(e)
			}
			keys = append(keys, fmt.Sprintf("%08d", i))
			vals = append(vals, v.B)
		}
		stock, got := vecEncodeStock5380(typ, keys, vals), typ.vecEncode(keys, vals)
		if !bytes.Equal(stock, got) || cap(stock) != cap(got) {
			t.Fatal("sparse untouched")
		}
	}
	db := t.TempDir()
	s, e := OpenStore(db)
	if e != nil {
		t.Fatal(e)
	}
	defer func() {
		if s != nil {
			s.Close()
		}
	}()
	var schema TypedSchema
	if e = json.Unmarshal([]byte(`{"fields":[{"name":"id","type":"int64"},{"name":"v","type":"vector(float32,128)"}],"key":["id"]}`), &schema); e != nil {
		t.Fatal(e)
	}
	r, e := s.TypedCreate(&schema, "capacity proof")
	if e != nil {
		t.Fatal(e)
	}
	rd, e := s.TypedOpen(r.ID, r.Gen)
	if e != nil {
		t.Fatal(e)
	}
	f, _ := rd.Schema().Field("v")
	var ops []TypedOp
	expected := map[string][]byte{}
	for i := 0; i < 1024; i++ {
		key := []TypedValue{TypedInt(int64(i))}
		tuple, e := rd.Schema().Tuple(key)
		if e != nil {
			t.Fatal(e)
		}
		v, e := VectorValue(f.Type, floats5315(raw[i], d))
		if e != nil {
			t.Fatal(e)
		}
		expected[string(tuple)] = v.B
		ops = append(ops, TypedOp{Op: "put", Key: key, Set: []TypedCell{{ID: f.ID, TypedValue: v}}})
	}
	rd.Close()
	b, e := s.TypedCommit(r.ID, &TypedBatch{Expect: r.Gen, Ops: ops})
	if e != nil {
		t.Fatal(e)
	}
	r = b.Root
	verify := func(store *Store) {
		rd, e := store.TypedOpen(r.ID, r.Gen)
		if e != nil {
			t.Fatal(e)
		}
		defer rd.Close()
		n := 0
		if e = rd.Vectors(ctx, "v", "", func(v *VectorRows) error {
			for j := 0; j < v.Len(); j++ {
				if !bytes.Equal(v.Bytes(j), expected[v.Tuple(j)]) {
					t.Fatal("native row")
				}
				n++
			}
			return nil
		}); e != nil || n != len(expected) {
			t.Fatal("native complete", n, e)
		}
	}
	verify(s)
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s = nil
	s, e = OpenStore(db)
	if e != nil {
		t.Fatal(e)
	}
	verify(s)
}
