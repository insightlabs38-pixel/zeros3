package main

import (
	"slices"
	"testing"
)

func TestBacklogWholeCert962(t *testing.T) {
	ms := []wholeMember{{refs: []uint32{0, 1}, total: 2}, {refs: []uint32{0, 1}, total: 2}}
	p := &wholePlan{seqM: []uint32{0, 1, 0, 1}, seqR: []int32{0, 0, 1, 1}, reads: []uint32{0, 1}}
	if got := wholeHashAliases(ms, p); !slices.Equal(got, []int{0, 0}) {
		t.Fatal("exact identical shared read schedule", got)
	}
	p.seqM = []uint32{0, 1, 1, 0}
	if got := wholeHashAliases(ms, p); got != nil {
		t.Fatal("representative feed not first", got)
	}
	p.seqM = []uint32{0, 1, 0, 1}
	p.seqR = []int32{0, 1, 2, 3}
	p.reads = []uint32{0, 0, 1, 1}
	if got := wholeHashAliases(ms, p); got != nil {
		t.Fatal("distinct physical reads not shared", got)
	}
	p.seqR = []int32{0, 0, 1, 1}
	p.reads = []uint32{0, 1}
	ms[1].want[0] = 1
	if got := wholeHashAliases(ms, p); got != nil {
		t.Fatal("different expected tuples", got)
	}
	ms[1].want[0] = 0
	ms[1].refs = []uint32{0, 2}
	if got := wholeHashAliases(ms, p); got != nil {
		t.Fatal("different ordered logical references", got)
	}
}
