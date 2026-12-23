package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func arrivals159Read(t *testing.T, s *Store, id string, manifest [32]byte, want []byte) {
	t.Helper()
	m, e := s.servedManifest(id, manifest)
	if e != nil {
		t.Fatal(e)
	}
	r := s.openBodyReaderFor(m, byteRange{0, int64(len(want)) - 1}, false)
	defer r.close()
	h := sha256.New()
	n := 0
	for {
		b, e := r.next()
		if e == io.EOF {
			break
		}
		if e != nil {
			t.Fatal(e)
		}
		h.Write(b)
		n += len(b)
	}
	sum := sha256.Sum256(want)
	if n != len(want) || !bytes.Equal(h.Sum(nil), sum[:]) {
		t.Fatal("retained version mismatch")
	}
}

func arrivals159Check(t *testing.T, s *Store, versions [][]byte, i int) {
	t.Helper()
	hist, cur, e := s.ListVersions("b", "lineage")
	if e != nil || cur == nil {
		t.Fatal(e, "current")
	}
	if len(hist) != min(i, 2) {
		t.Fatalf("history %d expected %d", len(hist), min(i, 2))
	}
	arrivals159Read(t, s, cur.manifestUUID, cur.manifestSHA256, versions[i])
	for j, v := range hist {
		arrivals159Read(t, s, v.manifestUUID, v.manifestSHA256, versions[i-len(hist)+j])
	}
}

