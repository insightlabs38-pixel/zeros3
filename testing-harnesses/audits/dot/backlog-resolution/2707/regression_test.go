package main

import (
	"bytes"
	"crypto/sha256"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestBacklogPresetFixedBias2707(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	type family struct {
		name    string
		dict    []byte
		records [][]byte
	}
	var families []family
	for _, spec := range []struct{ name, path, ext string }{
		{"Go", "/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/src", ".go"},
		{"Python", "/opt/codex/runtimes/codex-primary-runtime/dependencies/python/lib/python3.12", ".py"},
	} {
		f := family{name: spec.name}
		seen := map[[32]byte]bool{}
		must(filepath.WalkDir(spec.path, func(p string, d os.DirEntry, e error) error {
			if e != nil {
				return e
			}
			if len(f.records) >= 1024 {
				return filepath.SkipAll
			}
			if !d.Type().IsRegular() || filepath.Ext(p) != spec.ext {
				return nil
			}
			v, e := os.ReadFile(p)
			if e != nil {
				return e
			}
			if len(v) < 128 || len(v) > packPresetMaxRecord {
				return nil
			}
			sum := sha256.Sum256(v)
			if seen[sum] {
				return nil
			}
			seen[sum] = true
			if len(f.dict) < 32<<10 {
				f.dict = append(f.dict, v[:min(len(v), (32<<10)-len(f.dict))]...)
				return nil
			}
			f.records = append(f.records, v)
			return nil
		}))
		if len(f.records) < 128 || len(f.dict) != 32<<10 {
			t.Fatal("actual family", f.name, len(f.records), len(f.dict))
		}
		families = append(families, f)
	}
	raw, e := os.ReadFile("/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/resume0216/ma3820/tmp/full.pack")
	must(e)
	f := family{name: "Git-pack", dict: bytes.Clone(raw[:32<<10])}
	for i := 32 << 10; i+1024 <= len(raw); i += 1024 {
		f.records = append(f.records, raw[i:i+1024])
	}
	families = append(families, f)
	for _, f := range families {
		t.Run(f.name, func(t *testing.T) {
			must := func(e error) {
				t.Helper()
				if e != nil {
					t.Fatal(e)
				}
			}
			s, e := OpenStore(t.TempDir())
			must(e)
			defer s.Close()
			type rec struct {
				sum           [32]byte
				data, payload []byte
				codec         byte
			}
			arms := make(map[int][]rec)
			for _, bias := range []int{0, 4, 8, 16, 32} {
				dict := &packDict{sha: sha256.Sum256(f.dict), data: f.dict}
				copyPayload := append([]byte(packDictCopyMagic), f.dict...)
				dict.copySHA = sha256.Sum256(copyPayload)
				c := newPackCompressor()
				c.preset = true
				c.blk = dict
				c.pd = &pdEncoder{fixedBias: bias}
				b, e := s.newPackBuilder(tierWarm, nil, len(f.records)+2)
				must(e)
				b.addEncoded(dict.sha, len(dict.data), dict.data, packCodecPresetDict)
				var rows []rec
				var fixed, dyn, other, changed int
				var stored int64
				before := time.Now()
				for i, data := range f.records {
					z, codec := c.encode(data)
					z = bytes.Clone(z)
					sum := sha256.Sum256(data)
					rows = append(rows, rec{sum, data, z, codec})
					stored += int64(len(z))
					if codec == packCodecPreset {
						switch z[0] & 6 {
						case 2:
							fixed++
						case 4:
							dyn++
						default:
							t.Fatal("unexpected native preset block")
						}
					} else {
						other++
					}
					if bias != 0 && (codec != arms[0][i].codec || !bytes.Equal(z, arms[0][i].payload)) {
						changed++
					}
					b.addEncoded(sum, len(data), z, codec)
				}
				enc := time.Since(before)
				b.addEncoded(dict.copySHA, len(copyPayload), copyPayload, packCodecPresetDict)
				path, entries, e := b.Finish()
				must(e)
				info, _, e := verifyPackFile(path)
				must(e)
				alloc := allocatedBytes(path)
				// Do not publish duplicate copies across arms; each real staged pack
				// passed complete physical decode/hash proof.
				must(os.Remove(path))
				arms[bias] = rows
				t.Logf("actual family=%s bias=%d rows=%d fixed=%d dynamic=%d other=%d changed=%d payload=%d pack=%d alloc=%d encode-staging=%s entries=%d", f.name, bias, len(rows), fixed, dyn, other, changed, stored, info.size, alloc, enc, len(entries))
			}
			dictFunc := func(_ [32]byte) (packDictValue, error) { return packDictValue{data: f.dict}, nil }
			order := []int{0, 4, 8, 16, 32}
			for rep := 0; rep < 5; rep++ {
				for j := range order {
					bias := order[(j+rep)%len(order)]
					runtime.GC()
					var m0, m1 runtime.MemStats
					runtime.ReadMemStats(&m0)
					at := time.Now()
					dst := make([]byte, packPresetMaxRecord)
					for repeat := 0; repeat < 4; repeat++ {
						for _, r := range arms[bias] {
							out, e := decodePackPayloadD(r.codec, r.payload, uint32(len(r.data)), r.sum, dst, dictFunc, true)
							must(e)
							if !bytes.Equal(out, r.data) {
								t.Fatal("exact native decoded record", bias)
							}
						}
					}
					wall := time.Since(at)
					runtime.ReadMemStats(&m1)
					t.Logf("actual family=%s bias=%d rep=%d verified decode wall=%s alloc=%d", f.name, bias, rep, wall, m1.TotalAlloc-m0.TotalAlloc)
				}
			}
		})
	}
}
