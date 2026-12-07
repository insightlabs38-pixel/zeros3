package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
)

func TestMA290SameDescriptorKeepProof(t *testing.T) {
	root := t.TempDir()
	s, e := OpenStore(root)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	for _, n := range []int{32, 256, 1024} {
		for lane := 0; lane < 3; lane++ {
			var c *packCompressor
			if lane != 0 {
				c = newPackCompressor()
			}
			write, e := s.newPackBuilder(tierWarm, c, n)
			if e != nil {
				t.Fatal(e)
			}
			defer write.Abort()
			rng := rand.New(rand.NewPCG(uint64(n), uint64(290+lane)))
			for i := range n {
				data := make([]byte, ifSize290(lane, i))
				for j := range data {
					if lane == 1 || lane == 2 && i%2 == 1 {
						data[j] = byte((j+i)%57 + (j/223)%37)
					} else {
						data[j] = byte(rng.Uint32())
					}
				}
				copy(data, fmt.Sprintf("%d/%d/%d;", n, lane, i))
				write.Add(sha256.Sum256(data), data)
			}
			name, _, e := write.Finish()
			if e != nil {
				t.Fatal(e)
			}
			info, entries, e := statPackFile(name)
			if e != nil || len(entries) != n {
				t.Fatal("layout", n, lane, e)
			}
			dir := t.TempDir()
			path := filepath.Join(dir, info.id+packFileSuffix)
			if e = os.Rename(name, path); e != nil {
				t.Fatal(e)
			}
			required := make([]compactCandidate, n)
			for i, e := range entries {
				required[i] = compactCandidate{sum: e.sha, size: int64(e.logical)}
			}
			for shape := range 3 {
				want := slices.Clone(required)
				id := info.id
				if shape == 1 {
					want[n-1].size++
				}
				if shape == 2 {
					id = "another-planned-pack"
				}
				run := func(mode int, ws *packVerifyWorkspace151) (bool, int64) {
					var visits int64
					accept := func(e packEntry, data, stored []byte) bool {
						visits++
						out, codec := c.encode(data)
						return codec == e.codec && bytes.Equal(out, stored)
					}
					if mode == 0 {
						_, found, err := loadPackFile(path)
						if err != nil || len(found) != len(want) {
							return false, 0
						}
						for i, e := range found {
							if (e.codec != packCodecRaw && e.codec != packCodecDeflate) || e.sha != want[i].sum || int64(e.logical) != want[i].size {
								return false, 0
							}
						}
						actual, _, e := verifyPackFileWhile(path, accept)
						return e == nil && actual.id == id, visits
					}
					if mode == 1 {
						ws = nil
					}
					actual, _, e := verifyPackFileGate151(path, func(info packInfo, entries []packEntry) bool {
						return repackKeepIndex290(info, entries, path, id, want)
					}, accept, nil, ws)
					return e == nil && actual.id == id, visits
				}
				explicit := n
				n0, k0 := run(0, nil)
				for mode := 1; mode < 3; mode++ {
					var ws packVerifyWorkspace151
					hit, visits := run(mode, &ws)
					if hit != n0 || n0 != (shape == 0) || ((shape == 2 && visits != 0) || shape != 2 && visits != k0) {
						t.Fatal("distinct decision", n, lane, shape, mode, n0, hit, k0, visits)
					}
					if shape == 0 && visits != int64(explicit) {
						t.Fatal("incomplete proof", n, lane, mode, visits)
					}
				}
				if testing.Short() {
					continue
				}
				for r := range 6 {
					for i := range 4 {
						arm := (i + r) % 4
						mode := arm
						if mode == 3 {
							mode = 0
						}
						var ws packVerifyWorkspace151
						runtime.GC()
						var pre, post runtime.MemStats
						runtime.ReadMemStats(&pre)
						start := time.Now()
						count := max(4, min(100, 1500/n))
						var visited int64
						for range count {
							h, v := run(mode, &ws)
							visited += v
							if h != n0 {
								t.Fatal("acceptance changed", n, lane, shape, mode)
							}
						}
						d := time.Since(start)
						runtime.ReadMemStats(&post)
						fmt.Printf("MA290 %d %d %d %d %d %d %d %d %d\n", n, lane, shape, r, arm, count, visited, post.TotalAlloc-pre.TotalAlloc, d.Nanoseconds())
					}
				}
			}
		}
	}
}
func ifSize290(lane, i int) int {
	switch lane {
	case 0:
		return 96 + (i%8)*27
	case 1:
		return 1024 + (i%5)*103
	default:
		return 256 + (i%9)*221
	}
}
