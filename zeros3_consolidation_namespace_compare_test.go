package main

import (
	"strings"
	"testing"
)

func TestConsolidationNamespaceCompareBytes(t *testing.T) {
	cases := []string{"", "a", "b", "ba", "b\x00", "b\xfe", "b\xff", "雪", "😀", "é", "e\u0301"}
	for _, k := range []int{8, 31, 32, 63, 64, 127, 128, 512, 1024, 2048} {
		a := strings.Repeat("x", k)
		cases = append(cases, a, a+"\xff", a+"Y", a[:len(a)-1]+"z")
	}
	for _, a := range cases {
		for _, b := range cases {
			if got, want := nsCmpBS([]byte(a), b), strings.Compare(a, b); got != want {
				t.Fatalf("comparison of %q and %q = %d, want %d", a, b, got, want)
			}
		}
	}
}
