package main

import (
	"bytes"
	"fmt"
	"sort"
)

func stockMixedRange2244(skel []byte, ix *repIRRangeIndex, step int, unit func(i int) ([]byte, error),
	plainAt func(from, to int64) ([]byte, error), a, b int64) ([]byte, repIRRangeNeeds, error) {
	var need repIRRangeNeeds
	need.SkeletonBytes = len(skel)
	sk, err := repIRParseSkeleton(skel, 1<<40)
	if err != nil {
		return nil, need, err
	}
	if sk.Codec != repIRPred {
		return nil, need, repIRcorrupt("range materialization supports the predictive codec only")
	}
	if a < 0 || b < a || b > int64(sk.StreamLen) {
		return nil, need, fmt.Errorf("range [%d,%d) outside the %d byte stream", a, b, sk.StreamLen)
	}
	if out, ok, err := repIRStoredOnlyRange(sk, ix, plainAt, a, b, &need); ok {
		return out, need, err
	}

	nu := len(sk.Units)
	startPos := make([]int64, nu) // plaintext offset of each unit
	tokStart := make([]int, nu)   // global token index of each unit's first token
	storedPos := map[int]int64{}  // plaintext offset of each stored block
	blockTok := make([]int, len(sk.Blocks)+1)
	{
		for i := range sk.Blocks {
			blockTok[i+1] = blockTok[i] + sk.Blocks[i].NTokens
		}
		var acc int64
		next := 0 // next block to examine for stored placement
		ti := 0
		place := func(limit int) {
			for next < len(sk.Blocks) && blockTok[next] <= limit {
				if sk.Blocks[next].Kind == repDFStored {
					storedPos[next] = acc
					acc += int64(sk.Blocks[next].StoredLen)
				}
				next++
			}
		}
		for k, u := range sk.Units {
			place(ti)
			startPos[k], tokStart[k] = acc, ti
			acc += int64(u.PlainLen)
			ti += u.NTokens
		}
		place(1 << 60)
	}
	// starting unit: the last indexed unit whose first byte lies before a
	u0 := -1
	if a > 0 {
		if j := sort.Search(len(ix.UnitBits), func(i int) bool { return ix.UnitBits[i]/8 >= a }) - 1; j >= 0 {
			u0 = j * step
		}
	}
	var startBit int64
	g := 0 // global token index decoding starts at
	if u0 >= 0 {
		startBit, g = ix.UnitBits[u0/step], tokStart[u0]
		need.FirstUnit = u0
	}
	// block containing token g
	bi := 0
	for u0 >= 0 && bi < len(sk.Blocks) && (sk.Blocks[bi].Kind == repDFStored || blockTok[bi+1] <= g) {
		bi++
	}
	if u0 >= 0 && bi == len(sk.Blocks) {
		return nil, need, repIRcorrupt("unit %d starts after the last block", u0)
	}
	bi0 := bi

	// unit token cache (small LRU)
	type cached struct {
		k    int
		toks []repDFToken
	}
	var cache []cached
	var fetched [][2]int64
	tokensOf := func(k int) ([]repDFToken, error) {
		for _, c := range cache {
			if c.k == k {
				return c.toks, nil
			}
		}
		u := sk.Units[k]
		wbase := max(0, startPos[k]-repIRwarmMax)
		pl, err := plainAt(wbase, startPos[k]+int64(u.PlainLen))
		if err != nil {
			return nil, err
		}
		if int64(len(pl)) != startPos[k]+int64(u.PlainLen)-wbase {
			return nil, repIRcorrupt("plaintext fetch returned %d bytes", len(pl))
		}
		fetched = append(fetched, [2]int64{wbase, wbase + int64(len(pl))})
		data, err := unit(k)
		if err != nil {
			return nil, err
		}
		need.UnitBytes += len(data)
		need.UnitsDecoded++
		var carry repIRcarry
		runs, err := repIRnewPredictor(pl, 0).decodeUnitCarry(data, int(startPos[k]-wbase), u.PlainLen, false, &carry, startPos[k])
		carry.release()
		if err != nil {
			return nil, fmt.Errorf("unit %d: %w", k, err)
		}
		toks := make([]repDFToken, 0, u.NTokens)
		pos := int(startPos[k] - wbase)
		for _, r := range runs {
			for j := uint32(0); j < r.Lits; j++ {
				toks = append(toks, repDFLiteral(pl[pos]))
				pos++
			}
			if r.M != 0 {
				toks = append(toks, r.M)
				pos += r.M.Length()
			}
		}
		if len(toks) != u.NTokens {
			return nil, repIRcorrupt("unit %d decodes to %d tokens, index says %d", k, len(toks), u.NTokens)
		}
		cache = append(cache, cached{k, toks})
		if len(cache) > 128 {
			cache = cache[1:]
		}
		return toks, nil
	}
	unitOf := func(tok int) int { return sort.Search(nu, func(i int) bool { return tokStart[i] > tok }) - 1 }
	tokenAt := func(tok int) (repDFToken, error) {
		k := unitOf(tok)
		if k < 0 || k >= nu {
			return 0, repIRcorrupt("token %d has no unit", tok)
		}
		ts, err := tokensOf(k)
		if err != nil {
			return 0, err
		}
		return ts[tok-tokStart[k]], nil
	}

	emitted := map[int]bool{}
	var out bytes.Buffer
	w := repDFNewStreamWriterAt(&out, startBit)
	done := func() bool { return w.BitPos() >= 8*b }
	for ; bi < len(sk.Blocks) && !done(); bi++ {
		m := &sk.Blocks[bi]
		blk := repDFBlock{Final: m.Final, Kind: m.Kind}
		if m.Kind == repDFStored {
			blk.PadBits, blk.PadLen, blk.PlainLen, blk.AutoPad = m.PadBits, m.PadLen, m.StoredLen, m.AutoPad
			from := storedPos[bi]
			data, err := plainAt(from, from+int64(m.StoredLen))
			if err != nil {
				return nil, need, err
			}
			fetched = append(fetched, [2]int64{from, from + int64(len(data))})
			if err := w.Begin(&blk); err != nil {
				return nil, need, err
			}
			if err := w.Stored(&blk, data); err != nil {
				return nil, need, err
			}
			continue
		}
		if m.Kind == repDFDynamic && !m.Pred {
			blk.HLIT, blk.HDIST, blk.HCLEN, blk.CLLens, blk.CLSyms = m.HLIT, m.HDIST, m.HCLEN, m.CLLens, m.CLSyms
			if blk.LitLens, blk.DistLens = repIRExpandLengths(m); blk.LitLens == nil {
				return nil, need, repIRcorrupt("block %d code lengths", bi)
			}
		}
		if m.Pred { // every token of the block is needed before its header is known
			toks := make([]repDFToken, 0, m.NTokens)
			for t := blockTok[bi]; t < blockTok[bi+1]; t++ {
				tk, err := tokenAt(t)
				if err != nil {
					return nil, need, err
				}
				toks = append(toks, tk)
			}
			plainLen := 0
			for _, tk := range toks {
				plainLen += repIRtokenPlain(tk)
			}
			kind, pm, ok := repIRpredictBlock(m.PredBy, toks, plainLen)
			if !ok || kind != repDFDynamic {
				return nil, need, repIRcorrupt("block %d: predicted header is not dynamic", bi)
			}
			blk.HLIT, blk.HDIST, blk.HCLEN, blk.CLLens, blk.CLSyms = pm.HLIT, pm.HDIST, pm.HCLEN, pm.CLLens, pm.CLSyms
			if blk.LitLens, blk.DistLens = repIRExpandLengths(&pm); blk.LitLens == nil {
				return nil, need, repIRcorrupt("block %d: predicted code lengths", bi)
			}
		}
		first := blockTok[bi]
		if u0 >= 0 && bi == bi0 {
			// the range starts inside this block: its header lies before startBit
			first = g
			if err := w.Resume(&blk); err != nil {
				return nil, need, err
			}
		} else if err := w.Begin(&blk); err != nil {
			return nil, need, err
		}
		for t := first; t < blockTok[bi+1]; t++ {
			emitted[unitOf(t)] = true
			tk, err := tokenAt(t)
			if err != nil {
				return nil, need, err
			}
			if err := w.Token(tk); err != nil {
				return nil, need, err
			}
			if done() {
				break
			}
		}
		if done() {
			break
		}
		if err := w.End(); err != nil {
			return nil, need, err
		}
	}
	if bi >= len(sk.Blocks) && !done() {
		if err := w.Finish(sk.TailPadBits, sk.TailPadLen); err != nil {
			return nil, need, err
		}
	}
	if err := w.Drain(); err != nil {
		return nil, need, err
	}
	need.OutBytes = out.Len()
	need.RangeUnits = len(emitted)
	need.HeaderUnits = need.UnitsDecoded - need.RangeUnits
	sort.Slice(fetched, func(i, j int) bool { return fetched[i][0] < fetched[j][0] })
	hi := int64(-1)
	for _, iv := range fetched { // union of the fetched intervals
		if iv[1] <= hi {
			continue
		}
		need.PlainBytes += iv[1] - max(iv[0], hi)
		hi = iv[1]
	}
	base := startBit / 8
	if b > base+int64(out.Len()) {
		return nil, need, repIRcorrupt("range ends at %d but only %d bytes were produced from %d", b, base+int64(out.Len()), base)
	}
	return append([]byte(nil), out.Bytes()[a-base:b-base]...), need, nil
}
