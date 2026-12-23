package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestBacklogBlocked160(t *testing.T) {
	root := os.Getenv("ZEROS3_LZRC131_ROOT")
	var fams []struct {
		name  string
		paths []string
	}
	fams = append(fams, struct {
		name  string
		paths []string
	}{"source", []string{filepath.Join(root, "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt"), filepath.Join(root, "wholetrace47/corpus/6a8f18084021014b79f5b379c56c77554baa746e.go.txt")}})
	fams = append(fams, struct {
		name  string
		paths []string
	}{"json", []string{filepath.Join(root, "ingest84/corpus/real-cldr-crd-concat")}})
	fams = append(fams, struct {
		name  string
		paths []string
	}{"elf", []string{filepath.Join(root, "exe71/f6020da0439d4ae0cfb017bd66b943afba88cefd/zeros3"), filepath.Join(root, "exe71/6a8f18084021014b79f5b379c56c77554baa746e/zeros3")}})
	for _, fam := range fams {
		t.Run(fam.name, func(t *testing.T) {
			all := map[[32]byte][]byte{}
			var batch []compactCandidate
			// Native records of fixed 64 KiB: geometry is controlled, not a CDC claim.
			for _, p := range fam.paths {
				b, e := os.ReadFile(p)
				if e != nil {
					t.Fatal(e)
				}
				n := min(4<<20, len(b))
				for off := 0; off+64<<10 <= n; off += 64 << 10 {
					v := b[off : off+64<<10]
					h := sha256.Sum256(v)
					if all[h] == nil {
						all[h] = v
						batch = append(batch, compactCandidate{sum: h, size: int64(len(v))})
					}
				}
			}
			if len(batch) < 32 {
				t.Fatal("record sample too small")
			}
			read := func(h [32]byte) ([]byte, error) {
				v := all[h]
				if v == nil {
					return nil, fmt.Errorf("missing")
				}
				return v, nil
			}
			for _, log := range []uint8{13, 15} {
				t.Run(fmt.Sprint(log), func(t *testing.T) {
					for rep := 0; rep < 3; rep++ {
						for k := 0; k < 3; k++ {
							mode := []string{"none", "legacy", "cover"}[(k+rep)%3]
							s, e := OpenStore(t.TempDir())
							if e != nil {
								t.Fatal(e)
							}
							comp := newPackCompressor()
							comp.blockLog = log
							runtime.GC()
							var a, z runtime.MemStats
							runtime.ReadMemStats(&a)
							start, cpu := time.Now(), heat93CPU()
							p, e := s.newPackBuilder(tierWarm, comp, len(batch)+2)
							if e != nil {
								t.Fatal(e)
							}
							var d *packDict
							if mode == "legacy" {
								d = stagePackDict(p, batch, read)
							}
							if mode == "cover" {
								// Same record probe and thinning as stagePackDict, replace only the dictionary trainer.
								n := min(2*packDictRecords, len(batch))
								recs := make([][]byte, 0, n)
								probe := newPackCompressor()
								for i := range n {
									data := all[batch[i*len(batch)/n].sum]
									if _, codec := probe.encode(data[:min(len(data), 8<<10)]); codec == packCodecDeflate {
										recs = append(recs, data)
									}
								}
								if len(recs) > packDictRecords {
									thin := make([][]byte, packDictRecords)
									for i := range thin {
										thin[i] = recs[i*len(recs)/packDictRecords]
									}
									recs = thin
								}
								if data := coverPackDict(recs, packDictMaxBytes); data != nil {
									h, cp := sha256.Sum256(data), sha256.Sum256(append([]byte(packDictCopyMagic), data...))
									if all[h] != nil || all[cp] != nil {
										t.Fatal("unexpected context identity collision")
									}
									d = &packDict{sha: h, copySHA: cp, data: data}
									p.addEncoded(h, len(data), data, packCodecDict)
								}
							}
							training := heat93CPU() - cpu
							comp.blk = d
							for _, c := range batch {
								p.Add(c.sum, all[c.sum])
							}
							if d != nil {
								p.addDictCopy(d, packCodecDict)
							}
							path, _, e := p.Finish()
							if e != nil {
								t.Fatal(e)
							}
							wall, used := time.Since(start), heat93CPU()-cpu
							runtime.ReadMemStats(&z)
							info, rows, e := verifyPackFile(path)
							if e != nil {
								t.Fatal(e)
							}
							count, blocked := 0, 0
							for _, r := range rows {
								if isPackDict(r.codec) {
									continue
								}
								if b := all[r.sha]; b == nil || len(b) != int(r.logical) {
									t.Fatal("native row identity")
								}
								count++
								if r.codec == packCodecBlocked {
									blocked++
								}
							}
							if count != len(batch) {
								t.Fatal("missing rows")
							}
							dbytes := 0
							if d != nil {
								dbytes = len(d.data)
							}
							t.Logf("mode=%s rep=%d blocklog=%d rows=%d blocked=%d dict=%d pack=%d wall=%s cpu=%s train_cpu=%s alloc=%d", mode, rep, log, count, blocked, dbytes, info.size, wall, used, training, z.TotalAlloc-a.TotalAlloc)
							if e = s.Close(); e != nil {
								t.Fatal(e)
							}
						}
					}
				})
			}
		})
	}
}
