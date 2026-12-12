package main

import (
	"crypto/sha256"
	"encoding/binary"
	"reflect"
	"testing"
)

func TestMA2091AuthorityPieceCapsAndIdentity(t *testing.T) {
	for _, n := range []int{1, 3, 4, 16, 255, 256, 2048, 2049, 4096, 16384} {
		rec := &authRecord{SHA: sha256.Sum256([]byte("valid archive object identity")), Size: 16777216, Form: authFormDelta, Depth: 1, Gen: 1, Sketch: []uint64{7, 42}, Bases: []xdBaseRef{{sha256.Sum256([]byte("valid archive base")), 26}}}
		for i := range n {
			rec.Pieces = append(rec.Pieces, authPiece{sha256.Sum256(binary.AppendUvarint(nil, uint64(i))), []int64{1, 127, 128, 16383, 16384, 32768}[i%6]})
		}
		serialized, e := rec.marshal()
		if e != nil {
			t.Fatal(e)
		}
		got, e := unmarshalAuthRecord(serialized)
		if e != nil || !reflect.DeepEqual(rec, got) {
			t.Fatal("record fields changed", n, e)
		}
		if n >= 4 && n <= 2048 && cap(got.Pieces) != n {
			t.Fatal("expected bounded exact size", n, cap(got.Pieces))
		}
		if k := authProgIdentity(got); k != ma2091StockProgIdentity(rec) {
			t.Fatal("program identity changed", n, k)
		}
	}
}
func ma2091StockProgIdentity(rec *authRecord) (k [32]byte) {
	h := sha256.New()
	var b [binary.MaxVarintLen64]byte
	h.Write([]byte("zeros3/xdprog\x00"))
	h.Write(binary.AppendUvarint(b[:0], xdProgVersion))
	h.Write(rec.SHA[:])
	h.Write(binary.AppendUvarint(b[:0], uint64(rec.Size)))
	h.Write(binary.AppendUvarint(b[:0], uint64(len(rec.Pieces))))
	for _, p := range rec.Pieces {
		h.Write(p.SHA[:])
		h.Write(binary.AppendUvarint(b[:0], uint64(p.Len)))
	}
	h.Sum(k[:0])
	return k
}
