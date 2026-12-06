package main

import (
	"encoding/hex"
	"fmt"
	"reflect"
	"runtime"
	"testing"
	"time"
)

func TestMA153NativeBuildAndReport(t *testing.T) {
	for _, dup := range []bool{false, true} {
		path, _ := df22Store(t, 56, 673000)
		s, e := OpenStore(path)
		if e != nil {
			t.Fatal(e)
		}
		if dup {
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
		orig := &tierTargets{want: map[string]chunkWant{}}
		r := tierPolicy{}.resolver()
		both := orig.observer(r)
		var rows []input153
		rr, e := s.computeReachabilityObserved(false, func(sc rootScope, bucket, key string, refs []chunkRef) {
			both(sc, bucket, key, refs)
			where := r.resolve(sc, bucket, key)
			for _, ref := range refs {
				check, e := decodeHexSHA256(ref.SHA256)
				if e != nil || hex.EncodeToString(check[:]) != ref.SHA256 {
					t.Fatal("reference is not canonical", e)
				}
				rows = append(rows, input153{ref.SHA256, check, where})
			}
		})
		if e != nil || !rr.OK() || len(rows) == 0 {
			t.Fatal(e, len(rows))
		}
		ops := rebalanceOptions{TargetBytes: 8 << 20, Compress: true}
		ref, e := s.rebalance(rr, orig, ops)
		if e != nil {
			t.Fatal(e)
		}
		fmt.Printf("BUILDREF153\t%t\t%d\t%d\n", dup, len(orig.want), len(rows))
		modes := []string{"hex", "binary", "direct-slots"}
		for rep := range 10 {
			for k := range modes {
				v := modes[(k+rep)%len(modes)]
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				t0 := time.Now()
				var m *reps153
				if v == "direct-slots" {
					m = &reps153{name: "slots", tbl: newDigestTable(len(orig.want))}
					for _, r := range rows {
						k, e := decodeHexSHA256(r.name)
						if e != nil {
							t.Fatal(e)
						}
						j, fresh := m.tbl.add(k, 0)
						old := m.tbl.lens[j]
						w := fold153(chunkWant{tier(old >> 8), uint8(old)}, !fresh, r.t)
						m.tbl.lens[j] = int64(w.t)<<8 | int64(w.mask)
					}
				} else {
					m = build153(v, rows, len(orig.want))
				}
				setup := time.Since(t0).Nanoseconds()
				dst := &tierTargets{want: m.hx}
				if v != "hex" {
					dst.lookup153 = m.get
					dst.each153 = func(yield func(string, chunkWant)) {
						var hx [64]byte
						if m.bin != nil {
							for k, w := range m.bin {
								hex.Encode(hx[:], k[:])
								yield(string(hx[:]), w)
							}
						} else {
							for i, k := range m.tbl.keys {
								hex.Encode(hx[:], k[:])
								w := m.tbl.lens[i]
								yield(string(hx[:]), chunkWant{tier(w >> 8), uint8(w)})
							}
						}
					}
				}
				got, e := s.rebalance(rr, dst, ops)
				all := time.Since(t0).Nanoseconds()
				runtime.ReadMemStats(&b)
				if e != nil || !reflect.DeepEqual(ref, got) {
					t.Fatal("native build/report differs", v, e)
				}
				fmt.Printf("BUILDPLAN153\t%t\t%d\t%s\t%d\t%d\t%d\t%d\n", dup, rep, v, setup, all, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
			}
		}
		s.Close()
	}
}
