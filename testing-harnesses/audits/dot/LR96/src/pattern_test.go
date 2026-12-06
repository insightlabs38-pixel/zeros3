package main

import (
	"bytes"
	"math/rand"
	"testing"
)

func TestLR96PeriodicExact(t *testing.T) {
	r := rand.New(rand.NewSource(196))
	for i := 0; i < 50000; i++ {
		prefix, p := r.Intn(192), r.Intn(320)
		if prefix+p == 0 {
			continue
		}
		d := 1 + r.Intn(prefix+p)
		if i%2 == 0 {
			d = min(d, []int{1, 2, 4, 8}[i/2%4])
		}
		n := 1 + r.Intn(273)
		first, out := make([]byte, prefix), make([]byte, p+n)
		r.Read(first)
		r.Read(out[:p])
		control, wide := bytes.Clone(out), bytes.Clone(out)
		lzrcVirtualCopy158(first, control, p, d, n)
		lzrcVirtualCopyPeriodic16(first, out, p, d, n)
		lzrcVirtualCopyPeriodic40(first, wide, p, d, n)
		if !bytes.Equal(out, control) || !bytes.Equal(wide, control) {
			t.Fatalf("periodic=%d %d %d/%d", prefix, p, d, n)
		}
	}
}
