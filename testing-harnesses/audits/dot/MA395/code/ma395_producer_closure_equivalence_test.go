package main

import (
	"maps"
	"os"
	"slices"
	"testing"
)

func TestMA395ProducerClosureEquivalence(t *testing.T) {
	file := os.Getenv("MA395_PRIOR_SOURCE")
	if file == "" {
		t.Skip("set exact prior standalone file")
	}
	before, e := os.ReadFile(file)
	if e != nil {
		t.Fatal(e)
	}
	after, e := os.ReadFile("zeros3.go")
	if e != nil {
		t.Fatal(e)
	}
	a, _, e := df45ProducerSums(before)
	if e != nil {
		t.Fatal("prior closure", e)
	}
	b, _, e := df45ProducerSums(after)
	if e != nil {
		t.Fatal("edited closure", e)
	}
	for _, id := range slices.Sorted(maps.Keys(a)) {
		t.Logf("MA395 %c same=%t shipped_matches_baseline=%t shipped_matches_edited=%t", id, a[id] == b[id], rgProducerSums[id] == a[id], rgProducerSums[id] == b[id])
	}
	if !maps.Equal(a, b) {
		t.Fatalf("producer identities changed: baseline %v candidate %v", a, b)
	}
}
