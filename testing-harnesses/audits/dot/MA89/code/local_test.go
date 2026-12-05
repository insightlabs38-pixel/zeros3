package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"testing"
)

func TestMA89LevelActivation(t *testing.T) {
	var lr repPQlevelReader
	lr.maxDef = 3
	if e := lr.activate(binary.AppendUvarint(nil, 100<<4|3), 100, 24); e != nil {
		t.Fatal(e)
	}
	if lr.level != 3 || lr.remain != 76 {
		t.Fatal("seek relative run")
	}
	out, n, e := lr.read(76)
	if e != nil || n != 76 || out[0] != 3 || out[75] != 3 || lr.remain != 0 {
		t.Fatal("bulk repetition/count", e)
	}
	for _, test := range []struct {
		rec         []byte
		count, skip uint64
	}{
		{nil, 1, 0}, {[]byte{4}, 1, 0}, {[]byte{3}, 1, 2},
	} {
		if e := lr.activate(test.rec, test.count, test.skip); !errors.Is(e, repPQErrRecipe) {
			t.Fatal("refusal", e)
		}
	}
}
func TestMA89Parts(t *testing.T) {
	p := repPQsegParts{[]byte("header"), []byte("levels"), []byte("values")}
	all := []byte("headerlevelsvalues")
	for a := int64(0); a <= p.size(); a++ {
		for z := a; z <= p.size(); z++ {
			var b bytes.Buffer
			if e := p.write(&b, a, z); e != nil || !bytes.Equal(b.Bytes(), all[a:z]) {
				t.Fatal(a, z, e)
			}
		}
	}
	s := &repPQSeg{Hdr: []byte("hd"), Page: &repPQPage{Type: repPQPageDataV2, Comp: 2}}
	if _, e := repPQpageFinishParts(repPQNewCompressor(repPQCodecNone, repPQLimits{}), &repPQpageJob{s: s, rec: repPQCompRec{ID: repPQCompNone}, levels: []byte("1"), values: []byte("2")}); e != nil {
		t.Fatal(e)
	}
	s.Page.Comp = 1
	if p, e := repPQpageFinishParts(repPQNewCompressor(repPQCodecNone, repPQLimits{}), &repPQpageJob{s: s, rec: repPQCompRec{ID: repPQCompNone}, levels: []byte("1"), values: []byte("2")}); !errors.Is(e, repPQErrRecipe) || p.size() != 0 {
		t.Fatal("bad size produced parts", e)
	}
	w := &ma89Short{}
	if e := p.write(w, 5, 13); !errors.Is(e, io.ErrShortWrite) || w.calls != 1 {
		t.Fatal("parts short writer", w.calls, e)
	}
}
