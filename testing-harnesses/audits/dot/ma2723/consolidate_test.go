package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math/rand"
	"reflect"
	"slices"
	"strconv"
	"testing"
)

func ma2720Input(n, tiers int, shape string) ([]packUsage, []packUsage) {
	r := rand.New(rand.NewSource(int64(n * tiers)))
	all := make([]packUsage, n)
	var sel []packUsage
	for i := range all {
		u := packUsage{idx: int32(i), tier: tier(r.Intn(tiers)), Size: int64(r.Intn(1 << 21)), Records: 25, LiveRecords: r.Intn(25), ID: strconv.Itoa(i)}
		if shape == "dense-small" {
			u.Size %= 128 << 10
		}
		if shape == "large" {
			u.Size += 2 << 20
		}
		all[i] = u
		if shape == "many-chosen" && i%5 != 0 || shape != "many-chosen" && shape != "none-chosen" && i%17 == 0 {
			sel = append(sel, u)
		}
	}
	return all, sel
}

func TestMA2723TierConsolidationExact(t *testing.T) {
	for _, n := range []int{0, 1, 19, 256, 4099} {
		for _, tiers := range []int{1, 2, 3, 7} {
			for _, shape := range []string{"dense-small", "many-chosen", "large", "mixed", "none-chosen"} {
				in, sel := ma2720Input(n, tiers, shape)
				for _, minCount := range []int{1, 8, 99} {
					before := slices.Clone(in)
					a, b := RepackResult{ConsolidatedPacks: 2, ConsolidatedBytes: 21}, RepackResult{ConsolidatedPacks: 2, ConsolidatedBytes: 21}
					x, y := ma2720StockConsolidate(in, slices.Clone(sel), 1<<20, minCount, &a), consolidateSmallPacks(in, slices.Clone(sel), 1<<20, minCount, &b)
					var c = RepackResult{ConsolidatedPacks: 2, ConsolidatedBytes: 21}
					z := ma2723IndexConsolidate(in, slices.Clone(sel), 1<<20, minCount, &c)
					if !slices.Equal(x, z) || !reflect.DeepEqual(a, c) {
						t.Fatal("index control differs", n, tiers, shape, minCount)
					}
					if !slices.Equal(x, y) || !reflect.DeepEqual(a, b) || !slices.Equal(in, before) {
						t.Fatal("different rank, report or input", n, tiers, shape, minCount)
					}
				}
			}
		}
	}
}

func TestMA2723PhysicalTierMergeExact(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	mustOK(t, e)
	t.Cleanup(func() { s.Close() })
	all := map[string]bool{}
	data := map[[32]byte][]byte{}
	for i := 0; i < 41; i++ {
		level := tierHot
		if i >= 32 {
			level = tierWarm
		}
		b, e := s.newPackBuilder(level, nil, 2)
		mustOK(t, e)
		for j := range 2 {
			payload := genRandomBytes(int64(272300+i*2+j), 6000+i%91+j)
			d := sha256.Sum256(payload)
			b.Add(d, payload)
			all[hex.EncodeToString(d[:])] = true
			data[d] = payload
		}
		path, entries, e := b.Finish()
		if e != nil {
			b.Abort()
			t.Fatal(e)
		}
		_, e = s.publishPackExact(level, path, entries, &b.sum)
		mustOK(t, e)
	}
	rr := reachabilityResult{ReferencedChunks: all, JournalOK: true}
	var report RepackResult
	stock := ma2720StockConsolidate(s.packUsages(all), nil, 1<<20, 24, &report)
	if len(stock) != 32 || report.ConsolidatedPacks != 32 {
		t.Fatal("bad fixture tier counts", len(stock), report.ConsolidatedPacks)
	}
	opt := repackOptions{TargetBytes: 1 << 20, MaxLivePercent: 50, ConsolidateMin: 24, ConsolidateBelow: 1 << 20, DryRun: true}
	expect, e := s.repack(&rr, opt)
	mustOK(t, e)
	if !slices.Equal(expect.Selected, stock) || expect.ConsolidatedBytes != report.ConsolidatedBytes {
		t.Fatal("dry run differs", expect.PacksSelected)
	}
	opt.DryRun = false
	got, e := s.repack(&rr, opt)
	mustOK(t, e)
	if !slices.Equal(stock, got.Selected) || got.PacksDeleted != 32 || got.PacksWritten != 1 {
		t.Fatal("merge differs", got.PacksDeleted, got.PacksWritten)
	}
	root := s.root
	mustOK(t, s.Close())
	r, e := OpenStore(root)
	mustOK(t, e)
	defer r.Close()
	for d, w := range data {
		b, e := r.casRead(d)
		if e != nil || !bytes.Equal(w, b) {
			t.Fatal("survivor differs", d, e)
		}
	}
	n := 0
	for _, p := range r.packUsages(all) {
		if p.tier == tierWarm {
			n++
		}
	}
	if n != 9 {
		t.Fatal("warm tail merged unexpectedly", n)
	}
}

var ma2720Keep []packUsage

func BenchmarkMA2723TierConsolidation(b *testing.B) {
	for _, c := range []struct {
		n, tiers, min int
		shape         string
	}{{128, 1, 8, "dense-small"}, {32768, 1, 8, "dense-small"}, {32768, 3, 8, "dense-small"}, {32768, 3, 1024, "many-chosen"}, {32768, 3, 8, "large"}, {32768, 3, 32768, "dense-small"}, {32768, 3, 8, "none-chosen"}} {
		all, sel := ma2720Input(c.n, c.tiers, c.shape)
		for _, p := range []struct {
			name string
			f    func([]packUsage, []packUsage, int64, int, *RepackResult) []packUsage
		}{{"stock", ma2720StockConsolidate}, {"indices", ma2723IndexConsolidate}, {"presized", consolidateSmallPacks}} {
			b.Run(fmt.Sprintf("%d/%d/%d/%s/%s", c.n, c.tiers, c.min, c.shape, p.name), func(b *testing.B) {
				b.ReportAllocs()
				for i := 0; i < b.N; i++ {
					var res RepackResult
					ma2720Keep = p.f(all, slices.Clone(sel), 1<<20, c.min, &res)
				}
			})
		}
	}
}
