package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

type receipt473 struct {
	codec           byte
	logical, stored [32]byte
}

func TestBacklogDictFloor473(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	old := nativeColdLocal
	nativeColdLocal = true
	defer func() { nativeColdLocal = old; backlogProbe455Mode = 0 }()
	corpora := []struct {
		name, path string
		raw        []byte
	}{
		{"Go-held", "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt", nil},
		{"ELF-held", "elf116-corpus/rg-14.1.1.elf", nil},
		{"DEX-held", "dex111-corpus/calendar-24.dex", nil},
		{"science-held", "arrays108/fixtures/ncep-air-hold-2-53.bin", nil},
	}
	var js []byte
	files, e := filepath.Glob(filepath.Join(root, "ref64-structured/formatjs-locale/01/locale-data/*.js"))
	if e != nil || len(files) == 0 {
		t.Fatal("JS holdout files", e)
	}
	for _, p := range files {
		b, e := os.ReadFile(p)
		if e != nil {
			t.Fatal(e)
		}
		js = append(js, b...)
		js = append(js, '\n')
	}
	corpora = append(corpora, struct {
		name, path string
		raw        []byte
	}{"JS-held", "", js})
	ws, e := filepath.Glob(filepath.Join(root, "reference51/holdout/3.5.3/*.whl"))
	if e != nil || len(ws) == 0 {
		t.Fatal("wheel holdout", e)
	}
	wheel, e := os.ReadFile(ws[0])
	if e != nil {
		t.Fatal(e)
	}
	corpora = append(corpora, struct {
		name, path string
		raw        []byte
	}{"wheel-held", "", wheel})
	for _, f := range corpora {
		t.Run(f.name, func(t *testing.T) {
			raw := f.raw
			if raw == nil {
				var e error
				raw, e = os.ReadFile(filepath.Join(root, f.path))
				if e != nil {
					t.Fatal(e)
				}
			}
			for _, sz := range []int{256 << 10, 512 << 10, 1 << 20} {
				if len(raw) < sz {
					continue
				}
				start := (len(raw) - sz) * 3 / 4
				fixture := raw[start : start+sz]
				batch, data := d455Chunks(t, fixture)
				t.Logf("family=%s size=%d source_sha=%x sample_sha=%x records=%d", f.name, sz, sha256.Sum256(raw), sha256.Sum256(fixture), len(batch))
				read := func(k [32]byte) ([]byte, error) {
					v, ok := data[k]
					if !ok {
						return nil, fmt.Errorf("sample source")
					}
					return v, nil
				}
				var base map[[32]byte]receipt473
				var baseSize int64
				for rep := 0; rep < 3; rep++ {
					for j := 0; j < 3; j++ {
						mode := []int{0, 3, 4}[(rep+j)%3]
						backlogProbe455Mode = mode
						backlogProbe455Hits.Store(0)
						backlogProbe455SampleBytes.Store(0)
						s, e := OpenStore(t.TempDir())
						if e != nil {
							t.Fatal(e)
						}
						at := time.Now()
						p, _, e := s.stagePack(tierCold, batch, read, func(_ compactCandidate, e error) error { return e }, newBlockCompressor(true, 0))
						wall := time.Since(at)
						if e != nil || p == "" {
							s.Close()
							t.Fatal(e, p)
						}
						current := map[[32]byte]receipt473{}
						seen := map[[32]byte]bool{}
						var dict int64
						at = time.Now()
						info, _, e := verifyPackFileWhile(p, func(r packEntry, logical, stored []byte) bool {
							current[r.sha] = receipt473{r.codec, sha256.Sum256(logical), sha256.Sum256(stored)}
							if b, ok := data[r.sha]; ok {
								if !bytes.Equal(b, logical) {
									return false
								}
								seen[r.sha] = true
							}
							if r.codec == packCodecNativeDict {
								dict += int64(len(stored))
							}
							return true
						})
						verifyWall := time.Since(at)
						if e != nil || len(seen) != len(batch) {
							s.Close()
							t.Fatal("full native pack verify", e, len(seen))
						}
						if rep == 0 && mode == 0 {
							base = current
							baseSize = int64(info.size)
						}
						if mode == 0 && !reflect.DeepEqual(base, current) {
							s.Close()
							t.Fatal("stock deterministic stored record control")
						}
						t.Logf("mode=%d rep=%d size=%d pack=%d pack_delta=%d same_stored_records=%t dictionary_payload=%d probe=%d reused=%d encode=%s verify=%s", mode, rep, sz, info.size, int64(info.size)-baseSize, reflect.DeepEqual(base, current), dict, backlogProbe455SampleBytes.Load(), backlogProbe455Hits.Load(), wall, verifyWall)
						if e = s.Close(); e != nil {
							t.Fatal(e)
						}
					}
				}
			}
		})
	}
}
