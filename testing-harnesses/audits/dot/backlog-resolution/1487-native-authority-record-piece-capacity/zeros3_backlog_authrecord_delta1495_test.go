package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"os"
	"testing"
)

func TestBacklogAuthRecordDelta1495(t *testing.T) {
	raw, e := os.ReadFile(os.Getenv("ZEROS3_DF191_SOURCE"))
	if e != nil {
		t.Fatal(e)
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	base := append([]byte(nil), raw[:512<<10]...)
	target := append([]byte(nil), base...)
	copy(target[256<<10:], raw[len(raw)-(256<<10):])
	baseSHA, targetSHA := sha256.Sum256(base), sha256.Sum256(target)
	if baseSHA == targetSHA {
		t.Fatal("distinct")
	}
	stage := func(data []byte, width int) []authPiece {
		sink := s.newComponentSink()
		defer sink.Abort()
		var pieces []authPiece
		for at := 0; at < len(data); at += width {
			p := data[at:min(at+width, len(data))]
			h := sha256.Sum256(p)
			if e := sink.add(h, p); e != nil {
				t.Fatal(e)
			}
			pieces = append(pieces, authPiece{SHA: h, Len: int64(len(p))})
		}
		if e := sink.Flush(); e != nil {
			t.Fatal(e)
		}
		return pieces
	}
	proof := s.newAuthProofSet()
	defer proof.close()
	pin := &authRecord{SHA: baseSHA, Size: int64(len(base)), Gen: 1, Form: authFormPin, Pieces: stage(base, 4096)}
	if _, _, e = proof.prove(context.Background(), pin, nil, 0, nil); e != nil {
		t.Fatal(e)
	}
	if e = s.authPublish(pin); e != nil {
		t.Fatal(e)
	}
	blob, refs, e := xdEncode([]xdSrc{{sha: baseSHA, data: base}}, target, 64<<10)
	if e != nil || len(refs) != 1 || len(blob) < 16 {
		t.Fatal("native delta", e)
	}
	pieces := stage(blob, max(1, min(1024, len(blob)/16)))
	if len(pieces) < 8 {
		t.Fatal("delta geometry", len(pieces))
	}
	rec := &authRecord{SHA: targetSHA, Size: int64(len(target)), Gen: 1, Form: authFormDelta, Depth: 1, Bases: refs, Pieces: pieces}
	if _, _, e = proof.prove(context.Background(), rec, nil, 0, nil); e != nil {
		t.Fatal(e)
	}
	if e = s.authPublish(rec); e != nil {
		t.Fatal(e)
	}
	wire, e := rec.marshal()
	if e != nil {
		t.Fatal(e)
	}
	owned := append([]byte(nil), wire...)
	got, e := unmarshalAuthRecord(owned)
	if e != nil {
		t.Fatal(e)
	}
	clear(owned)
	b, e := got.marshal()
	if e != nil || !bytes.Equal(wire, b) {
		t.Fatal("exact owned delta", e)
	}
	stock, e := stockAuthRecord1487(wire)
	if e != nil {
		t.Fatal(e)
	}
	b, e = stock.marshal()
	if e != nil || !bytes.Equal(wire, b) {
		t.Fatal("exact stock delta", e)
	}
	var transfer bytes.Buffer
	if e = s.ExportAuthorityClosure(targetSHA, &transfer); e != nil {
		t.Fatal(e)
	}
	dst, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer dst.Close()
	if e = dst.ImportAuthorityClosure(&transfer); e != nil {
		t.Fatal(e)
	}
	ctx := dst.newAuthCtx()
	defer ctx.close()
	body, _, e := ctx.body(targetSHA, int64(len(target)), 1)
	if e != nil {
		t.Fatal(e)
	}
	out := make([]byte, len(target))
	n, e := body.ReadAt(out, 0)
	if e != nil || n != len(out) || !bytes.Equal(out, target) {
		t.Fatal("whole delta", n, e)
	}
	v, e := dst.Verify(true)
	if e != nil || !v.OK() {
		t.Fatal("recipient deep", e, v.Issues)
	}
	t.Logf("native delta pieces=%d raw envelope=%d exact full closure", len(pieces), len(blob))
}
