package main

import (
	"crypto/sha256"
	"encoding/hex"
	"slices"
	"sort"
	"sync"
)

func (m *authMigrator) stockBestDelta1921(o *authObj, target []byte, sk []uint64, srcs []xdSrc, idxs []int) *authCand {
	pol := m.pol
	prm := dwDcoreDefaultParams()
	type try struct {
		ops []dwDcoreOp
		sel []int // srcs used, in the program's base numbering
		est dwDcoreEstimate
	}
	tries := make([]try, len(srcs), len(srcs)+pol.MaxBases-1)
	xs := make([]*dwDcoreIndex, len(srcs))
	sem := make(chan struct{}, max(1, pol.workers()))
	var wg sync.WaitGroup
	for k := range srcs {
		wg.Add(1)
		sem <- struct{}{}
		go func() {
			defer func() { <-sem; wg.Done() }()
			x, err := m.idx.get(srcs[k].sha, srcs[k].data, prm)
			if err != nil {
				return
			}
			xs[k] = x
			ops := x.Match(target)
			tries[k] = try{ops: ops, sel: []int{k}, est: dwDcoreEstimateProgram(ops, dwDcoreEstimateOpts{})}
		}()
	}
	wg.Wait()
	order := make([]int, 0, len(srcs))
	for k := range srcs {
		if tries[k].ops != nil {
			order = append(order, k)
		}
	}
	sort.SliceStable(order, func(a, b int) bool { return tries[order[a]].est.Est < tries[order[b]].est.Est })
	if len(order) > 1 && pol.MaxBases >= 2 {
		ops, sel := tries[order[0]].ops, []int{order[0]}
		lit := tries[order[0]].est.Stats.LitBytes
		for _, k := range order[1:] {
			if len(sel) >= pol.MaxBases {
				break
			}
			if r, saved := authRefine(ops, xs[k], len(sel)); saved > 0 && saved*50 >= lit {
				ops, sel, lit = r, append(sel, k), lit-saved
				tries = append(tries, try{ops: ops, sel: slices.Clone(sel)})
			}
		}
		for k := len(srcs); k < len(tries); k++ {
			order = append(order, k)
		}
	}
	comp := newCompressor(!pol.PriceCurrentStorage)
	var best *authCand
	var bestSrcs []xdSrc
	for _, k := range order {
		if m.ctx.Err() != nil {
			return nil
		}
		ss := make([]xdSrc, len(tries[k].sel))
		for n, j := range tries[k].sel {
			ss[n] = srcs[j]
		}
		blob, refs, err := xdEncodeOpsPol(ss, xdFromDw(tries[k].ops), target, o.sha, pol.xdOpts())
		if err != nil || len(refs) == 0 || len(refs) > pol.MaxBases {
			continue
		}
		depth := 0
		var bj []int
		for _, r := range refs {
			for n, s2 := range srcs {
				if s2.sha == r.SHA {
					depth = max(depth, m.depth[idxs[n]]+1)
					bj = append(bj, idxs[n])
				}
			}
		}
		if depth > pol.MaxDepth {
			continue
		}
		rec := &authRecord{SHA: o.sha, Size: o.man.TotalLength, Gen: 1, Form: authFormDelta, Depth: byte(depth), Sketch: sk, Bases: refs}
		start := 0
		for _, end := range authPieceEnds(blob) {
			rec.Pieces = append(rec.Pieces, authPiece{sha256.Sum256(blob[start:end]), int64(end - start)})
			start = end
		}
		added, err := m.deltaAddedBytes(o, rec, blob, bj, comp)
		if err != nil {
			continue
		}
		if best == nil || added < best.added {
			best = &authCand{rec: rec, blob: blob, added: added, pins: bj, plan: AuthPlan{Form: "delta", Depth: depth}}
			bestSrcs = ss
			for _, r := range refs {
				best.plan.Bases = append(best.plan.Bases, hex.EncodeToString(r.SHA[:6]))
			}
		}
	}
	// The winner is chosen by its DEFLATE-framed price; it publishes with LZRC frames where smaller.
	if best != nil {
		if blob := pol.xdPublish(best.blob, bestSrcs, 0, 0); len(blob) < len(best.blob) {
			rec := *best.rec
			rec.Pieces = nil
			start := 0
			for _, end := range authPieceEnds(blob) {
				rec.Pieces = append(rec.Pieces, authPiece{sha256.Sum256(blob[start:end]), int64(end - start)})
				start = end
			}
			if added, err := m.deltaAddedBytes(o, &rec, blob, best.pins, comp); err == nil {
				best.rec, best.blob, best.added = &rec, blob, added
			}
		}
	}
	return best
}
