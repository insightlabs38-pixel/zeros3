package main

import (
	"crypto/sha256"
	"math/bits"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"testing"
	"time"
)

// Reference only: same native rolling primitive with scaled normalized cut
// geometry. Larger classes are not admitted into the native format.
func cdc266Cut(d []byte, scale int) int {
	mn, tar, mx := cdcMinChunkSize*scale, cdcTargetChunkSize*scale, cdcMaxChunkSize*scale
	d = d[:min(len(d), mx)]
	if len(d) < mn {
		return len(d)
	}
	shift := bits.TrailingZeros(uint(scale))
	look := cdcMaskLookback + shift
	sm := (uint64(1) << (16 + shift)) - 1
	lm := (uint64(1) << (15 + shift)) - 1
	i := mn - look
	var h uint64
	for ; i < mn-1; i++ {
		h = h<<1 + gearTable[d[i]]
	}
	end := min(len(d), tar-1)
	j, h := cdcScan(d[i:end], h, sm)
	if j >= 0 {
		return i + j + 1
	}
	i = end
	j, _ = cdcScan(d[i:], h, lm)
	if j >= 0 {
		return i + j + 1
	}
	return len(d)
}

type cdc266Part struct {
	sum [32]byte
	end int64
}

func cdc266File(raw []byte, scale int) []cdc266Part {
	var out []cdc266Part
	for off := 0; off < len(raw); {
		n := cdc266Cut(raw[off:], scale)
		if n <= 0 {
			panic("reference cut")
		}
		if scale == 1 && n != findCDCBoundary(raw[off:]) {
			panic("native v1 exact boundary mismatch")
		}
		out = append(out, cdc266Part{sha256.Sum256(raw[off : off+n]), int64(off + n)})
		off += n
	}
	return out
}
func TestBacklogCDC266SizeClass(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	families := map[string][]string{
		"go-elf":       {"exe71/410606201f1b97f87b007ecedd0cd6629031b185/zeros3", "exe71/6a8f18084021014b79f5b379c56c77554baa746e/zeros3", "exe71/f6020da0439d4ae0cfb017bd66b943afba88cefd/zeros3"},
		"rust-elf":     {"elf116-corpus/rg-14.1.1.elf", "elf116-corpus/rg-15.0.0.elf", "elf116-corpus/rg-15.1.0.elf"},
		"calendar-apk": {"dex111-corpus/calendar-23.apk", "dex111-corpus/calendar-25.apk"},
		"loop-apk":     {"dex111-corpus/loop-20300.apk", "dex111-corpus/loop-20301.apk"},
		"calendar-dex": {"dex111-corpus/calendar-23.dex", "dex111-corpus/calendar-24.dex", "dex111-corpus/calendar-25.dex"},
		"nupkg":        {"clr112-corpus/newtonsoft.json-13.0.2.nupkg", "clr112-corpus/newtonsoft.json-13.0.3.nupkg", "clr112-corpus/newtonsoft.json-13.0.4.nupkg"},
		"cldr-crd":     {"ingest84/corpus/real-cldr-crd-concat"},
	}
	var names []string
	for n := range families {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, family := range names {
		t.Run(family, func(t *testing.T) {
			var data [][]byte
			var total int64
			for _, p := range families[family] {
				b, e := os.ReadFile(filepath.Join(root, p))
				if e != nil {
					t.Fatal(e)
				}
				data = append(data, b)
				total += int64(len(b))
			}
			for _, scale := range []int{1, 4, 16, 64} {
				have := map[[32]byte]int64{}
				var unique, entries, logical, firstUnique, firstRows, firstEntries int64
				r := rand.New(rand.NewSource(266))
				var fetched, queries, spanCount int64
				at := time.Now()
				for v, raw := range data {
					parts := cdc266File(raw, scale)
					var start int64
					for _, p := range parts {
						n := p.end - start
						if n <= 0 {
							t.Fatal("cut geometry")
						}
						if seen, ok := have[p.sum]; !ok {
							have[p.sum] = n
							unique += n
							entries++
						} else if seen != n {
							t.Fatal("exact digest length")
						}
						logical++
						start = p.end
					}
					if start != int64(len(raw)) {
						t.Fatal("whole coverage")
					}
					if v == 0 {
						firstUnique, firstRows, firstEntries = unique, logical, entries
					}
					for i := 0; i < 2048; i++ {
						off := r.Int63n(int64(len(raw)) - 4096)
						end := off + 4096
						first := sort.Search(len(parts), func(i int) bool { return parts[i].end > off })
						for j := first; j < len(parts); j++ {
							start := int64(0)
							if j > 0 {
								start = parts[j-1].end
							}
							if start >= end {
								break
							}
							fetched += parts[j].end - start
							spanCount++
						}
						queries++
					}
				}
				d := time.Since(at)
				// Metadata-only pricing based on original v2 header+index and binary
				// manifest row bytes, not a claim of an admissible larger native chunk.
				meta := entries*int64(packIndexEntrySize+packRecHdr(true)) + logical*manifestBinChunk
				firstMeta := firstRows*manifestBinChunk + firstEntries*int64(packIndexEntrySize+packRecHdr(true))
				t.Logf("family=%s scale=%d source=%d versions=%d first_unique=%d first_rows=%d first_metadata_model=%d unique=%d entries=%d logical_rows=%d metadata_model=%d full_record_fallback_avg=%d touched_records_avg=%.3f wall=%s", family, scale, total, len(data), firstUnique, firstRows, firstMeta, unique, entries, logical, meta, fetched/queries, float64(spanCount)/float64(queries), d)
			}
		})
	}
}
