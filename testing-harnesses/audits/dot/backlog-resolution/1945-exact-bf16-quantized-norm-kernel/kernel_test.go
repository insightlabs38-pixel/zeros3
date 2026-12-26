package norm

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math/big"
	"math/bits"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"syscall"
	"testing"
	"time"
)

type acc1945 struct {
	v        [10]uint64
	nan, inf int
}

func (a *acc1945) add(v uint64, shift uint) {
	i, b := shift/64, shift%64
	lo, hi := v<<b, uint64(0)
	if b != 0 {
		hi = v >> (64 - b)
	}
	var c uint64
	a.v[i], c = bits.Add64(a.v[i], lo, 0)
	a.v[i+1], c = bits.Add64(a.v[i+1], hi, c)
	for j := i + 2; c != 0; j++ {
		if j >= 10 {
			panic("exact accumulator bound")
		}
		a.v[j], c = bits.Add64(a.v[j], 0, c)
	}
}
func (a acc1945) integer() *big.Int {
	var b [80]byte
	for j, v := range a.v {
		binary.BigEndian.PutUint64(b[(9-j)*8:], v)
	}
	return new(big.Int).SetBytes(b[:])
}
func parts1945(k uint16, frac, biasbits uint) (uint64, uint, bool, bool) {
	exp := (uint(k) >> frac) & ((1 << biasbits) - 1)
	m := uint64(k) & ((1 << frac) - 1)
	if exp == (1<<biasbits)-1 {
		return 0, 0, m != 0, m == 0
	}
	if exp == 0 {
		return m * m, 0, false, false
	}
	m |= 1 << frac
	return m * m, 2 * (exp - 1), false, false
}
func bf1945(b []byte) (a acc1945) {
	for len(b) > 0 {
		k := binary.LittleEndian.Uint16(b)
		b = b[2:]
		v, s, n, i := parts1945(k, 7, 8)
		if n {
			a.nan++
		} else if i {
			a.inf++
		} else {
			a.add(v, s)
		}
	}
	return
}
func bfBig1945(b []byte) (sum big.Int) {
	var v big.Int
	for len(b) > 0 {
		k := binary.LittleEndian.Uint16(b)
		b = b[2:]
		x, s, n, i := parts1945(k, 7, 8)
		if n || i {
			continue
		}
		v.SetUint64(x)
		v.Lsh(&v, s)
		sum.Add(&sum, &v)
	}
	return
}
func q1945(b []byte, typ string, factor bool) (a acc1945) {
	stride := 18
	if typ == "q8_0" {
		stride = 34
	}
	for len(b) > 0 {
		block := b[:stride]
		b = b[stride:]
		scale := binary.LittleEndian.Uint16(block)
		sq, shift, n, i := parts1945(scale, 10, 5)
		if n || i {
			panic("nonfinite quantized scale outside actual reference")
		}
		var total uint64
		if typ == "q4_0" {
			for _, x := range block[2:] {
				u, v := int64(x&15)-8, int64(x>>4)-8
				if factor {
					total += uint64(u*u + v*v)
				} else {
					a.add(sq*uint64(u*u), shift)
					a.add(sq*uint64(v*v), shift)
				}
			}
		} else {
			for _, x := range block[2:] {
				v := int64(int8(x))
				if factor {
					total += uint64(v * v)
				} else {
					a.add(sq*uint64(v*v), shift)
				}
			}
		}
		if factor {
			a.add(sq*total, shift)
		}
	}
	return
}

var sink1945 uint64

