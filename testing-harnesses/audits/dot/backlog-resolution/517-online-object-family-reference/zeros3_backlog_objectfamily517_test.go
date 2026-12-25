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

func cpu517() time.Duration {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		panic(e)
	}
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}

type object517 struct {
	raw   []byte
	list  []compactCandidate
	label int
}
type group517 struct {
	list    []compactCandidate
	objects int
	size    int64
}

func classify517(objs []object517, prefix bool) ([][]compactCandidate, int, int64) {
	first := map[uint64]int{}
	var groups []group517
	var features int64
	for _, ob := range objs {
		b := ob.raw
		lvl := uint8(9)
		if prefix {
			b = b[:min(len(b), 256<<10)]
			lvl = 7
		}
		fs := rsNorm(rsScan(nil, b, 0, len(b)-rsWindow+1, 0, &lvl, 8192), lvl)
		features += int64(len(fs))
		votes := map[int]int{}
		for _, f := range fs {
			if j, ok := first[f.h]; ok {
				votes[j]++
			}
		}
		best, second, chosen := 0, 0, -1
		for j, n := range votes {
			if n > best || n == best && (chosen < 0 || j < chosen) {
				second = best
				best = n
				chosen = j
			} else if n > second {
				second = n
			}
		}
		if best < max(8, len(fs)/16) || best*5 <= second*6 {
			chosen = -1
		}
		if chosen < 0 {
			chosen = len(groups)
			groups = append(groups, group517{})
		}
		g := &groups[chosen]
		g.objects++
		g.list = append(g.list, ob.list...)
		for _, c := range ob.list {
			g.size += c.size
		}
		for _, f := range fs {
			if _, ok := first[f.h]; !ok {
				first[f.h] = chosen
			}
		}
	}
	var out [][]compactCandidate
	var rest []compactCandidate
	for _, g := range groups {
		if g.objects >= 2 && g.size >= relatedMin {
			out = append(out, g.list)
		} else {
			rest = append(rest, g.list...)
		}
	}
	if len(rest) > 0 {
		out = append([][]compactCandidate{rest}, out...)
	}
	return out, len(groups), features
}
func label517(objs []object517) [][]compactCandidate {
	groups := make([][]compactCandidate, 4)
	for _, o := range objs {
		groups[o.label] = append(groups[o.label], o.list...)
	}
	return groups
}
func TestBacklogObjectFamily517(t *testing.T) {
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
			var objects []object517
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
					ob := object517{raw: raw, label: k}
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
						c := compactCandidate{sum: id, size: int64(len(b))}
						batch = append(batch, c)
						ob.list = append(ob.list, c)
						total += int64(len(b))
					}
					ch.release()
					objects = append(objects, ob)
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
			for _, mode := range []string{"arrival", "label-control", "online-full-object", "online-prefix-object"} {
				at := cpu517()
				var groups [][]compactCandidate
				var clusters int
				var features int64
				switch mode {
				case "arrival":
					groups = [][]compactCandidate{batch}
				case "label-control":
					groups = label517(objects)
				case "online-full-object", "online-prefix-object":
					groups, clusters, features = classify517(objects, mode == "online-prefix-object")
				}
				groupCPU := cpu517() - at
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
					at = cpu517()
					path, _, e := s.stagePack(tierHot, g, read, func(_ compactCandidate, e error) error { return e }, newBlockCompressor(true, 0))
					stageCPU += cpu517() - at
					if e != nil {
						t.Fatal(e)
					}
					proof := map[[32]byte]bool{}
					at = cpu517()
					pi, _, e := verifyPackFileWhile(path, func(r packEntry, logical, stored []byte) bool {
						if want, ok := data[r.sha]; ok {
							if !bytes.Equal(want, logical) {
								return false
							}
							proof[r.sha] = true
						}
						return true
					})
					proofCPU += cpu517() - at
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
