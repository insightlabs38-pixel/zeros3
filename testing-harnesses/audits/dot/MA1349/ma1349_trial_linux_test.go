package main

import (
	"bufio"
	"cmp"
	"encoding/hex"
	"fmt"
	"math/rand/v2"
	"path/filepath"
	"slices"
)

func (r *rawSampler) ma1349BaselineDense(u packUsage, limit int64) (float64, error) {
	if u.CompressedRecs > 0 || u.LiveLogicalBytes == 0 {
		return 0, nil
	}
	path := r.st.packs[u.idx].path
	f, e := openPackScan(path)
	if e != nil {
		return 0, e
	}
	defer f.Close()
	st, e := f.Stat()
	if e != nil {
		return 0, e
	}
	type draw struct {
		at    int64
		order int
	}
	type sample struct {
		i int
		e packEntry
	}
	var draws [rawSampleStrata]draw
	var samples [rawSampleStrata]sample
	total := u.LiveLogicalBytes
	rng := rand.New(rand.NewPCG(sealedPackKey(u.tier, u.ID), uint64(total)))
	for seq, k := range rawSampleOrder {
		lo, hi := int64(k)*total/rawSampleStrata, (int64(k)+1)*total/rawSampleStrata
		draws[seq] = draw{lo + rng.Int64N(max(1, hi-lo)), seq}
	}
	slices.SortFunc(draws[:], func(a, b draw) int { return cmp.Compare(a.at, b.at) })
	var end int64
	next := 0
	var seen packDigestSet
	var digests [][32]byte
	br := bufio.NewReaderSize(nil, 64<<10)
	base, e := scanPackLayout(f, st.Size(), br, func(n uint64) { seen.reset(n); digests = make([][32]byte, 0, n) }, func(i uint64, row *packEntry) error {
		seen.add(&row.sha)
		digests = append(digests, row.sha)
		if isPackDict(row.codec) || !r.live.has(row.sha) {
			return nil
		}
		end += int64(row.logical)
		for next < len(draws) && draws[next].at < end {
			samples[draws[next].order] = sample{int(i), *row}
			next++
		}
		return nil
	})
	if e != nil {
		return 0, e
	}
	if e := seen.check(len(digests), func(i int) *[32]byte { return &digests[i] }); e != nil {
		return 0, e
	}

	id := hex.EncodeToString(base[:])
	if filepath.Base(path) != id+packFileSuffix {
		return 0, fmt.Errorf("pack: file name does not match footer id %s", id)
	}
	if end != total || next != len(draws) {
		return r.saving(u, limit)
	}
	got := map[int]float64{}
	var sum float64
	var n int
	var read int64

	for seq := range samples {
		i, e := samples[seq].i, samples[seq].e
		f, ok := got[i]
		if !ok {
			if read >= rawSamplePackBytes {
				break
			}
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
func (r *rawSampler) ma1349Indexed(u packUsage, limit int64) (float64, error) {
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
	rng := rand.New(rand.NewPCG(sealedPackKey(u.tier, u.ID), uint64(total)))
	return r.ma1349Probe(u, limit, func(_ int, k uint8) (int, packEntry) {
		lo, hi := int64(k)*total/rawSampleStrata, (int64(k)+1)*total/rawSampleStrata
		at := lo + rng.Int64N(max(1, hi-lo))
		i, _ := slices.BinarySearch(ends, at+1)
		return i, es[i]
	})
}
func (r *rawSampler) ma1349Dense(u packUsage, limit int64) (float64, error) {
	if u.CompressedRecs > 0 || u.LiveLogicalBytes == 0 {
		return 0, nil
	}
	path := r.st.packs[u.idx].path
	f, e := openPackScan(path)
	if e != nil {
		return 0, e
	}
	defer f.Close()
	st, e := f.Stat()
	if e != nil {
		return 0, e
	}
	type draw struct {
		at    int64
		order int
	}
	type sample struct {
		i int
		e packEntry
	}
	var draws [rawSampleStrata]draw
	var samples [rawSampleStrata]sample
	total := u.LiveLogicalBytes
	rng := rand.New(rand.NewPCG(sealedPackKey(u.tier, u.ID), uint64(total)))
	for seq, k := range rawSampleOrder {
		lo, hi := int64(k)*total/rawSampleStrata, (int64(k)+1)*total/rawSampleStrata
		draws[seq] = draw{lo + rng.Int64N(max(1, hi-lo)), seq}
	}
	slices.SortFunc(draws[:], func(a, b draw) int { return cmp.Compare(a.at, b.at) })
	var end int64
	next := 0
	var seen packDigestSet
	var digests [][32]byte
	br := bufio.NewReaderSize(nil, 64<<10)
	base, e := scanPackLayout(f, st.Size(), br, func(n uint64) { seen.reset(n); digests = make([][32]byte, 0, n) }, func(i uint64, row *packEntry) error {
		seen.add(&row.sha)
		digests = append(digests, row.sha)
		if isPackDict(row.codec) || !r.live.has(row.sha) {
			return nil
		}
		end += int64(row.logical)
		for next < len(draws) && draws[next].at < end {
			samples[draws[next].order] = sample{int(i), *row}
			next++
		}
		return nil
	})
	if e != nil {
		return 0, e
	}
	if e := seen.check(len(digests), func(i int) *[32]byte { return &digests[i] }); e != nil {
		return 0, e
	}

	id := hex.EncodeToString(base[:])
	if filepath.Base(path) != id+packFileSuffix {
		return 0, fmt.Errorf("pack: file name does not match footer id %s", id)
	}
	if end != total || next != len(draws) {
		return r.saving(u, limit)
	}
	return r.ma1349Probe(u, limit, func(seq int, _ uint8) (int, packEntry) {
		return samples[seq].i, samples[seq].e
	})
}
func (r *rawSampler) ma1349Probe(u packUsage, limit int64, entry func(int, uint8) (int, packEntry)) (float64, error) {
	got := map[int]float64{}
	var sum float64
	var n int
	var read int64
	for seq, k := range rawSampleOrder {
		i, e := entry(seq, k)
		f, ok := got[i]
		if !ok {
			if read >= rawSamplePackBytes {
				break
			}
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
