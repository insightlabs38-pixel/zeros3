package main

import (
	"bytes"
	"fmt"
	"testing"
)

func TestMA158WarmAllocation(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	d := want157(t)
	st, _, dict := makeNative157(t, s, d, d[25<<10:105<<10])
	r := st.dictFor(0)
	if v, e := r(dict.sha); e != nil || !bytes.Equal(v.data, d) {
		t.Fatalf("warmup %v", e)
	}
	n := testing.AllocsPerRun(1500, func() {
		v, e := r(dict.sha)
		if e != nil || len(v.data) != len(d) {
			panic("bad warm result")
		}
	})
	fmt.Printf("MA158HEAP %g allocs/op\n", n)
	if n != 0 {
		t.Fatalf("warm path allocated %g per lookup", n)
	}
}
