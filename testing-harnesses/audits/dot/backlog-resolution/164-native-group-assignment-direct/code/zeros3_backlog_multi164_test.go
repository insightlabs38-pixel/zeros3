package main

import (
	"crypto/sha256"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestBacklogMulti164(t *testing.T) {
	root := os.Getenv("ZEROS3_LZRC131_ROOT")
	previous := nativeColdLocal
	nativeColdLocal = true
	defer func() { nativeColdLocal = previous }()
	for _, fam := range []struct {
		name            string
		paths           []string
		offsets, counts []int
	}{
		{"new-mix", []string{"base139/zeros3.go", "ingest84/corpus/real-cldr-crd-concat", "dex111-corpus/loop-20302.dex"}, []int{1 << 20, 12 << 20, 2 << 20}, []int{32, 32, 32}},
		{"skewed-text-binary", []string{"ingest84/corpus/real-cldr-crd-concat", "exe71/410606201f1b97f87b007ecedd0cd6629031b185/zeros3"}, []int{16 << 20, 8 << 20}, []int{80, 16}},
		{"one-family", []string{"ingest84/corpus/real-cldr-crd-concat"}, []int{24 << 20}, []int{96}},
	} {
		t.Run(fam.name, func(t *testing.T) {
			var rows [][]byte
			var batch []compactCandidate
			known := map[[32]byte][]byte{}
			for j, p := range fam.paths {
				b, e := os.ReadFile(filepath.Join(root, p))
				if e != nil {
					t.Fatal(e)
				}
				count := 0
				for off := fam.offsets[j]; off+64<<10 <= len(b) && count < fam.counts[j]; off += 64 << 10 {
					q := b[off : off+64<<10]
					h := sha256.Sum256(q)
					if known[h] == nil {
						known[h] = q
						rows = append(rows, q)
						batch = append(batch, compactCandidate{sum: h, size: int64(len(q))})
						count++
					}
				}
				if count < fam.counts[j] {
					t.Fatalf("insufficient actual rows %s: %d", p, count)
				}
			}
			read := func(h [32]byte) ([]byte, error) {
				v := known[h]
				if v == nil {
					return nil, fmt.Errorf("bad input")
				}
				return v, nil
			}
			for rep := 0; rep < 2; rep++ {
				for k := 0; k < 3; k++ {
					mode := []string{"native", "group-only", "group+incumbent"}[(rep+k)%3]
					s, e := OpenStore(t.TempDir())
					if e != nil {
						t.Fatal(e)
					}
					at, cpu := time.Now(), heat93CPU()
					if mode == "native" {
						p, _, e := s.stagePack(tierCold, batch, read, func(_ compactCandidate, e error) error { return e }, newBlockCompressor(true, 0))
						if e != nil {
							t.Fatal(e)
						}
						wall, c := time.Since(at), heat93CPU()-cpu
						info, es, e := verifyPackFile(p)
						if e != nil {
							t.Fatal(e)
						}
						n := 0
						for _, x := range es {
							if !isPackDict(x.codec) {
								if known[x.sha] == nil {
									t.Fatal("native digest")
								}
								n++
							}
						}
						if n != len(rows) {
							t.Fatal("native row count")
						}
						t.Logf("rep=%d mode=%s pack=%d CPU=%s wall=%s", rep, mode, info.size, c, wall)
					} else {
						groups := multi161Cluster(rows, 4)
						dicts := []*packDict{nil}
						if mode == "group+incumbent" {
							if d := selectNativeDict(batch, read, nativeDictMaxBytes); d != nil {
								dicts = append(dicts, d)
							}
						}
						for _, g := range groups {
							if len(g) < 4 {
								continue
							}
							var recs [][]byte
							for _, i := range g {
								recs = append(recs, rows[i])
							}
							d := newNativeDict(coverPackDict(recs, packDictMaxBytes), batch)
							if d == nil {
								continue
							}
							unique := true
							for _, x := range dicts {
								if x != nil && (x.sha == d.sha || x.copySHA == d.copySHA || x.sha == d.copySHA || x.copySHA == d.sha) {
									unique = false
								}
							}
							if unique {
								dicts = append(dicts, d)
							}
						}
						trainCPU := heat93CPU() - cpu
						// Only two spread 16KiB samples per group and candidate. No full matrix.
						prices := make([][]int64, len(groups))
						probes := 0
						sampleCPU := heat93CPU()
						for j, g := range groups {
							prices[j] = make([]int64, len(dicts))
							if len(g) == 0 {
								continue
							}
							samples := []int{g[len(g)/4], g[(3*len(g))/4]}
							if samples[0] == samples[1] {
								samples = samples[:1]
							}
							for q, d := range dicts {
								comp := newPackCompressor()
								comp.native = true
								comp.blockLog = nativeBlockLog
								comp.num = packNumeric
								comp.blk = d
								for _, i := range samples {
									z, _ := comp.encode(rows[i][:16<<10])
									prices[j][q] += int64(len(z))
									probes++
								}
								prices[j][q] *= int64(4 * len(g))
								prices[j][q] /= int64(len(samples))
							}
						}
						mask, best := 1, int64(math.MaxInt64)
						for m := 1; m < 1<<len(dicts); m += 2 {
							var v int64
							for j, d := range dicts {
								if m&(1<<j) != 0 {
									v += multi161Size(d)
								}
							}
							for j, g := range groups {
								if len(g) == 0 {
									continue
								}
								p := int64(math.MaxInt64)
								for q, c := range prices[j] {
									if m&(1<<q) != 0 {
										p = min(p, c)
									}
								}
								v += p
							}
							if v < best {
								best, mask = v, m
							}
						}
						sampleUsed := heat93CPU() - sampleCPU
						assigned := make([]int, len(rows))
						for j, g := range groups {
							winner, p := 0, int64(math.MaxInt64)
							for q, x := range prices[j] {
								if mask&(1<<q) != 0 && x < p {
									winner, p = q, x
								}
							}
							for _, i := range g {
								assigned[i] = winner
							}
						}
						// Native single-pass full-record encoding after sampled group assignment.
						comps := make([]*packCompressor, len(dicts))
						for j, d := range dicts {
							if mask&(1<<j) != 0 {
								c := newPackCompressor()
								c.native = true
								c.blockLog = nativeBlockLog
								c.num = packNumeric
								c.blk = d
								comps[j] = c
							}
						}
						p, e := s.newPackBuilder(tierCold, nil, len(rows)+2*len(dicts))
						if e != nil {
							t.Fatal(e)
						}
						counts := make([]int, len(dicts))
						// Open selected contexts exactly once, including their repair copy.
						for j, d := range dicts {
							if d != nil && mask&(1<<j) != 0 {
								p.addEncoded(d.sha, len(d.data), d.stream, packCodecNativeDict)
							}
						}
						for i, q := range rows {
							j := assigned[i]
							z, codec := comps[j].encode(q)
							if codec == packCodecNative {
								counts[j]++
							}
							p.addEncoded(batch[i].sum, len(q), z, codec)
						}
						for j, d := range dicts {
							if d != nil && mask&(1<<j) != 0 {
								p.addEncoded(d.copySHA, len(nativeDictCopyMagic)+len(d.data), append([]byte(nativeDictCopyMagic), d.stream...), packCodecNativeDict)
							}
						}
						path, _, e := p.Finish()
						if e != nil {
							t.Fatal(e)
						}
						wall, used := time.Since(at), heat93CPU()-cpu
						info, es, e := verifyPackFile(path)
						if e != nil {
							t.Fatal(e)
						}
						n := 0
						for _, x := range es {
							if !isPackDict(x.codec) {
								if known[x.sha] == nil {
									t.Fatal("native digest")
								}
								n++
							}
						}
						if n != len(rows) {
							t.Fatal("row count")
						}
						t.Logf("rep=%d mode=%s pack=%d CPU=%s wall=%s trainer=%s samples=%s probes=%d mask=%b uses=%v", rep, mode, info.size, used, wall, trainCPU, sampleUsed, probes, mask, counts)
					}
					if e = s.Close(); e != nil {
						t.Fatal(e)
					}
				}
			}
		})
	}
}
