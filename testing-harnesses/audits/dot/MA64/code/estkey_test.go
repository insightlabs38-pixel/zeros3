package main

import (
	"crypto/sha256"
	"fmt"
	"testing"
)

func TestMA64EstimateKey(t *testing.T) {
	g := ma64Graph(1000)
	var h = sha256.New()
	for _, n := range []int{0, 1, 2, 4, 5, 32, 133, 777} {
		a := make([]int32, n)
		for i := range a {
			a[i] = int32((i*353 + 661) % len(g.nodes))
		}
		var b []byte
		for _, v := range a {
			b = append(b, rgSizeKey(g.nodes[v].sha, g.nodes[v].size)...)
		}
		got := g.estKey(a)
		if got != string(b) {
			t.Fatal("different persisted base-list key", n)
		}
		h.Write([]byte(got))
	}
	t.Logf("MA64ESTKEY exact=%x", h.Sum(nil))
}

var ma64String string

func BenchmarkMA64EstimateKey(b *testing.B) {
	g := ma64Graph(40)
	for _, n := range []int{0, 1, 2, 4, 8, 32} {
		a := make([]int32, n)
		for i := range a {
			a[i] = int32(i)
		}
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				ma64String = g.estKey(a)
			}
		})
	}
}
