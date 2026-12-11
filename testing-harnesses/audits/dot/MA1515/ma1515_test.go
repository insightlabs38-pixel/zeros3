package main

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

type ma1515Fixture struct {
	st   *packState
	live *liveSet
	u    packUsage
}

func ma1515Pack(t testing.TB, n int, mixed bool) ma1515Fixture {
	root := t.TempDir()
	s, e := OpenStore(root)
	mustOKTB(t, e)
	b, e := s.newPackBuilder(tierCold, nil, n)
	mustOKTB(t, e)
	live := &liveSet{chunks: newDigestTable(n), manifests: newDigestTable(0)}
	var liveBytes int64
	r := rand.New(rand.NewPCG(uint64(1515+n), 842))
	for i := range n {
		size := 320 + r.IntN(4900)
		if mixed && i%15 == 0 {
			size = 55000 + r.IntN(76000)
		}
		var data []byte
		if i%5 == 0 {
			data = genRandomBytes(int64(i)+4578, size)
		} else {
			data = df72Text(7001+i*33, size)
		}
		binary.LittleEndian.PutUint64(data[:8], uint64(i))
		sum := sha256.Sum256(data)
		b.addEncoded(sum, len(data), data, packCodecRaw)
		if !mixed || i%4 != 1 {
			live.chunks.put(sum, int64(size))
			liveBytes += int64(size)
		}
	}
	src, _, e := b.Finish()
	mustOKTB(t, e)
	id := hex.EncodeToString(b.sum[:])
	path := filepath.Join(root, id+packFileSuffix)
	mustOKTB(t, os.Rename(src, path))
	mustOKTB(t, s.Close())
	info, _, e := loadPackFile(path)
	mustOKTB(t, e)
	info.tier = tierCold
	u := packUsage{idx: 0, tier: tierCold, ID: id, Size: info.size, Records: n, LiveLogicalBytes: liveBytes}
	return ma1515Fixture{&packState{packs: []packInfo{info}}, live, u}
}
func TestMA1515ExactNativeRawSampler(t *testing.T) {
	for _, n := range []int{94, 832, 8192} {
		for _, mixed := range []bool{false, true} {
			a := ma1515Pack(t, n, mixed)
			for _, limit := range []int64{1, 512, 16 << 10, 64 << 10, 128 << 10, 256 << 10, math.MaxInt64} {
				type result struct {
					f    float64
					e    error
					read int64
				}
				var x [2]result
				for i := range 2 {
					sample := newRawSampler(a.st, a.live, 0)
					var f float64
					var e error
					if i == 0 {
						f, e = sample.stockRawSaving1515(a.u, limit)
					} else {
						f, e = sample.saving(a.u, limit)
					}
					sample.close()
					x[i] = result{f, e, sample.read}
				}
				if (x[0].e != nil) != (x[1].e != nil) || x[0].e != nil && !errors.Is(x[1].e, x[0].e) || math.Float64bits(x[0].f) != math.Float64bits(x[1].f) || x[0].read != x[1].read {
					t.Fatal("sampler changes selection, bytes, or budget behavior", n, mixed, limit, x)
				}
			}
			t.Logf("MA1515 exact counts=%d live=%d mixed_sizes=%t budgets=7", n, a.live.chunks.len(), mixed)
		}
	}
}

func (r *rawSampler) stockRawSaving1515(u packUsage, limit int64) (float64, error) {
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
