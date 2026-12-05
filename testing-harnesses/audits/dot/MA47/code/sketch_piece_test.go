package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"math/rand"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

type ma47ShortAt struct {
	data []byte
	step int
}

func (r ma47ShortAt) ReadAt(dst []byte, off int64) (int, error) {
	if off >= int64(len(r.data)) {
		return 0, io.EOF
	}
	n := min(len(dst), r.step, len(r.data)-int(off))
	copy(dst[:n], r.data[off:off+int64(n)])
	if n != len(dst) {
		return n, io.EOF
	}
	return n, nil
}
func ma47SmallOracle(data []byte, k int) []uint64 {
	m := map[uint64]bool{}
	for i := 0; i+xdWindow <= len(data); i++ {
		m[xdMix(xdWindowHash(data[i:i+xdWindow]))] = true
	}
	out := make([]uint64, 0, len(m))
	for h := range m {
		out = append(out, h)
	}
	slices.Sort(out)
	return out[:min(k, len(out))]
}

type ma47Data struct {
	name string
	data []byte
}

func ma47Fixtures(t testing.TB) []ma47Data {
	out := []ma47Data{{"empty", nil}, {"short", bytes.Repeat([]byte{23}, 15)}, {"single-window", bytes.Repeat([]byte{5}, 16)}}
	r := rand.New(rand.NewSource(470783))
	d := make([]byte, 4<<10)
	r.Read(d)
	out = append(out, ma47Data{"small", d}, ma47Data{"repeat", bytes.Repeat(d[:13], 1907)})
	for _, name := range []string{"lua.tar", "nginx.tar", "zstd-src-fragment.tar"} {
		p, e := os.ReadFile(filepath.Join(os.Getenv("MA47_FIXTURES"), name))
		if e != nil {
			t.Fatal(e)
		}
		out = append(out, ma47Data{name, p})
	}
	return out
}

