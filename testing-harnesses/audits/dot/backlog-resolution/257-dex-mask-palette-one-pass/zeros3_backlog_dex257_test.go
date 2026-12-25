package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
	"time"
	"unsafe"
)

func dex257Stock(f *repDXFile, r io.ReaderAt) (*repDXWalked, []repIXPatch, error) {
	n := 0
	w, e := repDXWalkAtVisit(f, r, repDXWalkOpts{Offsets: true, Debug: true}, func(repDXSlot) error {
		n++
		if n > 4<<20 {
			return repDXErrLimit
		}
		return nil
	})
	if e != nil {
		return nil, nil, e
	}
	patches := make([]repIXPatch, n)
	i := 0
	_, e = repDXwalkAtVisit(f, r, repDXWalkOpts{Offsets: true, Debug: true}, func(s repDXSlot) error {
		if i >= len(patches) {
			return repDXErrLimit
		}
		var b [5]byte
		local := s
		local.Off = 0
		repDXMaskSlot(b[:s.Len], &local)
		patches[i] = repIXPatch{Off: s.Off, Len: s.Len, Bytes: b}
		i++
		return nil
	}, false)
	if e != nil || i != n {
		return nil, nil, fmt.Errorf("stock walk mismatch %v", e)
	}
	return w, patches, nil
}
func dex257Compact(f *repDXFile, r io.ReaderAt, hint int) (*repDXWalked, []dex257Patch, []dex257Mask, error) {
	p := make([]dex257Patch, 0, hint)
	var palette []dex257Mask
	index := map[dex257Mask]uint8{}
	w, e := repDXWalkAtVisit(f, r, repDXWalkOpts{Offsets: true, Debug: true}, func(s repDXSlot) error {
		if len(p) >= 4<<20 || s.Off < 0 || uint64(s.Off) > math.MaxUint32 {
			return repDXErrLimit
		}
		var b [5]byte
		local := s
		local.Off = 0
		repDXMaskSlot(b[:s.Len], &local)
		mask := dex257Mask{b, s.Len}
		code, ok := index[mask]
		if !ok {
			if len(palette) >= 256 {
				return repDXErrLimit
			}
			code = uint8(len(palette))
			index[mask] = code
			palette = append(palette, mask)
		}
		p = append(p, dex257Patch{uint32(s.Off), code})
		return nil
	})
	return w, p, palette, e
}
func TestBacklogDEX257PatchPalette(t *testing.T) {
	root := os.Getenv("ZEROS3_DEX77_CORPUS")
	files, e := filepath.Glob(filepath.Join(root, "*.dex"))
	if e != nil || len(files) < 4 {
		t.Fatal("real source fixtures", e)
	}
	for _, path := range files {
		t.Run(filepath.Base(path), func(t *testing.T) {
			raw, e := os.ReadFile(path)
			if e != nil {
				t.Fatal(e)
			}
			r := bytes.NewReader(raw)
			f, e := repDXParse(r, int64(len(raw)), repDXLimits{})
			if e != nil {
				t.Fatal(e)
			}
			w, a, e := dex257Stock(f, r)
			if e != nil {
				t.Fatal(e)
			}
			x, b, p, e := dex257Compact(f, r, 0)
			if e != nil || !reflect.DeepEqual(w, x) || len(a) != len(b) {
				t.Fatal("metadata/patch count", e)
			}
			mOff, mLen := f.mapSpan()
			t.Logf("family=%s source=%d slots=%d palette=%d stock_bytes=%d compact_bytes=%d compact_capacity_bytes=%d", filepath.Base(path), len(raw), len(a), len(p), uintptr(len(a))*unsafe.Sizeof(repIXPatch{}), uintptr(len(b))*unsafe.Sizeof(dex257Patch{})+uintptr(len(p))*unsafe.Sizeof(dex257Mask{}), uintptr(cap(b))*unsafe.Sizeof(dex257Patch{})+uintptr(cap(p))*unsafe.Sizeof(dex257Mask{}))
			for _, excised := range [][]repIXSpan{nil, {{Off: 0, Len: repDXHeaderSize}, {Off: mOff, Len: mLen}}} {
				av, e := repIXNewWindowView(r, f.Size, excised, a)
				if e != nil {
					t.Fatal(e)
				}
				bv, e := dex257NewView(r, f.Size, excised, b, p)
				if e != nil || av.Size() != bv.Size() {
					t.Fatal(e)
				}
				for i := range a {
					if a[i] != bv.patch(b[i]) {
						t.Fatal("exact ordered patch", i)
					}
				}
				ha, hb := sha256.New(), sha256.New()
				for off := int64(0); off < av.Size(); {
					n := min(65536, av.Size()-off)
					aa, bb := make([]byte, n), make([]byte, n)
					na, ea := av.ReadAt(aa, off)
					nb, eb := bv.ReadAt(bb, off)
					if na != nb || ea != eb || !bytes.Equal(aa, bb) {
						t.Fatal("exact full view", off, ea, eb)
					}
					ha.Write(aa)
					hb.Write(bb)
					off += n
				}
				if !bytes.Equal(ha.Sum(nil), hb.Sum(nil)) {
					t.Fatal("whole digest")
				}
				rand := rand.New(rand.NewSource(257))
				for i := 0; i < 512; i++ {
					off := rand.Int63n(av.Size())
					n := rand.Intn(8192) + 1
					aa, bb := make([]byte, n), make([]byte, n)
					na, ea := av.ReadAt(aa, off)
					nb, eb := bv.ReadAt(bb, off)
					if na != nb || ea != eb || !bytes.Equal(aa, bb) {
						t.Fatal("exact random", off, ea, eb)
					}
				}
				if excised == nil {
					oa, e := repDXnewOffCoderAt(f, w, av, 3)
					if e != nil {
						t.Fatal(e)
					}
					ob, e := repDXnewOffCoderAt(f, x, bv, 3)
					if e != nil || !reflect.DeepEqual(oa, ob) {
						t.Fatal("native offset class", e)
					}
				}
			}
			for rep := 0; rep < 4; rep++ {
				for _, mode := range []int{rep % 3, (rep + 1) % 3, (rep + 2) % 3} {
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					at := time.Now()
					var e error
					if mode == 0 {
						var w *repDXWalked
						var p []repIXPatch
						w, p, e = dex257Stock(f, r)
						runtime.KeepAlive(w)
						runtime.KeepAlive(p)
					} else {
						var w *repDXWalked
						var p []dex257Patch
						var pal []dex257Mask
						hint := 0
						if mode == 2 {
							hint = min(4<<20, len(raw)/16)
						}
						w, p, pal, e = dex257Compact(f, r, hint)
						runtime.KeepAlive(w)
						runtime.KeepAlive(p)
						runtime.KeepAlive(pal)
					}
					if e != nil {
						t.Fatal(e)
					}
					elapsed := time.Since(at)
					runtime.ReadMemStats(&b)
					t.Logf("family=%s rep=%d mode=%d time=%s alloc=%d", filepath.Base(path), rep, mode, elapsed, b.TotalAlloc-a.TotalAlloc)
				}
			}
		})
	}
}
