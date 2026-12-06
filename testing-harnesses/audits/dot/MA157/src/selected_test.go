package main

import (
	"bytes"
	"fmt"
	"os"
	"sync"
	"testing"
)

func TestMA157Selected(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	data := want157(t)
	a, _, d := makeNative157(t, s, data, data[25<<10:105<<10])
	b, _, _ := makeNative157(t, s, data, data[25<<10:105<<10])
	ready := make(chan struct{})
	var wg sync.WaitGroup
	errs := make(chan error, 32)
	for i := range 32 {
		st := a
		if i%2 != 0 {
			st = b
		}
		wg.Go(func() {
			<-ready
			v, e := st.dictFor(0)(d.sha)
			if e == nil && (!bytes.Equal(v.data, d.data) || v.model == nil || v.wins == nil) {
				e = fmt.Errorf("wrong native dictionary")
			}
			errs <- e
		})
	}
	close(ready)
	wg.Wait()
	close(errs)
	for v := range errs {
		if v != nil {
			t.Fatal(v)
		}
	}
	packDicts.Lock()
	p := len(packDicts.work)
	_, aok := packDicts.m[packDictKey{a.packs[0].path, d.sha}]
	_, bok := packDicts.m[packDictKey{b.packs[0].path, d.sha}]
	packDicts.Unlock()
	if p != 0 || !aok || !bok {
		t.Fatal("verified proof not installed independently or work not drained")
	}
	c, _, _ := makeNative157(t, s, data, data[25<<10:105<<10])
	path := c.packs[0].path
	if e = os.Rename(path, path+".inactive"); e != nil {
		t.Fatal(e)
	}
	r := c.dictFor(0)
	if v, e := r(d.sha); e == nil || v.data != nil {
		t.Fatal("failure was shared as success")
	}
	if e = os.Rename(path+".inactive", path); e != nil {
		t.Fatal(e)
	}
	if got, e := r(d.sha); e != nil || !bytes.Equal(got.data, data) {
		t.Fatal("failed flight denied independent retry")
	}
	packDicts.Lock()
	p = len(packDicts.work)
	packDicts.Unlock()
	if p != 0 {
		t.Fatal("flight did not drain")
	}
}
