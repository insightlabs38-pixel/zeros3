package main

import (
	"crypto/sha256"
	"fmt"
	"math/rand"
	"testing"
)

func TestMA116StringBounds(t *testing.T) {
	r := rand.New(rand.NewSource(116))
	for n := 0; n < 160; n++ {
		raw := make([]byte, n*4)
		var offsets []int
		for i := range raw {
			raw[i] = byte(r.Intn(15))
			if raw[i] != 0 && i > 0 && raw[i-1] != 0 && r.Intn(8) == 0 {
				offsets = append(offsets, i)
			}
		}
		if n%3 == 0 && len(raw) > 0 {
			raw[len(raw)-1] = 0
		}
		for _, limit := range []int64{0, 1, int64(n * 3), int64(n * 6), int64(n * 20)} {
			var h [2][32]byte
			var work [2]int64
			var errors [2]string
			for j := range h {
				c := &repCLCtx{str: raw, K0: 2, Auto: 12, workLimit: limit}
				if j == 1 {
					if e := c.prepareStringBounds(); e != nil {
						t.Fatal(n, e)
					}
				}
				if e := c.SetStrExtra(offsets); e != nil {
					t.Fatal(n, e)
				}
				idx := c.StrIndex()
				h[j], work[j], errors[j] = receipt116(t, idx), c.workUsed, fmt.Sprint(c.err)
				if c.err == nil && c.StrIndex() != idx {
					t.Fatal("warm string index was replaced")
				}
			}
			if h[0] != h[1] || work[0] != work[1] || errors[0] != errors[1] {
				t.Fatal(n, limit, "prepared versus scanner mismatch")
			}
			t.Logf("bounds116 %d %d %d %x %s", n, limit, work[0], h[0], errors[0])
		}
	}
}

func TestMA116ClassOwnership(t *testing.T) {
	r := rand.New(rand.NewSource(1146))
	for cell := 0; cell < 380; cell++ {
		n := cell % 193
		h0 := make([]int, n, n+cell%9)
		ids := make([]repIXIdentity, n, n+cell%9)
		for i := range h0 {
			h0[i] = i * 3
			var src = [6]byte{byte(i), byte(i >> 8), byte(cell), byte(cell >> 8), 0, 1}
			if cell%3 == 0 {
				src[0] = byte(i % 4)
			}
			ids[i] = sha256.Sum256(src[:])
		}
		if cell%2 == 0 {
			r.Shuffle(n, func(i, j int) { h0[i], h0[j] = h0[j], h0[i] })
		}
		if cell%7 == 0 && n > 4 {
			h0[n-1] = h0[1]
			ids[n-1] = ids[2]
		}
		c := &repCLCtx{K0: cell%4 + 1}
		expected := repIXNewClassIndex(h0, ids, c.K0)
		got := c.classIndex(h0, ids)
		for _, x := range append(append([]int(nil), h0...), -17, n*3+5) {
			a, e0 := expected.Put([]byte{8}, x)
			b, e1 := got.Put([]byte{8}, x)
			if string(a) != string(b) || fmt.Sprint(e0) != fmt.Sprint(e1) {
				t.Fatal(cell, x, e0, e1)
			}
			if e0 == nil {
				u, ar, ae := expected.Get(a[1:])
				v, br, be := got.Get(b[1:])
				if u != v || string(ar) != string(br) || fmt.Sprint(ae) != fmt.Sprint(be) {
					t.Fatal(cell, x, ae, be)
				}
			}
		}
		if expected.Duplicates() != got.Duplicates() || expected.Collisions() != got.Collisions() {
			t.Fatal(cell, "index stats")
		}
	}
}
