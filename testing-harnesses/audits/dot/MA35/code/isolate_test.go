//go:build linux

package main

import (
	"slices"
	"testing"
)

func TestMA35IsolateDenseDispatch(t *testing.T) {
	methods := []struct {
		name string
		fn   func(*packState, *liveSet) []packUsage
	}{
		{"base", ma35Reference}, {"inline", ma35Sparse}, {"outline", ma35Outline}, {"dispatch", ma35Dispatch},
	}
	for _, shape := range []ma35Shape{{levels: 1, digests: 131072}, {levels: 1, digests: 131072, retire: true, copies: true}, {levels: 4, digests: 131072, retire: true, copies: true}} {
		st, sums := ma35Fixture(shape)
		for _, stride := range []int{1, 8, 32, 256} {
			for _, man := range []int{0, 7} {
				l := ma35Live(sums, stride, man)
				want := ma35Reference(st, l)
				for _, m := range methods {
					if !slices.Equal(m.fn(st, l), want) {
						t.Fatal("dispatch accounting changed", m.name)
					}
				}
				for rep := 0; rep < 4; rep++ {
					var time [4]int64
					loops := 7
					for j := 0; j < loops; j++ {
						for k := range methods {
							i := (k + j + rep) % len(methods)
							b := ma35CPU(t)
							ma35UsageSink = methods[i].fn(st, l)
							time[i] += ma35CPU(t) - b
						}
					}
					for i, m := range methods {
						t.Logf("MA35ISO levels=%d retired=%t stride=%d man=%d rep=%d lane=%s iters=%d cpuUS=%d", shape.levels, shape.retire, stride, man, rep, m.name, loops, time[i])
					}
				}
			}
		}
	}
}
