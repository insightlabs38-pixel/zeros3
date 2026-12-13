package main

import (
	"os"
	"slices"
	"testing"
)

func pairedWidths() []struct {
	name string
	fn   func([]bundleChunkDesc) ([]bundleChunkDesc, error)
} {
	return []struct {
		name string
		fn   func([]bundleChunkDesc) ([]bundleChunkDesc, error)
	}{
		{"w8", width8}, {"w10", width10}, {"w12", width12},
	}
}

func TestLR797AuthenticWidthHoldouts(t *testing.T) {
	for _, env := range []string{"MA2694_CURL", "MA2694_CMAKE", "MA2688_CMAKE"} {
		rows := ma2694Archive(t, env, 8192)
		want, e := plannedStock(rows)
		if e != nil {
			t.Fatal(e)
		}
		for _, v := range pairedWidths() {
			x, e := v.fn(slices.Clone(rows))
			if e != nil || !slices.Equal(x, want) {
				t.Fatal(env, v.name, e)
			}
		}
		t.Logf("LR797 %s exact occurrences=%d unique=%d", env, len(rows), len(want))
	}
}

func BenchmarkLR797AuthenticWidth(b *testing.B) {
	lane := os.Getenv("LR797_LANE")
	if lane == "" {
		b.Fatal("select an authentic archive")
	}
	rows := ma2694Archive(b, lane, 8192)
	for _, v := range pairedWidths() {
		b.Run(v.name, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				x, e := v.fn(slices.Clone(rows))
				if e != nil {
					b.Fatal(e)
				}
				ma2686Sink = x
			}
		})
	}
}
