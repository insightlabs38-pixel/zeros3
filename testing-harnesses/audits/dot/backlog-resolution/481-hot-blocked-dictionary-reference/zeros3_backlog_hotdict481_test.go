package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestBacklogHotDict481(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	paths := []string{"wholetrace47/corpus/acf2bf82de896654b4f975ba9620f85de9106e7e.go.txt", "elf116-corpus/rg-14.1.1.elf", "dex111-corpus/calendar-25.dex", "arrays108/fixtures/ncep-air-hold-2-53.bin", "ingest84/corpus/real-cldr-crd-concat"}
	var bodies [][]byte
	for _, p := range paths {
		b, e := os.ReadFile(filepath.Join(root, p))
		if e != nil {
			t.Fatal(e)
		}
		bodies = append(bodies, b)
	}
	jsFiles, e := filepath.Glob(filepath.Join(root, "ref64-structured/formatjs-locale/01/locale-data/*.js"))
	if e != nil || len(jsFiles) == 0 {
		t.Fatal(e)
	}
	var js []byte
	for _, p := range jsFiles {
		b, e := os.ReadFile(p)
		if e != nil {
			t.Fatal(e)
		}
		js = append(js, b...)
		js = append(js, '\n')
	}
	bodies = append(bodies, js)
	paths = append(paths, "actual JS concat")
	defer func() { backlogHot481 = 0 }()
	for i, b := range bodies {
		t.Run(fmt.Sprintf("%d", i), func(t *testing.T) {
			for _, size := range []int{512 << 10, 2 << 20} {
				if len(b) < size {
					continue
				}
				off := (len(b) - size) / 3
				fixture := b[off : off+size]
				batch, data := d455Chunks(t, fixture)
				t.Logf("family=%s sample_size=%d sample_sha=%x records=%d", paths[i], size, sha256.Sum256(fixture), len(batch))
				read := func(k [32]byte) ([]byte, error) {
					x, ok := data[k]
					if !ok {
						return nil, fmt.Errorf("valid source missing")
					}
					return x, nil
				}
				for rep := 0; rep < 3; rep++ {
					for j := 0; j < 3; j++ {
						mode := (rep + j) % 3
						backlogHot481 = mode
						backlogHot481Calls.Store(0)
						s, e := OpenStore(t.TempDir())
						if e != nil {
							t.Fatal(e)
						}
						comp := newBlockCompressor(true, 16)
						// This is the existing explicit blocked-DEFLATE mode, not
						// a claim ordinary hot packs always choose that route.
						comp.native = false
						at := time.Now()
						p, _, e := s.stagePack(tierHot, batch, read, func(_ compactCandidate, e error) error { return e }, comp)
						wall := time.Since(at)
						if e != nil || p == "" {
							s.Close()
							t.Fatal(e, p)
						}
						seen := map[[32]byte]bool{}
						var dict int64
						var codecs [256]int
						at = time.Now()
						info, _, e := verifyPackFileWhile(p, func(r packEntry, logical, stored []byte) bool {
							if x, ok := data[r.sha]; ok {
								if !bytes.Equal(x, logical) {
									return false
								}
								seen[r.sha] = true
							}
							if r.codec == packCodecDict {
								dict += int64(len(stored))
							}
							codecs[r.codec]++
							return true
						})
						verify := time.Since(at)
						if e != nil || len(seen) != len(data) {
							s.Close()
							t.Fatal("complete native pack", e, len(seen))
						}
						t.Logf("mode=%d rep=%d calls=%d pack=%d raw_dict_payload=%d encode=%s verify=%s codecs=%v", mode, rep, backlogHot481Calls.Load(), info.size, dict, wall, verify, codecs)
						if e = s.Close(); e != nil {
							t.Fatal(e)
						}
					}
				}
			}
		})
	}
}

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
