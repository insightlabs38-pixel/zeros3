package main

import (
	"cmp"
	"slices"
	"time"
)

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

// replicaRecord is the file of a client that keeps a replica.
type replicaRecord struct {
	Format  string         `json:"format"`
	Version int            `json:"version"`
	Series  string         `json:"series"`
	Source  string         `json:"source_store,omitempty"` // the last one an update came from
	Replica string         `json:"replica_store"`          // the proofs are about this store
	Proofs  []ReplicaProof `json:"proofs"`                 // oldest first; one per capture
}

func (r *replicaRecord) add(p *ReplicaProof) {
	if p.OldestRead = p.At; p.Since > 0 {
		p.OldestRead = time.Time{}
		if i := slices.IndexFunc(r.Proofs, func(x ReplicaProof) bool { return x.Generation == p.Since }); i >= 0 {
			p.OldestRead = r.Proofs[i].OldestRead
		}
	}
	r.Proofs = slices.DeleteFunc(r.Proofs, func(x ReplicaProof) bool { return x.Generation == p.Generation })
	r.Proofs = append(r.Proofs, *p)
	slices.SortStableFunc(r.Proofs, func(a, b ReplicaProof) int { return cmp.Compare(a.Generation, b.Generation) })
}
