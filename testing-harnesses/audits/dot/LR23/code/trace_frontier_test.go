package main

import (
	"bytes"
	"testing"
)

// Test-only cost attribution, no dwell-time benchmark or patch selection.
func TestLR23FrontierTrace(t *testing.T) {
	for _, a := range ma33Archives(t) {
		if a.name != "lua" && a.name != "nginx" && a.name != "curl" {
			continue
		}
		for _, p := range []uint8{0, 7} {
			t.Run(a.name, func(t *testing.T) {
				lr23ObsFrontier, lr23ObsTotal, lr23ObsExact, lr23ObsExactShort = 0, 0, 0, 0
				clear(lr23ObsByLen[:])
				h, e := gzipHeaderLen(a.gz)
				if e != nil {
					t.Fatal(e)
				}
				sink := &ma33CountSink{}
				if _, _, e := repIREncodeStream(bytes.NewReader(a.gz[h:]), repIRStreamConfig{Workers: 1, Profile: p}, sink); e != nil {
					t.Fatal(e)
				}
				var firstLt4, firstLt8 int64
				for i, n := range lr23ObsByLen {
					if i < 4 {
						firstLt4 += n
					}
					if i < 8 {
						firstLt8 += n
					}
				}
				t.Logf("LR23COMPARES family=%s profile=%d frontierRejects=%d exactQueries=%d before4=%d before8=%d cacheExact=%d cacheExactShort=%d", a.name, p, lr23ObsFrontier, lr23ObsTotal, firstLt4, firstLt8, lr23ObsExact, lr23ObsExactShort)
			})
		}
	}
}
