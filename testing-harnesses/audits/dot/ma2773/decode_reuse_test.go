package main

import (
	"reflect"
	"testing"
)

func TestMA2773OrdinaryDecodeReuse(t *testing.T) {
	id := ma2744Digest(37001)
	piece := authPiece{SHA: ma2744Digest(37002), Len: 64}
	base := xdBaseRef{SHA: ma2744Digest(37003), Size: 64}
	pin := authRecord{SHA: id, Gen: 1, Size: 64, Form: authFormPin, Pieces: []authPiece{piece}}
	delta := authRecord{SHA: id, Gen: 2, Size: 64, Form: authFormDelta, Depth: 1,
		Pieces: []authPiece{piece}, Bases: []xdBaseRef{base}, Sketch: []uint64{14, 82}}
	rep := authRecord{SHA: id, Gen: 3, Size: 64, Form: authFormRep,
		Root: &repRoot{ManifestUUID: "210d3527-a538-441a-b33a-7deadcf413de", ObjSHA: id, ObjSize: 64, Rep: ma2744Digest(37004)}}
	large := pin
	large.Size = 1025 * 64
	large.Pieces = make([]authPiece, 1025)
	for i := range large.Pieces {
		large.Pieces[i] = piece
	}
	var scratch authRecord
	for i, record := range []authRecord{pin, delta, pin, rep, pin, large, pin, delta, rep, pin} {
		b, e := record.marshal()
		mustOK(t, e)
		want, e := unmarshalAuthRecord(b)
		mustOK(t, e)
		have, e := unmarshalAuthRecordReuse(b, &scratch)
		mustOK(t, e)
		if have != &scratch || !reflect.DeepEqual(have, want) {
			t.Fatal("ordinary records decode differently", i, record.Form)
		}
		if i == 6 && cap(scratch.Pieces) > 1024 {
			t.Fatal("inspect-only decoder retained oversized piece storage", cap(scratch.Pieces))
		}
	}
}
