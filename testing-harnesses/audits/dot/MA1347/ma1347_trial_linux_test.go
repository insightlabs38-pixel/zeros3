package main

import (
	"math/rand/v2"
	"slices"
)

func (r *rawSampler) ma1347PrimarySaving(u packUsage, limit int64) (float64, error) {
	if u.CompressedRecs > 0 || u.LiveLogicalBytes == 0 {
		return 0, nil
	}
	_, es, err := loadPackFile(r.st.packs[u.idx].path)
	if err != nil {
		return 0, err
	}
	es = slices.DeleteFunc(es, func(e packEntry) bool { return isPackDict(e.codec) || !r.live.has(e.sha) })
	// If the immutable physical index contains extra live copies,
	// match the population used by gainOf before choosing ranks.
	if len(es) != u.LiveRecords {
		es = slices.DeleteFunc(es, func(e packEntry) bool {
			loc, ok := r.st.lookup(e.sha)
			return !ok || loc.pack != u.idx
		})
		if len(es) != u.LiveRecords {
			return r.saving(u, limit)
		}
	}
	ends := make([]int64, len(es)) // cumulative live logical bytes
	var total int64
	for i, e := range es {
		total += int64(e.logical)
		ends[i] = total
	}
	if total != u.LiveLogicalBytes {
		return r.saving(u, limit)
	}
	if total == 0 {
		return 0, nil
	}
	got := map[int]float64{}
	var sum float64
	var n int
	var read int64
	rng := rand.New(rand.NewPCG(sealedPackKey(u.tier, u.ID), uint64(total)))
	for _, k := range rawSampleOrder {
		lo, hi := int64(k)*total/rawSampleStrata, (int64(k)+1)*total/rawSampleStrata
		at := lo + rng.Int64N(max(1, hi-lo))
		i, _ := slices.BinarySearch(ends, at+1)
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
