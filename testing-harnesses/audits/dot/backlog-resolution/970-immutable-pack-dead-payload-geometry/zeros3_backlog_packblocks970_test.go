package main

import (
	"bytes"
	"crypto/sha256"
	"io"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func ceil970(x, n int64) int64 { return (x + n - 1) / n * n }
func TestBacklogPackBlocks970(t *testing.T) {
	w := os.Getenv("ZEROS3_BACKLOG_970_ROOT")
	for _, c := range []struct{ name, path string }{
		{"ELF", "elf116-corpus/rg-14.1.1.elf"},
		{"DEX", "dex111-corpus/calendar-23.dex"},
		{"Go", "wholetrace47/corpus/6a8f18084021014b79f5b379c56c77554baa746e.go.txt"},
		{"CLDR", "ingest84/corpus/real-cldr-crd-concat"},
		{"APK", "dex111-corpus/loop-20300.apk"},
		{"LAZ", "rows122/data/pdal-autzen-real.laz"},
	} {
		t.Run(c.name, func(t *testing.T) {
			f, e := os.Open(filepath.Join(w, c.path))
			if e != nil {
				t.Fatal(e)
			}
			raw, e := io.ReadAll(io.LimitReader(f, 8<<20))
			f.Close()
			if e != nil || len(raw) < 1<<20 {
				t.Fatal(e, len(raw))
			}
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			expected := map[[32]byte][]byte{}
			var batch []compactCandidate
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
				if expected[id] != nil {
					continue
				}
				expected[id] = bytes.Clone(b)
				batch = append(batch, compactCandidate{sum: id, size: int64(len(b))})
			}
			ch.release()
			slices.SortFunc(batch, func(a, b compactCandidate) int { return bytes.Compare(a.sum[:], b.sum[:]) })
			path, es, e := s.stagePack(tierHot, batch, func(id [32]byte) ([]byte, error) { return expected[id], nil }, func(_ compactCandidate, e error) error { return e }, newBlockCompressor(true, 0))
			if e != nil {
				t.Fatal(e)
			}
			defer os.Remove(path)
			seen := map[[32]byte]bool{}
			refs := 0
			pi, _, e := verifyPackFileWhile(path, func(r packEntry, logical, stored []byte) bool {
				if isRefRecord(r.codec) {
					refs++
					return true
				}
				if seen[r.sha] || !bytes.Equal(logical, expected[r.sha]) {
					return false
				}
				seen[r.sha] = true
				return true
			})
			if e != nil || len(seen) != len(expected) {
				t.Fatal("exact full native pack", e, len(seen), len(expected))
			}
			sortEntries := slices.Clone(es)
			slices.SortFunc(sortEntries, func(a, b packEntry) int {
				if a.off < b.off {
					return -1
				}
				if a.off > b.off {
					return 1
				}
				return 0
			})
			var prev int64
			for _, r := range sortEntries {
				if int64(r.off) < prev || int64(r.off)+int64(r.stored) > pi.size {
					t.Fatal("native stored extents inconsistent")
				}
				prev = int64(r.off) + int64(r.stored)
			}
			t.Logf("blocks970 corpus=%s input=%d native=%d entries=%d refrecords=%d", c.name, len(raw), pi.size, len(es), refs)
			for _, keep := range []int{25, 50, 75} {
				for _, mode := range []string{"striped", "clustered", "large-live"} {
					live := map[[32]byte]bool{}
					order := slices.Clone(sortEntries)
					if mode == "large-live" {
						slices.SortFunc(order, func(a, b packEntry) int {
							if a.stored > b.stored {
								return -1
							}
							if a.stored < b.stored {
								return 1
							}
							return bytes.Compare(a.sha[:], b.sha[:])
						})
					}
					var deadPayload, livePayload int64
					for i, r := range order {
						l := false
						switch mode {
						case "striped":
							l = (i*37)%100 < keep
						default:
							l = i*100 < len(order)*keep
						}
						live[r.sha] = l
						if l {
							livePayload += int64(r.stored)
						} else {
							deadPayload += int64(r.stored)
						}
					}
					for _, block := range []int64{4096, 65536, 1 << 20} {
						var interior, aligned, padding, runs, largest int64
						for _, r := range sortEntries {
							n := int64(r.stored)
							aligned += ceil970(n, block)
							if live[r.sha] {
								continue
							}
							// Geometry only: keep every existing header, index and other byte.
							// No operation on the source pack, no assertion that dependencies
							// or the existing immutable format permit reclaiming these blocks.
							start, end := ceil970(int64(r.off), block), (int64(r.off)+n)/block*block
							if end > start {
								q := end - start
								interior += q
								runs++
								largest = max(largest, q)
							}
						}
						padding = aligned - deadPayload - livePayload
						t.Logf("blocks970 mode=%s keep=%d block=%d deadpayload=%d livepayload=%d geometricinterior=%d runs=%d largest=%d alignedpadding=%d", mode, keep, block, deadPayload, livePayload, interior, runs, largest, padding)
					}
				}
			}
		})
	}
}
