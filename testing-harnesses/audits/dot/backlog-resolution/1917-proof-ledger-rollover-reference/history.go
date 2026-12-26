package main

import (
	"cmp"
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

func (r *replicaRecord) about(dst *CaptureHistory) {
	if r.Replica != dst.StoreID {
		r.Proofs = nil
	}
	r.Replica = dst.StoreID
	r.Proofs = slices.DeleteFunc(r.Proofs, func(p ReplicaProof) bool {
		g := dst.at(p.Generation)
		return g == nil || g.Commitment != p.Commitment
	})
}
