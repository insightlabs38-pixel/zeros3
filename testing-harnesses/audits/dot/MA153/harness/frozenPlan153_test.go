package main

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestMA153FreezeFixtures(t *testing.T) {
	root := os.Getenv("MA153_FIXTURE_ROOT")
	if root == "" {
		t.Skip("set MA153_FIXTURE_ROOT to an empty workspace directory")
	}
	if e := os.Mkdir(root, 0700); e != nil {
		t.Fatal(e)
	}
	for _, c := range []struct {
		name string
		dup  bool
	}{{"large", false}, {"retiering-duplicates", true}} {
		path, _ := df22Store(t, 56, 673000)
		s, e := OpenStore(path)
		if e != nil {
			t.Fatal(e)
		}
		if c.dup {
			for _, p := range s.packSnap().packs {
				if p.tier != tierCold || p.open {
					continue
				}
				_, rows, e := loadPackFile(p.path)
				if e != nil {
					t.Fatal(e)
				}
				for _, target := range []tier{tierWarm, tierHot} {
					if e = s.prepareTier(target); e != nil {
						t.Fatal(e)
					}
					f, e := s.copyPackToTier(p.path, target)
					if e != nil {
						t.Fatal(e)
					}
					if _, e = s.publishPack(target, f, rows); e != nil {
						t.Fatal(e)
					}
				}
			}
		}
		if e = s.Close(); e != nil {
			t.Fatal(e)
		}
		if e = os.Rename(path, filepath.Join(root, c.name)); e != nil {
			t.Fatal(e)
		}
	}
	path := filepath.Join(root, "many-roots")
	if e := os.Mkdir(path, 0700); e != nil {
		t.Fatal(e)
	}
	old := smallObjectSegments
	smallObjectSegments = false
	defer func() { smallObjectSegments = old }()
	s, e := OpenStore(path)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.CreateBucket("r"); e != nil {
		t.Fatal(e)
	}
	for i := range 4096 {
		data := make([]byte, 2048)
		for j := range data {
			data[j] = byte(j)
		}
		binary.LittleEndian.PutUint64(data, uint64(i)*2303)
		if _, e = s.PutObject("r", fmt.Sprintf("k%05d", i), data, "application/octet-stream", nil); e != nil {
			t.Fatal(e)
		}
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	opt := defaultCompactOptions()
	opt.Tier = tierCold
	opt.TargetBytes = 8 << 20
	opt.MinBytes = 1024
	opt.Compress = false
	opt.PackSmall = true
	_, e = compactStore(path, opt)
	if e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(path)
	if e != nil {
		t.Fatal(e)
	}
	if len(s.packSnap().packs) == 0 {
		t.Fatal("frozen large root fixture has no sealed pack")
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
}

func TestMA153FrozenNativePlanCosts(t *testing.T) {
	root := os.Getenv("MA153_FIXTURE_ROOT")
	if root == "" {
		t.Skip("set MA153_FIXTURE_ROOT to the previously frozen workspace directory")
	}
	for _, shape := range []string{"large", "retiering-duplicates", "many-roots"} {
		s, e := OpenStore(filepath.Join(root, shape))
		if e != nil {
			t.Fatal(e)
		}
		tg := &tierTargets{want: map[string]chunkWant{}}
		rr, e := s.computeReachabilityObserved(false, tg.observer(tierPolicy{}.resolver()))
		if e != nil || !rr.OK() || len(tg.want) == 0 {
			t.Fatal("frozen exact target fixture failed", e)
		}
		opts := rebalanceOptions{Apply: false, TargetBytes: 8 << 20, Compress: true}
		w, e := s.rebalance(rr, tg, opts)
		if e != nil {
			t.Fatal(e)
		}
		data, e := json.Marshal(w)
		if e != nil {
			t.Fatal(e)
		}
		sum := sha256.Sum256(data)
		fmt.Printf("EXACTHASH153\t%s\t%d\t%d\t%x\n", shape, len(tg.want), len(s.packSnap().packs), sum)
		for rep := range 5 {
			runtime.GC()
			var a, b runtime.MemStats
			runtime.ReadMemStats(&a)
			ns := time.Now()
			var last RebalanceResult
			for range 24 {
				last, e = s.rebalance(rr, tg, opts)
				if e != nil {
					t.Fatal(e)
				}
			}
			t1 := time.Since(ns).Nanoseconds()
			runtime.ReadMemStats(&b)
			data, e = json.Marshal(last)
			if e != nil || sha256.Sum256(data) != sum {
				t.Fatal("native planner shifted while timing", e)
			}
			fmt.Printf("EXACTPLAN153\t%s\t%d\t%d\t%d\t%d\t%d\n", shape, rep, 24, t1, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
		}
		s.Close()
	}
}