func TestMA47ExactSketch(t *testing.T) {
	for _, f := range ma47Fixtures(t) {
		for _, k := range []int{1, 8, 16, 64} {
			a := authFeatures(f.data, k)
			b, e := authSketchAt(bytes.NewReader(f.data), int64(len(f.data)), k)
			if e != nil || !slices.Equal(a, b) {
				t.Fatalf("%s k=%d in-memory vs streamed", f.name, k)
			}
			if len(f.data) <= 100000 {
				if !slices.Equal(a, ma47SmallOracle(f.data, k)) {
					t.Fatalf("%s k=%d independent short rolling oracle", f.name, k)
				}
			}
			for _, step := range []int{17, 257, 32749} {
				if len(f.data) > 50000 && step == 17 {
					continue
				}
				b, e := authSketchAt(ma47ShortAt{f.data, step}, int64(len(f.data)), k)
				if e != nil || !slices.Equal(a, b) {
					t.Fatalf("%s k=%d short block=%d %v", f.name, k, step, e)
				}
			}
			var wire []byte
			for _, h := range a {
				wire = binary.LittleEndian.AppendUint64(wire, h)
			}
			t.Logf("MA47SKETCH input=%s bytes=%d k=%d count=%d sha=%x", f.name, len(f.data), k, len(a), sha256.Sum256(wire))
		}
	}
}
func ma47Delta(t testing.TB) ([]byte, []byte) {
	r := rand.New(rand.NewSource(470105))
	base := make([]byte, 379781)
	r.Read(base)
	target := append([]byte(nil), base...)
	// Materialize incompressible literal islands so both native envelopes
	// cross real piece and frame alignment boundaries.
	for i := 909; i < len(target); i += 9681 {
		width := 3451 + (i*17)%5200
		r.Read(target[i:min(i+width, len(target))])
	}
	old, _, e := xdEncode([]xdSrc{{sha: sha256.Sum256(base), data: base}}, target, 64<<10)
	if e != nil {
		t.Fatal(e)
	}
	var ops []xdOp
	for i := 0; i < len(target); {
		if target[i] == base[i] {
			j := i + 1
			for j < len(target) && target[j] == base[j] {
				j++
			}
			ops = append(ops, xdOp{tpos: int64(i), n: int64(j - i), base: 0, off: int64(i)})
			i = j
		} else {
			j := i + 1
			for j < len(target) && target[j] != base[j] {
				j++
			}
			ops = append(ops, xdOp{tpos: int64(i), n: int64(j - i), base: -1, lit: target[i:j]})
			i = j
		}
	}
	coded, _, e := xdEncodeExt([]xdSrc{{sha: sha256.Sum256(base), data: base}}, ops, target, sha256.Sum256(target), 29<<10, 3<<10, xdEncOpts{coding: true, dict: true})
	if e != nil {
		t.Fatal(e)
	}
	return old, coded
}
func TestMA47ExactPieceEnds(t *testing.T) {
	old, coded := ma47Delta(t)
	shapes := []ma47Data{{"empty", nil}, {"raw-edge", bytes.Repeat([]byte{11}, 2*xdPieceSize+1)}, {"legacy", old}, {"coded", coded}, {"opaque-short", coded[:len(coded)-1]}}
	for _, f := range shapes {
		h, more, e := xdParseHeader(f.data)
		w := &authPieceWriter{buf: make([]byte, 0, xdPieceSize)}
		write := func(off, end int) {
			w.align(int64(end - off))
			n, e := w.Write(f.data[off:end])
			if n != end-off || e != nil {
				t.Fatal(e)
			}
		}
		if e == nil && !more && h.total == int64(len(f.data)) {
			off := int(h.hdrLen)
			write(0, off)
			for _, fr := range h.frames {
				end := off + int(fr.plen)
				write(off, end)
				off = end
			}
		} else {
			write(0, len(f.data))
		}
		got := authPieceEnds(f.data)
		pieces, e := w.finish()
		if e != nil {
			t.Fatal(e)
		}
		var want []int
		at := 0
		hash := sha256.New()
		for _, p := range pieces {
			end := at + int(p.Len)
			if p.SHA != sha256.Sum256(f.data[at:end]) {
				t.Fatal("writer digest")
			}
			want = append(want, end)
			hash.Write(p.SHA[:])
			at = end
		}
		if (f.name == "legacy" || f.name == "coded") && len(got) < 3 {
			t.Fatalf("fixture failed to exercise real piece boundaries: %s %d", f.name, len(got))
		}
		if !slices.Equal(got, want) || at != len(f.data) {
			t.Fatalf("%s alignment %v != %v", f.name, got, want)
		}
		t.Logf("MA47PIECES input=%s bytes=%d pieces=%d ends=%v wire=%x", f.name, len(f.data), len(pieces), got, hash.Sum(nil))
	}
}

var ma47Int []int
var ma47Hashes []uint64

func BenchmarkMA47Sketch(b *testing.B) {
	items := ma47Fixtures(b)
	for _, f := range items {
		if len(f.data) < 4096 {
			continue
		}
		b.Run(fmt.Sprintf("slice/%s", f.name), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				ma47Hashes = authFeatures(f.data, 16)
			}
		})
		b.Run(fmt.Sprintf("reader/%s", f.name), func(b *testing.B) {
			b.ReportAllocs()
			r := bytes.NewReader(f.data)
			for b.Loop() {
				v, e := authSketchAt(r, int64(len(f.data)), 16)
				if e != nil {
					b.Fatal(e)
				}
				ma47Hashes = v
			}
		})
	}
}
func BenchmarkMA47PieceEnds(b *testing.B) {
	u, v := ma47Delta(b)
	for _, f := range []ma47Data{{"legacy", u}, {"coded", v}, {"raw-1MiB", make([]byte, 1<<20)}} {
		b.Run(f.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				ma47Int = authPieceEnds(f.data)
			}
		})
	}
}
