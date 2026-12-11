package main

import (
	"math/rand/v2"
	"slices"
)

type ma1442Stock struct {
	st      *packState
	live    *liveSet
	comp    *packCompressor
	handles packHandles
	read    int64 // payload bytes sampled
}

func newMA1442Stock(st *packState, live *liveSet, blockLog uint8) *ma1442Stock {
	return &ma1442Stock{st: st, live: live, comp: newBlockCompressor(true, blockLog)}
}

func (r *ma1442Stock) close() { r.handles.close() }

// saving estimates the saved fraction of u's live logical bytes, reading at
// most limit payload bytes (errRawSampleBudget when even the first record
// does not fit). A pack with a coded record gains nothing (see above).
func (r *ma1442Stock) saving(u packUsage, limit int64) (float64, error) {
	if u.CompressedRecs > 0 || u.LiveLogicalBytes == 0 {
		return 0, nil
	}
	_, es, err := loadPackFile(r.st.packs[u.idx].path)
	if err != nil {
		return 0, err
	}
	es = slices.DeleteFunc(es, func(e packEntry) bool { return isPackDict(e.codec) || !r.live.has(e.sha) })
	ends := make([]int64, len(es)) // cumulative live logical bytes
	var total int64
	for i, e := range es {
		total += int64(e.logical)
		ends[i] = total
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
