package main

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math"
	"runtime"
	"slices"
	"testing"
	"time"
)

func TestMA4184FullPackSampler(t *testing.T) {
	for _, n := range []int{512, 65536} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			s := b4OpenMaint(t, t.TempDir())
			defer s.Close()
			b, e := s.newPackBuilder(tierHot, nil, n)
			mustOK(t, e)
			defer b.Abort()
			for i := range n {
				var data [192]byte
				u := sha256.Sum256(binary.LittleEndian.AppendUint64(nil, uint64(i)))
				copy(data[:], u[:])
				for j := 64; j < len(data); j++ {
					data[j] = byte(i % 7)
				}
				p := data[:128+i%64]
				b.Add(sha256.Sum256(p), p)
			}
			staged, es, e := b.Finish()
			mustOK(t, e)
			info, e := s.publishPack(tierHot, staged, es)
			mustOK(t, e)
			st := s.packSnap()
			idx := slices.IndexFunc(st.packs, func(p packInfo) bool { return p.id == info.id && p.tier == tierHot })
			if idx < 0 {
				t.Fatal("missing published raw pack")
			}
			_, es, e = loadPackFile(st.packs[idx].path)
			mustOK(t, e)
			if len(es) != n {
				t.Fatal("wrong pack cardinality", len(es), n)
			}
			for _, coverage := range []string{"all", "half"} {
				live := &liveSet{chunks: newDigestTable(n), manifests: newDigestTable(0)}
				for i, r := range es {
					if coverage == "all" || i%2 == 0 {
						live.chunks.put(r.sha, int64(r.logical))
					}
				}
				var u packUsage
				for _, v := range s.packUsagesLive(live) {
					if int(v.idx) == idx {
						u = v
						break
					}
				}
				want := n
				if coverage == "half" {
					want /= 2
				}
				if !u.rawCandidate() || u.LiveRecords != want {
					t.Fatal("wrong live pack metadata", u.LiveRecords, want)
				}
				list := make([][]packEntry, 6)
				for i := range list {
					list[i] = slices.Clone(es)
				}
				tries := 6
				if testRace {
					tries = 2
				}
				for _, lim := range []int64{0, 1024, math.MaxInt64} {
					for round := range tries {
						var bits [2]uint64
						var read [2]int64
						var errText [2]string
						for arm := range 2 {
							v := (arm + round) % 2
							copy(list[round], es)
							r := newRawSampler(st, live, 0)
							var x, y runtime.MemStats
							runtime.ReadMemStats(&x)
							now := time.Now()
							f := r.savingOf
							if v == 1 {
								f = r.ma4170SavingOf
							}
							z, e := f(u, list[round], lim)
							elapsed := time.Since(now)
							runtime.ReadMemStats(&y)
							bits[v], read[v], errText[v] = math.Float64bits(z), r.read, fmt.Sprint(e)
							r.close()
							t.Logf("MA4184 trial size=%d live=%s limit=%d round=%d arm=%d alloc=%d ns=%d sampled=%d float=%d error=%q", n, coverage, lim, round, v, y.TotalAlloc-x.TotalAlloc, elapsed.Nanoseconds(), read[v], bits[v], errText[v])
						}
						if bits[0] != bits[1] || read[0] != read[1] || errText[0] != errText[1] {
							t.Fatal("true full pack behavior diverged", n, coverage, lim, bits, read, errText)
						}
					}
				}
				t.Logf("MA4184 exact: size=%d coverage=%s stock vs sorted sampler", n, coverage)
			}
		})
	}
}
