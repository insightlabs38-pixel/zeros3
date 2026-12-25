package main

import (
	"bufio"
	"bytes"
	"crypto/md5"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"testing"
	"time"
)

type repmax1123Chunk struct {
	sum [32]byte
	n   int
}

func repmax1123Cut(b []byte, c ContentDefinedChunker) (out []repmax1123Chunk, err error) {
	h := sha256.New()
	pos := 0
	add := func(p []byte) error {
		if len(p) == 0 || len(p) > len(b)-pos || !bytes.Equal(b[pos:pos+len(p)], p) {
			return fmt.Errorf("exact chunk coverage at %d", pos)
		}
		h.Write(p)
		out = append(out, repmax1123Chunk{sha256.Sum256(p), len(p)})
		pos += len(p)
		return nil
	}
	if c == nil {
		for pos < len(b) {
			n := findCDCBoundary(b[pos:])
			if err := add(b[pos : pos+n]); err != nil {
				return nil, err
			}
		}
	} else {
		r := c.NewChunkReader(bufio.NewReaderSize(bytes.NewReader(b), c.GetMaximumPeekSizeBytes()))
		for {
			p, e := r.ReadNextChunk()
			if e == io.EOF {
				break
			}
			if e != nil {
				return nil, e
			}
			if err := add(p); err != nil {
				return nil, err
			}
		}
	}
	if pos != len(b) || !bytes.Equal(h.Sum(nil), sha256Bytes1123(b)) {
		return nil, fmt.Errorf("whole identity")
	}
	return out, nil
}
func sha256Bytes1123(b []byte) []byte { x := sha256.Sum256(b); return x[:] }

func repmax1123Resume(b []byte, c ContentDefinedChunker, full []repmax1123Chunk) (int, error) {
	boundaries := map[int]int{}
	at := 0
	for i, v := range full {
		boundaries[at] = i
		at += v.n
	}
	matched := 0
	for _, offset := range []int{len(b) / 4, len(b) / 2, 3 * len(b) / 4} {
		r := bytes.NewReader(b[offset:])
		br := bufio.NewReaderSize(r, c.GetMaximumPeekSizeBytes())
		err := c.DiscardUpToGuaranteedChunk(br)
		if err == io.EOF {
			continue
		}
		if err != nil {
			return matched, err
		}
		pos := len(b) - r.Len() - br.Buffered()
		i, ok := boundaries[pos]
		if !ok || pos < offset {
			return matched, fmt.Errorf("noncanonical resume at %d", pos)
		}
		cr := c.NewChunkReader(br)
		for _, want := range full[i:] {
			p, err := cr.ReadNextChunk()
			if err != nil || len(p) != want.n || sha256.Sum256(p) != want.sum {
				return matched, fmt.Errorf("resume suffix identity at %d", pos)
			}
			pos += len(p)
		}
		if _, err := cr.ReadNextChunk(); err != io.EOF {
			return matched, fmt.Errorf("resume EOF")
		}
		matched++
	}
	return matched, nil
}

