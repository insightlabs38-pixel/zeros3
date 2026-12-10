package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"io"
	"math/rand"
	"os"
	"reflect"
	"testing"
)

func ma1050Picked(w int) byte {
	for a := range 256 {
		if (dwDcore_rollInit(bytes.Repeat([]byte{byte(a)}, w))*dwDcore_sampleK)>>(64-5) == 0 {
			return byte(a)
		}
	}
	panic("no fixture byte")
}
func ma1050Fixture(t testing.TB, k string, n int) []byte {
	t.Helper()
	if k == "real" {
		f, e := os.Open("../../ma808/inputs/git.tar.gz")
		if e != nil {
			t.Fatal(e)
		}
		z, e := gzip.NewReader(f)
		if e != nil {
			t.Fatal(e)
		}
		a, e := io.ReadAll(io.LimitReader(z, int64(n)))
		z.Close()
		f.Close()
		if e != nil {
			t.Fatal(e)
		}
		return a
	}
	q := make([]byte, n)
	rng := rand.New(rand.NewSource(19989))
	if k == "random" {
		rng.Read(q)
		return q
	}
	if k == "zero" {
		return q
	}
	c := ma1050Picked(16)
	for i := range q {
		q[i] = c
	}
	if k == "nearly" {
		for i := 10343; i+93 < n; i += 1 << 20 {
			rng.Read(q[i : i+93])
		}
	}
	if k == "mixed" {
		for i := 256 << 10; i+12000 < n; i += 1 << 20 {
			rng.Read(q[i : i+12000])
		}
	}
	return q
}
func TestMA1050Exact(t *testing.T) {
	for _, k := range []string{"real", "uniform", "nearly", "mixed", "random", "zero"} {
		b := ma1050Fixture(t, k, 4<<20+257)
		h := sha256.Sum256(b)
		r := bytes.NewReader(b)
		for _, w := range []int{4, 16, 63} {
			p := dwDcoreDefaultParams()
			p.Window = w
			p.MaxAnchors = (1 << 17) + 64
			for _, s := range []int{1, 4, 16} {
				p.Slots = s
				var known *[32]byte
				if w != 63 {
					known = &h
				}
				a, e := ma1050Before(r, int64(len(b)), p, 4, known)
				if e != nil {
					t.Fatal(e)
				}
				for _, m := range []int{1} {
					q, e := dwDcoreBuildWIndex(r, int64(len(b)), p, 4, known)
					if e != nil || !reflect.DeepEqual(q, a) {
						t.Fatalf("kind=%s w=%d slots=%d mode=%d differs %v", k, w, s, m, e)
					}
				}
			}
		}
	}

}

func TestMA1050SparseRecord(t *testing.T) {
	for _, k := range []string{"zero", "nearly", "mixed"} {
		raw := ma1050Fixture(t, k, 9<<20)
		q := append([]byte(nil), raw...)
		for i := 173; i < len(q); i += 78291 {
			q[i] ^= 56
		}
		h := sha256.Sum256(raw)
		r, x := bytes.NewReader(raw), bytes.NewReader(q)
		wp := dwDcoreDefaultWParams()
		wp.Window = 512 << 10
		wp.Segment = 32 << 10
		wp.Coded = true
		wp.Resid = true
		wp.Demote = true
		wp.Workers = 4
		wp.Anchor.MaxAnchors = 1 << 18
		b, e := ma1050Before(r, int64(len(raw)), wp.Anchor, 4, &h)
		if e != nil {
			t.Fatal(e)
		}
		c, e := dwDcoreBuildWIndex(r, int64(len(raw)), wp.Anchor, 4, &h)
		if e != nil {
			t.Fatal(e)
		}
		if !reflect.DeepEqual(b, c) {
			t.Fatal("anchor changed")
		}
		var x0, x1 bytes.Buffer
		if _, e = dwDcoreWEncode(&x0, x, int64(len(q)), r, int64(len(raw)), b, wp); e != nil {
			t.Fatal(e)
		}
		if _, e = dwDcoreWEncode(&x1, x, int64(len(q)), r, int64(len(raw)), c, wp); e != nil {
			t.Fatal(e)
		}
		if !bytes.Equal(x0.Bytes(), x1.Bytes()) {
			t.Fatal("native coding changed")
		}
		w, e := dwDcoreOpenWRecord(bytes.NewReader(x1.Bytes()), int64(x1.Len()))
		if e != nil {
			t.Fatal(e)
		}
		var d bytes.Buffer
		if _, e = w.Decode(&d, r, wp); e != nil || !bytes.Equal(d.Bytes(), q) {
			t.Fatal("reconstructed mismatch", e)
		}
	}
}
