package main

import (
	"bytes"
	"crypto/sha256"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"sort"
	"syscall"
	"testing"
	"time"
)

type bud359Family struct {
	name string
	v    [][]byte
}
type bud359Result struct {
	name          string
	bytes, saving int64
	cost, feature time.Duration
	score         float64
}

func bud359CPU() time.Duration {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		panic(e)
	}
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}
func bud359Overlap(a, b []uint64) float64 {
	if len(a) == 0 || len(b) == 0 {
		return 0
	}
	i, j, hit := 0, 0, 0
	for i < len(a) && j < len(b) {
		if a[i] == b[j] {
			hit++
			i++
			j++
		} else if a[i] < b[j] {
			i++
		} else {
			j++
		}
	}
	return float64(hit) / float64(min(len(a), len(b)))
}
func TestBacklogBudget359(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	read := func(p string, limit int) []byte {
		b, e := os.ReadFile(filepath.Join(root, p))
		if e != nil {
			t.Fatal(e)
		}
		return b[:min(len(b), limit)]
	}
	ids := []string{"f6020da0439d4ae0cfb017bd66b943afba88cefd", "410606201f1b97f87b007ecedd0cd6629031b185", "6a8f18084021014b79f5b379c56c77554baa746e"}
	var source, elf [][]byte
	for _, id := range ids {
		source = append(source, read("wholetrace47/corpus/"+id+".go.txt", 1<<20))
		elf = append(elf, read("exe71/"+id+"/zeros3", 2<<20))
	}
	ver := func(dir, p string, limit int) [][]byte {
		var v [][]byte
		for _, x := range []string{"01", "02", "03"} {
			v = append(v, read(dir+"/"+x+"/"+p, limit))
		}
		return v
	}
	// Authentic bounded version and unrelated controls, no synthetic corruption.
	rg := [][]byte{read("elf116-corpus/rg-14.1.1.elf", 2<<20), read("elf116-corpus/rg-15.0.0.elf", 2<<20), read("elf116-corpus/rg-15.1.0.elf", 2<<20)}
	zstd := [][]byte{read("elf116-corpus/zstd-1.5.5.elf", 2<<20), read("elf116-corpus/zstd-1.5.6.elf", 2<<20)}
	gw := ver("ref72-structured/gateway-crd", "config/crd/experimental/gateway.networking.k8s.io_httproutes.yaml", 1<<20)
	cf := [][]byte{read("ref64-structured/cldr-dates/01/main/ar/ca-gregorian.json", 1<<20), read("ref64-structured/cldr-dates/02/main/ar/ca-gregorian.json", 1<<20)}
	cldr := read("ingest84/corpus/real-cldr-crd-concat", 3<<20)
	families := []bud359Family{
		{"mixed-large", [][]byte{elf[0], cldr[:2<<20], rg[1]}}, {"source", source}, {"rg", rg}, {"small-locale", cf}, {"zstd", zstd}, {"gateway", gw}, {"mixed-small", [][]byte{source[0], cldr[:1<<20], rg[0][:1<<20]}}, {"elf", elf},
	}
	var results []bud359Result
	for _, f := range families {
		t.Run(f.name, func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			var entries []*objectEntry
			var total int64
			var sketches [][]uint64
			atCPU := bud359CPU()
			for _, b := range f.v {
				total += int64(len(b))
				sketches = append(sketches, authFeatures(b, 128))
			}
			feature := bud359CPU() - atCPU
			var pred float64
			for i := 1; i < len(f.v); i++ {
				pred += bud359Overlap(sketches[i-1], sketches[i]) * float64(min(len(f.v[i-1]), len(f.v[i])))
			}
			score := pred / float64(total)
			for _, b := range f.v {
				ent, e := seal199Put(s, "b", "lineage", b, "application/octet-stream", nil)
				if e != nil {
					t.Fatal(e)
				}
				entries = append(entries, ent)
			}
			if _, e = s.placeAuthorityArchive(t.Context(), 0, true, 0, 0, 0); e != nil {
				t.Fatal(e)
			}
			_, _, before := s.packTotals()
			pol := OptimizePolicy{AuthPolicy: AuthPolicy{Apply: true, Order: "newest", AllowDelta: true, AllowRep: true, MaxDepth: 3, Workers: 2}, Profile: "archive", FastReencode: true}
			cpu := bud359CPU()
			rep, e := s.AuthorityOptimize(t.Context(), pol)
			optCPU := bud359CPU() - cpu
			if e != nil || rep.Failed != 0 {
				t.Fatal("native family optimizer", e, rep.Failed)
			}
			cpu = bud359CPU()
			if _, e = s.placeAuthorityArchive(t.Context(), 0, true, 0, 0, 0); e != nil {
				t.Fatal(e)
			}
			placeCPU := bud359CPU() - cpu
			_, _, after := s.packTotals()
			for i, ent := range entries {
				m, _, e := s.readManifestSHA(ent.manifestUUID, ent.manifestSHA256)
				if e != nil {
					t.Fatal(e)
				}
				r := s.newManifestReaderAt(m)
				h := sha256.New()
				n, e := io.Copy(h, io.NewSectionReader(r, 0, ent.size))
				r.close()
				want := sha256.Sum256(f.v[i])
				if e != nil || n != ent.size || !bytes.Equal(h.Sum(nil), want[:]) {
					t.Fatal("native retained whole exact", e)
				}
			}
			w, e := s.Verify(true)
			if e != nil || !w.OK() {
				t.Fatal("native deep", e, w.Issues)
			}
			results = append(results, bud359Result{f.name, total, before - after, optCPU + placeCPU, feature, score})
			t.Logf("family=%s input=%d native_pack_before=%d native_pack_after=%d actual_pack_saving=%d native_planned_saving=%d score_hint=%.5f native_feature_cpu=%s native_opt_cpu=%s place_cpu=%s", f.name, total, before, after, before-after, rep.Current.Bytes-rep.Planned.Bytes, score, feature, optCPU, placeCPU)
		})
	}
	var totalCPU, featureCPU time.Duration
	var totalSaving int64
	for _, r := range results {
		totalCPU += r.cost
		totalSaving += r.saving
		featureCPU += r.feature
	}
	// Offline prefix-budget simulation over independently measured actual scope
	// costs. No native scheduler change, no claim of cross-family plan equivalence.
	for seed := 0; seed < 3; seed++ {
		for _, mode := range []string{"fifo", "largest-first", "hint", "oracle"} {
			list := append([]bud359Result(nil), results...)
			rng := rand.New(rand.NewPCG(359, uint64(seed)))
			rng.Shuffle(len(list), func(i, j int) { list[i], list[j] = list[j], list[i] })
			switch mode {
			case "largest-first":
				sort.SliceStable(list, func(i, j int) bool { return list[i].bytes > list[j].bytes })
			case "hint":
				sort.SliceStable(list, func(i, j int) bool { return list[i].score > list[j].score })
			case "oracle":
				sort.SliceStable(list, func(i, j int) bool {
					return float64(list[i].saving)/float64(max(list[i].cost, 1)) > float64(list[j].saving)/float64(max(list[j].cost, 1))
				})
			}
			for _, pct := range []int{25, 50, 75, 100} {
				budget := time.Duration(pct) * totalCPU / 100
				var used time.Duration
				var saving int64
				var n int
				if mode == "hint" {
					used = featureCPU
				}
				for _, r := range list {
					if used+r.cost > budget {
						break
					}
					used += r.cost
					saving += r.saving
					n++
				}
				t.Logf("offline_seed=%d order=%s budget_pct=%d completed=%d realized_pack_saving=%d total_pack_saving=%d actual_charged_cpu=%s budget=%s", seed, mode, pct, n, saving, totalSaving, used, budget)
			}
		}
	}
}