func TestBacklogRepMax1123(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_1123_ROOT")
	file := func(p string) string { return filepath.Join(root, p) }
	// Same five real object families, with independently pinned source identities.
	cases := []struct {
		name, a, b, member, as, bs string
		gzip                       bool
	}{
		{"Go", file("wholetrace47/corpus/410606201f1b97f87b007ecedd0cd6629031b185.go.txt"), file("wholetrace47/corpus/6a8f18084021014b79f5b379c56c77554baa746e.go.txt"), "", "4d4a1dfb12f6459d594a1c5edfe3e7bb67669f2b744de7f4355a7f9ee61bd38e", "d99faaf941f7eba01e49c92c492ff841d600969bf257c5dcc057abae0d9af92a", false},
		{"ELF", file("elf116-corpus/rg-15.0.0.elf"), file("elf116-corpus/rg-15.1.0.elf"), "", "0ba0eb29936b942e281d2745cd0cfff2c7e1eca84c165f01ee2666f238e56399", "ebeaf56f8a25e102e9419933423738b3a2a613a444fd749d695e15eba53f71f2", false},
		{"DEX", file("dex111-corpus/calendar-23.dex"), file("dex111-corpus/calendar-25.dex"), "", "5c009729c5e6bbb6f0261f01747861dc30199d12d4b87393d55ce2489391c12a", "476bec7e7dc25f8dd105d808e0e54681c721ee5fe6e1fc9826e3c083a73d41ce", false},
		{"zstd-tar", file("elf116-corpus/zstd-1.5.6.tar.gz"), file("elf116-corpus/zstd-1.5.7.tar.gz"), "", "89f406d3b7a499e935882397536642d394f52b085281072e44aaada0550c19c2", "f1cb05ca79a264c240772c789429fc6ecd0d9e5fcd8be5fdeb98338841d65d2c", true},
		{"TS-tsc", "/tmp/zs-ts528-corpus/4.3.2.tgz", "/tmp/zs-ts528-corpus/4.3.3.tgz", "package/lib/tsc.js", "a9f6021a93904b72bcb46581398c7358633436e4d9c825fd0072c1b3d48b10c3", "c58168d4add063b45a8241ec549f5f91c1e613325c24a8cfb8b7c113d38276e3", true},
	}
	nativeGear := &GearTable{values: gearTable}
	protocolGear := &GearTable{}
	// Standardized rolling hash constants, not used for content identity.
	for i := range protocolGear.values {
		v := md5.Sum([]byte{byte(i)})
		protocolGear.values[i] = binary.BigEndian.Uint64(v[:8])
	}
	type arm struct {
		name string
		c    ContentDefinedChunker
		min  int
		gear *GearTable
	}
	arms := []arm{{"stock", nil, 0, nil}}
	for _, g := range []struct {
		name string
		gear *GearTable
	}{{"same-gear", nativeGear}, {"literal-reapi-gear", protocolGear}, {"official-vector-gear", &FastContentDefinedChunkerGearTable}} {
		for _, m := range []int{40 << 10, 48 << 10, 56 << 10, 256 << 10} {
			arms = append(arms, arm{fmt.Sprintf("%s-%d", g.name, m), NewRepMaxContentDefinedChunker(g.gear, m, 8*m), m, g.gear})
		}
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			read := func(path string) []byte {
				if c.gzip {
					return seg541Gzip(t, path, c.member)
				}
				b, e := os.ReadFile(path)
				if e != nil {
					t.Fatal(e)
				}
				return b
			}
			a, b := read(c.a), read(c.b)
			if fmt.Sprintf("%x", sha256.Sum256(a)) != c.as || fmt.Sprintf("%x", sha256.Sum256(b)) != c.bs {
				t.Fatal("corpus pin")
			}
			// Short real source prefix validates optimized and simple independent reference implementations.
			sample := a[:min(len(a), 768<<10)]
			for _, x := range arms[1:] {
				fast, e := repmax1123Cut(sample, x.c)
				if e != nil {
					t.Fatal(e)
				}
				slow, e := repmax1123Cut(sample, NewSimpleRepMaxContentDefinedChunker(x.gear, x.min, 8*x.min))
				if e != nil || len(fast) != len(slow) {
					t.Fatal("simple reference", e)
				}
				for i := range fast {
					if fast[i] != slow[i] {
						t.Fatal("reference boundary", i)
					}
				}
			}
			for trial := 0; trial < 3; trial++ {
				for j := range arms {
					x := arms[(j+trial)%len(arms)]
					at := time.Now()
					base, e := repmax1123Cut(a, x.c)
					if e != nil {
						t.Fatal(e)
					}
					target, e := repmax1123Cut(b, x.c)
					if e != nil {
						t.Fatal(e)
					}
					elapsed := time.Since(at)
					seen := map[[32]byte]bool{}
					for _, z := range base {
						seen[z.sum] = true
					}
					missing, missOccurrence, missCount := 0, 0, 0
					lengths := make([]int, 0, len(target))
					uniq := map[[32]byte]bool{}
					for _, z := range target {
						if x.min > 0 && len(b) >= x.min && (z.n < x.min || z.n >= 2*x.min) {
							t.Fatalf("RepMax size %d outside [%d,%d)", z.n, x.min, 2*x.min)
						}
						lengths = append(lengths, z.n)
						if !seen[z.sum] {
							missOccurrence += z.n
							if !uniq[z.sum] {
								missing += z.n
								missCount++
								uniq[z.sum] = true
							}
						}
					}
					sort.Ints(lengths)
					// Exact geometry under uniform legal 4 KiB request starts.
					// Sum interval intersection counts for each logical chunk.
					// This is not a serving/verification or device-read measurement.
					width := min(4096, len(b))
					positions := len(b) - width + 1
					var sumBytes, sumChunks int64
					off := 0
					for _, z := range target {
						starts := max(0, min(off+z.n-1, positions-1)-max(0, off-width+1)+1)
						sumBytes += int64(starts) * int64(z.n)
						sumChunks += int64(starts)
						off += z.n
					}
					resumed := 0
					if x.c != nil && trial == 0 {
						resumed, e = repmax1123Resume(b, x.c, target)
						if e != nil {
							t.Fatal(e)
						}
					}
					t.Logf("repmax1123 family=%s arm=%s trial=%d base_chunks=%d target_chunks=%d mean_target=%d min=%d p95=%d max=%d target_bytes=%d missing_unique=%d missing_occurrence=%d missing_count=%d directory_estimate=%d uniform4k_touched_bytes=%.3f uniform4k_touched_chunks=%.6f cut_and_proof_ns=%d exact_resume=%d", c.name, x.name, trial, len(base), len(target), len(b)/len(target), lengths[0], lengths[(len(lengths)-1)*95/100], lengths[len(lengths)-1], len(b), missing, missOccurrence, missCount, 36*len(target), float64(sumBytes)/float64(positions), float64(sumChunks)/float64(positions), elapsed.Nanoseconds(), resumed)
				}
			}
		})
	}
}
