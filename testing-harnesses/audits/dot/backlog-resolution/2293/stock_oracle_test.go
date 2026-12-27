package main

import "fmt"

func (p *repIRpredictor) stockEncode2293(runs []repIRRun, start, plainLen int, cost *[repIRNumCats]float64) ([]byte, error) {
	w, m := p.newState(start, plainLen)
	defer w.release()
	e := repIRnewEncoder()
	io := &repIRrcio{enc: e, cost: cost}
	pos, lits := start, 0
	for _, r := range runs {
		for i := uint32(0); i < r.Lits; i++ {
			if _, n, err := p.token(io, m, w, pos, lits, repDFLiteral(0)); err != nil {
				return nil, err
			} else {
				pos += n
			}
			lits++
			p.Stats.Tokens++
		}
		if r.M != 0 {
			tok, n, err := p.token(io, m, w, pos, lits, r.M)
			if err == nil {
				p.Stats.IdxHist[min(p.lastIdx, 7)]++
			}
			if err != nil {
				return nil, err
			}
			if tok != r.M {
				return nil, fmt.Errorf("predictor changed a token (%#x -> %#x)", uint32(r.M), uint32(tok))
			}
			pos += n
			lits = 0
			p.Stats.Tokens++
			p.Stats.Matches++
		}
	}
	p.Stats.Work += w.work
	return append([]byte{byte(repIRPred) | p.prof.ID<<4}, e.finish()...), nil
}
