package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"runtime"
	"sort"
	"strconv"
	"sync"
	"testing"
	"time"
)

func TestMA279NativeTinySegmentPublication(t *testing.T) {
	n, e := strconv.Atoi(os.Getenv("MA279_SIZE"))
	if e != nil {
		t.Fatal(e)
	}
	w, e := strconv.Atoi(os.Getenv("MA279_CONC"))
	if e != nil {
		t.Fatal(e)
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	const count = 384
	raws := make([][]byte, count)
	sha := make([][32]byte, count)
	keys := make([]string, count)
	ns := make([]int64, count)
	for i := range raws {
		b := make([]byte, n)
		for j := range b {
			b[j] = byte(i*29 + j + j/31)
		}
		if len(b) >= 8 {
			copy(b, fmt.Sprintf("%08d", i))
		}
		raws[i], sha[i], keys[i] = b, sha256.Sum256(b), fmt.Sprintf("key%04d", i)
	}
	var group sync.WaitGroup
	errs := make(chan error, w)
	runtime.GC()
	st := time.Now()
	for k := range w {
		group.Add(1)
		go func(k int) {
			defer group.Done()
			for i := k; i < count; i += w {
				b := raws[i]
				now := time.Now()
				a, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(n), overlapFlush: true})
				if e != nil || a.seg == nil || a.objSHA256 != sha[i] {
					errs <- fmt.Errorf("ingest %d: %v", i, e)
					return
				}
				if _, e = s.commitIngested("b", keys[i], a, "binary/fixture", nil, putCondition{}); e != nil {
					errs <- e
					return
				}
				ns[i] = time.Since(now).Nanoseconds()
			}
		}(k)
	}
	group.Wait()
	elapsed := time.Since(st).Nanoseconds()
	close(errs)
	for e := range errs {
		t.Fatal(e)
	}
	sort.Slice(ns, func(i, j int) bool { return ns[i] < ns[j] })
	vr, e := s.Verify(true)
	if e != nil || !vr.OK() {
		t.Fatal(e)
	}
	for i := 0; i < len(keys); i += 17 {
		_, sm, e := s.headServed("b", keys[i])
		if e != nil || sm.man.ObjectSHA256 != fmt.Sprintf("%x", sha[i]) {
			t.Fatal(i, e)
		}
	}
	fmt.Printf("NATIVE279 %d %d %d %d %d\n", n, w, count, elapsed, ns[len(ns)*99/100])
}
