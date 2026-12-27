package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"math/bits"
	"os"
	"path/filepath"
	"testing"
	"time"
)

const k2475 = 6

func ringColumns2475() []uint64 {
	v := make([]uint64, 2*k2475)
	for i := 0; i < k2475; i++ {
		v[i] = 1 << i
		v[k2475+i] = v[i] | 1<<((i+1)%k2475)
	}
	return v
}
func binaryRank2475(cols []uint64, loss uint64) int {
	var basis [k2475]uint64
	rank := 0
	for j, v := range cols {
		if loss>>j&1 != 0 {
			continue
		}
		for v != 0 {
			i := bits.Len64(v) - 1
			if basis[i] == 0 {
				basis[i] = v
				rank++
				break
			}
			v ^= basis[i]
		}
	}
	return rank
}

type pair2475 struct{ dst, a, b int }

func ringSteps2475(cols []uint64, loss uint64) ([][]pair2475, bool) {
	known := (uint64(1<<len(cols)) - 1) &^ loss
	var stages [][]pair2475
	for known != uint64(1<<len(cols))-1 {
		var round []pair2475
		for j, c := range cols {
			if known>>j&1 != 0 {
				continue
			}
			found := false
			for a := range cols {
				if known>>a&1 == 0 {
					continue
				}
				for b := a + 1; b < len(cols); b++ {
					if known>>b&1 != 0 && cols[a]^cols[b] == c {
						round = append(round, pair2475{j, a, b})
						found = true
						break
					}
				}
				if found {
					break
				}
			}
		}
		if len(round) == 0 {
			return stages, false
		}
		for _, p := range round {
			known |= 1 << p.dst
		}
		stages = append(stages, round)
	}
	return stages, true
}

type physical2475 struct {
	paths                                 []string
	cols                                  [][]byte
	hash                                  [][32]byte
	pages                                 [][][32]byte
	allocated, proofBytes, proofAllocated int64
}

