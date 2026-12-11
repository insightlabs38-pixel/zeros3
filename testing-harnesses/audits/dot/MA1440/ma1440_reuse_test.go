package main

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"math/rand/v2"
	"path/filepath"
	"slices"
	"strings"
)

type ma1440Sampler struct {
	st      *packState
	live    *liveSet
	comp    *packCompressor
	handles packHandles
	entries []packEntry
	ends    []int64
	seen    packDigestSet
	br      *bufio.Reader
	nextBuf int
	read    int64 // payload bytes sampled
}

func newMA1440Sampler(st *packState, live *liveSet, blockLog uint8) *ma1440Sampler {
	return &ma1440Sampler{st: st, live: live, comp: newBlockCompressor(true, blockLog)}
}

func (r *ma1440Sampler) close() { r.handles.close() }

// saving estimates the saved fraction of u's live logical bytes, reading at
// most limit payload bytes (errRawSampleBudget when even the first record
// does not fit). A pack with a coded record gains nothing (see above).
func (r *ma1440Sampler) saving(u packUsage, limit int64) (float64, error) {
	if u.CompressedRecs > 0 || u.LiveLogicalBytes == 0 {
		return 0, nil
	}
	es, err := r.readLayout(r.st.packs[u.idx].path)
	if err != nil {
		return 0, err
	}
	es = slices.DeleteFunc(es, func(e packEntry) bool { return isPackDict(e.codec) || !r.live.has(e.sha) })
	ends := slices.Grow(r.ends[:0], len(es))[:len(es)]
	if cap(ends) <= 4096 {
		r.ends = ends
	}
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

// Same layout proof, including every physical row and exact duplicate check.
// Reuse stops at 4,096 entries to avoid pinning a large one-off layout.
func (r *ma1440Sampler) readLayout(path string) ([]packEntry, error) {
	f, err := openPackScan(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if r.nextBuf > 0 && (r.br == nil || r.br.Size() < r.nextBuf) {
		r.br = bufio.NewReaderSize(nil, r.nextBuf)
	}
	var es []packEntry
	seen := &r.seen
	size := st.Size()
	digest, err := scanPackLayout(f, size, r.br, func(n uint64) {
		if n <= 4096 {
			if n >= 128 {
				r.nextBuf = max(r.nextBuf, scanBufSize(int64(n)*packIndexEntrySize, 256<<10))
			}
			es = slices.Grow(r.entries[:0], int(n))[:0]
		} else {
			es = make([]packEntry, 0, n)
			seen = new(packDigestSet)
		}
		seen.reset(n)
	}, func(_ uint64, e *packEntry) error {
		seen.add(&e.sha)
		es = append(es, *e)
		return nil
	})
	if r.br != nil {
		r.br.Reset(nil)
	}
	if cap(es) <= 4096 {
		r.entries = es
	}
	if err == nil {
		err = seen.check(len(es), func(i int) *[32]byte { return &es[i].sha })
	}
	if err != nil {
		return nil, err
	}
	var id [64]byte
	hex.Encode(id[:], digest[:])
	name, ok := strings.CutSuffix(filepath.Base(path), packFileSuffix)
	if !ok || name != string(id[:]) {
		return nil, fmt.Errorf("pack: file name does not match footer id %s", id[:])
	}
	return es, nil
}
