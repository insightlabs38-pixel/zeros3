package main

import (
	"bytes"
	"fmt"
	"os"
	"sync"
	"testing"
	"time"
)

func TestMA157PathsFailure(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	dict := want157(t)
	body := dict[25<<10 : 105<<10]
	a, _, d := makeNative157(t, s, dict, body)
	b, _, _ := makeNative157(t, s, dict, body)
	for _, m := range modeList157() {
		m.reset()
		for _, st := range []*packState{a, b} {
			r := m.call(st, 0)
			v, e := r(d.sha)
			if e != nil || !bytes.Equal(v.data, dict) {
				t.Fatalf("%s verify %v", m.name, e)
			}
		}
		if m.loads() != 2 {
			t.Fatalf("%s different pack paths were shared", m.name)
		}
		m.reset()
		src := a.packs[0].path
		if e = os.Rename(src, src+".removed"); e != nil {
			t.Fatal(e)
		}
		access := m.call(a, 0)
		if v, e := access(d.sha); e == nil || v.data != nil {
			t.Fatalf("%s supplied bytes for unavailable pack", m.name)
		}
		if e = os.Rename(src+".removed", src); e != nil {
			t.Fatal(e)
		}
		v, e := access(d.sha)
		if e != nil || !bytes.Equal(v.data, dict) {
			t.Fatalf("%s missed recovery %v", m.name, e)
		}
	}
}

func TestMA157Warm(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	dict := want157(t)
	st, _, d := makeNative157(t, s, dict, dict[25<<10:105<<10])
	modes := modeList157()
	for _, workers := range []int{1, 8, 32} {
		for rep := 0; rep < 5; rep++ {
			for j := range modes {
				m := modes[(j+rep)%len(modes)]
				m.reset()
				r := m.call(st, 0)
				if _, e := r(d.sha); e != nil {
					t.Fatal(e)
				}
				const count = 120000
				var wg sync.WaitGroup
				ready := make(chan struct{})
				errs := make(chan error, workers)
				for w := 0; w < workers; w++ {
					wg.Go(func() {
						<-ready
						for i := w; i < count; i += workers {
							if v, e := r(d.sha); e != nil || len(v.data) != len(dict) {
								errs <- fmt.Errorf("warm lookup: %v", e)
								return
							}
						}
					})
				}
				start := time.Now()
				close(ready)
				wg.Wait()
				close(errs)
				for e := range errs {
					t.Fatal(e)
				}
				fmt.Printf("MA157WARM %s %d %d %d %d\n", m.name, workers, rep, time.Since(start).Nanoseconds(), m.loads())
				if m.loads() != 1 {
					t.Fatal("warm cache reloaded")
				}
			}
		}
	}
}