func writePhysical2475(t *testing.T, where string, cols [][]byte) *physical2475 {
	t.Helper()
	p := &physical2475{cols: cols}
	if e := os.MkdirAll(where, 0700); e != nil {
		t.Fatal(e)
	}
	for i, b := range cols {
		path := filepath.Join(where, fmt.Sprint(i))
		if e := os.WriteFile(path, b, 0600); e != nil {
			t.Fatal(e)
		}
		p.paths = append(p.paths, path)
		p.hash = append(p.hash, sha256.Sum256(b))
		var pages [][32]byte
		for off := 0; off < len(b); off += 4096 {
			pages = append(pages, sha256.Sum256(b[off:off+4096]))
		}
		p.pages = append(p.pages, pages)
		proof := append([]byte(nil), p.hash[i][:]...)
		for _, h := range pages {
			proof = append(proof, h[:]...)
		}
		proofPath := path + ".proof"
		if e := os.WriteFile(proofPath, proof, 0600); e != nil {
			t.Fatal(e)
		}
		check, e := os.ReadFile(proofPath)
		if e != nil || !bytes.Equal(check, proof) {
			t.Fatal("serialized proof metadata", e)
		}
		p.allocated += allocatedSize(path)
		p.proofAllocated += allocatedSize(proofPath)
		p.proofBytes += int64(len(proof))
	}
	return p
}
func (p *physical2475) read(t *testing.T, j, off, n int) []byte {
	t.Helper()
	f, e := os.Open(p.paths[j])
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	b := make([]byte, n)
	m, e := f.ReadAt(b, int64(off))
	if e != nil && e != io.EOF || m != n {
		t.Fatal("helper read", e, m)
	}
	if off == 0 && n == len(p.cols[j]) {
		if sha256.Sum256(b) != p.hash[j] {
			t.Fatal("helper digest")
		}
	} else {
		if n != 4096 || off%4096 != 0 || sha256.Sum256(b) != p.pages[j][off/4096] {
			t.Fatal("helper page digest")
		}
	}
	return b
}
func rsCols2475(data [][]byte, m int) [][]byte {
	out := append([][]byte(nil), data...)
	for r := 0; r < m; r++ {
		p := make([]byte, len(data[0]))
		for j, d := range data {
			protMulAdd(p, d, protCoef(k2475, k2475+r, j))
		}
		out = append(out, p)
	}
	return out
}
func ringCols2475(data [][]byte) [][]byte {
	out := append([][]byte(nil), data...)
	for j := range data {
		p := bytes.Clone(data[j])
		protMulAdd(p, data[(j+1)%len(data)], 1)
		out = append(out, p)
	}
	return out
}
func repair2475(t *testing.T, p *physical2475, loss uint64, off, n int, ring bool) (int64, int, int) {
	t.Helper()
	cache := map[int][]byte{}
	var calls, depth int
	read := func(i int) []byte {
		if b, ok := cache[i]; ok {
			return b
		}
		if loss>>i&1 != 0 {
			t.Fatal("erased helper used")
		}
		b := p.read(t, i, off, n)
		cache[i] = b
		calls++
		return b
	}
	if ring {
		stages, ok := ringSteps2475(ringColumns2475(), loss)
		if !ok {
			t.Fatal("ring unexpectedly undecodable")
		}
		depth = len(stages)
		for _, stage := range stages {
			for _, step := range stage {
				b := bytes.Clone(read(step.a))
				protMulAdd(b, read(step.b), 1)
				if !bytes.Equal(b, p.cols[step.dst][off:off+n]) {
					t.Fatal("local reconstruction")
				}
				cache[step.dst] = b
			}
		}
	} else {
		var use []int
		for j := range p.cols {
			if loss>>j&1 == 0 {
				use = append(use, j)
				if len(use) == k2475 {
					break
				}
			}
		}
		inv, e := protDecoder(k2475, use)
		if e != nil {
			t.Fatal("native parity inverse", e)
		}
		depth = 1
		for j := 0; j < k2475; j++ {
			if loss>>j&1 != 0 {
				b := make([]byte, n)
				for i, h := range use {
					protMulAdd(b, read(h), inv[j][i])
				}
				cache[j] = b
			}
		}
		for j := k2475; j < len(p.cols); j++ {
			if loss>>j&1 != 0 {
				b := make([]byte, n)
				for i := 0; i < k2475; i++ {
					protMulAdd(b, read(i), protCoef(k2475, j, i))
				}
				cache[j] = b
			}
		}
	}
	for j := range p.cols {
		if loss>>j&1 != 0 && !bytes.Equal(cache[j], p.cols[j][off:off+n]) {
			t.Fatal("exact recovered missing column")
		}
	}
	return int64(calls * n), calls, depth
}
func TestBacklogRingLocalRepair2475(t *testing.T) {
	cols := ringColumns2475()
	var rankFull, peel int
	var totalBy, successBy [13]int
	var maxDepth int
	for loss := uint64(0); loss < 1<<len(cols); loss++ {
		count := bits.OnesCount64(loss)
		totalBy[count]++
		rank := binaryRank2475(cols, loss) == k2475
		st, ok := ringSteps2475(cols, loss)
		if rank != ok {
			t.Fatal("rank and local repair differ", loss)
		}
		if ok {
			rankFull++
			peel++
			successBy[count]++
			maxDepth = max(maxDepth, len(st))
		}
		if count <= 2 && !ok {
			t.Fatal("guaranteed two losses violated")
		}
	}
	t.Logf("ring matrix all=%d rankFull=%d easyRepair=%d successByErasure=%v allByErasure=%v maxSequentialRounds=%d", 1<<len(cols), rankFull, peel, successBy, totalBy, maxDepth)
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	if e != nil {
		t.Fatal(e)
	}
	elf, e := os.ReadFile("/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/go")
	if e != nil {
		t.Fatal(e)
	}
	for _, size := range []int{16, 64} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			builder, e := s.newPackBuilder(tierHot, nil, size)
			if e != nil {
				t.Fatal(e)
			}
			for j := 0; j < size; j++ {
				b := raw
				if j%2 != 0 {
					b = elf
				}
				at := j * 65536
				p := b[at : at+65536]
				builder.Add(sha256.Sum256(p), p)
			}
			path, _, e := builder.Finish()
			if e != nil {
				t.Fatal(e)
			}
			defer os.Remove(path)
			if _, _, e = verifyPackFile(path); e != nil {
				t.Fatal(e)
			}
			pack, e := os.ReadFile(path)
			if e != nil {
				t.Fatal(e)
			}
			width := ((len(pack)+k2475-1)/k2475 + 4095) / 4096 * 4096
			pad := make([]byte, k2475*width)
			copy(pad, pack)
			var data [][]byte
			for j := 0; j < k2475; j++ {
				data = append(data, pad[j*width:(j+1)*width])
			}
			var arms []struct {
				name string
				ring bool
				p    *physical2475
			}
			root := t.TempDir()
			arms = append(arms, struct {
				name string
				ring bool
				p    *physical2475
			}{"nativeRS6+2", false, writePhysical2475(t, filepath.Join(root, "rs2"), rsCols2475(data, 2))}, struct {
				name string
				ring bool
				p    *physical2475
			}{"nativeRS6+6", false, writePhysical2475(t, filepath.Join(root, "rs6"), rsCols2475(data, 6))}, struct {
				name string
				ring bool
				p    *physical2475
			}{"ring6+6", true, writePhysical2475(t, filepath.Join(root, "ring"), ringCols2475(data))})
			for _, a := range arms {
				for _, n := range []int{4096, width} {
					off := 0
					if n == 4096 {
						off = (width / 4096 / 2) * 4096
					}
					var helper int64
					var calls, depth, cases int
					start := time.Now()
					// Same data-node erasures, fair guaranteed-loss comparison. Separate all
					// ring symbol cases exhaustively checked via rank/peel above.
					for i := 0; i < k2475; i++ {
						for j := i; j < k2475; j++ {
							loss := uint64(1<<i | 1<<j)
							b, c, d := repair2475(t, a.p, loss, off, n, a.ring)
							helper += b
							calls += c
							depth = max(depth, d)
							cases++
						}
					}
					t.Logf("pack=%d geometry=%s width=%d physicalPayload=%d dataAllocated=%d proofBytes=%d proofAllocated=%d readLen=%d cases=%d helperBytes=%d helperReads=%d maxRound=%d wall=%s", len(pack), a.name, width, len(a.p.cols)*width, a.p.allocated, a.p.proofBytes, a.p.proofAllocated, n, cases, helper, calls, depth, time.Since(start))
				}
			}
			if !bytes.Equal(bytes.Join(data, nil)[:len(pack)], pack) {
				t.Fatal("native pack identity")
			}
		})
	}
}
