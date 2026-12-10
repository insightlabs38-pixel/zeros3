package main

import (
	"bytes"
	"math/rand"
	"strings"
	"testing"
)

func TestMA726ComparatorExact(t *testing.T) {
	r := rand.New(rand.NewSource(726))
	check := func(a, b []byte) {
		if got, want := nsCmpBS(a, string(b)), bytes.Compare(a, b); got != want {
			t.Fatalf("comparator=%d expected=%d", got, want)
		}
	}
	for i := range 10000 {
		n := r.Intn(2048)
		a := make([]byte, n)
		r.Read(a)
		b := bytes.Clone(a)
		at := r.Intn(n + 1)
		switch i % 4 {
		case 0:
			if at < n {
				b[at] ^= 255
			}
		case 1:
			b = b[:at]
		case 2:
			b = append(b, 0)
		}
		check(a, b)
		check(b, a)
	}
	check(nil, nil)
	check([]byte{0}, nil)
	check([]byte{0xff}, []byte{0})
	q := []byte(strings.Repeat("ab\x00", 1024))
	s := string(q)
	n := 0
	if a := testing.AllocsPerRun(500, func() { n += nsCmpBS(q, s) }); a != 0 || n != 0 {
		t.Fatalf("allocation comparator %v %v", a, n)
	}
}
