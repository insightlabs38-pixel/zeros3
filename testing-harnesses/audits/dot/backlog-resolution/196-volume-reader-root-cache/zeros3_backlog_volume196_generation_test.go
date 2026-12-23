package main

import (
	"bytes"
	"sync"
	"testing"
)

func TestBacklogVolume196Generation(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	const block = 4096
	v, e := s.VolumeCreate(16<<20, VolumeGeometry{})
	if e != nil {
		t.Fatal(e)
	}
	w, e := s.VolumeOpenWriter(v.Volume, v.Gen)
	if e != nil {
		t.Fatal(e)
	}
	old := bytes.Repeat([]byte{13}, block)
	for i := 0; i < 1024; i++ {
		if _, e = w.WriteAt(old, int64(i*4*block)); e != nil {
			t.Fatal(e)
		}
	}
	v, e = w.Commit()
	if e != nil {
		t.Fatal(e)
	}
	w.Close()
	if len(v.runs) != 0 || v.tree.n == 0 {
		t.Fatal("need folded tree")
	}
	rd, e := s.VolumeOpenReader(v.Volume, v.Gen)
	if e != nil {
		t.Fatal(e)
	}
	defer rd.Close()
	// Warm the retained top node from the ordinary read path.
	buf := make([]byte, block)
	if n, e := rd.ReadAt(buf, 0); e != nil || n != block || !bytes.Equal(buf, old) {
		t.Fatal(n, e)
	}
	if rd.view.top == nil || rd.view.top.Load() == nil {
		t.Fatal("fixture did not exercise retained node")
	}
	fresh := bytes.Repeat([]byte{37}, block)
	w, e = s.VolumeOpenWriter(v.Volume, v.Gen)
	if e != nil {
		t.Fatal(e)
	}
	if n, e := w.WriteAt(fresh, 0); e != nil || n != block {
		t.Fatal(n, e)
	}
	v2, e := w.Commit()
	if e != nil {
		t.Fatal(e)
	}
	w.Close()
	rd2, e := s.VolumeOpenReader(v2.Volume, v2.Gen)
	if e != nil {
		t.Fatal(e)
	}
	defer rd2.Close()
	var wg sync.WaitGroup
	for range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 128 {
				for _, x := range []struct {
					rd   *VolumeReader
					want []byte
				}{{rd, old}, {rd2, fresh}} {
					b := make([]byte, block)
					n, e := x.rd.ReadAt(b, 0)
					if e != nil || n != block || !bytes.Equal(b, x.want) {
						t.Errorf("generation mismatch %d %v", n, e)
						return
					}
				}
			}
		}()
	}
	wg.Wait()
	p, e := s.Verify(true)
	if e != nil || !p.OK() {
		t.Fatal(e, p.Issues)
	}
}
