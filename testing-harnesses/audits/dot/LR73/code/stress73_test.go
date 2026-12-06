package main

import (
	"bytes"
	"testing"
)

func TestLR73TemplateExact(t *testing.T) {
	var p []byte
	var ss []sig73
	for i := range 36 {
		p = append(p, 0xfe, byte(i))
		q := sig73{lo: len(p), k: repCLBlobMethod, shape: []byte{0, 0, 0x12, 0}, widths: []byte{byte(i % 3)}}
		v, e := prepShape73(key73(q, shape73))
		if e != nil {
			t.Fatal(e)
		}
		q.masked, e = expandShape73(nil, v, q.widths)
		if e != nil {
			t.Fatal(e)
		}
		p = append(p, q.masked...)
		q.hi = len(p)
		ss = append(ss, q)
	}
	p = append(p, 0xff, 0xed)
	var s [repCLNumStreams][]byte
	s[0] = []byte{1, 2, 3}
	s[repCLNumStreams-1] = []byte{0, 6, 9, 5, 4, 2}
	part := repIXPackComp(p, s[:])
	keys := keys73(ss, shape73, 64, 3)
	encoded := dictionary73(keys)
	dict, e := parseDictionary73(encoded)
	if e != nil || len(dict) != 1 {
		t.Fatal(dict, e)
	}
	for _, m := range []byte{exact73, shape73, lane73, shared73} {
		q, n, e := codePart73(part, ss, 0, m, dict, 32)
		if e != nil || n != len(ss) || len(q) == 0 {
			t.Fatal(m, n, e)
		}
		b, e := decodePart73(q, dict)
		if e != nil || !bytes.Equal(b, part) {
			t.Fatal(m, e)
		}
		for cut := len(magic73); cut < len(q); cut++ {
			if _, e = decodePart73(q[:cut], dict); e == nil {
				t.Fatal("short accepted", m, cut)
			}
		}
	}
}

func TestLR73OrdinalExact(t *testing.T) {
	p := []byte{0xef, 0xcd, 0xfc, 0xfd}
	var loc []blobLoc73
	var ss []sig73
	for i := range 52 {
		pre := len(p)
		if i%6 == 0 {
			p = append(p, 3, 0xcc, 0x0a, 1)
			loc = append(loc, blobLoc73{pre, pre + 1, pre + 4})
			continue
		}
		q := sig73{k: repCLBlobMethod, shape: []byte{0, 0, 0x12, 0}, widths: []byte{byte(i % 3)}}
		v, e := prepShape73(key73(q, shape73))
		if e != nil {
			t.Fatal(e)
		}
		q.masked, e = expandShape73(nil, v, q.widths)
		if e != nil {
			t.Fatal(e)
		}
		if i%4 == 0 {
			p = append(p, 0x80, byte(len(q.masked)))
		} else {
			p = append(p, byte(len(q.masked)))
		}
		q.lo = len(p)
		p = append(p, q.masked...)
		q.hi = len(p)
		loc = append(loc, blobLoc73{pre, q.lo, q.hi})
		ss = append(ss, q)
	}
	p = append(p, 0xab, 0xcd)
	s := make([][]byte, repCLNumStreams)
	s[0] = []byte{1, 5, 6}
	b := repIXPackComp(p, s)
	d := keys73(ss, shape73, 32, 3)
	for _, m := range []byte{ordExact73, ordShape73, ordShared73} {
		q, n, e := ordinal73(b, ss, loc, 0, m, d, 32)
		if e != nil || n != len(ss) {
			t.Fatal(m, n, e)
		}
		back, e := decodePart73(q, d)
		if e != nil || !bytes.Equal(back, b) {
			t.Fatal(m, e)
		}
		for cut := len(magic73); cut < len(q); cut++ {
			if _, e = decodePart73(q[:cut], d); e == nil {
				t.Fatal("short accepted", m, cut)
			}
		}
	}
}
func TestLR73FragmentExact(t *testing.T) {
	var ss []sig73
	var loc []blobLoc73
	var raw []byte
	for i := range 48 {
		b := append(bytes.Repeat([]byte{0x15, 0x12, 0x80, 0, 2, 0x08, 0x02, 0x20}, 4), byte(i))
		lo := len(raw)
		raw = append(raw, byte(len(b)))
		raw = append(raw, b...)
		loc = append(loc, blobLoc73{lo, lo + 1, len(raw)})
		ss = append(ss, sig73{lo: lo + 1, hi: len(raw), k: repCLBlobMethod, masked: b})
	}
	st := make([][]byte, repCLNumStreams)
	st[0] = []byte{1, 2, 3}
	part := repIXPackComp(raw, st)
	for _, size := range []int{-64, 64} {
		b, n, e := ordinal73(part, ss, loc, 0, ordFrag73, nil, size)
		if e != nil || n != len(ss) {
			t.Fatal(size, n, e)
		}
		got, e := decodePart73(b, nil)
		if e != nil || !bytes.Equal(part, got) {
			t.Fatal(size, e)
		}
		for cut := len(magic73); cut < len(b); cut++ {
			if _, e = decodePart73(b[:cut], nil); e == nil {
				t.Fatal("fragment short accepted", cut)
			}
		}
	}
}