func TestBacklogArrivals159(t *testing.T) {
	root := os.Getenv("ZEROS3_LZRC131_ROOT")
	ids := []string{"f6020da0439d4ae0cfb017bd66b943afba88cefd", "410606201f1b97f87b007ecedd0cd6629031b185", "acf2bf82de896654b4f975ba9620f85de9106e7e", "6a8f18084021014b79f5b379c56c77554baa746e"}
	sources := make([][]byte, 0, 5)
	for _, id := range ids {
		b, e := os.ReadFile(filepath.Join(root, "wholetrace47", "corpus", id+".go.txt"))
		if e != nil {
			t.Fatal(e)
		}
		sources = append(sources, b)
	}
	final, e := os.ReadFile(filepath.Join(root, "base139", "zeros3.go"))
	if e != nil {
		t.Fatal(e)
	}
	sources = append(sources, final)
	var binaries [][]byte
	for _, idx := range []int{0, 1, 3} {
		b, e := os.ReadFile(filepath.Join(root, "exe71", ids[idx], "zeros3"))
		if e != nil {
			t.Fatal(e)
		}
		// Bounded actual ELF byte windows; not a claim about complete executable formats.
		binaries = append(binaries, b[:8<<20])
	}
	for _, family := range []struct {
		name string
		v    [][]byte
	}{{"source", sources}, {"elf-window", binaries}} {
		t.Run(family.name, func(t *testing.T) {
			for i, v := range family.v {
				t.Logf("version=%d bytes=%d sha=%x", i, len(v), sha256.Sum256(v))
			}
			for _, mode := range []string{"deferred", "eager", "retention-aware-eager"} {
				t.Run(mode, func(t *testing.T) {
					dir := t.TempDir()
					s, e := OpenStore(dir)
					if e != nil {
						t.Fatal(e)
					}
					defer func() { s.Close() }()
					if e = s.CreateBucket("b"); e != nil {
						t.Fatal(e)
					}
					s.writeBinaryManifests = true
					if e = s.ensureFeature(agFeature); e != nil {
						t.Fatal(e)
					}
					pol := OptimizePolicy{AuthPolicy: AuthPolicy{Apply: true, Order: "newest", AllowDelta: true, AllowRep: true, MaxDepth: 3, Workers: 2}, Profile: "archive", FastReencode: true}
					var sumPhysical, sumLogical, sumWritten int64
					var totalOpt, totalIngest, totalPlace, totalPrune time.Duration
					for i, b := range family.v {
						start, cpu := time.Now(), heat93CPU()
						done := s.beginOp()
						ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b)), overlapFlush: true})
						if e == nil {
							_, e = s.commitIngested("b", "lineage", ing, "application/octet-stream", nil, putCondition{})
						}
						done()
						if e != nil {
							t.Fatal(e)
						}
						putCPU := heat93CPU() - cpu
						totalIngest += putCPU
						putWall := time.Since(start)
						keep := 2
						cpu = heat93CPU()
						p, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", Key: "lineage", KeepLast: &keep})
						if e != nil {
							t.Fatal(e)
						}
						if len(p.Versions) > 0 {
							if e = s.ApplyHistoryPrune(&p); e != nil {
								t.Fatal(e)
							}
						}
						pruneCPU := heat93CPU() - cpu
						totalPrune += pruneCPU
						// All policies share this same retention and placement schedule. Optimization happens after ACK.
						// Retention-aware arm skips epochs before the full retained window, then optimizes every epoch.
						run := i > 0 && (mode == "eager" || mode == "retention-aware-eager" && i >= 2 || (i+1)%3 == 0 || i == len(family.v)-1)
						var optCPU time.Duration
						failedTransition := false
						if run {
							cpu = heat93CPU()
							rep, e := s.AuthorityOptimize(t.Context(), pol)
							optCPU = heat93CPU() - cpu
							totalOpt += optCPU
							if e != nil {
								t.Fatal(e)
							}
							if rep.Failed != 0 {
								failedTransition = true
								t.Errorf("native optimizer transition failure, epoch=%d failed=%d; still verify retained bytes", i, rep.Failed)
							}
							sumWritten += rep.Written
							q, e := json.Marshal(rep)
							if e != nil {
								t.Fatal(e)
							}
							t.Logf("native_opt epoch=%d %s", i, q)
						}
						cpu = heat93CPU()
						place, e := s.placeAuthorityArchive(t.Context(), 0, false, 0, archiveMinBenefit, 0)
						if e != nil {
							t.Fatal(e)
						}
						placeCPU := heat93CPU() - cpu
						totalPlace += placeCPU
						q, e := json.Marshal(place)
						if e != nil {
							t.Fatal(e)
						}
						t.Logf("native_place epoch=%d %s", i, q)
						l, pbytes, e := heat93Allocation(dir)
						if e != nil {
							t.Fatal(e)
						}
						sumPhysical += pbytes
						sumLogical += l
						arrivals159Check(t, s, family.v, i)
						t.Logf("epoch=%d optimized=%t put_wall=%s put_cpu=%s prune_cpu=%s opt_cpu=%s place_cpu=%s logical=%d allocated=%d", i, run, putWall, putCPU, pruneCPU, optCPU, placeCPU, l, pbytes)
						if failedTransition && i == len(family.v)-1 {
							// Distinct follow-up after the original measured schedule and native physical collection.
							// Do not replace or suppress the first transition failure.
							retryAt, retryCPU := time.Now(), heat93CPU()
							retry, err := s.AuthorityOptimize(t.Context(), pol)
							if err != nil {
								t.Fatal(err)
							}
							q, err := json.Marshal(retry)
							if err != nil {
								t.Fatal(err)
							}
							t.Logf("post_collection_retry epoch=%d wall=%s cpu=%s %s", i, time.Since(retryAt), heat93CPU()-retryCPU, q)
							if _, err = s.placeAuthorityArchive(t.Context(), 0, false, 0, archiveMinBenefit, 0); err != nil {
								t.Fatal(err)
							}
							arrivals159Check(t, s, family.v, i)
							heat93Verify(t, s)
							afterL, afterP, err := heat93Allocation(dir)
							if err != nil {
								t.Fatal(err)
							}
							t.Logf("post_collection_retry bytes logical=%d allocated=%d failed=%d", afterL, afterP, retry.Failed)
						}

					}
					if e = s.Close(); e != nil {
						t.Fatal(e)
					}
					s, e = OpenStore(dir)
					if e != nil {
						t.Fatal(e)
					}
					arrivals159Check(t, s, family.v, len(family.v)-1)
					heat93Verify(t, s)
					l, p, e := heat93Allocation(dir)
					if e != nil {
						t.Fatal(e)
					}
					t.Logf("TOTAL mode=%s epoch_integral_logical=%d epoch_integral_allocated=%d final_logical=%d final_allocated=%d opt_written=%d put_cpu=%s prune_cpu=%s opt_cpu=%s place_cpu=%s", mode, sumLogical, sumPhysical, l, p, sumWritten, totalIngest, totalPrune, totalOpt, totalPlace)
				})
			}
		})
	}
}
