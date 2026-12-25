package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

func d455Chunks(t *testing.T, raw []byte) ([]compactCandidate, map[[32]byte][]byte) {
	t.Helper()
	c := newCDCChunker(bytes.NewReader(raw))
	defer c.release()
	var out []compactCandidate
	payload := map[[32]byte][]byte{}
	for {
		b, e := c.nextView()
		if e == io.EOF {
			break
		}
		if e != nil {
			t.Fatal(e)
		}
		k := sha256.Sum256(b)
		if payload[k] == nil {
			payload[k] = bytes.Clone(b)
			out = append(out, compactCandidate{sum: k, size: int64(len(b))})
		}
	}
	return out, payload
}
func TestBacklogDictProbe455(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	wheels, e := filepath.Glob(filepath.Join(root, "reference51/holdout/*/*.whl"))
	if e != nil || len(wheels) == 0 {
		t.Fatal("wheel", e)
	}
	old := nativeColdLocal
	nativeColdLocal = true
	defer func() { nativeColdLocal = old; backlogProbe455Mode = 0 }()
	for _, f := range []struct{ name, path string }{
		{"CLDR", filepath.Join(root, "ingest84/corpus/real-cldr-crd-concat")},
		{"Go", filepath.Join(root, "wholetrace47/corpus/8ac0aa78d7a14b41367e2120a29530ae62e2fdc3.go.txt")},
		{"ELF", filepath.Join(root, "elf116-corpus/rg-15.1.0.elf")},
		{"scientific", filepath.Join(root, "arrays108/fixtures/ersst-sst-hold-4-180.bin")},
		{"wheel", wheels[0]},
	} {
		t.Run(f.name, func(t *testing.T) {
			raw, e := os.ReadFile(f.path)
			if e != nil || len(raw) < 64<<10 {
				t.Fatal(e, len(raw))
			}
			raw = raw[:min(len(raw), 4<<20)]
			batch, data := d455Chunks(t, raw)
			var blocks, multiblock int
			for _, c := range batch {
				n := (int(c.size)-1)/(64<<10) + 1
				blocks += n
				if n > 1 {
					multiblock++
				}
			}
			t.Logf("family=%s source=%s bytes=%d sha=%x records=%d blocks=%d multiblock=%d", f.name, f.path, len(raw), sha256.Sum256(raw), len(batch), blocks, multiblock)
			source := func(k [32]byte) ([]byte, error) {
				b := data[k]
				if b == nil {
					return nil, fmt.Errorf("missing source")
				}
				return b, nil
			}
			type receipt struct {
				codec byte
				wire  [32]byte
			}
			var expected map[[32]byte]receipt
			for rep := 0; rep < 2; rep++ {
				for j := 0; j < 3; j++ {
					mode := (j + rep) % 3
					backlogProbe455Mode = mode
					backlogProbe455Hits.Store(0)
					backlogProbe455LaterHits.Store(0)
					backlogProbe455LaterSample.Store(0)
					s, e := OpenStore(t.TempDir())
					if e != nil {
						t.Fatal(e)
					}
					at := time.Now()
					p, _, e := s.stagePack(tierCold, batch, source, func(_ compactCandidate, e error) error { return e }, newBlockCompressor(true, 0))
					elapsed := time.Since(at)
					if e != nil || p == "" {
						s.Close()
						t.Fatal(e)
					}
					actual := map[[32]byte]receipt{}
					seen := map[[32]byte]bool{}
					var dictCost int64
					info, _, e := verifyPackFileWhile(p, func(r packEntry, logical, stored []byte) bool {
						actual[r.sha] = receipt{r.codec, sha256.Sum256(stored)}
						if b, ok := data[r.sha]; ok {
							if !bytes.Equal(b, logical) {
								return false
							}
							seen[r.sha] = true
						}
						if r.codec == packCodecNativeDict {
							dictCost += int64(len(stored))
						}
						return true
					})
					if e != nil || len(seen) != len(batch) {
						s.Close()
						t.Fatal("exact full pack", e, len(seen))
					}
					if rep == 0 && mode == 0 {
						expected = actual
					} else if mode != 2 && !reflect.DeepEqual(expected, actual) {
						s.Close()
						t.Fatal("reuse must preserve every stored record", mode, rep)
					}
					t.Logf("mode=%d rep=%d native_pack=%d dictionary_payload=%d hits=%d later_hits=%d later_sample=%d wall=%s", mode, rep, info.size, dictCost, backlogProbe455Hits.Load(), backlogProbe455LaterHits.Load(), backlogProbe455LaterSample.Load(), elapsed)
					if e = s.Close(); e != nil {
						t.Fatal(e)
					}
				}
			}
		})
	}
}

func TestBacklogDictProbe455Small(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	old := nativeColdLocal
	nativeColdLocal = true
	defer func() { nativeColdLocal = old; backlogProbe455Mode = 0 }()
	for _, f := range []struct{ name, path string }{
		{"CLDR", "ingest84/corpus/real-cldr-crd-concat"},
		{"Go", "wholetrace47/corpus/8ac0aa78d7a14b41367e2120a29530ae62e2fdc3.go.txt"},
		{"science", "arrays108/fixtures/ersst-sst-hold-4-180.bin"},
	} {
		t.Run(f.name, func(t *testing.T) {
			raw, e := os.ReadFile(filepath.Join(root, f.path))
			if e != nil || len(raw) < 1<<20 {
				t.Fatal(e, len(raw))
			}
			// Independent small-batch windows, not the first-window training panel.
			for _, size := range []int{512 << 10, 1 << 20} {
				start := (len(raw) - size) / 2
				batch, data := d455Chunks(t, raw[start:start+size])
				t.Logf("family=%s small=%d records=%d fixture_sha=%x", f.name, size, len(batch), sha256.Sum256(raw[start:start+size]))
				source := func(k [32]byte) ([]byte, error) {
					b := data[k]
					if b == nil {
						return nil, fmt.Errorf("missing source")
					}
					return b, nil
				}
				for rep := 0; rep < 3; rep++ {
					for j := 0; j < 3; j++ {
						mode := []int{0, 3, 4}[(rep+j)%3]
						backlogProbe455Mode = mode
						backlogProbe455SampleBytes.Store(0)
						backlogProbe455Hits.Store(0)
						s, e := OpenStore(t.TempDir())
						if e != nil {
							t.Fatal(e)
						}
						at := time.Now()
						p, _, e := s.stagePack(tierCold, batch, source, func(_ compactCandidate, e error) error { return e }, newBlockCompressor(true, 0))
						elapsed := time.Since(at)
						if e != nil || p == "" {
							s.Close()
							t.Fatal(e)
						}
						seen := map[[32]byte]bool{}
						var dictCost int64
						info, _, e := verifyPackFileWhile(p, func(r packEntry, logical, stored []byte) bool {
							if b, ok := data[r.sha]; ok {
								if !bytes.Equal(b, logical) {
									return false
								}
								seen[r.sha] = true
							}
							if r.codec == packCodecNativeDict {
								dictCost += int64(len(stored))
							}
							return true
						})
						if e != nil || len(seen) != len(batch) {
							s.Close()
							t.Fatal("exact native small pack", e, len(seen))
						}
						t.Logf("small=%d mode=%d rep=%d native_pack=%d dictionary_payload=%d probe_bytes=%d reused=%d wall=%s", size, mode, rep, info.size, dictCost, backlogProbe455SampleBytes.Load(), backlogProbe455Hits.Load(), elapsed)
						if e = s.Close(); e != nil {
							t.Fatal(e)
						}
					}
				}
			}
		})
	}
}
