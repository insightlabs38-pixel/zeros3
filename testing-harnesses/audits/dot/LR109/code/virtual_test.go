package main

import (
	"bytes"
	"fmt"
	"slices"
	"testing"
)

func TestLR109NativeVirtualExactLength(t *testing.T) {
	l := authHistoryLab(t, 109401, 5, 700000)
	l.migrate(AuthPolicy{MinSaving: 0.05})
	l.reclaim()
	candidates := l.s.authVirtualIndex()
	sums := make([][32]byte, 0, len(candidates))
	for sha := range candidates {
		sums = append(sums, sha)
	}
	slices.SortFunc(sums, func(a, b [32]byte) int { return bytes.Compare(a[:], b[:]) })
	checked := 0
	for _, sha := range sums {
		if _, e := l.s.casRead(sha); e == nil {
			continue
		}
		v, virtual, e := l.s.casReadOrVirtual(sha)
		if e != nil || !virtual {
			continue
		}
		for mode := range 4 {
			h := &packHandles{}
			if mode == 1 || mode == 3 {
				h.data165 = &packDataScratch165{limit: cdcMaxChunkSize}
			}
			if e = proofRead109(l.s, mode, h, sha, uint32(len(v))); e != nil {
				t.Fatal(mode, e)
			}
			e = proofRead109(l.s, mode, h, sha, uint32(len(v)+1))
			if e == nil || report109Error(e) != report109Error(l.s.checkBaseRef(sha, uint32(len(v)+1))) {
				t.Fatal("wrong virtual length control", mode, e)
			}
			h.close()
		}
		checked++
		if checked == 8 {
			break
		}
	}
	if checked == 0 {
		t.Fatal("no actual retired reconstructible chunks")
	}
	fmt.Printf("LR109VIRTUAL retired_verified_checked=%d exact_length_rejected=true\n", checked)
}
