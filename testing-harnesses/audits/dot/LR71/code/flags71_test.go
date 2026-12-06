package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/gob"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"testing"
	"time"
)

type flags71 struct{ impl, f uint16 }

func flagsFrom71(raw []byte, methods []sample71) ([]flags71, error) {
	out := make([]flags71, len(methods))
	for i, m := range methods {
		off := m.Pos
		if off < 0 || off > int64(len(raw))-8 || binary.LittleEndian.Uint32(raw[off:]) != m.Actual {
			return nil, err71("physical MethodDef row")
		}
		out[i] = flags71{binary.LittleEndian.Uint16(raw[off+4:]), binary.LittleEndian.Uint16(raw[off+6:])}
	}
	return out, nil
}

// ECMA-335 MethodDef flags are intrinsic to the assembly. This is only
// a prediction: the exceptions lane always preserves the actual code.
func predFlags71(f flags71, rule byte) uint64 {
	switch rule {
	case 1:
		if f.f&0x0400 != 0 {
			return 2
		} // Abstract
	case 2:
		if f.f&(0x2000|0x0400) != 0 || f.impl&3 == 3 || f.impl&0x1000 != 0 {
			return 2
		} // PInvoke, Abstract, Runtime, InternalCall
	case 3:
		if f.f&(0x2000|0x0400) != 0 || f.impl&3 != 0 || f.impl&(0x1000|0x0010) != 0 {
			return 2
		}
	}
	return 0
}
func feature71(ms []sample71, fs []flags71, mode string) (wire []byte, miss int, err error) {
	raw := make([]byte, 0, len(ms))
	switch mode {
	case "native":
		for _, m := range ms {
			raw = put71(raw, m.Code)
		}
	case "twoBits":
		raw = make([]byte, (len(ms)+3)/4)
		for i, m := range ms {
			v := min(m.Code, 3)
			raw[i/4] |= byte(v) << uint((i%4)*2)
			if v == 3 {
				raw = put71(raw, m.Code)
			}
		}
	case "flags1", "flags2", "flags3", "zeroExceptions":
		rule := byte(0)
		if mode != "zeroExceptions" {
			rule = mode[len(mode)-1] - '0'
		}
		var repairs []byte
		prev := -1
		for i, m := range ms {
			if m.Code == predFlags71(fs[i], rule) {
				continue
			}
			miss++
			repairs = put71(repairs, uint64(i-prev))
			repairs = put71(repairs, m.Code)
			prev = i
		}
		raw = put71(raw, uint64(miss))
		raw = append(raw, repairs...)
	default:
		return nil, 0, err71("feature mode")
	}
	b, e := compress71(raw)
	return b, miss, e
}
func undoFeature71(data []byte, fs []flags71, mode string) ([]uint64, error) {
	n := len(fs)
	raw, e := expand71(data, n*20+128)
	if e != nil {
		return nil, e
	}
	out := make([]uint64, n)
	switch mode {
	case "native":
		for j := range out {
			out[j], e = get71(&raw, 4*0xffffffff+8)
			if e != nil {
				return nil, e
			}
		}
	case "twoBits":
		z := (n + 3) / 4
		if len(raw) < z {
			return nil, err71("mode bitmap")
		}
		m := raw[:z]
		raw = raw[z:]
		for i := range out {
			q := uint64(m[i/4] >> uint(i%4*2) & 3)
			if q == 3 {
				q, e = get71(&raw, 4*0xffffffff+8)
				if e != nil || q < 3 {
					return nil, err71("mode escape")
				}
			}
			out[i] = q
		}
	case "flags1", "flags2", "flags3", "zeroExceptions":
		rule := byte(0)
		if mode != "zeroExceptions" {
			rule = mode[len(mode)-1] - '0'
		}
		for i, f := range fs {
			out[i] = predFlags71(f, rule)
		}
		k, e := get71(&raw, uint64(n))
		if e != nil {
			return nil, e
		}
		prev := -1
		for j := uint64(0); j < k; j++ {
			gap, e := get71(&raw, uint64(n))
			if e != nil || gap == 0 {
				return nil, err71("exception gap")
			}
			i := prev + int(gap)
			if i >= n {
				return nil, err71("exception position")
			}
			v, e := get71(&raw, 4*0xffffffff+8)
			if e != nil {
				return nil, e
			}
			out[i] = v
			prev = i
		}
	default:
		return nil, err71("feature unknown")
	}
	if len(raw) != 0 {
		return nil, err71("feature tail")
	}
	return out, nil
}
func loadFlags71(t testing.TB) []file71 {
	t.Helper()
	gl := os.Getenv("LR71_CAPTURE_LIST")
	var f []file71
	for _, p := range filepath.SplitList(gl) {
		g, e := filepath.Glob(p)
		if e != nil {
			t.Fatal(e)
		}
		for _, q := range g {
			b, e := os.Open(q)
			if e != nil {
				t.Fatal(e)
			}
			var x file71
			e = gob.NewDecoder(b).Decode(&x)
			b.Close()
			if e != nil {
				t.Fatal(e)
			}
			f = append(f, x)
		}
	}
	if len(f) == 0 {
		t.Fatal("no method files")
	}
	return f
}
func sourceFlags71(t testing.TB) map[string]string {
	t.Helper()
	out := map[string]string{}
	for _, p := range filepath.SplitList(os.Getenv("LR71_SOURCE_LIST")) {
		g, e := filepath.Glob(p)
		if e != nil {
			t.Fatal(e)
		}
		for _, q := range g {
			out[filepath.Base(q)] = q
		}
	}
	return out
}
func TestLR71Flags(t *testing.T) {
	fmt.Println("FLAGS\tfile\trows\tframe_rows\tmode\traw_repairs\tarchive_B\tfull_decode_us\tp95_frame_B\tnative_code_sha")
	paths := sourceFlags71(t)
	for _, x := range loadFlags71(t) {
		path, ok := paths[x.Name]
		if !ok {
			t.Fatal("source path", x.Name)
		}
		b, e := os.ReadFile(path)
		if e != nil || sha256.Sum256(b) != x.SourceSHA {
			t.Fatal(x.Name, e)
		}
		fl, e := flagsFrom71(b, x.Methods)
		if e != nil {
			t.Fatal(x.Name, e)
		}
		for _, n := range []int{64, 256, 1024, rowsMax71} {
			for _, mode := range []string{"native", "twoBits", "zeroExceptions", "flags1", "flags2", "flags3"} {
				size, miss := 45, 0
				var tm int64
				var fsizes []int
				hash := sha256.New()
				for p := 0; p < len(fl); p += n {
					z := min(p+n, len(fl))
					q, r, e := feature71(x.Methods[p:z], fl[p:z], mode)
					if e != nil {
						t.Fatal(e)
					}
					fsizes = append(fsizes, len(q))
					size += len(q) + 4
					miss += r
					st := time.Now()
					got, e := undoFeature71(q, fl[p:z], mode)
					tm += time.Since(st).Microseconds()
					if e != nil {
						t.Fatal(x.Name, n, mode, e)
					}
					for i, u := range got {
						if u != x.Methods[i+p].Code {
							t.Fatal(x.Name, n, mode, i, u)
						}
						hash.Write(put71(nil, u))
					}
				}
				sort.Ints(fsizes)
				if len(fsizes) == 0 {
					continue
				}
				fmt.Printf("FLAGS\t%s\t%d\t%d\t%s\t%d\t%d\t%d\t%d\t%x\n", x.Name, len(fl), n, mode, miss, size, tm, fsizes[(len(fsizes)*95+99)/100-1], hash.Sum(nil))
			}
		}
	}
}
func TestLR71FlagsSynthetic(t *testing.T) {
	f := []flags71{{}, {0x1000, 0}, {0, 0x0400}, {0, 0x2000}, {3, 0}, {0, 0}, {0, 0}, {0, 0}}
	raw := []uint64{0, 0, 2, 1, 2, 3, 48, 4*0xffffffff + 6}
	m := make([]sample71, len(raw))
	for i, k := range raw {
		m[i].Code = k
	}
	for _, z := range []string{"native", "twoBits", "zeroExceptions", "flags1", "flags2", "flags3"} {
		b, _, e := feature71(m, f, z)
		if e != nil {
			t.Fatal(e)
		}
		q, e := undoFeature71(b, f, z)
		if e != nil {
			t.Fatal(e)
		}
		var g, h bytes.Buffer
		for _, v := range q {
			g.Write(put71(nil, v))
		}
		for _, v := range raw {
			h.Write(put71(nil, v))
		}
		if !bytes.Equal(g.Bytes(), h.Bytes()) {
			t.Fatal(z)
		}
	}
}
