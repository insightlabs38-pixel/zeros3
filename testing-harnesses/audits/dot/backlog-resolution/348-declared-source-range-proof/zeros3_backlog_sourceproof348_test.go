package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestBacklogSourceProof348(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	for _, f := range []struct{ name, dir, file string }{{"go-pcg", "go-large-64MiB", "data.bin"}, {"numpy-pcg", "python-large-64MiB", "array.npy"}} {
		t.Run(f.name, func(t *testing.T) {
			dir := filepath.Join(root, "producer79/generated", f.dir)
			raw, e := os.ReadFile(filepath.Join(dir, "source.json"))
			if e != nil {
				t.Fatal(e)
			}
			var spec SourceSpec
			if e = json.Unmarshal(raw, &spec); e != nil {
				t.Fatal(e)
			}
			r, e := spec.recipe()
			if e != nil {
				t.Fatal(e)
			}
			file, e := os.Open(filepath.Join(dir, f.file))
			if e != nil {
				t.Fatal(e)
			}
			defer file.Close()
			fi, e := file.Stat()
			if e != nil || fi.Size() != r.size {
				t.Fatal("actual producer length", e)
			}
			const window = 1 << 20
			widths := []int64{4 << 10, 64 << 10, 256 << 10, 1 << 20}
			tables := make(map[int64][][32]byte)
			a, b := make([]byte, window), make([]byte, window)
			whole := sha256.New()
			at := time.Now()
			for off := int64(0); off < r.size; off += window {
				n := min(int64(window), r.size-off)
				x, y := a[:n], b[:n]
				if e = r.read(x, off, nil); e != nil {
					t.Fatal("native generator", e)
				}
				if k, e := file.ReadAt(y, off); e != nil || k != len(y) || !bytes.Equal(x, y) {
					t.Fatal("actual producer full exact", off, k, e)
				}
				whole.Write(x)
				for _, w := range widths {
					for i := int64(0); i < n; i += w {
						tables[w] = append(tables[w], sha256.Sum256(x[i:min(i+w, n)]))
					}
				}
			}
			t.Logf("family=%s actual_producer_bytes=%d whole_sha=%x native_recipe_bytes=%d fused_generation_and_oracle_wall=%s", f.name, r.size, whole.Sum(nil), len(r.marshal()), time.Since(at))
			rng := rand.New(rand.NewPCG(348, 18))
			var offsets []int64
			for i := 0; i < 128; i++ {
				offsets = append(offsets, rng.Int64N(r.size-4096))
			}
			oracle := make([][]byte, len(offsets))
			for i, o := range offsets {
				oracle[i] = make([]byte, 4096)
				if k, e := file.ReadAt(oracle[i], o); e != nil || k != 4096 {
					t.Fatal(e, k)
				}
			}
			for _, w := range widths {
				var rootData []byte
				rootData = binary.LittleEndian.AppendUint64(rootData, uint64(r.size))
				rootData = binary.LittleEndian.AppendUint64(rootData, uint64(w))
				table := tables[w]
				pages := [][]byte{}
				pageIDs := [][32]byte{}
				const per = 1024
				batch := []compactCandidate{}
				payload := map[[32]byte][]byte{}
				add := func(p []byte) [32]byte {
					k := sha256.Sum256(p)
					if payload[k] == nil {
						payload[k] = bytes.Clone(p)
						batch = append(batch, compactCandidate{sum: k, size: int64(len(p))})
					}
					return k
				}
				for i := 0; i < len(table); i += per {
					var p []byte
					for _, h := range table[i:min(i+per, len(table))] {
						p = append(p, h[:]...)
					}
					pages = append(pages, p)
					k := add(p)
					pageIDs = append(pageIDs, k)
					rootData = append(rootData, k[:]...)
				}
				rootID := add(rootData)
				s, e := OpenStore(t.TempDir())
				if e != nil {
					t.Fatal(e)
				}
				read := func(k [32]byte) ([]byte, error) {
					p, ok := payload[k]
					if !ok {
						return nil, fmt.Errorf("unknown proof piece")
					}
					return p, nil
				}
				p, _, e := s.stagePack(tierHot, batch, read, func(_ compactCandidate, e error) error { return e }, newBlockCompressor(true, 0))
				if e != nil {
					t.Fatal(e)
				}
				seen := map[[32]byte]bool{}
				info, _, e := verifyPackFileWhile(p, func(x packEntry, logical, stored []byte) bool {
					if isPackDict(x.codec) {
						return true
					}
					want, ok := payload[x.sha]
					if ok && bytes.Equal(logical, want) {
						seen[x.sha] = true
						return true
					}
					return false
				})
				if e != nil || len(seen) != len(batch) {
					t.Fatal("native proof component pack exact", e, len(seen), len(batch))
				}
				s.Close()
				var plainWall, proofWall time.Duration
				var generated, proofRead int64
				pbuf := make([]byte, w)
				for i, o := range offsets {
					v := make([]byte, 4096)
					at := time.Now()
					if e = r.read(v, o, nil); e != nil {
						t.Fatal(e)
					}
					plainWall += time.Since(at)
					if !bytes.Equal(v, oracle[i]) {
						t.Fatal("baseline range exact")
					}
					at = time.Now()
					var out []byte
					// Root digest is known; verify only pages touched and their generated
					// leaf blocks. No new format; table is reference in memory.
					if sha256.Sum256(rootData) != rootID {
						t.Fatal("proof root")
					}
					proofRead += int64(len(rootData))
					for k := o / w; k <= (o+4095)/w; k++ {
						page := int(k) / per
						row := int(k) % per
						if sha256.Sum256(pages[page]) != pageIDs[page] || !bytes.Equal(pageIDs[page][:], rootData[16+32*page:16+32*(page+1)]) {
							t.Fatal("exact proof page")
						}
						proofRead += int64(len(pages[page]))
						start := k * w
						l := min(w, r.size-start)
						block := pbuf[:l]
						if e = r.read(block, start, nil); e != nil {
							t.Fatal(e)
						}
						digest := sha256.Sum256(block)
						if !bytes.Equal(digest[:], pages[page][32*row:32*(row+1)]) {
							t.Fatal("exact generated block proof")
						}
						generated += l
						lo, hi := max(o, start), min(o+4096, start+l)
						out = append(out, block[lo-start:hi-start]...)
					}
					proofWall += time.Since(at)
					if !bytes.Equal(out, oracle[i]) {
						t.Fatal("verified range exact")
					}
				}
				t.Logf("family=%s width=%d leaf_count=%d proof_pages=%d root_bytes=%d actual_native_proof_pack_bytes=%d requested_bytes=%d generated_for_proof=%d proof_metadata_bytes_inspected=%d plain_wall=%s verified_wall=%s", f.name, w, len(table), len(pages), len(rootData), info.size, len(offsets)*4096, generated, proofRead, plainWall, proofWall)
			}
		})
	}
}
