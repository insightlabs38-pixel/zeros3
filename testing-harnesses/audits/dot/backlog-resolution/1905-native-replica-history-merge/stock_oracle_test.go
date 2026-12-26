package main

import (
	"cmp"
	"fmt"
)

func stockReplica1905(src, dst *CaptureHistory) ReplicaStatus {
	st := ReplicaStatus{Series: src.Series, Name: cmp.Or(src.Name, dst.Name), State: "current", Source: src.side(), Replica: dst.side(),
		Missing: []uint64{}, Retained: []uint64{}, Skipped: []uint64{}}
	last := dst.head()
	for _, g := range dst.Generations {
		if x := src.at(g.Generation); x == nil {
			st.Retained = append(st.Retained, g.Generation)
		} else if x.Commitment != g.Commitment && st.State != "diverged" {
			st.State, st.Detail = "diverged", fmt.Sprintf("capture %d is another one at the replica (%.12s, at the source %.12s)", g.Generation, g.Commitment, x.Commitment)
		}
	}
	for _, g := range src.Generations {
		if g.Generation > last.Generation {
			st.Missing = append(st.Missing, g.Generation)
		} else if dst.at(g.Generation) == nil {
			st.Skipped = append(st.Skipped, g.Generation)
		}
	}
	if len(src.Generations) > 0 && len(dst.Generations) > 0 {
		st.LagSeconds = max(0, src.head().Captured.Sub(last.Captured).Seconds())
	}
	switch {
	case st.State == "diverged":
	case last.Generation > src.head().Generation:
		st.State, st.Detail = "ahead", fmt.Sprintf("the replica has capture %d, the source's newest is %d", last.Generation, src.head().Generation)
	case len(dst.Generations) == 0:
		st.State = "absent"
	case len(st.Missing) > 0:
		st.State = "behind"
	}
	return st
}
