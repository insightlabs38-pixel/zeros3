package main

import (
	"bytes"
	"crypto/sha256"
	"math/rand"
	"slices"
	"testing"
)

// Build valid tables whose frame tuples describe normal literal tree output.
// Pure table fixture doesn't touch payload or prove frame integrity by itself.
func ma1046Table(t testing.TB, n int, irregular bool, stock bool) ([]byte, []dwDcore_frameRec) {
	t.Helper()
	var out bytes.Buffer
	out.WriteString(dwDcore_wMagic)
	recs := make([]dwDcore_frameRec, n)
	d := sha256.Sum256([]byte{7})
	var total int64
	for i := range recs {
		z := int64(4 << 20)
		if i == n-1 {
			z = 70 << 10
		} else if irregular && i%13 == 11 {
			z /= 2
		}
		recs[i] = dwDcore_frameRec{tlen: z, plen: 4, mode: 1, sum: d}
		// Table opening uses metadata; native checks below cover real blobs.
		out.Write([]byte{3, 0, 0, 0})
		total += z
	}
	f := dwDcore_writeTable
	if stock {
		f = ma1046OldWrite
	}
	_, e := f(&out, nil, dwDcore_wTrailerMagic, d, 17, total, d, recs, int64(out.Len()))
	if e != nil {
		t.Fatal(e)
	}
	return out.Bytes(), recs
}
func TestMA1046Exact(t *testing.T) {
	for _, n := range []int{0, 1, 2, 8, 127, 128, 129, 4096, 32768} {
		for _, ir := range []bool{false, true} {
			b, _ := ma1046Table(t, n, ir, true)
			q, _ := ma1046Table(t, n, ir, false)
			if !bytes.Equal(q, b) {
				t.Fatal("table writer changed bytes")
			}
			a, e := ma1046OldOpen(bytes.NewReader(b), int64(len(b)))
			if e != nil {
				t.Fatal(e)
			}
			z, e := dwDcoreOpenWRecord(bytes.NewReader(q), int64(len(q)))
			if e != nil {
				t.Fatal(e)
			}
			if !slices.Equal(a.frames, z.frames) || !slices.Equal(a.tstart, z.tstart) || !slices.Equal(a.pstart, z.pstart) || a.maxWindow != z.maxWindow {
				t.Fatal("validated table fields changed")
			}
			r := rand.New(rand.NewSource(142))
			for j, f := range z.frames {
				off := z.tstart[j] + r.Int63n(f.tlen)
				if a.frameAt(off) != z.frameAt(off) {
					t.Fatal("lookup changed")
				}
			}
		}
	}
}
