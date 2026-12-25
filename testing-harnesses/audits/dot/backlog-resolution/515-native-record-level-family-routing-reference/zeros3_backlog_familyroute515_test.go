package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"syscall"
	"testing"
	"time"
)

func cpu515() time.Duration {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		panic(e)
	}
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}

type group515 struct {
	list []compactCandidate
	size int64
}

func sparse515(b []byte, sparse bool) []rsFeat {
	lvl := uint8(relatedLevel)
	if !sparse {
		return rsNorm(rsScan(nil, b, 0, len(b)-rsWindow+1, 0, &lvl, 4096), lvl)
	}
	const sub = 512
	var out []rsFeat
	// Equal disjoint short windows; no labels, and no later record features.
	for j := 0; j < 8; j++ {
		a := j * len(b) / 8
		e := min(a+sub, len(b))
		if e-a < rsWindow {
			continue
		}
		out = rsScan(out, b, a, e-rsWindow+1, 0, &lvl, 4096)
	}
	return rsNorm(out, lvl)
}
func online515(batch []compactCandidate, data map[[32]byte][]byte, sparse bool) ([][]compactCandidate, int, int64) {
	first := map[uint64]int{}
	var groups []group515
	var featureN int64
	for _, c := range batch {
		fs := sparse515(data[c.sum], sparse)
		featureN += int64(len(fs))
		votes := map[int]int{}
		for _, v := range fs {
			if j, ok := first[v.h]; ok {
				votes[j]++
			}
		}
		best, second, which := 0, 0, -1
		for j, n := range votes {
			if n > best || n == best && (which < 0 || j < which) {
				second = best
				best = n
				which = j
			} else if n > second {
				second = n
			}
		}
		if best < max(2, len(fs)/relatedShare) || best == second {
			which = -1
		}
		if which < 0 {
			which = len(groups)
			groups = append(groups, group515{})
		}
		g := &groups[which]
		g.list = append(g.list, c)
		g.size += c.size
		for _, v := range fs {
			if _, ok := first[v.h]; !ok {
				first[v.h] = which
			}
		}
	}
	// Do not create small separate output packs; same general rule as the owner.
	// This reference keeps first arrival assignment, then combines small groups.
	var huge [][]compactCandidate
	var rest []compactCandidate
	var restN int64
	for _, g := range groups {
		if g.size >= relatedMin {
			huge = append(huge, g.list)
		} else {
			rest = append(rest, g.list...)
			restN += g.size
		}
	}
	if len(huge) == 0 {
		return [][]compactCandidate{batch}, len(groups), featureN
	}
	if len(rest) > 0 && restN < relatedMin/4 {
		largest := 0
		for i := range huge {
			if len(huge[i]) > len(huge[largest]) {
				largest = i
			}
		}
		huge[largest] = append(rest, huge[largest]...)
	} else if len(rest) > 0 {
		huge = append([][]compactCandidate{rest}, huge...)
	}
	return huge, len(groups), featureN
}
func TestBacklogFamilyRoute515(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	paths := [][]string{
		{"elf116-corpus/rg-14.1.1.elf", "dex111-corpus/loop-20300.dex", "wholetrace47/corpus/6a8f18084021014b79f5b379c56c77554baa746e.go.txt", "arrays108/fixtures/ersst-sst-dev-4-180.bin"},
		{"elf116-corpus/rg-15.0.0.elf", "dex111-corpus/loop-20301.dex", "wholetrace47/corpus/8ac0aa78d7a14b41367e2120a29530ae62e2fdc3.go.txt", "arrays108/fixtures/ersst-sst-hold-4-180.bin"},
		{"elf116-corpus/rg-15.1.0.elf", "dex111-corpus/loop-20302.dex", "wholetrace47/corpus/acf2bf82de896654b4f975ba9620f85de9106e7e.go.txt", "arrays108/fixtures/rasm-tair-hold-8-275.bin"},
	}
	for _, order := range []string{"release-interleave", "family-shuffled"} {
		t.Run(order, func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			data := map[[32]byte][]byte{}
			labels := map[[32]byte]int{}
			var batch []compactCandidate
			var total int64
			for r := range paths {
				for j := range paths[r] {
					k := j
					if order == "family-shuffled" {
						k = (j + r) % len(paths[r])
					}
					raw, e := os.ReadFile(filepath.Join(root, paths[r][k]))
					if e != nil {
						t.Fatal(e)
					}
					raw = raw[:min(len(raw), 2<<20)]
					ch := newCDCChunker(bytes.NewReader(raw))
					for {
						b, e := ch.nextView()
						if e == io.EOF {
							break
						}
						if e != nil {
							t.Fatal(e)
						}
						id := sha256.Sum256(b)
						if _, ok := data[id]; ok {
							continue
						}
						data[id] = bytes.Clone(b)
						labels[id] = k
						batch = append(batch, compactCandidate{sum: id, size: int64(len(b))})
						total += int64(len(b))
					}
					ch.release()
				}
			}
			rawBuilder, e := s.newPackBuilder(tierHot, nil, len(batch))
			if e != nil {
				t.Fatal(e)
			}
			for _, c := range batch {
				rawBuilder.Add(c.sum, data[c.sum])
			}
			file, ent, e := rawBuilder.Finish()
			if e != nil {
				t.Fatal(e)
			}
			if _, e = s.publishPack(tierHot, file, ent); e != nil {
				t.Fatal(e)
			}
			read := func(h [32]byte) ([]byte, error) {
				b, e := s.casRead(h)
				if e != nil {
					return nil, e
				}
				if !bytes.Equal(data[h], b) {
					return nil, fmt.Errorf("source mismatch")
				}
				return b, nil
			}
			for _, mode := range []string{"arrival", "native-global", "online-full", "online-sparse"} {
				at := cpu515()
				var groups [][]compactCandidate
				var clusters int
				var features int64
				switch mode {
				case "arrival":
					groups = [][]compactCandidate{batch}
				case "native-global":
					groups, e = s.relatedRecords(batch, packEncoding{})
					if e != nil {
						t.Fatal(e)
					}
				case "online-full", "online-sparse":
					groups, clusters, features = online515(batch, data, mode == "online-sparse")
				}
				groupCPU := cpu515() - at
				var stored int64
				var stageCPU, proofCPU time.Duration
				var groupPurity int64
				seen := map[[32]byte]bool{}
				for _, g := range groups {
					if len(g) == 0 {
						continue
					}
					var by [4]int64
					for _, c := range g {
						by[labels[c.sum]] += c.size
						if seen[c.sum] {
							t.Fatal("duplicate grouping")
						}
						seen[c.sum] = true
					}
					groupPurity += slices.Max(by[:])
					at = cpu515()
					path, _, e := s.stagePack(tierHot, g, read, func(_ compactCandidate, e error) error { return e }, newBlockCompressor(true, 0))
					stageCPU += cpu515() - at
					if e != nil {
						t.Fatal(e)
					}
					proof := map[[32]byte]bool{}
					at = cpu515()
					pi, _, e := verifyPackFileWhile(path, func(r packEntry, logical, stored []byte) bool {
						if want, ok := data[r.sha]; ok {
							if !bytes.Equal(want, logical) {
								return false
							}
							proof[r.sha] = true
						}
						return true
					})
					proofCPU += cpu515() - at
					if e != nil {
						t.Fatal(e)
					}
					for _, c := range g {
						if !proof[c.sum] {
							t.Fatal("missing native component")
						}
					}
					stored += pi.size
					if e = os.Remove(path); e != nil {
						t.Fatal(e)
					}
				}
				if len(seen) != len(batch) {
					t.Fatal("incomplete grouping")
				}
				t.Logf("order=%s mode=%s logical=%d unique=%d groups=%d provisional=%d features=%d stored=%d purity_bytes=%d group_cpu=%s stage_cpu=%s proof_cpu=%s", order, mode, total, len(batch), len(groups), clusters, features, stored, groupPurity, groupCPU, stageCPU, proofCPU)
			}
		})
	}
}
