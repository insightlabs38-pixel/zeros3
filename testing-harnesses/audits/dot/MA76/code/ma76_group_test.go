// This differential needs the window-major candidate.
package main

import (
	"fmt"
	"testing"
)

func TestMA76WindowMajorScores(t *testing.T) {
	for _, cohort := range []string{"pythia", "smol"} {
		for _, win := range []int64{777, 8192, 32768} {
			f := ma76Floats(t, cohort, 5, true)
			want := make([]float64, len(f.cands)+1)
			o := ncNumcoreEncOpts{Window: win, Exhaustive: true}
			e := f.open(o)
			td := &f.lay.T[0]
			for j := range want {
				var ref *ncNumcoreRef
				var src ncNumcoreSource
				if j != 0 {
					c := f.cands[j-1]
					ref = &ncNumcoreRef{Slot: uint8(c.Slot), TIdx: uint32(c.TIdx), Perm: c.Perm}
					src = e.bases[c.Slot].Src
				}
				v, err := e.fullCost(td, ref, src)
				if err != nil {
					t.Fatal(err)
				}
				want[j] = v
			}
			e2 := f.open(o)
			lanes := make([]ncNumcore_fullLane, len(want))
			lanes[0] = e2.fullLane(td, nil, nil)
			for j, c := range f.cands {
				r := &ncNumcoreRef{Slot: uint8(c.Slot), TIdx: uint32(c.TIdx), Perm: c.Perm}
				lanes[j+1] = e2.fullLane(td, r, e2.bases[c.Slot].Src)
			}
			if err := e2.fullCosts(lanes); err != nil {
				t.Fatal(err)
			}
			for j, v := range want {
				if v != lanes[j].cost {
					t.Fatalf("%s win=%d candidate=%d: cost %g != %g", cohort, win, j, lanes[j].cost, v)
				}
			}
			if e.st.FullEvals != e2.st.FullEvals {
				t.Fatal("full count differs")
			}
			fmt.Printf("cohort=%s win=%d exact_costs=%v\n", cohort, win, want)
		}
	}
}
