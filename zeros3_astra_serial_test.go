package main

import (
	"bytes"
	"testing"
)

// Stopping after one slice must release the whole read window without
// decoding any of the other complete records already read from disk.
func TestAstraSerialWindow(t *testing.T) {
	useProductionLayout(t)
	l := newAuthLab(t)
	body := genRandomBytes(931, 3<<20)
	l.put("serial", body)
	l.close()
	l.open()
	rng := byteRange{317, int64(len(body)) - 501}
	if authCommitHook != nil {
		got, err := g1ReadAll(l, "serial", rng)
		if err != nil || !bytes.Equal(got, body[rng.start:rng.end+1]) {
			t.Fatalf("retired serial read: %v", err)
		}
		return
	}
	_, sm, err := l.s.headServed("b", "serial")
	if err != nil {
		t.Fatal(err)
	}
	old := readYieldBytes
	defer func() { readYieldBytes = old }()
	readYieldBytes = 0
	r := l.s.newServedReader(sm, rng)
	defer r.close()
	b, err := r.next()
	if err != nil || !bytes.Equal(b, body[rng.start:sm.length(0)]) {
		t.Fatalf("first slice: length %d, error %v", len(b), err)
	}
	if r.pr == nil || r.runStart != 0 || r.runEnd < 2 || len(r.window.buf) == 0 {
		t.Fatal("expected a coalesced first window")
	}
	if int64(r.pr.decoded) != sm.length(0) {
		t.Fatalf("decoded %d bytes for first chunk of %d", r.pr.decoded, sm.length(0))
	}
	r.close()
	if r.window.buf != nil || r.pr.buf != nil || r.pr.arena != nil || r.pr.f != nil || r.runEnd != 0 {
		t.Fatal("retained window or pack after cancellation")
	}
}
