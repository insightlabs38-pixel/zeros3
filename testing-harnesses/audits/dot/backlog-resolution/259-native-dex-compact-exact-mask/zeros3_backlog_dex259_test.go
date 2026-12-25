package main

import (
	"bytes"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
	"time"
)

func dex259FixedPalette() []dex257Mask {
	p := make([]dex257Mask, 20)
	for n := 1; n <= 5; n++ {
		for k := 0; k < 4; k++ {
			var b [5]byte
			if k >= 2 {
				for i := 0; i < n-1; i++ {
					b[i] = 0x80
				}
			}
			if k&1 != 0 {
				b[0] |= 1
			}
			p[(n-1)*4+k] = dex257Mask{b, uint8(n)}
		}
	}
	return p
}
func dex259Code(p []dex257Mask, b [5]byte, n uint8) (uint8, bool) {
	if n == 0 || n > 5 {
		return 0, false
	}
	var k uint8
	switch b[0] {
	case 0:
		k = 0
	case 1:
		k = 1
	case 0x80:
		k = 2
	case 0x81:
		k = 3
	default:
		return 0, false
	}
	code := 4*(n-1) + k
	return code, p[code] == (dex257Mask{b, n})
}
func dex259TwoPassCompact(f *repDXFile, r io.ReaderAt, fixed bool) (*repDXWalked, []dex257Patch, []dex257Mask, error) {
	n := 0
	w, e := repDXWalkAtVisit(f, r, repDXWalkOpts{Offsets: true, Debug: true}, func(repDXSlot) error {
		n++
		if n > 4<<20 {
			return repDXErrLimit
		}
		return nil
	})
	if e != nil {
		return nil, nil, nil, e
	}
	patches := make([]dex257Patch, n)
	var palette []dex257Mask
	var index map[dex257Mask]uint8
	if fixed {
		palette = dex259FixedPalette()
	} else {
		index = map[dex257Mask]uint8{}
	}
	i := 0
	_, e = repDXwalkAtVisit(f, r, repDXWalkOpts{Offsets: true, Debug: true}, func(s repDXSlot) error {
		if i >= len(patches) || s.Off < 0 || uint64(s.Off) > math.MaxUint32 {
			return repDXErrLimit
		}
		var b [5]byte
		local := s
		local.Off = 0
		repDXMaskSlot(b[:s.Len], &local)
		mask := dex257Mask{b, s.Len}
		var code uint8
		var ok bool
		if fixed {
			code, ok = dex259Code(palette, b, s.Len)
			if !ok {
				return fmt.Errorf("unrepresented exact mask")
			}
		} else {
			code, ok = index[mask]
			if !ok {
				if len(palette) >= 256 {
					return repDXErrLimit
				}
				code = uint8(len(palette))
				index[mask] = code
				palette = append(palette, mask)
			}
		}
		patches[i] = dex257Patch{uint32(s.Off), code}
		i++
		return nil
	}, false)
	if e != nil || i != n {
		return nil, nil, nil, fmt.Errorf("compact walk mismatch %v", e)
	}
	return w, patches, palette, nil
}
func TestBacklogDEX259TwoPass(t *testing.T) {
	files, e := filepath.Glob(filepath.Join(os.Getenv("ZEROS3_DEX77_CORPUS"), "*.dex"))
	if e != nil || len(files) < 4 {
		t.Fatal(e)
	}
	for _, p := range files {
		t.Run(filepath.Base(p), func(t *testing.T) {
			raw, e := os.ReadFile(p)
			if e != nil {
				t.Fatal(e)
			}
			r := bytes.NewReader(raw)
			f, e := repDXParse(r, int64(len(raw)), repDXLimits{})
			if e != nil {
				t.Fatal(e)
			}
			ws, a, e := dex257Stock(f, r)
			if e != nil {
				t.Fatal(e)
			}
			for _, fixed := range []bool{false, true} {
				w, b, p, e := dex259TwoPassCompact(f, r, fixed)
				if e != nil || len(a) != len(b) || !reflect.DeepEqual(w, ws) {
					t.Fatal("exact metadata", e)
				}
				for i := range a {
					v := p[b[i].code]
					if int64(b[i].off) != a[i].Off || v.n != a[i].Len || v.b != a[i].Bytes {
						t.Fatal("exact ordered mask", i)
					}
				}
				av, e := repIXNewWindowView(r, f.Size, nil, append([]repIXPatch(nil), a...))
				if e != nil {
					t.Fatal(e)
				}
				bv, e := dex257NewView(r, f.Size, nil, b, p)
				if e != nil {
					t.Fatal(e)
				}
				oa, e := repDXnewOffCoderAt(f, ws, av, 3)
				if e != nil {
					t.Fatal(e)
				}
				ob, e := repDXnewOffCoderAt(f, w, bv, 3)
				if e != nil || !reflect.DeepEqual(oa, ob) {
					t.Fatal("exact native coder", e)
				}
			}
			slots := len(a)
			for rep := 0; rep < 4; rep++ {
				for _, mode := range []int{rep % 3, (rep + 1) % 3, (rep + 2) % 3} {
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					at := time.Now()
					if mode == 0 {
						w, p, e := dex257Stock(f, r)
						if e != nil {
							t.Fatal(e)
						}
						runtime.KeepAlive(w)
						runtime.KeepAlive(p)
					} else {
						w, p, pal, e := dex259TwoPassCompact(f, r, mode == 2)
						if e != nil {
							t.Fatal(e)
						}
						runtime.KeepAlive(w)
						runtime.KeepAlive(p)
						runtime.KeepAlive(pal)
					}
					d := time.Since(at)
					runtime.ReadMemStats(&b)
					t.Logf("family=%s slots=%d mode=%d rep=%d wall=%s alloc=%d", filepath.Base(p), slots, mode, rep, d, b.TotalAlloc-a.TotalAlloc)
				}
			}
		})
	}
}
