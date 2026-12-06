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
