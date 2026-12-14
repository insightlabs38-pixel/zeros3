package main

import "testing"

func TestMA3015Threshold(t *testing.T) {
	for _, v := range []struct {
		e, r int
		want bool
	}{{0, 0, false}, {0, 1, true}, {1, 7, false}, {1, 8, true}, {1024, 8192, true}, {1025, 8192, false}} {
		if deltaOmitUnusedShared(v.e, v.r) != v.want {
			t.Fatal(v)
		}
	}
	t.Log("MA3015 threshold controls exact=6")
}
