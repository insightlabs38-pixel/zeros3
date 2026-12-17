package main

import (
	"crypto/sha256"
	"fmt"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
)

func TestMA4682PackProofScratch(t *testing.T) {
	for _, fx := range df122Fixtures {
		t.Run(fx.name, func(t *testing.T) {
			dir, objs, opt := fx.make(t)
			r, err := df122Repack(t, dir, true, opt)
			if err != nil || r.RecordsSealProven == 0 {
				t.Fatalf("not a genuine sealed carry: %+v %v", r, err)
			}
			df47Check(t, dir, objs)
			s, err := OpenStore(dir)
			if err != nil {
				t.Fatal(err)
			}
			var paths []string
			for _, p := range s.packSnap().packs {
				paths = append(paths, p.path)
			}
			s.Close()
			slices.Sort(paths)
			if len(paths) == 0 {
				t.Fatal("no native packs")
			}
			check := func(path string, f func(string, func(packEntry, []byte, []byte) bool, func(string, int, packEntry, error), bool) (packInfo, []packEntry, error)) (packInfo, []packEntry, uint64) {
				var n uint64
				info, entries, err := f(path, func(e packEntry, logical, stored []byte) bool {
					n += uint64(len(logical) + len(stored))
					return true
				}, nil, false)
				if err != nil {
					t.Fatalf("%s: %v", filepath.Base(path), err)
				}
				return info, entries, n
			}
			outputHash := func(path string, f func(string, func(packEntry, []byte, []byte) bool, func(string, int, packEntry, error), bool) (packInfo, []packEntry, error)) [32]byte {
				h := sha256.New()
				_, _, err := f(path, func(e packEntry, logical, stored []byte) bool {
					h.Write(logical)
					h.Write(stored)
					return true
				}, nil, false)
				if err != nil {
					t.Fatal(err)
				}
				var sum [32]byte
				h.Sum(sum[:0])
				return sum
			}
			coverage := map[byte]int{}
			for _, path := range paths {
				a, ae, an := check(path, verifyPackFileSeed)
				b, be, bn := check(path, verifyPackFileSizedMA4682)
				if a.id != b.id || a.size != b.size || !slices.Equal(ae, be) || an != bn {
					t.Fatal("different proof")
				}
				if outputHash(path, verifyPackFileSeed) != outputHash(path, verifyPackFileSizedMA4682) {
					t.Fatal("different verified output bytes")
				}
				for _, e := range ae {
					coverage[e.codec]++
				}
			}
			arms := []func(string, func(packEntry, []byte, []byte) bool, func(string, int, packEntry, error), bool) (packInfo, []packEntry, error){verifyPackFileSeed, verifyPackFileSizedMA4682, verifyPackFileSeed}
			for round := range 3 {
				for offset := range 3 {
					arm := (offset + round) % 3
					runtime.GC()
					var m0, m1 runtime.MemStats
					runtime.ReadMemStats(&m0)
					start := time.Now()
					var covered uint64
					for pass := 0; pass < 6; pass++ {
						for _, path := range paths {
							_, _, n := check(path, arms[arm])
							covered += n
						}
					}
					elapsed := time.Since(start)
					runtime.ReadMemStats(&m1)
					fmt.Printf("MA4682 shape=%s round=%d arm=%d packs=%d coverage=%v decoded_and_stored=%d ns=%d alloc_bytes=%d alloc_count=%d\n", fx.name, round, arm, len(paths), coverage, covered, elapsed.Nanoseconds(), m1.TotalAlloc-m0.TotalAlloc, m1.Mallocs-m0.Mallocs)
				}
			}
		})
	}
}
