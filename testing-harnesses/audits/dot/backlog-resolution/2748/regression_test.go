package main

import (
	"bytes"
	"cmp"
	"fmt"
	"os"
	"slices"
	"testing"
	"time"
)

func stockLayerExtents2748(l *volLayer, b0, b1 uint64) []volRow {
	var top []volRow
	for b := range l.blocks {
		if b >= b0 && b < b1 {
			top = append(top, volRow{start: b, n: 1, kind: volData})
		}
	}
	slices.SortFunc(top, func(a, b volRow) int { return cmp.Compare(a.start, b.start) })
	return volMerge(volClip(l.rows, b0, b1), top)
}
func stockSessionExtents2748(d *VolumeSession, off, n int64, max int) ([]VolumeExtent, int64, error) {
	d.mu.RLock()
	if e := d.usable(); e != nil {
		d.mu.RUnlock()
		return nil, 0, e
	}
	size, base := d.a.size, d.base
	base.refs.Add(1)
	var over [][]volRow
	if off >= 0 && n >= 0 && off <= size && n <= size-off {
		for _, l := range []*volLayer{d.f, d.a} {
			if l != nil {
				over = append(over, stockLayerExtents2748(l, uint64(off)>>d.geo.blockLog, d.geo.blocks(off+n)))
			}
		}
	}
	d.mu.RUnlock()
	defer base.release()
	return volExtents(base.rd, size, over, off, n, max)
}
func TestBacklogVolumeLayerRange2748(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	const bs = 4096
	const size = 64 << 20
	source, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	source = source[:6<<20]
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	v, e := s.VolumeCreate(size, VolumeGeometry{Block: bs, Fanout: 64})
	must(e)
	w, e := s.VolumeOpenWriter(v.Volume, v.Gen)
	must(e)
	_, e = w.WriteAt(source[:2<<20], 0)
	must(e)
	v, e = w.Commit()
	must(e)
	must(w.Close())
	d, e := s.VolumeOpenSession(v.Volume, v.Gen, [16]byte{})
	must(e)
	expected := make([]byte, size)
	copy(expected, source[:2<<20])
	_, e = d.WriteAt(source, 8<<20)
	must(e)
	copy(expected[8<<20:], source)
	for i := 0; i < 96; i++ {
		off := int64(8<<20) + (int64(i*13) * bs)
		if i%2 == 0 {
			must(d.WriteZeroes(off, bs))
		} else {
			must(d.Discard(off, bs))
		}
		clear(expected[off : off+bs])
	}
	_, e = d.WriteAt(source[:31], 9<<20+7)
	must(e)
	copy(expected[9<<20+7:], source[:31])
	d.mu.RLock()
	count := len(d.a.blocks)
	d.mu.RUnlock()
	if count < 1000 {
		t.Fatal("actual active layer did not remain resident", count)
	}
	type query struct {
		off, n int64
		limit  int
	}
	var narrow, wide []query
	for i := 0; i < 320; i++ {
		off := int64((i * 7919) % (size - 128*bs))
		n := int64((1 + i%16) * bs)
		narrow = append(narrow, query{off, n, 1 + i%9})
	}
	wide = []query{{0, size, 1}, {0, size, 10000}, {1, size - 2, 10000}, {8 << 20, 6 << 20, 1}, {8 << 20, 6 << 20, 10000}, {size, 0, 1}, {-1, 1, 1}, {0, 1, 0}}
	for _, q := range append(slices.Clone(narrow), wide...) {
		a, x, e := stockSessionExtents2748(d, q.off, q.n, q.limit)
		b, y, f := d.Extents(q.off, q.n, q.limit)
		if fmt.Sprint(e) != fmt.Sprint(f) || x != y || !slices.Equal(a, b) {
			t.Fatal("native extent equality", q, a, b, x, y, e, f)
		}
	}
	for _, panel := range []struct {
		name string
		q    []query
	}{{"narrow", narrow}, {"wide", wide[:5]}} {
		for _, arm := range []bool{false, true, true, false} {
			at := time.Now()
			n := 0
			for k := 0; k < 6; k++ {
				for _, q := range panel.q {
					fn := stockSessionExtents2748
					if arm {
						fn = func(d *VolumeSession, o, n int64, m int) ([]VolumeExtent, int64, error) { return d.Extents(o, n, m) }
					}
					a, _, e := fn(d, q.off, q.n, q.limit)
					must(e)
					n += len(a)
				}
			}
			t.Logf("actual online layer entries=%d panel=%s candidate=%v queries=%d extents=%d wall=%s", count, panel.name, arm, 6*len(panel.q), n, time.Since(at))
		}
	}
	for _, off := range []int64{0, 1, 8 << 20, 9<<20 + 7, 13 << 20, 40 << 20, size - 32<<10} {
		b := make([]byte, 32<<10)
		_, e = d.ReadAt(b, off)
		must(e)
		if !bytes.Equal(b, expected[off:off+int64(len(b))]) {
			t.Fatal("live bytes", off)
		}
	}
	must(d.Close())
	head, e := s.VolumeRootAt(v.Volume, 0)
	must(e)
	r, e := s.VolumeOpenReader(v.Volume, head.Gen)
	must(e)
	buf := make([]byte, 1<<20)
	for off := int64(0); off < size; off += int64(len(buf)) {
		_, e = r.ReadAt(buf, off)
		must(e)
		if !bytes.Equal(buf, expected[off:off+int64(len(buf))]) {
			t.Fatal("committed bytes", off)
		}
	}
	must(r.Close())
	proof, e := s.Verify(true)
	must(e)
	if !proof.OK() {
		t.Fatal(proof.Issues)
	}
}
