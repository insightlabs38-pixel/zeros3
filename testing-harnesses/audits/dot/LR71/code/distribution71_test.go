package main

import (
	"bytes"
	"fmt"
	"os"
	"sort"
	"testing"
)

type band71 struct{ rvaDelta, startGap, gapLen, zero, cc int64 }

func TestLR71Distribution(t *testing.T) {
	paths := sourceFlags71(t)
	fmt.Println("BANDS\tfile\trows\tliteral_mode\trva_delta\tphysical_gap\tbytes_seen\tzero_bytes\tcc_bytes\tcount")
	for _, x := range loadFlags71(t) {
		b, e := os.ReadFile(paths[x.Name])
		if e != nil {
			t.Fatal(x.Name, e)
		}
		by := map[band71]int{}
		prevEnd := int64(-1)
		for _, m := range x.Methods {
			if m.Code>>1 >= 2 {
				d := band71{rvaDelta: int64(m.Actual) - int64(m.Pred), startGap: m.BodyStart - prevEnd}
				if prevEnd >= 0 && m.BodyStart >= prevEnd && m.BodyStart <= int64(len(b)) {
					z := b[prevEnd:min(m.BodyStart, prevEnd+24)]
					d.gapLen = int64(len(z))
					d.zero = int64(bytes.Count(z, []byte{0}))
					d.cc = int64(bytes.Count(z, []byte{0xcc}))
				}
				by[d]++
			}
			if m.Resolved {
				prevEnd = m.BodyEnd
			}
		}
		var ks []band71
		for k := range by {
			ks = append(ks, k)
		}
		sort.Slice(ks, func(i, j int) bool {
			a, b := ks[i], ks[j]
			if by[a] != by[b] {
				return by[a] > by[b]
			}
			if a.rvaDelta != b.rvaDelta {
				return a.rvaDelta < b.rvaDelta
			}
			if a.startGap != b.startGap {
				return a.startGap < b.startGap
			}
			if a.gapLen != b.gapLen {
				return a.gapLen < b.gapLen
			}
			if a.zero != b.zero {
				return a.zero < b.zero
			}
			return a.cc < b.cc
		})
		for _, k := range ks {
			fmt.Printf("BANDS\t%s\t%d\tstock\t%d\t%d\t%d\t%d\t%d\t%d\n", x.Name, len(x.Methods), k.rvaDelta, k.startGap, k.gapLen, k.zero, k.cc, by[k])
		}
	}
}
