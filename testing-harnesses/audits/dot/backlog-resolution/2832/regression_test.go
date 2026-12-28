package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"math/big"
	"math/bits"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"testing"
	"time"
)

type f32facts2832 struct {
	Elements uint64 `json:"elements"`
	Finite   uint64 `json:"finite"`
	NaN      uint64 `json:"nan"`
	PosInf   uint64 `json:"positive_inf"`
	NegInf   uint64 `json:"negative_inf"`
	PosZero  uint64 `json:"positive_zero"`
	NegZero  uint64 `json:"negative_zero"`
	MinBits  uint32 `json:"min_bits"`
	MaxBits  uint32 `json:"max_bits"`
	Norm     string `json:"norm_coefficient"`
	SHA      string `json:"sha256,omitempty"`
}
type f32acc2832 struct {
	out     f32facts2832
	buckets [255][2]uint64
}

func (a *f32acc2832) add(v uint32, count uint64) {
	if count == 0 {
		return
	}
	o := &a.out
	o.Elements += count
	exp, frac := (v>>23)&255, v&0x7fffff
	sgn := v >> 31
	if exp == 255 {
		if frac != 0 {
			o.NaN += count
		} else if sgn == 0 {
			o.PosInf += count
		} else {
			o.NegInf += count
		}
		return
	}
	before := o.Finite
	o.Finite += count
	if v&0x7fffffff == 0 {
		if sgn == 0 {
			o.PosZero += count
		} else {
			o.NegZero += count
		}
	}
	f := math.Float32frombits(v)
	min, max := math.Float32frombits(o.MinBits), math.Float32frombits(o.MaxBits)
	if before == 0 || f < min || f == 0 && min == 0 && v == 0x80000000 {
		o.MinBits = v
	}
	if before == 0 || f > max || f == 0 && max == 0 && v == 0 {
		o.MaxBits = v
	}
	mant := uint64(frac)
	if exp != 0 {
		mant |= 1 << 23
	}
	hi, lo := bits.Mul64(mant*mant, count)
	old := &a.buckets[exp]
	l, c := bits.Add64(old[0], lo, 0)
	h, c := bits.Add64(old[1], hi, c)
	if c != 0 {
		panic("native binary32 coefficient bound exceeded")
	}
	old[0], old[1] = l, h
}
func (a *f32acc2832) finish() f32facts2832 {
	var total, v, w big.Int
	for i, p := range a.buckets {
		if p[0] == 0 && p[1] == 0 {
			continue
		}
		v.SetUint64(p[1])
		v.Lsh(&v, 64)
		w.SetUint64(p[0])
		v.Add(&v, &w)
		v.Lsh(&v, uint(2*max(i-1, 0)))
		total.Add(&total, &v)
	}
	a.out.Norm = total.Text(16)
	return a.out
}
func directNorm2832(raw []byte) string {
	var sum, tmp big.Int
	for i := 0; i < len(raw); i += 4 {
		v := binary.LittleEndian.Uint32(raw[i:])
		exp, frac := (v>>23)&255, v&0x7fffff
		if exp == 255 {
			continue
		}
		m := uint64(frac)
		if exp != 0 {
			m |= 1 << 23
		}
		tmp.SetUint64(m * m)
		tmp.Lsh(&tmp, uint(2*max(int(exp)-1, 0)))
		sum.Add(&sum, &tmp)
	}
	return sum.Text(16)
}
func TestBacklogExactSparseArrayFacts2832(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var expected map[string]f32facts2832
	oracle, e := os.ReadFile("/tmp/zs-resume/studies/2832/out/oracle.json")
	must(e)
	must(json.Unmarshal(oracle, &expected))
	base := "/tmp/zs-resume/studies/1937/data"
	huge := t.TempDir()
	meta, e := os.ReadFile(filepath.Join(base, "t5-zstd-base", "zarr.json"))
	must(e)
	var obj map[string]any
	must(json.Unmarshal(meta, &obj))
	obj["shape"] = []int64{1 << 25, 32}
	obj["fill_value"] = 3.5
	meta, e = json.Marshal(obj)
	must(e)
	must(os.WriteFile(filepath.Join(huge, "zarr.json"), meta, 0600))
	cell, e := os.ReadFile(filepath.Join(base, "t5-zstd-base", "c", "0", "0"))
	must(e)
	for _, key := range []string{"0", "131071"} {
		d := filepath.Join(huge, "c", key)
		must(os.MkdirAll(d, 0700))
		must(os.WriteFile(filepath.Join(d, "0"), cell, 0600))
	}
	for _, name := range []string{"t5-zstd-base", "t5-zstd-edit", "t5-shard-edit", "bert-gzip-big", "llama-raw", "bert-shard-control", "huge-sparse"} {
		path := filepath.Join(base, name)
		if name == "huge-sparse" {
			path = huge
		}
		s, e := OpenStore(t.TempDir())
		must(e)
		root, e := s.ArrayImportDir(t.Context(), path, "", "")
		must(e)
		f, e := s.arrayOpen(root.Tree, root.Generation)
		must(e)
		a, e := f.array("")
		must(e)
		if a.dtype.name != "float32" {
			t.Fatal("native understood float32", a.dtype)
		}
		cells, e := f.cells(a)
		must(e)
		var acc f32acc2832
		var covered int64
		var decoded int64
		runtime.GC()
		var before, after runtime.MemStats
		runtime.ReadMemStats(&before)
		start := time.Now()
		for _, c := range cells {
			lo := arrayOrigin(c, a.chunk)
			hi := slices.Clone(lo)
			for i := range lo {
				hi[i] = min(lo[i]+a.chunk[i], a.shape[i])
			}
			box := arrayBox{lo, hi}
			b, st, e := f.readSel(a, box.sel())
			must(e)
			if len(b)%4 != 0 {
				t.Fatal("native exact element width")
			}
			for i := 0; i < len(b); i += 4 {
				acc.add(binary.LittleEndian.Uint32(b[i:]), 1)
			}
			covered += int64(len(b) / 4)
			decoded += st.Bytes
		}
		total := arrayProd(a.shape)
		if total < covered || total >= arrayProdMax {
			t.Fatal("reference count")
		}
		acc.add(binary.LittleEndian.Uint32(a.fill), uint64(total-covered))
		got := acc.finish()
		runtime.ReadMemStats(&after)
		elapsed := time.Since(start)
		if name != "huge-sparse" {
			all, _, e := s.ArrayRead(root.Tree, root.Generation, "", "", false)
			must(e)
			got.SHA = fmt.Sprintf("%x", sha256.Sum256(all))
			// Exact independent per-value accumulator, no bucket grouping.
			if got.Norm != directNorm2832(all) {
				t.Fatal("per-value exact norm", name)
			}
		} else if covered != 16384 || len(cells) != 2 {
			t.Fatal("sparse control", covered, len(cells))
		}
		if !reflect.DeepEqual(got, expected[name]) {
			t.Fatalf("%s native=%+v external=%+v", name, got, expected[name])
		}
		t.Logf("%s elements=%d actual stored cells=%d decoded elements=%d analytical fill=%d encoded read=%d exact finite/NaN/inf/zero/min/max/norm, wall=%s alloc=%d coefficient=%s", name, total, len(cells), covered, total-covered, decoded, elapsed, after.TotalAlloc-before.TotalAlloc, got.Norm)
		f.close()
		must(s.Close())
	}
	// Exact arithmetic adversarial finite/subnormal/extreme/signed-zero/NaN/inf controls.
	var acc f32acc2832
	var raw bytes.Buffer
	for _, v := range []uint32{0, 0x80000000, 1, 0x80000001, 0x007fffff, 0x00800000, 0x7f7fffff, 0xff7fffff, 0x7f800000, 0xff800000, 0x7fc00001, 0x3f800000} {
		for i := 0; i < 100; i++ {
			acc.add(v, 1)
			var b [4]byte
			binary.LittleEndian.PutUint32(b[:], v)
			raw.Write(b[:])
		}
	}
	got := acc.finish()
	if got.Norm != directNorm2832(raw.Bytes()) || got.NaN != 100 || got.PosInf != 100 || got.NegInf != 100 || got.PosZero != 100 || got.NegZero != 100 || got.MinBits != 0xff7fffff || got.MaxBits != 0x7f7fffff {
		t.Fatal("exact extreme facts", got)
	}
}
