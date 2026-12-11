package main

import (
	"cmp"
	"errors"
	"math/rand/v2"
	"slices"
)

func (r *rawSampler) ma1334RankSaving(u packUsage, limit int64) (float64, error) {
	if u.CompressedRecs > 0 || u.LiveLogicalBytes == 0 {
		return 0, nil
	}
	_, es, err := loadPackFile(r.st.packs[u.idx].path)
	if err != nil {
		return 0, err
	}
	es = slices.DeleteFunc(es, func(e packEntry) bool { return isPackDict(e.codec) || !r.live.has(e.sha) })
	var total int64
	for _, e := range es {
		total += int64(e.logical)
	}
	if total == 0 {
		return 0, nil
	}
	type draw struct {
		at    int64
		order int
	}
	var draws [rawSampleStrata]draw
	rng := rand.New(rand.NewPCG(sealedPackKey(u.tier, u.ID), uint64(total)))
	for seq, k := range rawSampleOrder {
		lo, hi := int64(k)*total/rawSampleStrata, (int64(k)+1)*total/rawSampleStrata
		draws[seq] = draw{lo + rng.Int64N(max(1, hi-lo)), seq}
	}
	slices.SortFunc(draws[:], func(a, b draw) int { return cmp.Compare(a.at, b.at) })
	var idx [rawSampleStrata]int
	var end int64
	j := 0
	for i, e := range es {
		end += int64(e.logical)
		for j < len(draws) && draws[j].at < end {
			idx[draws[j].order] = i
			j++
		}
		if j == len(draws) {
			break
		}
	}
	if j != len(draws) {
		return 0, errors.New("raw sample rank outside live record span")
	}
	got := map[int]float64{}
	var sum float64
	var n int
	var read int64
	for _, i := range idx {
		f, ok := got[i]
		if !ok {
			if read >= rawSamplePackBytes {
				break
			}
			e := es[i]
			if int64(e.logical) > limit-read {
				if n == 0 {
					return 0, errRawSampleBudget
				}
				break
			}
			loc := packLoc{pack: u.idx, tier: u.tier, codec: e.codec, logical: e.logical, stored: e.stored, off: e.off}
			data, err := r.st.readPackedH(e.sha, loc, &r.handles)
			if err != nil {
				return 0, err
			}
			read += int64(len(data))
			if out, codec := r.comp.encode(data); codec != packCodecRaw && len(data) > 0 {
				f = float64(len(data)-len(out)) / float64(len(data))
			}
			got[i] = f
		}
		sum += f
		n++
	}
	r.read += read
	return sum / float64(n), nil
}
