package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

type lr59Extent struct {
	tag    uint16
	off, n int64
}
type lr59Meter struct {
	io.ReaderAt
	calls, bytes int64
}

func (r *lr59Meter) ReadAt(p []byte, off int64) (int, error) {
	n, e := r.ReaderAt.ReadAt(p, off)
	r.calls++
	r.bytes += int64(n)
	return n, e
}
func lr59Extract(t testing.TB, p string) (*repDXFile, *repDXWalked, *repIXWindowView, *lr59Meter, []lr59Extent) {
	t.Helper()
	input, e := os.ReadFile(p)
	if e != nil {
		t.Fatal(e)
	}
	r := bytes.NewReader(input)
	f, e := repDXParse(r, int64(len(input)), repDXLimits{})
	if e != nil {
		t.Fatal(e)
	}
	var patches []repIXPatch
	w, e := repDXWalkAtVisit(f, r, repDXWalkOpts{Offsets: true, Debug: true}, func(s repDXSlot) error {
		var b [5]byte
		local := s
		local.Off = 0
		repDXMaskSlot(b[:s.Len], &local)
		patches = append(patches, repIXPatch{Off: s.Off, Len: s.Len, Bytes: b})
		return nil
	})
	if e != nil {
		t.Fatal(e)
	}
	mr := &lr59Meter{ReaderAt: r}
	x, e := repIXNewWindowView(mr, f.Size, nil, patches)
	if e != nil {
		t.Fatal(e)
	}
	types := map[uint16]bool{}
	var ex []lr59Extent
	for _, tag := range repDXOffTarget[1:] {
		if types[tag] {
			continue
		}
		types[tag] = true
		for _, it := range w.Items {
			if it.Type == tag {
				ex = append(ex, lr59Extent{tag, it.Off, it.Len})
			}
		}
		if tag == repDXTypeStringData {
			for i, o := range w.StrOff {
				ex = append(ex, lr59Extent{tag, int64(o), int64(w.StrEnd[i] - o)})
			}
		}
	}
	return f, w, x, mr, ex
}
func lr59LocalDex(t testing.TB) []string {
	var a []string
	for _, p := range ma100Files(t) {
		if strings.HasSuffix(p, ".dex") {
			a = append(a, p)
		}
	}
	if len(a) == 0 {
		t.Skip("no DEX")
	}
	return a
}

type lr59Fault struct {
	r        io.ReaderAt
	at       int
	calls    int
	announce bool
}

func (r *lr59Fault) ReadAt(p []byte, o int64) (int, error) {
	r.calls++
	if r.calls == r.at {
		if r.announce {
			return 0, os.ErrClosed
		}
		return r.r.ReadAt(p[:min(1, len(p))], o)
	}
	return r.r.ReadAt(p, o)
}
func lr59Stock(r io.ReaderAt, e lr59Extent, buf []byte) ([32]byte, error) {
	h := sha256.New()
	h.Write([]byte{'O', byte(e.tag), byte(e.tag >> 8)})
	_, err := io.CopyBuffer(h, io.NewSectionReader(r, e.off, e.n), buf)
	var out [32]byte
	h.Sum(out[:0])
	return out, err
}

