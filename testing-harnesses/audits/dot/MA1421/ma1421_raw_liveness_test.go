package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math"
	"math/rand/v2"
	"testing"
)

func TestMA1421RawCacheLiveness(t *testing.T) {
	const records = 128
	var totalFlips, sameGeometryFlips int
	for _, width := range []int{1024, 2048} {
		for _, nComp := range []int{26, 32, 40, 48, 56} {
			t.Run(fmt.Sprintf("width=%d/compressible=%d", width, nComp), func(t *testing.T) {
				s, e := OpenStore(t.TempDir())
				mustOK(t, e)
				defer s.Close()
				b, e := s.newPackBuilder(tierHot, nil, records)
				mustOK(t, e)
				ids := make([]string, records)
				coded := make([]bool, records)
				order := rand.New(rand.NewPCG(uint64(width), uint64(nComp))).Perm(records)
				for i := range records {
					k := order[i]
					coded[i] = k < nComp
					body := b4Body(53000+k, width)
					if coded[i] {
						body = df72Text(53000+k, width)
					}
					sum := sha256.Sum256(body)
					ids[i] = hex.EncodeToString(sum[:])
					b.Add(sum, body)
				}
				path, entries, e := b.Finish()
				mustOK(t, e)
				pi, e := s.publishPack(tierHot, path, entries)
				mustOK(t, e)
				all := func() map[string]bool {
					m := make(map[string]bool, len(ids))
					for _, id := range ids {
						m[id] = true
					}
					return m
				}
				remove := func(count int, category bool) map[string]bool {
					m := all()
					for i, id := range ids {
						if count == 0 {
							break
						}
						if coded[i] == category {
							delete(m, id)
							count--
						}
					}
					if count != 0 {
						t.Fatal("incomplete liveness test fixture")
					}
					return m
				}
				usage := func(m map[string]bool) (*liveSet, packUsage) {
					live := liveSetFromMap(m)
					for _, u := range s.packUsagesLive(live) {
						if u.ID == pi.id {
							if !u.rawCandidate() || u.Utilization < 0.5 {
								t.Fatal("case isn't eligible for ordinary DF72 raw screening")
							}
							return live, u
						}
					}
					t.Fatal("same immutable pack missing")
					return nil, packUsage{}
				}
				run := func(m map[string]bool) (bool, int64, float32, packUsage) {
					live, u := usage(m)
					rep := MaintReport{}
					keep := s.maintScreenRaw(s.packSnap(), live, []packUsage{u}, 0, &rep)
					prior, ok := s.maintRawSaving[[2]string{u.Tier, u.ID}]
					if !ok || math.IsNaN(float64(prior.saving)) {
						t.Fatal("sample not observed")
					}
					return len(keep) == 1, rep.RawProbeBytes, prior.saving, u
				}
				for _, drop := range []int{10, 14, 18, 22} {
					for _, sameSize := range []bool{false, true} {
						before := all()
						if sameSize {
							before = remove(drop, true)
						}
						after := remove(drop, false)
						s.maintRawSaving = nil
						_, first, old, left := run(before)
						kept, again, stale, right := run(after)
						s.maintRawSaving = nil
						freshKept, fresh, freshScore, now := run(after)
						if first <= 0 || again != 0 || fresh <= 0 || old != stale || right.ID != left.ID || right.ID != now.ID {
							t.Fatal("did not observe a stock stale hit and fresh reread on same pack")
						}
						equal := left.LiveRecords == right.LiveRecords && left.LiveBytes == right.LiveBytes && left.LiveLogicalBytes == right.LiveLogicalBytes
						if equal != sameSize {
							t.Fatal("incorrect liveness geometry")
						}
						flip := kept != freshKept
						if flip {
							totalFlips++
							if equal {
								sameGeometryFlips++
							}
						}
						t.Logf("MA1421 width=%d compressible=%d drop=%d same_geometry=%t before_records=%d after_records=%d stale=%0.6f fresh=%0.6f cached_admit=%t fresh_admit=%t changed=%t probe_bytes=%d", width, nComp, drop, equal, left.LiveRecords, right.LiveRecords, stale, freshScore, kept, freshKept, flip, fresh)
					}
				}
			})
		}
	}
	t.Logf("MA1421 flips=%d same_geometry_flips=%d", totalFlips, sameGeometryFlips)
}
