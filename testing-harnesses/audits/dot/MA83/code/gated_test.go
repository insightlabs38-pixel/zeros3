package main

import "testing"

func TestMA83GatedExplicitEligibility(t *testing.T) {
	v, p := ma83Read(t, "checker.63391.ext9.lz4"), ma83Read(t, "checker.plain")
	rec, _ := ma83MakeExplicit(t, v, p)
	r := hcLz4z3_rd{b: rec}
	if _, e := r.take(1); e != nil {
		t.Fatal(e)
	}
	h, e := r.uv(64)
	if e != nil {
		t.Fatal(e)
	}
	hdr, e := r.take(h)
	if e != nil {
		t.Fatal(e)
	}
	d, e := hcLz4z3_parseDescriptor(hdr)
	if e != nil {
		t.Fatal(e)
	}
	lim := (hcLz4z3Limits{}).norm()
	n, e := r.uv(uint64(lim.MaxBlocks))
	if e != nil {
		t.Fatal(e)
	}
	id, _, last, ok := hcLz4z3_fastWindowProfile(r, n, d, lim)
	if !ok || id != 0 || last != -1 {
		t.Fatalf("explicit-only mode rejected: id=%d last=%d ok=%t", id, last, ok)
	}
}