// Batching is only a projection on a stable byte image; it does not preserve
// general reader fault chronology or late observations, and is not a patch.
func lr59Batch(r io.ReaderAt, x []lr59Extent, maxGroup, gap int, dst [][32]byte) (int, error) {
	buf := make([]byte, maxGroup+3)
	joint := 0
	for i := 0; i < len(x); {
		first := x[i].off
		end := first + x[i].n
		j := i + 1
		if end-first > int64(maxGroup) {
			var e error
			dst[i], e = lr59Stock(r, x[i], buf[3:])
			if e != nil {
				return joint, e
			}
			i++
			joint++
			continue
		}
		for j < len(x) && x[j].tag == x[i].tag && x[j].off >= first && x[j].off <= end+int64(gap) && x[j].off+x[j].n-first <= int64(maxGroup) {
			end = max(end, x[j].off+x[j].n)
			j++
		}
		n := int(end - first)
		if n > 0 {
			took, e := r.ReadAt(buf[3:3+n], first)
			if took != n || (e != nil && e != io.EOF) {
				return joint, fmt.Errorf("batch read %d: %d/%d %v", first, took, n, e)
			}
		}
		for k := i; k < j; k++ {
			// Save the three bytes immediately before this item so overlapping
			// reads would not see a mutated retained image.
			o := int(x[k].off - first)
			save := [3]byte{buf[o], buf[o+1], buf[o+2]}
			buf[o], buf[o+1], buf[o+2] = 'O', byte(x[k].tag), byte(x[k].tag>>8)
			dst[k] = sha256.Sum256(buf[o : o+3+int(x[k].n)])
			copy(buf[o:o+3], save[:])
		}
		i = j
		joint++
	}
	return joint, nil
}
func TestLR59ExtentHashing(t *testing.T) {
	for _, p := range lr59LocalDex(t) {
		f, w, mask, meter, ext := lr59Extract(t, p)
		frames := make([]int, len(ext))
		want := make([][32]byte, len(ext))
		buf := make([]byte, 64<<10)
		short, small := 0, 0
		for i, x := range ext {
			frames[i] = int(x.n)
			if x.n <= 52 {
				short++
			}
			if x.n <= 1024 {
				small++
			}
			var e error
			want[i], e = lr59Stock(mask, x, buf)
			if e != nil {
				t.Fatal(e)
			}
		}
		slices.Sort(frames)
		if len(frames) == 0 {
			t.Fatal("empty offset topology")
		}
		t.Logf("extents\t%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d", filepath.Base(p), len(ext), short, small, frames[len(frames)/2], frames[len(frames)*95/100], meter.calls, meter.bytes)
		native, err := repDXnewOffCoderAt(f, w, mask, 3)
		if err != nil || native == nil {
			t.Fatal(err)
		}
		at := 0
		done := map[uint16]bool{}
		for k, tag := range repDXOffTarget {
			if k == 0 || done[tag] {
				continue
			}
			done[tag] = true
			c := native.kinds[k].cls
			for i := range native.kinds[k].list {
				got, pos := c.pi.ids[0], int64(native.kinds[k].list[i])
				if pos != ext[at].off || tag != ext[at].tag {
					t.Fatal("extent order")
				}
				// Class table may collapse duplicate identities; independently encode
				// and decode the opaque handle against its exact class digest.
				b, e := c.Put(nil, i)
				if e != nil {
					t.Fatal(e)
				}
				cl, _, e := c.pi.Get(b)
				if e != nil {
					t.Fatal(e)
				}
				got = c.pi.ids[cl]
				if got != want[at] {
					t.Fatal("native digest mismatch", at)
				}
				at++
			}
		}
		if at != len(ext) {
			t.Fatal(at, len(ext))
		}
		for _, lim := range []int{512, 4096, 32768, 65536} {
			for _, gap := range []int{0, 8, 32, 128} {
				out := make([][32]byte, len(ext))
				meter.calls, meter.bytes = 0, 0
				groups, e := lr59Batch(mask, ext, lim, gap, out)
				if e != nil || !slices.Equal(out, want) {
					t.Fatal("batch identity", lim, gap, e)
				}
				t.Logf("projection\t%s\t%d\t%d\t%d\t%d\t%d", filepath.Base(p), lim, gap, groups, meter.calls, meter.bytes)
			}
		}
	}
}
func BenchmarkLR59OffsetConstruction(b *testing.B) {
	for _, p := range lr59LocalDex(b) {
		f, w, mask, _, _ := lr59Extract(b, p)
		b.Run(filepath.Base(p), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				x, e := repDXnewOffCoderAt(f, w, mask, 3)
				if e != nil || x == nil {
					b.Fatal(e)
				}
			}
		})
	}
}
