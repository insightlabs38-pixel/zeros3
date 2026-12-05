package main

import (
	"bytes"
	"compress/flate"
	"encoding/binary"
	"io"
	"testing"
)

func TestLR42StoredBlockEdges(t *testing.T) {
	var payload, encoded []byte
	var starts []int64
	sizes := []int{0, 1, 13, 4096, 65535, 7, 4361, 65535, 65535, 65535, 0}
	for i, n := range sizes {
		starts = append(starts, int64(len(encoded)))
		h := byte((7*i+13)%32) << 3
		if i == len(sizes)-1 {
			h |= 1
		}
		encoded = append(encoded, h)
		encoded = binary.LittleEndian.AppendUint16(encoded, uint16(n))
		encoded = binary.LittleEndian.AppendUint16(encoded, ^uint16(n))
		for k := range n {
			b := byte(k*17 + i*29)
			encoded = append(encoded, b)
			payload = append(payload, b)
		}
	}
	in := flate.NewReader(bytes.NewReader(encoded))
	dec, e := io.ReadAll(in)
	in.Close()
	if e != nil || !bytes.Equal(dec, payload) {
		t.Fatalf("fixture is not an ordinary DEFLATE stream: %v", e)
	}
	var sink zipPlainSink
	st, _, e := repIREncodeStream(bytes.NewReader(encoded), repIRStreamConfig{Target: 16 << 10, Profile: repIRAutoProfile, Workers: 1}, &sink)
	if e != nil || st.Units != 0 {
		t.Fatalf("encode: %+v %v", st, e)
	}
	sk, e := repIRParseSkeleton(st.Skeleton, len(payload))
	if e != nil {
		t.Fatal(e)
	}
	blocks := zipStoredLayout(sk, int64(len(payload)), int64(len(encoded)))
	if len(blocks) != len(sizes) {
		t.Fatalf("layout has %d blocks for %d", len(blocks), len(sizes))
	}
	s := &zipSeg{kind: zipSegDeflate, plainLen: int64(len(payload)), outLen: int64(len(encoded)), storedDF: blocks}
	count := 0
	for _, base := range starts {
		for d := -7; d <= 7; d++ {
			for _, n := range []int64{1, 4, 4096, 65536} {
				a := max(0, base+int64(d))
				b := min(a+n, int64(len(encoded)))
				if a >= b {
					continue
				}
				var got bytes.Buffer
				if e := zipWriteStoredDF(s, bytes.NewReader(payload), a, b, &got); e != nil || !bytes.Equal(got.Bytes(), encoded[a:b]) {
					t.Fatalf("%d:%d != original: %v", a, b, e)
				}
				count++
			}
		}
	}
	t.Logf("exact %d ranges including variable stored-block padding", count)
}
