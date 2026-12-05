package main

import (
	"bytes"
	"io"
	"testing"
)

func TestLR42IndexedWholeProof(t *testing.T) {
	dir, _ := lr42Cases(t)
	plain, data := lr42Files(t, dir, "json-default")
	var body zipPlainSink
	st, _, e := repIREncodeStream(bytes.NewReader(data), repIRStreamConfig{Target: 16 << 10, Profile: repIRAutoProfile, Workers: 1}, &body)
	if e != nil {
		t.Fatal(e)
	}
	ix, e := st.Index()
	if e != nil || len(ix.UnitBits) < 2 {
		t.Fatalf("fixture index %+v %v", ix, e)
	}
	sk, e := repIRParseSkeleton(st.Skeleton, len(plain))
	if e != nil {
		t.Fatal(e)
	}
	replay, e := newDFSeekLayout(sk, ix.UnitBits, int64(len(plain)))
	if e != nil {
		t.Fatal(e)
	}
	replay.inline = body.units
	s := &zipSeg{kind: zipSegDeflate, outLen: int64(len(data)), plainLen: int64(len(plain)), skel: st.Skeleton, units: body.units, seek: replay}
	var got bytes.Buffer
	if e := zipWrite(s, bytes.NewReader(plain), 0, int64(len(data)), &got); e != nil || !bytes.Equal(data, got.Bytes()) {
		t.Fatalf("whole valid: %v", e)
	}
	s.seek.bits[len(s.seek.bits)/2]++
	if e := zipWrite(s, bytes.NewReader(plain), 0, int64(len(data)), io.Discard); e == nil {
		t.Fatal("whole proof accepted offset inconsistent with actual stream")
	}
}