func cpu1945() int64 {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		panic(e)
	}
	return r.Utime.Sec*1e6 + r.Utime.Usec + r.Stime.Sec*1e6 + r.Stime.Usec
}
func TestNativeFormatNorm1945(t *testing.T) {
	raw, e := os.ReadFile("/tmp/zs-resume/studies/1945/manifest.json")
	if e != nil {
		t.Fatal(e)
	}
	type row struct {
		File, Name, Type, SHA256, Acc         string
		Offset, Bytes, Values, Unit, Nan, Inf int
	}
	var m struct {
		Sources []struct {
			File, SHA256 string
			Bytes        int
		}
		Tensors []row
	}
	if e = json.Unmarshal(raw, &m); e != nil {
		t.Fatal(e)
	}
	data := map[string][]byte{}
	for _, r := range m.Sources {
		d := "/tmp/zs-resume/studies/1860/data"
		if filepath.Ext(r.File) == ".safetensors" {
			d = "/tmp/zs-resume/studies/1872/data"
		}
		b, e := os.ReadFile(filepath.Join(d, r.File))
		if e != nil || len(b) != r.Bytes || fmt.Sprintf("%x", sha256.Sum256(b)) != r.SHA256 {
			t.Fatal("source identity", r.File)
		}
		data[r.File] = b
	}
	grouped := map[string][]row{}
	total := 0
	for _, r := range m.Tensors {
		b := data[r.File][r.Offset : r.Offset+r.Bytes]
		if fmt.Sprintf("%x", sha256.Sum256(b)) != r.SHA256 {
			t.Fatal("tensor bytes", r.Name)
		}
		var got acc1945
		if r.Type == "bf16" {
			got = bf1945(b)
			v := bfBig1945(b)
			if v.Text(16) != r.Acc || r.Unit != -266 {
				t.Fatal("big bf16 proof", r.Name)
			}
		} else {
			got = q1945(b, r.Type, true)
			v := q1945(b, r.Type, false)
			if got != v || r.Unit != -48 {
				t.Fatal("per-value versus factorized", r.Name)
			}
		}
		if got.integer().Text(16) != r.Acc || got.nan != r.Nan || got.inf != r.Inf {
			t.Fatal("independent oracle", r.Type, r.Name, got.integer().Text(16), r.Acc)
		}
		grouped[r.Type] = append(grouped[r.Type], r)
		total += r.Values
	}
	if len(m.Tensors) != 1126 || total != 58105728 {
		t.Fatal("actual source roster", len(m.Tensors), total)
	}
	// Extreme quantized scale and BF16 subnormal/maximum finite, signs and NaN.
	for _, typ := range []string{"q4_0", "q8_0"} {
		stride := 18
		if typ == "q8_0" {
			stride = 34
		}
		b := make([]byte, stride*3)
		for i, k := range []uint16{1, 0x7bff, 0xfbff} {
			binary.LittleEndian.PutUint16(b[i*stride:], k)
			for j := 2; j < stride; j++ {
				b[i*stride+j] = byte(i*77 + j*41)
			}
		}
		if q1945(b, typ, true) != q1945(b, typ, false) {
			t.Fatal("quant extreme")
		}
	}
	b := []byte{1, 0, 0x7f, 0x7f, 0x7f, 0xff, 0, 0x80, 0xc1, 0x7f, 0x80, 0x7f, 0x80, 0xff}
	x := bf1945(b)
	y := bfBig1945(b)
	if x.integer().Cmp(&y) != 0 || x.nan != 1 || x.inf != 2 {
		t.Fatal("bf controls")
	}
	t.Logf("actual complete sources4 tensors=%d q4=%d q8=%d bf16=%d values=%d all exact", len(m.Tensors), len(grouped["q4_0"]), len(grouped["q8_0"]), len(grouped["bf16"]), total)
	for _, typ := range []string{"bf16", "q4_0", "q8_0"} {
		r := grouped[typ]
		sort.Slice(r, func(i, j int) bool { return r[i].Values > r[j].Values })
		r = r[:min(4, len(r))]
		for p := 0; p < 5; p++ {
			for j := 0; j < 2; j++ {
				baseline := (p+j)%2 == 0
				runtime.GC()
				var a, z runtime.MemStats
				runtime.ReadMemStats(&a)
				pc := cpu1945()
				t0 := time.Now()
				var u uint64
				for repeat := 0; repeat < 3; repeat++ {
					for _, v := range r {
						b := data[v.File][v.Offset : v.Offset+v.Bytes]
						if typ == "bf16" {
							if baseline {
								x := bfBig1945(b)
								u ^= x.Uint64()
							} else {
								x := bf1945(b)
								u ^= x.v[0]
							}
						} else {
							x := q1945(b, typ, !baseline)
							u ^= x.v[0]
						}
					}
				}
				cpu := cpu1945() - pc
				dt := time.Since(t0)
				runtime.ReadMemStats(&z)
				sink1945 = u
				t.Logf("type=%s baseline=%t pair=%d cpu_us=%d wall=%s alloc=%d tensors=%d", typ, baseline, p, cpu, dt, z.TotalAlloc-a.TotalAlloc, len(r))
			}
		}
	}
}
