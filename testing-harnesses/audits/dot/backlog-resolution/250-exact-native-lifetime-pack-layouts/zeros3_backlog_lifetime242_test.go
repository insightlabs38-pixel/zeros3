package main

import (
	"crypto/sha256"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

type life242Record struct {
	sum            [32]byte
	cost           int64
	horizon, first int
}
type life242Pack []life242Record

func life242Horizon(key string) int {
	switch {
	case strings.HasPrefix(key, "short/"):
		return 1
	case strings.HasPrefix(key, "medium/"):
		return 4
	default:
		return 16
	}
}
func life242Capture(t *testing.T, s *Store) (map[[32]byte]bool, map[[32]byte]int) {
	t.Helper()
	live := map[[32]byte]bool{}
	h := map[[32]byte]int{}
	e := s.eachLiveManifest(nil, func(m liveMan) error {
		for _, r := range m.man.Chunks {
			id, e := decodeHexSHA256(r.SHA256)
			if e != nil {
				return e
			}
			live[id] = true
			h[id] = max(h[id], life242Horizon(m.key))
		}
		return nil
	})
	if e != nil {
		t.Fatal(e)
	}
	return live, h
}
func life242Layout(rows []life242Record, target int64, strict bool) []life242Pack {
	var ps []life242Pack
	var cur life242Pack
	var n int64
	for _, r := range rows {
		if len(cur) > 0 && (n+r.cost > target || strict && r.horizon != cur[0].horizon) {
			ps = append(ps, cur)
			cur = nil
			n = 0
		}
		cur = append(cur, r)
		n += r.cost
	}
	if len(cur) > 0 {
		ps = append(ps, cur)
	}
	return ps
}
func life242Measure(ps []life242Pack, live map[[32]byte]bool) (kept, dead, carry int64, files int) {
	for _, p := range ps {
		total, alive := int64(packHeaderSize+packFooterSize), int64(0)
		for _, r := range p {
			total += r.cost
			if live[r.sum] {
				alive += r.cost
			}
		}
		if alive > 0 {
			kept += total
			files++
			dead += total - alive - int64(packHeaderSize+packFooterSize)
			if alive+int64(packHeaderSize+packFooterSize) < total {
				carry += alive
			}
		}
	}
	return
}
func TestBacklogLifetime242KnownHorizon(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_242_ROOT")
	paths := []string{"ext94/exact-image-cache/a1.ext4.gz", "ext94/exact-image-cache/a2.ext4.gz", "ext94/exact-image-cache/a3.ext4.gz", "ingest84/corpus/real-cldr-crd-concat", "exe71/f6020da0439d4ae0cfb017bd66b943afba88cefd/zeros3"}
	data := make([][]byte, len(paths))
	for i, p := range paths {
		b, e := os.ReadFile(filepath.Join(root, p))
		if e != nil {
			t.Fatal(e)
		}
		data[i] = b
	}
	for _, drift := range []bool{false, true} {
		t.Run(fmt.Sprintf("drift=%t", drift), func(t *testing.T) {
			// Ordinary native segment geometry; no new production placement policy.
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			first := map[[32]byte]int{}
			allKeys := map[string][32]byte{}
			var seq int
			put := func(key string, body []byte) {
				o, e := seal199Put(s, "b", key, body, "application/octet-stream", nil)
				if e != nil {
					t.Fatal(e)
				}
				m, _, e := s.readManifestSHA(o.manifestUUID, o.manifestSHA256)
				if e != nil {
					t.Fatal(e)
				}
				allKeys[key] = sha256.Sum256(body)
				for _, r := range m.Chunks {
					id, e := decodeHexSHA256(r.SHA256)
					if e != nil {
						t.Fatal(e)
					}
					if _, ok := first[id]; !ok {
						first[id] = seq
						seq++
					}
				}
			}
			classes := []string{"short", "medium", "long"}
			rng := rand.New(rand.NewPCG(242, 19))
			const size = 128 << 10
			// Actual interleaved byte ranges from five distinct real files, not a
			// modeled independent-record assumption. Cross-class aliases occur
			// intentionally; only the last live owning root determines expiration.
			for off := 0; off < 28<<20; off += size {
				for fi, b := range data {
					if off+size > len(b) {
						continue
					}
					cl := fi % 3
					if drift {
						cl = rng.IntN(3)
					}
					kind := "normal"
					if (off/size)%8 == 0 {
						kind = "drift"
					}
					key := fmt.Sprintf("%s/%s/%d-%06d", classes[cl], kind, fi, off/size)
					put(key, b[off:off+size])
					if (off/size)%12 == 0 {
						other := (cl + 1) % 3
						key = fmt.Sprintf("%s/alias/%d-%06d", classes[other], fi, off/size)
						put(key, b[off:off+size])
					}
				}
			}
			s.sealSegments()
			live, h := life242Capture(t, s)
			var rows []life242Record
			var native []life242Pack
			seen := map[[32]byte]bool{}
			files, e := listPackInventory(s.root, s.formatSnapshot().StoreFormatVersion)
			if e != nil {
				t.Fatal(e)
			}
			for _, f := range files {
				_, es, e := verifyPackFile(f.path)
				if e != nil {
					t.Fatal(e)
				}
				var p life242Pack
				for _, r := range es {
					if !live[r.sha] || seen[r.sha] {
						continue
					}
					loc, ok := s.packLookup(r.sha)
					if !ok {
						t.Fatal("live record lacks native pack location")
					}
					if filepath.Clean(s.packSnap().packs[loc.pack].path) != filepath.Clean(f.path) || loc.off != r.off {
						continue
					}
					seen[r.sha] = true
					row := life242Record{r.sha, int64(r.stored) + r.recHdr() + packIndexEntrySize, h[r.sha], first[r.sha]}
					p = append(p, row)
					rows = append(rows, row)
				}
				if len(p) > 0 {
					native = append(native, p)
				}
			}
			if len(seen) != len(live) {
				t.Fatal("not all live data refs packed", len(seen), len(live))
			}
			slices.SortFunc(rows, func(a, b life242Record) int { return a.first - b.first })
			ordered := slices.Clone(rows)
			slices.SortStableFunc(ordered, func(a, b life242Record) int { return a.horizon - b.horizon })
			layouts := map[string][]life242Pack{"actual-data-membership": native}
			for _, target := range []int64{4 << 20, 16 << 20, 64 << 20} {
				arrival := life242Layout(rows, target, false)
				sorted := life242Layout(ordered, target, false)
				strict := life242Layout(ordered, target, true)
				layouts[fmt.Sprintf("%d-arrival", target)] = arrival
				layouts[fmt.Sprintf("%d-strict", target)] = strict
				layouts[fmt.Sprintf("%d-shared-tail", target)] = sorted
				if len(sorted) > len(arrival) {
					sorted = arrival
				}
				layouts[fmt.Sprintf("%d-guarded", target)] = sorted
			}
			byteEpoch := map[string]int64{}
			deadEpoch := map[string]int64{}
			log := func(epoch, duration int) {
				live, _ = life242Capture(t, s)
				for name, p := range layouts {
					kept, dead, carry, files := life242Measure(p, live)
					byteEpoch[name] += kept * int64(duration)
					deadEpoch[name] += dead * int64(duration)
					t.Logf("drift=%t epoch=%d duration=%d layout=%s initial_packs=%d remaining_packs=%d live_records=%d modeled_kept=%d modeled_dead=%d one_step_carry=%d byte_epochs=%d dead_byte_epochs=%d", drift, epoch, duration, name, len(p), files, len(live), kept, dead, carry, byteEpoch[name], deadEpoch[name])
				}
				v, e := s.Verify(true)
				if e != nil || !v.OK() {
					t.Fatal(e, v.Issues)
				}
			}
			// Prospective placements frozen above; the second lane unexpectedly
			// captures some short roots after the placement decision.
			var snap string
			if drift {
				entries, e := s.captureSnapshotEntries("b", "short/drift")
				if e != nil || len(entries) == 0 {
					t.Fatal(e, len(entries))
				}
				snap = newUUIDv7()
				if e = s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: snap, CreatedAt: time.Now().UTC(), SourceBucket: "b", Entries: entries}); e != nil {
					t.Fatal(e)
				}
			}
			log(0, 1)
			for _, epoch := range []int{1, 4, 16} {
				for k := range allKeys {
					if life242Horizon(k) == epoch {
						if e = s.DeleteObject("b", k); e != nil {
							t.Fatal(e)
						}
					}
				}
				keep := 0
				plan, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: &keep})
				if e != nil {
					t.Fatal(e)
				}
				if e = s.ApplyHistoryPrune(&plan); e != nil {
					t.Fatal(e)
				}
				dur := 3
				if epoch == 4 {
					dur = 12
				}
				if epoch == 16 {
					dur = 4
				}
				log(epoch, dur)
			}
			if drift {
				if e = s.deleteSnapshot(snap); e != nil {
					t.Fatal(e)
				}
				keep := 0
				pr, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: &keep})
				if e != nil {
					t.Fatal(e)
				}
				if e = s.ApplyHistoryPrune(&pr); e != nil {
					t.Fatal(e)
				}
			}
			log(20, 0)
			if len(live) != 0 {
				t.Fatal("final roots not empty", len(live))
			}
			// Exact final no-live-root native proof. The baseline physical inventory
			// stayed frozen; computed lifetimes do not authorize native reclamation.
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			s, e = OpenStore(s.root)
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			v, e := s.Verify(true)
			if e != nil || !v.OK() {
				t.Fatal(e, v.Issues)
			}
		})
	}
}
