package main

import (
	"reflect"
	"testing"
)

func TestMA1742AuthorityMarkMatchesObserved(t *testing.T) {
	g1CDCSpecific(t, "cdcbaseline")
	l := b5Family(t)
	defer l.close()
	s := l.s
	same := func(x, y *digestTable) bool {
		if x == nil || y == nil {
			return x == y
		}
		if x.len() != y.len() {
			return false
		}
		for i, key := range x.keys {
			j := y.find(key)
			if j < 0 || x.lens[i] != y.lens[j] {
				return false
			}
		}
		return true
	}
	for i := range 4 {
		deep := i%2 != 0
		var observed int
		before, e := s.reachabilityScanOpts(reachOpts{deep: deep, dependencies: true, obs: func(_ rootScope, _, _ string, _ []chunkRef) { observed++ }})
		mustOK(t, e)
		after, e := s.reachabilityScanOpts(reachOpts{deep: deep, dependencies: true})
		mustOK(t, e)
		if !after.OK() || observed == 0 || after.AuthPins < 1 || after.AuthDeltas < 2 {
			t.Fatalf("closure or observer control not exercised: %+v", after)
		}
		if !same(before.tbl, after.tbl) || !same(before.manTbl, after.manTbl) || !same(before.directChunks, after.directChunks) {
			t.Fatal("transitive/direct/manifest digest tables differ")
		}
		before.tbl, before.manTbl, before.directChunks = nil, nil, nil
		after.tbl, after.manTbl, after.directChunks = nil, nil, nil
		if !reflect.DeepEqual(before, after) {
			t.Fatal("full reachability summaries differ")
		}
	}
}
