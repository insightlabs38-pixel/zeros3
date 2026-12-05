package main

import "testing"

func TestMA46VerifyBufferNative(t *testing.T) {
	g1CDCSpecific(t, "hook")
	b9Grouped(t, 8<<10)
	l := ma46PinStore(t, 21)
	rr, e := l.s.reachabilityScan(false, nil)
	if e != nil || !rr.OK() || len(rr.AuthLive) != 21 {
		t.Fatalf("native authority setup: %v %+v", e, rr.issueTracker)
	}
	for range 2 {
		var v VerifyResult
		l.s.verifyBodiesDeep(rr, &v)
		if !v.issueTracker.ok() || v.AuthoritiesVerified != 21 {
			t.Fatalf("proof checked %d: %+v", v.AuthoritiesVerified, v.issueTracker)
		}
	}
	t.Logf("MA46VERIFY objects=%d repeat=2 table=%s", len(rr.AuthLive), ma46TableWire(rr.tbl))
}
func BenchmarkMA46VerifyBuffer(b *testing.B) {
	b9Grouped(b, 8<<10)
	l := ma46PinStore(b, 32)
	rr, e := l.s.reachabilityScan(false, nil)
	if e != nil || !rr.OK() || len(rr.AuthLive) != 32 {
		b.Fatal(e)
	}
	b.ReportAllocs()
	for b.Loop() {
		var v VerifyResult
		l.s.verifyBodiesDeep(rr, &v)
		if !v.issueTracker.ok() || v.AuthoritiesVerified != 32 {
			b.Fatal(v.AuthoritiesVerified)
		}
	}
}
