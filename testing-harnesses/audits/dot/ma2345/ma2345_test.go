//go:build linux

package main

import (
	"compress/gzip"
	"encoding/binary"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"testing"
)

func TestMA2345RawBlocksInRestartableRecords(t *testing.T) {
	g1CDCSpecific(t, "layout")
	oldSmall, oldNative := smallObjectSegments, nativeColdRecords
	smallObjectSegments, nativeColdRecords = false, true
	defer func() { smallObjectSegments, nativeColdRecords = oldSmall, oldNative }()
	for _, source := range []string{"nginx-1.28.3.tar.gz", "zstd-1.5.7.tar.gz", "synthetic-striped"} {
		t.Run(source, func(t *testing.T) {
			bodies := map[string][]byte{}
			if source == "synthetic-striped" {
				rng := rand.New(rand.NewPCG(2345, 1212))
				for i := range 24 {
					data := b5Text(uint64(i)+150, 260<<10)
					for k := 0; k < len(data); k++ {
						if (k>>15+i)%3 == 0 {
							data[k] = byte(rng.Uint64())
						}
					}
					bodies[fmt.Sprintf("k%02d", i)] = data
				}
			} else {
				f, e := os.Open(filepath.Join(os.Getenv("LR631_CORPUS"), source))
				mustOK(t, e)
				g, e := gzip.NewReader(f)
				mustOK(t, e)
				data, e := io.ReadAll(g)
				mustOK(t, e)
				mustOK(t, g.Close())
				mustOK(t, f.Close())
				for i := range 32 {
					at := i * (len(data) - (260 << 10)) / 31
					bodies[fmt.Sprintf("k%02d", i)] = data[at : at+(260<<10)]
				}
			}
			dir := df23Native(t, bodies)
			s, e := OpenStore(dir)
			mustOK(t, e)
			defer s.Close()
			var packs, records, rawRecords, blocked, mixed, allRaw, rawBlocks, blocks int
			var allStarts, rawOneStarts, rawRunStarts int64
			for _, p := range s.packSnap().packs {
				if p.open || p.tier != tierCold {
					continue
				}
				packs++
				_, entries, e := loadPackFile(p.path)
				mustOK(t, e)
				f, e := os.Open(p.path)
				mustOK(t, e)
				for _, e := range entries {
					if isPackDict(e.codec) {
						continue
					}
					records++
					if e.codec == packCodecRaw {
						rawRecords++
					}
					if !isBlockedCodec(e.codec) {
						continue
					}
					var header [packBlockHeader]byte
					_, err := f.ReadAt(header[:], int64(e.off))
					mustOK(t, err)
					n := int(binary.LittleEndian.Uint16(header[2:4]))
					table := make([]byte, packBlockHeader+packBlockEntry*n)
					if uint32(len(table)) > e.stored {
						t.Fatal("native table exceeds own record")
					}
					_, err = f.ReadAt(table, int64(e.off))
					mustOK(t, err)
					b, err := parsePackBlocksCodec(e.codec, table, int(e.stored), e.logical)
					mustOK(t, err)
					blocked++
					blocks += n
					allStarts += int64(max(0, int(e.logical)-4095))
					nr, run := 0, 0
					for i, l := range b.lens {
						lo, hi := b.blockSpan(i, e.logical)
						if l&packBlockRaw != 0 {
							rawBlocks++
							nr++
							run += hi - lo
							rawOneStarts += int64(max(0, hi-lo-4095))
						} else if run > 0 {
							rawRunStarts += int64(max(0, run-4095))
							run = 0
						}
					}
					rawRunStarts += int64(max(0, run-4095))
					if nr == n {
						allRaw++
					} else if nr > 0 {
						mixed++
					}
				}
				mustOK(t, f.Close())
			}
			if packs == 0 || blocked == 0 {
				t.Fatal("no real restartable records")
			}
			if rawOneStarts > rawRunStarts || rawRunStarts > allStarts {
				t.Fatal("impossible raw-span density")
			}
			t.Logf("MA2345 source=%s packs=%d records=%d raw_records=%d blocked=%d mixed=%d all_raw=%d blocks=%d raw_blocks=%d starts_4k=%d one_raw_4k=%d run_raw_4k=%d", source, packs, records, rawRecords, blocked, mixed, allRaw, blocks, rawBlocks, allStarts, rawOneStarts, rawRunStarts)
		})
	}
}
