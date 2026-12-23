package main

import (
	"bytes"
	"fmt"
	"slices"
	"sync"
	"testing"
)

func TestBacklogVolume195ConcurrentExtents(t *testing.T) {
	s, err := OpenStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	const block, stride, count = 4096, 1 << 20, 2048
	v, err := s.VolumeCreate((count+1)*stride, VolumeGeometry{Block: block, Fanout: 1024})
	if err != nil {
		t.Fatal(err)
	}
	w, err := s.VolumeOpenWriter(v.Volume, v.Gen)
	if err != nil {
		t.Fatal(err)
	}
	var want []VolumeExtent
	for i := 0; i < count; i++ {
		off := int64(i * stride)
		x := VolumeExtent{Off: off, Len: block, Zero: i%5 != 0}
		if x.Zero {
			err = w.WriteZeroes(off, block)
		} else {
			var n int
			n, err = w.WriteAt(bytes.Repeat([]byte{byte(i%251 + 1)}, block), off)
			if n != block {
				t.Fatal(n)
			}
		}
		if err != nil {
			t.Fatal(err)
		}
		want = append(want, x)
	}
	v, err = w.Commit()
	if err != nil {
		t.Fatal(err)
	}
	w.Close()
	if len(v.runs) != 0 || v.tree.n == 0 {
		t.Fatal("expected folded tree")
	}
	rd, err := s.VolumeOpenReader(v.Volume, v.Gen)
	if err != nil {
		t.Fatal(err)
	}
	defer rd.Close()
	var wg sync.WaitGroup
	errs := make(chan error, 4)
	for range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 8 {
				var got []VolumeExtent
				err := rd.Extents(func(x VolumeExtent) error { got = append(got, x); return nil })
				if err != nil || !slices.Equal(got, want) {
					errs <- fmt.Errorf("extent mismatch: %v, %d != %d", err, len(got), len(want))
					return
				}
			}
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Error(err)
	}
	proof, err := s.Verify(true)
	if err != nil || !proof.OK() {
		t.Fatal(err, proof.Issues)
	}
}
