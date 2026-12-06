package main

import (
	"bytes"
	"fmt"
	"runtime"
	"testing"
	"time"
)

func TestLR94OneStage(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	opts := []int{0, 3, 6, 9}
	for _, x := range fixtureList156(t) {
		st, loc := local194(t, s, x, true)
		for rep := 0; rep < 4; rep++ {
			for j := range opts {
				n := opts[(j+rep)%len(opts)]
				var handles packHandles
				gotRead := 0
				readB := int64(0)
				read := func(sum [32]byte) ([]byte, error) {
					l := loc[sum]
					p, e := st.readPackedH(sum, l, &handles)
					if e == nil && !bytes.Equal(p, x.source[sum]) {
						t.Fatal("verified read drift")
					}
					gotRead++
					readB += int64(l.stored) + packRecordHeaderSize
					return p, e
				}
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				t0 := time.Now()
				var d *packDict
				if n == 0 {
					d = selectNativeDict(x.list, read, nativeDictMaxBytes)
				} else {
					d = selectAnchors194(x.list, read, nativeDictMaxBytes, n)
				}
				ns := time.Since(t0).Nanoseconds()
				runtime.ReadMemStats(&b)
				handles.close()
				bytesOut := artifact156(t, s, x, d)
				fmt.Printf("LR94ONE %s %d %d %d %d %d %d %d\n", x.name, rep, n, ns, b.TotalAlloc-a.TotalAlloc, gotRead, readB, bytesOut)
			}
		}
	}
}
