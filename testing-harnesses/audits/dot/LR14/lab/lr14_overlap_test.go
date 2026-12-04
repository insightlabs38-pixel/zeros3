package main

import (
	"errors"
	"sort"
)

type lr14Reply struct {
	left, right []byte
	err         error
}
type lr14Waves struct {
	steps, queued, spent, limit, fixed, perWave int
	ids                                         []int
	paired                                      lr14Reply
	level                                       int
}

func (st *lr14Waves) branches(d, s *projectionPeer, level int, ids []int, width int, request []byte) ([]byte, []byte, error) {
	block := namespaceProjectionWidth * width
	if st.ids != nil && st.level == level {
		var l, r []byte
		saved := st.paired
		old := st.ids
		st.ids = nil
		if saved.err != nil {
			return nil, nil, saved.err
		}
		if len(saved.left) != len(old)*block || len(saved.right) != len(old)*block {
			return nil, nil, errProjectionProof
		}
		if len(old) == len(ids) {
			return saved.left, saved.right, nil
		}
		l, r = make([]byte, 0, len(ids)*block), make([]byte, 0, len(ids)*block)
		for _, id := range ids {
			i := sort.SearchInts(old, id)
			if i == len(old) || old[i] != id {
				return nil, nil, errProjectionProof
			}
			l = append(l, saved.left[i*block:(i+1)*block]...)
			r = append(r, saved.right[i*block:(i+1)*block]...)
		}
		return l, r, nil
	}
	st.steps++
	// Each prefetch predicts no more than the full set of children of the
	// named current frontier. The conservative quote charges all its bytes.
	if level+1 < namespaceProjectionDepth && len(ids) <= 8 && st.limit > st.spent {
		expanded := make([]int, 0, len(ids)*namespaceProjectionWidth)
		for _, id := range ids {
			for off := 0; off < namespaceProjectionWidth; off++ {
				expanded = append(expanded, id*namespaceProjectionWidth+off)
			}
		}
		speculative := projectionAppendIDs([]byte{byte(level + 1), byte(width)}, expanded)
		quote := 2*len(speculative) + 2*len(expanded)*block + st.fixed
		if quote <= st.perWave && st.spent+quote <= st.limit {
			ch := make(chan lr14Reply, 1)
			go func() {
				l, r, e := projectionPair(d, s, projectionBranchesRequest, speculative, speculative)
				ch <- lr14Reply{l, r, e}
			}()
			l, r, e := projectionPair(d, s, projectionBranchesRequest, request, request)
			st.ids, st.paired, st.level = expanded, <-ch, level+1
			st.spent += quote
			st.queued++
			return l, r, e
		}
	}
	return projectionPair(d, s, projectionBranchesRequest, request, request)
}
func lr14CompareOverlap(d, s *projectionPeer, mirror bool, st *lr14Waves) (projectionPlan, error) {
	st.steps++
	if err := projectionOpenPair(d, s); err != nil {
		return projectionPlan{}, err
	}
	if mirror && !d.mirror {
		return projectionPlan{}, errors.New("peer does not support mirror")
	}
	if !s.bucketExists {
		return projectionPlan{}, errNoSuchBucket
	}
	if d.root == s.root {
		return projectionPlan{rounds: 1}, nil
	}
	p, e := lr14OverlapTraverse(d, s, mirror, false, st)
	if errors.Is(e, errProjectionProof) {
		st.ids = nil
		p, e = lr14OverlapTraverse(d, s, mirror, true, st)
	}
	return p, e
}
