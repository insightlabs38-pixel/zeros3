package main

import (
	"crypto/sha256"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

type life250Pack struct {
	records life242Pack
	size    int64
}

func life250Build(t *testing.T, src *Store, packs []life242Pack, name string, drift bool) []life250Pack {
	t.Helper()
	dir, e := os.MkdirTemp("", "zs250-packs-")
	if e != nil {
		t.Fatal(e)
	}
	defer os.RemoveAll(dir)
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	var out []life250Pack
	var total int64
	at := time.Now()
	done := s.beginOp()
	for _, p := range packs {
		b, e := s.newPackBuilder(tierHot, nil, len(p))
		if e != nil {
			t.Fatal(e)
		}
		for _, r := range p {
			data, e := src.casRead(r.sum)
			if e != nil || sha256.Sum256(data) != r.sum {
				t.Fatal("source bytes", e)
			}
			b.Add(r.sum, data)
		}
		path, entries, e := b.Finish()
		if e != nil {
			t.Fatal(e)
		}
		info, e := s.publishPackExact(tierHot, path, entries, &b.sum)
		if e != nil {
			t.Fatal(e)
		}
		if len(entries) != len(p) {
			t.Fatal("exact pack membership")
		}
		total += info.size
		out = append(out, life250Pack{p, info.size})
	}
	done()
	wall := time.Since(at)
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	for _, p := range out {
		for _, r := range p.records {
			data, e := s.casRead(r.sum)
			if e != nil || sha256.Sum256(data) != r.sum {
				t.Fatal("reopened exact record", e)
			}
		}
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	t.Logf("drift=%t layout=%s actual_packs=%d actual_file_bytes=%d staged_verified_wall=%s", drift, name, len(out), total, wall)
	return out
}
func TestBacklogLifetime250Physical(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_250_ROOT")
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

			// Rebuild equal-target actual native raw pack layouts independently.
			// Original roots still live: all bytes read and digest checked.
			rawRows := slices.Clone(rows)
			for i := range rawRows {
				loc, ok := s.packLookup(rawRows[i].sum)
				if !ok {
					t.Fatal("source record location")
				}
				rawRows[i].cost = int64(loc.logical) + s.newPackRecordBytes()
			}
			orderedRaw := slices.Clone(rawRows)
			slices.SortStableFunc(orderedRaw, func(a, b life242Record) int { return a.horizon - b.horizon })
			physical := map[string][]life250Pack{}
			for _, target := range []int64{16 << 20, 64 << 20} {
				arrival := life242Layout(rawRows, target, false)
				cohort := life242Layout(orderedRaw, target, false)
				if len(cohort) > len(arrival) {
					cohort = arrival
				}
				for _, lane := range []struct {
					name  string
					packs []life242Pack
				}{{"arrival", arrival}, {"cohort", cohort}} {
					name := fmt.Sprintf("%d-%s", target, lane.name)
					physical[name] = life250Build(t, s, lane.packs, name, drift)
				}
			}
			byteEpoch := map[string]int64{}
			log := func(epoch, duration int) {
				live, _ = life242Capture(t, s)
				for name, ps := range physical {
					var kept int64
					count := 0
					for _, p := range ps {
						any := false
						for _, row := range p.records {
							if live[row.sum] {
								any = true
								break
							}
						}
						if any {
							kept += p.size
							count++
						}
					}
					byteEpoch[name] += kept * int64(duration)
					t.Logf("drift=%t epoch=%d layout=%s packs=%d retained=%d file_bytes=%d byte_epochs=%d", drift, epoch, name, len(ps), count, kept, byteEpoch[name])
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
