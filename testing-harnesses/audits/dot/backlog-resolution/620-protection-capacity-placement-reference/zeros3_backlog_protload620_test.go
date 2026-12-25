package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

type pack620 struct {
	id   string
	size int64
}

func allocation620(g protGeom, j int) int64 {
	return (g.fileLen(j, 1, false) + protPage - 1) / protPage * protPage
}
func place620(t *testing.T, item pack620, cfg *protectConfig, groups []string, loads []int64, cap []int64, adaptive bool) ([]int, int) {
	g := cfg.geom(item.size)
	if !g.valid() {
		t.Fatal("native geometry")
	}
	n := len(groups)
	id, e := decodeHexSHA256(item.id)
	if e != nil {
		t.Fatal(e)
	}
	start := int(binary.BigEndian.Uint64(id[:8]) % uint64(n))
	busy := make([]bool, n)
	byGroup := map[string]int{}
	where := make([]int, g.k+g.m)
	for j := range where {
		where[j] = -1
		if g.colBytes(j) == 0 {
			continue
		}
		at := -1
		size := allocation620(g, j)
		for r := range n {
			d := (start + j + r) % n
			if busy[d] {
				continue
			}
			if at < 0 || byGroup[groups[d]] < byGroup[groups[at]] {
				at = d
				continue
			}
			if adaptive && byGroup[groups[d]] == byGroup[groups[at]] && float64(loads[d]+size)/float64(cap[d]) < float64(loads[at]+size)/float64(cap[at]) {
				at = d
			}
		}
		if at < 0 {
			t.Fatal("insufficient domains")
		}
		busy[at] = true
		byGroup[groups[at]]++
		where[j] = at
		loads[at] += size
	}
	return where, protTolerates(byGroup, g.m)
}
func use620(load, cap []int64) (maxU, minU, dev float64) {
	minU = math.Inf(1)
	var total, capacity int64
	for i, v := range load {
		total += v
		capacity += cap[i]
		u := float64(v) / float64(cap[i])
		maxU = max(maxU, u)
		minU = min(minU, u)
	}
	mean := float64(total) / float64(capacity)
	for i, v := range load {
		d := float64(v)/float64(cap[i]) - mean
		dev += d * d
	}
	return maxU, minU, math.Sqrt(dev / float64(len(load)))
}
func TestBacklogProtectionLoad620(t *testing.T) {
	var inventories [][]pack620
	for k, target := range []int64{256 << 10, 1 << 20, 4 << 20} {
		func() {
			old, oldMin := segTargetBytes, segMinSealBytes
			defer func() { segTargetBytes, segMinSealBytes = old, oldMin }()
			segTargetBytes, segMinSealBytes = target, target/4
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			// Three differently-sized native cohorts drawn from complete real package bytes.
			versions := []string{"2.0.9", "3.9.10", "4.3.3"}
			whole, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_620_TS"), versions[k]+".tgz"))
			if e != nil {
				t.Fatal(e)
			}
			for i, off := 0, 0; off < len(whole); i++ {
				size := min(len(whole)-off, ((i*31337)%300000)+4096)
				body := whole[off : off+size]
				off += size
				done := s.beginOp()
				ing, e := s.ingestStream(bytes.NewReader(body), true, ingestOptions{size: int64(size), overlapFlush: true})
				if e == nil {
					_, e = s.commitIngested("b", fmt.Sprintf("source/real-%06d", i), ing, "application/octet-stream", nil, putCondition{})
				}
				done()
				if e != nil {
					t.Fatal(e)
				}
			}
			// Controlled compressible and incompressible mixed sizes to widen actual pack geometry.
			rng := rand.New(rand.NewPCG(uint64(620+k), 19))
			for i := 0; i < 64; i++ {
				size := ((i * 65537) % 260000) + 1024
				body := make([]byte, size)
				for j := range body {
					if i%3 == 0 {
						body[j] = byte(rng.Uint32())
					} else {
						body[j] = byte((j + i) % 251)
					}
				}
				done := s.beginOp()
				ing, e := s.ingestStream(bytes.NewReader(body), true, ingestOptions{size: int64(size), overlapFlush: true})
				if e == nil {
					_, e = s.commitIngested("b", fmt.Sprintf("control/%06d", i), ing, "application/octet-stream", nil, putCondition{})
				}
				done()
				if e != nil {
					t.Fatal(e)
				}
			}
			s.sealSegments()
			vr, e := s.Verify(true)
			if e != nil || !vr.OK() {
				t.Fatal("source deep", e, vr.Issues)
			}
			files, e := listPackInventory(s.root, s.formatSnapshot().StoreFormatVersion)
			if e != nil {
				t.Fatal(e)
			}
			var actual []pack620
			var bytes int64
			for _, f := range files {
				fi, e := os.Stat(f.path)
				if e != nil {
					t.Fatal(e)
				}
				_, _, e = verifyPackFile(f.path)
				if e != nil {
					t.Fatal(e)
				}
				actual = append(actual, pack620{strings.TrimSuffix(filepath.Base(f.path), packFileSuffix), fi.Size()})
				bytes += fi.Size()
			}
			if len(actual) < 1 {
				t.Fatal("no native packs")
			}
			t.Logf("real_native cohort=%d target_bytes=%d source_bytes=%d actual_packs=%d actual_pack_bytes=%d deep=true", k, target, len(whole), len(actual), bytes)
			inventories = append(inventories, actual)
		}()
	}
	all := slices.Concat(inventories...)
	inventories = append(inventories, all)
	groupsUnique := []string{"a", "b", "c", "d", "e", "f", "g", "h"}
	groupsPaired := []string{"a", "a", "b", "b", "c", "c", "d", "d"}
	for idx, inv := range inventories {
		for _, prof := range []struct {
			name   string
			groups []string
			cap    []int64
		}{{"equal", groupsUnique, []int64{1, 1, 1, 1, 1, 1, 1, 1}}, {"heterogeneous", groupsUnique, []int64{1, 2, 1, 3, 1, 2, 1, 3}}, {"paired", groupsPaired, []int64{1, 2, 1, 3, 1, 2, 1, 3}}} {
			cfg := &protectConfig{K: 4, M: 2, Slice: protDefaultSlice, Column: protDefaultColumn, Domains: make([]protDomainConf, len(prof.groups))}
			for i, g := range prof.groups {
				cfg.Domains[i].Group = g
			}
			var maxStock, maxAdaptive, devStock, devAdaptive float64
			wins := 0
			for trial := 0; trial < 32; trial++ {
				items := slices.Clone(inv)
				rng := rand.New(rand.NewPCG(uint64(idx*100+trial), 620))
				rng.Shuffle(len(items), func(i, j int) { items[i], items[j] = items[j], items[i] })
				stock, adaptive := make([]int64, len(prof.groups)), make([]int64, len(prof.groups))
				var need int64
				for _, p := range items {
					g := cfg.geom(p.size)
					need += g.allocated(false)
					before := slices.Clone(stock)
					after := slices.Clone(adaptive)
					x, tx := place620(t, p, cfg, prof.groups, stock, prof.cap, false)
					y, ty := place620(t, p, cfg, prof.groups, adaptive, prof.cap, true)
					if ty != tx || ty < cfg.tolerates(g) {
						t.Fatal("group tolerance differs", x, y, tx, ty)
					}
					var sx, sy int64
					for i := range stock {
						sx += stock[i] - before[i]
						sy += adaptive[i] - after[i]
					}
					if sx != g.allocated(false) || sy != sx {
						t.Fatal("native geometry allocation mismatch")
					}
				}
				var sumX, sumY int64
				for i := range stock {
					sumX += stock[i]
					sumY += adaptive[i]
				}
				if sumX != need || sumY != need {
					t.Fatal("total bytes")
				}
				mx, _, dx := use620(stock, prof.cap)
				my, _, dy := use620(adaptive, prof.cap)
				maxStock += mx
				maxAdaptive += my
				devStock += dx
				devAdaptive += dy
				if my < mx {
					wins++
				}
			}
			t.Logf("reference cohort=%d profile=%s actual_packs=%d trials=32 lower_peak=%d mean_peak_ratio=%.6f mean_deviation_ratio=%.6f", idx, prof.name, len(inv), wins, maxAdaptive/maxStock, devAdaptive/max(1, devStock))
		}
	}
}
