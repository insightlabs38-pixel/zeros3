package main

import (
	"bytes"
	"testing"
)

func TestLR23Trace(t *testing.T) {
	for _, a := range ma33Archives(t) {
		if a.name != "nginx" && a.name != "lua" && a.name != "multi" && a.name != "curl" {
			continue
		}
		for _, p := range []uint8{0, 7} {
			t.Run(a.name, func(t *testing.T) {
				lr23ObsTotal, lr23ObsExact, lr23ObsMatched8, lr23ObsBack = 0, 0, 0, 0
				clear(lr23ObsByLen[:])
				h, e := gzipHeaderLen(a.gz)
				if e != nil {
					t.Fatal(e)
				}
				sink := &ma33CountSink{}
				if _, _, e := repIREncodeStream(bytes.NewReader(a.gz[h:]), repIRStreamConfig{Workers: 1, Profile: p}, sink); e != nil {
					t.Fatal(e)
				}
				var lt8, ge32, atCap int64
				for i, n := range lr23ObsByLen {
					if i < 8 {
						lt8 += n
					}
					if i >= 32 {
						ge32 += n
					}
					if i == 258 {
						atCap = n
					}
				}
				t.Logf("LR23OBS family=%s profile=%d total=%d lt8=%d ge32=%d cap=%d exact=%d prefix8=%d backwards=%d",
					a.name, p, lr23ObsTotal, lt8, ge32, atCap, lr23ObsExact, lr23ObsMatched8, lr23ObsBack)
			})
		}
	}
}
