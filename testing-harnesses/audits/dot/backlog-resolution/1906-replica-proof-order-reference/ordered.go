package main

import (
	"cmp"
	"slices"
	"time"
)

type orderedProofs struct {
	replicaRecord
	ordered bool
}

func orderedProofAdd(r *orderedProofs, p *ReplicaProof) {
	if !r.ordered {
		r.replicaRecord.add(p)
		r.ordered = true
		return
	}
	find := func(g uint64) int {
		i, _ := slices.BinarySearchFunc(r.Proofs, g, func(x ReplicaProof, g uint64) int { return cmp.Compare(x.Generation, g) })
		return i
	}
	if p.OldestRead = p.At; p.Since > 0 {
		p.OldestRead = time.Time{}
		i := find(p.Since)
		if i < len(r.Proofs) && r.Proofs[i].Generation == p.Since {
			p.OldestRead = r.Proofs[i].OldestRead
		}
	}
	i := find(p.Generation)
	j := i
	for j < len(r.Proofs) && r.Proofs[j].Generation == p.Generation {
		j++
	}
	v := *p
	if j > i {
		r.Proofs[i] = v
		r.Proofs = slices.Delete(r.Proofs, i+1, j)
	} else {
		r.Proofs = slices.Insert(r.Proofs, i, v)
	}
}
