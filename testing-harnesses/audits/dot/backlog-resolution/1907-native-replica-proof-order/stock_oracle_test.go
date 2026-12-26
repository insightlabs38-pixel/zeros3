package main

import (
	"cmp"
	"slices"
	"time"
)

func stockProofAdd1907(r *replicaRecord, p *ReplicaProof) {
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
