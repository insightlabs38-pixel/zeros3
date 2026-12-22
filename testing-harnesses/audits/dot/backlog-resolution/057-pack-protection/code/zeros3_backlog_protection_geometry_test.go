package main

import (
	"crypto/sha256"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestBacklogProtectionGeometry(t *testing.T) {
	for _, sz := range []int{64 << 10, 256 << 10, 1 << 20, 8 << 20} {
		t.Run(fmt.Sprintf("%d", sz), func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			b, e := s.newPackBuilder(tierHot, nil, 1+sz/(64<<10))
			if e != nil {
				t.Fatal(e)
			}
			rng := rand.New(rand.NewPCG(470, 1))
			for off := 0; off < sz; {
				n := min(64<<10, sz-off)
				data := make([]byte, n)
				for j := range data {
					data[j] = byte(rng.Uint32())
				}
				b.Add(sha256.Sum256(data), data)
				off += n
			}
			path, _, e := b.Finish()
			if e != nil {
				t.Fatal(e)
			}
			defer os.Remove(path)
			info, _, e := verifyPackFile(path)
			if e != nil {
				t.Fatal(e)
			}
			for trial, order := range [][]int{{2, 4, 8}, {8, 4, 2}, {4, 2, 8}} {
				for _, k := range order {
					root := t.TempDir()
					cfg := protectConfig{FormatVersion: 1, K: k, M: 2, Slice: protDefaultSlice}
					doms, _, e := protDomains(root, &cfg, true)
					if e != nil {
						t.Fatal(e)
					}
					var st protEncodeStats
					start := time.Now()
					e = protEncodePack(path, info, &cfg, doms, &st)
					elapsed := time.Since(start)
					if e != nil {
						t.Fatal(e)
					}
					sets, bad := protLoadSets(doms)
					if len(bad) != 0 || len(sets) != 1 || !protComplete(sets[info.id], doms) {
						t.Fatal("protection not complete")
					}
					var physical, logical int64
					var files int
					e = filepath.WalkDir(root, func(p string, d os.DirEntry, e error) error {
						if e != nil {
							return e
						}
						physical += allocatedBytes(p)
						if !d.IsDir() {
							fi, e := d.Info()
							if e != nil {
								return e
							}
							files++
							logical += fi.Size()
						}
						return nil
					})
					if e != nil {
						t.Fatal(e)
					}
					t.Logf("trial=%d data=%d pack=%d k=%d m=2 logical=%d allocated=%d files=%d encode=%s", trial, sz, info.size, k, logical, physical, files, elapsed)
				}
			}
		})
	}
}
