package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"syscall"
	"testing"
	"time"
)

func cpu512() time.Duration {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		panic(e)
	}
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}
func TestBacklogCoderPrice512(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	inputs := []struct {
		family, split, path string
		offset              int
	}{
		{"ELF", "dev", "elf116-corpus/rg-14.1.1.elf", 0}, {"ELF", "hold", "elf116-corpus/rg-15.1.0.elf", 0},
		{"DEX", "dev", "dex111-corpus/calendar-23.dex", 0}, {"DEX", "hold", "dex111-corpus/calendar-25.dex", 0},
		{"Go", "dev", "wholetrace47/corpus/6a8f18084021014b79f5b379c56c77554baa746e.go.txt", 0}, {"Go", "hold", "wholetrace47/corpus/acf2bf82de896654b4f975ba9620f85de9106e7e.go.txt", 0},
		{"numeric", "dev", "arrays108/fixtures/ersst-sst-dev-4-180.bin", 0}, {"numeric", "hold", "arrays108/fixtures/ersst-sst-hold-4-180.bin", 0},
		{"CLDR", "dev", "ingest84/corpus/real-cldr-crd-concat", 0}, {"CLDR", "hold", "ingest84/corpus/real-cldr-crd-concat", 16 << 20},
		{"archive", "dev", "dex111-corpus/loop-20300.apk", 0}, {"archive", "hold", "dex111-corpus/loop-20301.apk", 0},
	}
	for _, x := range inputs {
		t.Run(x.family+"-"+x.split, func(t *testing.T) {
			raw, e := os.ReadFile(filepath.Join(root, x.path))
			if e != nil {
				t.Fatal(e)
			}
			if len(raw) <= x.offset {
				t.Fatal("holdout offset")
			}
			raw = raw[x.offset:min(len(raw), x.offset+4<<20)]
			inputSHA := sha256.Sum256(raw)
			ch := newCDCChunker(bytes.NewReader(raw))
			defer ch.release()
			expected := map[[32]byte][]byte{}
			var batch []compactCandidate
			var unique int64
			for {
				b, e := ch.nextView()
				if e == io.EOF {
					break
				}
				if e != nil {
					t.Fatal(e)
				}
				h := sha256.Sum256(b)
				if _, ok := expected[h]; ok {
					continue
				}
				expected[h] = bytes.Clone(b)
				batch = append(batch, compactCandidate{sum: h, size: int64(len(b))})
				unique += int64(len(b))
			}
			slices.SortFunc(batch, func(a, b compactCandidate) int { return bytes.Compare(a.sum[:], b.sum[:]) })
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			rawBuilder, e := s.newPackBuilder(tierHot, nil, len(batch))
			if e != nil {
				t.Fatal(e)
			}
			for _, c := range batch {
				rawBuilder.Add(c.sum, expected[c.sum])
			}
			rawFile, rawEnt, e := rawBuilder.Finish()
			if e != nil {
				t.Fatal(e)
			}
			orig, e := s.publishPack(tierHot, rawFile, rawEnt)
			if e != nil {
				t.Fatal(e)
			}
			read := func(h [32]byte) ([]byte, error) {
				b, e := s.casRead(h)
				if e != nil {
					return nil, e
				}
				if !bytes.Equal(b, expected[h]) {
					return nil, fmt.Errorf("source output differs")
				}
				return b, nil
			}
			for rep := 0; rep < 3; rep++ {
				for _, coded := range []bool{rep%2 == 1, rep%2 == 0} {
					runtime.GC()
					var comp *packCompressor
					if coded {
						comp = newBlockCompressor(true, 0)
					}
					ac, aw := cpu512(), time.Now()
					stage, _, e := s.stagePack(tierHot, batch, read, func(_ compactCandidate, e error) error { return e }, comp)
					stageCPU, stageWall := cpu512()-ac, time.Since(aw)
					if e != nil {
						t.Fatal(e)
					}
					seen := map[[32]byte]bool{}
					codecCounts := map[byte]int{}
					ac, aw = cpu512(), time.Now()
					pi, _, e := verifyPackFileWhile(stage, func(r packEntry, logical, stored []byte) bool {
						if want, ok := expected[r.sha]; ok {
							if !bytes.Equal(want, logical) {
								return false
							}
							seen[r.sha] = true
							codecCounts[r.codec]++
						}
						return true
					})
					proofCPU, proofWall := cpu512()-ac, time.Since(aw)
					if e != nil || len(seen) != len(expected) {
						t.Fatal("complete verified native stage", e, len(seen), len(expected))
					}
					gain := orig.size - pi.size
					t.Logf("family=%s split=%s rep=%d coded=%t source_sha=%x logical_unique=%d records=%d original=%d staged=%d gain=%d stage_cpu=%s stage_wall=%s proof_cpu=%s proof_wall=%s codecs=%v", x.family, x.split, rep, coded, inputSHA, unique, len(batch), orig.size, pi.size, gain, stageCPU, stageWall, proofCPU, proofWall, codecCounts)
					if e = os.Remove(stage); e != nil {
						t.Fatal(e)
					}
				}
			}
		})
	}
}
