package main

import (
	"cmp"
	"fmt"
	"slices"
	"time"
)

type CaptureHistory struct {
	StoreID     string              `json:"store_id"`
	Series      string              `json:"series"`
	Name        string              `json:"name,omitempty"`
	Generations []CaptureGeneration `json:"generations"`
}

type CaptureGeneration struct {
	Generation uint64    `json:"generation"`
	Commitment string    `json:"commitment"`
	Captured   time.Time `json:"captured"`
}

func (h *CaptureHistory) at(gen uint64) *CaptureGeneration {
	if i, ok := slices.BinarySearchFunc(h.Generations, gen, func(g CaptureGeneration, n uint64) int { return cmp.Compare(g.Generation, n) }); ok {
		return &h.Generations[i]
	}
	return nil
}

func (h *CaptureHistory) head() *CaptureGeneration {
	if n := len(h.Generations); n > 0 {
		return &h.Generations[n-1]
	}
	return &CaptureGeneration{}
}

// ReplicaStatus compares a series at its source with its replica.
type ReplicaStatus struct {
	Series string `json:"series"`
	Name   string `json:"name,omitempty"`
	// State: absent (the replica has nothing), current, behind, incomplete (it has the newest record, but not all members),
	// ahead (the replica has captures newer than the source's last: the source lost some), or diverged.
	State      string        `json:"state"`
	Detail     string        `json:"detail,omitempty"`
	Source     ReplicaSide   `json:"source"`
	Replica    ReplicaSide   `json:"replica"`
	Missing    []uint64      `json:"missing"`          // to be sent
	Retained   []uint64      `json:"only_at_replica"`  // pruned at the source, or never there
	Skipped    []uint64      `json:"cannot_be_sent"`   // older than the replica's newest
	LagSeconds float64       `json:"lag_seconds"`      // between the instants of the two newest captures
	Proven     *ReplicaProof `json:"proven,omitempty"` // the newest proof in the record file that still applies
}

type ReplicaSide struct {
	StoreID    string `json:"store_id"`
	Captures   int    `json:"captures"`
	Oldest     uint64 `json:"oldest,omitempty"`
	Newest     uint64 `json:"newest,omitempty"`
	Commitment string `json:"commitment,omitempty"`
}

func (h *CaptureHistory) side() ReplicaSide {
	out := ReplicaSide{StoreID: h.StoreID, Captures: len(h.Generations), Newest: h.head().Generation, Commitment: h.head().Commitment}
	if len(h.Generations) > 0 {
		out.Oldest = h.Generations[0].Generation
	}
	return out
}

// compareReplica says how the replica's history lies to the source's.
func compareReplica(src, dst *CaptureHistory) ReplicaStatus {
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

// ReplicaProof is a check of one capture at the replica that found everything readable and right.
type ReplicaProof struct {
	Generation uint64    `json:"generation"`
	Commitment string    `json:"commitment"`
	At         time.Time `json:"at"`
	Since      uint64    `json:"since,omitempty"` // 0: everything was read; else what this older capture does not have
	// OldestRead is when the oldest of the reads that this proof stands on ended: its own, and by way of Since those of
	// earlier proofs. Absent: Since had no proof.
	OldestRead time.Time `json:"oldest_read,omitzero"`
	Chunks     int64     `json:"chunks"`
	Bytes      int64     `json:"bytes"`
}
