package main

import (
	"cmp"
	"fmt"
)

func strictReplica(h []CaptureGeneration) bool {
	for i := 1; i < len(h); i++ {
		if h[i-1].Generation >= h[i].Generation {
			return false
		}
	}
	return true
}
func linearReplica(src, dst *CaptureHistory) ReplicaStatus {
	if len(src.Generations) < 128 || len(dst.Generations) < 128 || !strictReplica(src.Generations) || !strictReplica(dst.Generations) {
		return compareReplica(src, dst)
	}
	st := ReplicaStatus{Series: src.Series, Name: cmp.Or(src.Name, dst.Name), State: "current", Source: src.side(), Replica: dst.side(), Missing: []uint64{}, Retained: []uint64{}, Skipped: []uint64{}}
	last := dst.head()
	i, j := 0, 0
	for i < len(src.Generations) && j < len(dst.Generations) {
		a, b := src.Generations[i], dst.Generations[j]
		if a.Generation < b.Generation {
			st.Skipped = append(st.Skipped, a.Generation)
			i++
		} else if a.Generation > b.Generation {
			st.Retained = append(st.Retained, b.Generation)
			j++
		} else {
			if a.Commitment != b.Commitment && st.State != "diverged" {
				st.State, st.Detail = "diverged", fmt.Sprintf("capture %d is another one at the replica (%.12s, at the source %.12s)", b.Generation, b.Commitment, a.Commitment)
			}
			i++
			j++
		}
	}
	for ; j < len(dst.Generations); j++ {
		st.Retained = append(st.Retained, dst.Generations[j].Generation)
	}
	for ; i < len(src.Generations); i++ {
		g := src.Generations[i]
		if g.Generation > last.Generation {
			st.Missing = append(st.Missing, g.Generation)
		} else {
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
