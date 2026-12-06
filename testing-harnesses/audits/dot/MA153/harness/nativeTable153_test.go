package main

import (
	"fmt"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"
)

func fromOld153(v string, old *tierTargets) *reps153 {
	res := &reps153{name: v}
	switch v {
	case "hex", "hex-pairs":
		res.hx = old.want
	case "freeze":
		res.bin = make(map[[32]byte]chunkWant, len(old.want))
		for name, w := range old.want {
			k, e := decodeHexSHA256(name)
			if e != nil || strings.IndexAny(name, "ABCDEF") >= 0 {
				panic("native fixture must use canonical names")
			}
			res.bin[k] = w
		}
	case "slots":
		res.tbl = newDigestTable(len(old.want))
		for name, w := range old.want {
			k, e := decodeHexSHA256(name)
			if e != nil || strings.IndexAny(name, "ABCDEF") >= 0 {
				panic("native fixture must use canonical names")
			}
			res.tbl.put(k, int64(w.t)<<8|int64(w.mask))
		}
	default:
		panic(v)
	}
	return res
}

func TestMA153NativePlanMatrix(t *testing.T) {
	for _, c := range []struct {
		name      string
		n, size   int
		duplicate bool
	}{{"small", 24, 210000, false}, {"large", 56, 673000, false}, {"retiering-duplicates", 56, 673000, true}} {
		path, _ := df22Store(t, c.n, c.size)
		s, e := OpenStore(path)
		if e != nil {
			t.Fatal(e)
		}
		if c.duplicate {
			for _, pack := range s.packSnap().packs {
				if pack.tier != tierCold || pack.open {
					continue
				}
				_, entries, e := loadPackFile(pack.path)
				if e != nil {
					t.Fatal(e)
				}
				for _, target := range []tier{tierWarm, tierHot} {
					if e = s.prepareTier(target); e != nil {
						t.Fatal(e)
					}
					copied, e := s.copyPackToTier(pack.path, target)
					if e != nil {
						t.Fatal(e)
					}
					if _, e = s.publishPack(target, copied, entries); e != nil {
						t.Fatal(e)
					}
				}
			}
		}
		old := &tierTargets{want: map[string]chunkWant{}}
		val := tierPolicy{}.resolver()
		rr, e := s.computeReachabilityObserved(false, old.observer(val))
		if e != nil || !rr.OK() || len(old.want) == 0 {
			t.Fatal("missing exact native tier target roots", e)
		}
		ops := rebalanceOptions{Apply: false, TargetBytes: 8 << 20, Compress: true}
		want, e := s.rebalance(rr, old, ops)
		if e != nil {
			t.Fatal(e)
		}
		var queries int
		counted := *old
		counted.lookup153 = func(k [32]byte) (chunkWant, bool) { queries++; return old.of(k) }
		got, e := s.rebalance(rr, &counted, ops)
		if e != nil || !reflect.DeepEqual(want, got) || queries < 1 {
			t.Fatal("native count changed planner", e, queries)
		}
		fmt.Printf("CALLS153\t%s\t%d\t%d\t%d\t%d\n", c.name, len(old.want), queries, len(want.Steps), len(s.packSnap().packs))
		modes := []string{"hex", "hex-pairs", "freeze", "slots", "hex-lib-hook", "hex-table4"}
		for rep := range 12 {
			for j := range modes {
				v := modes[(j+rep)%len(modes)]
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				now := time.Now()
				state := *old
				switch v {
				case "hex-lib-hook", "hex-table4":
					enc := oldHex153
					if v == "hex-table4" {
						enc = hexTable4_153
					}
					state.lookup153 = func(k [32]byte) (chunkWant, bool) {
						var dst [64]byte
						enc(&k, &dst)
						w, ok := old.want[string(dst[:])]
						return w, ok
					}
				case "hex":
				default:
					state.lookup153 = fromOld153(v, old).get
				}
				setup := time.Since(now).Nanoseconds()
				got, e := s.rebalance(rr, &state, ops)
				total := time.Since(now).Nanoseconds()
				runtime.ReadMemStats(&b)
				if e != nil || !reflect.DeepEqual(want, got) {
					t.Fatal("native plan drift", v, e)
				}
				fmt.Printf("PLAN153\t%s\t%d\t%s\t%d\t%d\t%d\t%d\n", c.name, rep, v, setup, total, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
			}
		}
		s.Close()
	}
}
