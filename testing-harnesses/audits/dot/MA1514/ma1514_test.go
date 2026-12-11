package main

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"testing"
)

type ma1514Fixture struct {
	st   *packState
	live *liveSet
	u    packUsage
}

func ma1514Pack(t testing.TB, n int, mixed bool) ma1514Fixture {
	root := t.TempDir()
	s, e := OpenStore(root)
	mustOKTB(t, e)
	b, e := s.newPackBuilder(tierCold, nil, n)
	mustOKTB(t, e)
	live := &liveSet{chunks: newDigestTable(n), manifests: newDigestTable(0)}
	var liveBytes int64
	r := rand.New(rand.NewPCG(uint64(1514+n), 842))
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
	return ma1514Fixture{&packState{packs: []packInfo{info}}, live, u}
}
func TestMA1514ExactNativeRawSampler(t *testing.T) {
	defer func() { ma1514SweepMode = false }()
	for _, n := range []int{94, 832, 8192} {
		for _, mixed := range []bool{false, true} {
			a := ma1514Pack(t, n, mixed)
			for _, limit := range []int64{1, 512, 16 << 10, 64 << 10, 128 << 10, 256 << 10, math.MaxInt64} {
				type result struct {
					f    float64
					e    error
					read int64
				}
				var x [2]result
				for i := range 2 {
					ma1514SweepMode = i == 1
					sample := newRawSampler(a.st, a.live, 0)
					f, e := sample.saving(a.u, limit)
					sample.close()
					x[i] = result{f, e, sample.read}
				}
				if (x[0].e != nil) != (x[1].e != nil) || x[0].e != nil && !errors.Is(x[1].e, x[0].e) || math.Float64bits(x[0].f) != math.Float64bits(x[1].f) || x[0].read != x[1].read {
					t.Fatal("sampler changes selection, bytes, or budget behavior", n, mixed, limit, x)
				}
			}
			t.Logf("MA1514 exact counts=%d live=%d mixed_sizes=%t budgets=7", n, a.live.chunks.len(), mixed)
		}
	}
}
func BenchmarkMA1514NativeSampler(b *testing.B) {
	for _, n := range []int{94, 832, 8192} {
		a := ma1514Pack(b, n, true)
		for _, enabled := range []bool{false, true} {
			b.Run(fmt.Sprintf("records%d/sweep%t", n, enabled), func(b *testing.B) {
				defer func() { ma1514SweepMode = false }()
				ma1514SweepMode = enabled
				sample := newRawSampler(a.st, a.live, 0)
				defer sample.close()
				b.ReportAllocs()
				for b.Loop() {
					if _, e := sample.saving(a.u, math.MaxInt64); e != nil {
						b.Fatal(e)
					}
				}
			})
		}
	}
}
