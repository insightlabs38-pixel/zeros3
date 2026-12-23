package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

const kv207Tile = 64
const kv207Prefix = 384
const kv207TokenBytes = kv206Layers * kv206Heads * kv206Width
const kv207LayerTokenBytes = kv206Heads * kv206Width

func kv207Body(raw []byte, layout string, tile int) []byte {
	switch layout {
	case "token":
		return raw
	case "layer":
		out := make([]byte, len(raw))
		for l := 0; l < kv206Layers; l++ {
			for t := 0; t < kv206Tokens; t++ {
				from := (t*kv206Layers + l) * kv207LayerTokenBytes
				to := (l*kv206Tokens + t) * kv207LayerTokenBytes
				copy(out[to:to+kv207LayerTokenBytes], raw[from:from+kv207LayerTokenBytes])
			}
		}
		return out
	case "tile-layer":
		out := make([]byte, kv207Tile*kv207TokenBytes)
		for l := 0; l < kv206Layers; l++ {
			for t := 0; t < kv207Tile; t++ {
				from := ((tile*kv207Tile+t)*kv206Layers + l) * kv207LayerTokenBytes
				to := (l*kv207Tile + t) * kv207LayerTokenBytes
				copy(out[to:to+kv207LayerTokenBytes], raw[from:from+kv207LayerTokenBytes])
			}
		}
		return out
	}
	panic("unknown layout")
}
func TestBacklogKV207Prefix(t *testing.T) {
	root := os.Getenv("ZEROS3_LZRC131_ROOT")
	paths, e := filepath.Glob(filepath.Join(root, "arrays108/fixtures/*-hold-*.bin"))
	if e != nil {
		t.Fatal(e)
	}
	dev, e := filepath.Glob(filepath.Join(root, "arrays108/fixtures/*-dev-*.bin"))
	if e != nil {
		t.Fatal(e)
	}
	paths = append(paths, dev...)
	var src []byte
	for _, p := range paths {
		b, e := os.ReadFile(p)
		if e != nil {
			t.Fatal(e)
		}
		src = append(src, b...)
	}
	if len(src) < (kv206Tokens+kv206Tokens-kv207Prefix)*kv207TokenBytes {
		t.Fatal("insufficient real fixture data")
	}
	a := src[:kv206Tokens*kv207TokenBytes]
	b := bytes.Clone(a)
	copy(b[kv207Prefix*kv207TokenBytes:], src[kv206Tokens*kv207TokenBytes:])
	if bytes.Equal(a, b) {
		t.Fatal("holdout must diverge")
	}
	for _, layout := range []string{"token", "layer", "tile-layer"} {
		t.Run(layout, func(t *testing.T) {
			dir := t.TempDir()
			s, e := OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			names := [2][]string{}
			seen := map[[32]byte]string{}
			measure := func() (int64, int64) {
				files, _, _, e := handoffList(dir, false)
				if e != nil {
					t.Fatal(e)
				}
				var p, all int64
				for _, f := range files {
					if f.pack != "" {
						p += f.size
					}
					all += allocatedBytes(filepath.Join(dir, f.rel))
				}
				return p, all
			}
			for idx, raw := range [][]byte{a, b} {
				chunks := 1
				if layout == "tile-layer" {
					chunks = kv206Tokens / kv207Tile
				}
				for i := 0; i < chunks; i++ {
					body := kv207Body(raw, layout, i)
					sum := sha256.Sum256(body)
					key, ok := seen[sum]
					if !ok {
						key = fmt.Sprintf("%x", sum)
						if _, e = seal199Put(s, "b", key, body, "application/octet-stream", nil); e != nil {
							t.Fatal(e)
						}
						seen[sum] = key
					}
					names[idx] = append(names[idx], key)
				}
				s.sealSegments()
				pack, all := measure()
				t.Logf("layout=%s contexts=%d unique_objects=%d pack_bytes=%d file_allocated=%d", layout, idx+1, len(seen), pack, all)
			}
			if layout == "tile-layer" {
				for i := 0; i < kv207Prefix/kv207Tile; i++ {
					if names[0][i] != names[1][i] {
						t.Fatal("shared prefix not reused")
					}
				}
			}
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			s, e = OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			for idx, raw := range [][]byte{a, b} {
				refs := make([]*servedManifest, len(names[idx]))
				for i, k := range names[idx] {
					_, m, e := s.headServed("b", k)
					if e != nil {
						t.Fatal(e)
					}
					refs[i] = m
				}
				for rep := 0; rep < 3; rep++ {
					start := time.Now()
					first := time.Duration(0)
					calls := 0
					for layer := 0; layer < kv206Layers; layer++ {
						switch layout {
						case "token":
							for token := 0; token < kv207Prefix; token++ {
								off := (token*kv206Layers + layer) * kv207LayerTokenBytes
								n := kv207LayerTokenBytes
								got, e := s.readServedRange(refs[0], int64(off), int64(off+n))
								if e != nil || !bytes.Equal(got, raw[off:off+n]) {
									t.Fatal(e, layer, token)
								}
								calls++
							}
						case "layer":
							off := layer * kv206Tokens * kv207LayerTokenBytes
							n := kv207Prefix * kv207LayerTokenBytes
							got, e := s.readServedRange(refs[0], int64(off), int64(off+n))
							if e != nil || len(got) != n {
								t.Fatal(e)
							}
							for token := 0; token < kv207Prefix; token++ {
								c := (token*kv206Layers + layer) * kv207LayerTokenBytes
								g := token * kv207LayerTokenBytes
								if !bytes.Equal(got[g:g+kv207LayerTokenBytes], raw[c:c+kv207LayerTokenBytes]) {
									t.Fatal(layer, token)
								}
							}
							calls++
						case "tile-layer":
							for tile := 0; tile < kv207Prefix/kv207Tile; tile++ {
								off := layer * kv207Tile * kv207LayerTokenBytes
								n := kv207Tile * kv207LayerTokenBytes
								got, e := s.readServedRange(refs[tile], int64(off), int64(off+n))
								if e != nil || len(got) != n {
									t.Fatal(e)
								}
								for t0 := 0; t0 < kv207Tile; t0++ {
									c := ((tile*kv207Tile+t0)*kv206Layers + layer) * kv207LayerTokenBytes
									g := t0 * kv207LayerTokenBytes
									if !bytes.Equal(got[g:g+kv207LayerTokenBytes], raw[c:c+kv207LayerTokenBytes]) {
										t.Fatal(layer, tile, t0)
									}
								}
								calls++
							}
						}
						if layer == 0 {
							first = time.Since(start)
						}
					}
					t.Logf("layout=%s context=%d rep=%d plan=layerwise calls=%d logical=%d first_layer=%s total=%s", layout, idx, rep, calls, kv207Prefix*kv207TokenBytes, first, time.Since(start))
					if layout == "token" {
						start = time.Now()
						got, e := s.readServedRange(refs[0], 0, kv207Prefix*kv207TokenBytes)
						if e != nil || !bytes.Equal(got, raw[:kv207Prefix*kv207TokenBytes]) {
							t.Fatal(e)
						}
						t.Logf("layout=%s context=%d rep=%d plan=whole-prefix calls=1 logical=%d first_layer=%s total=%s", layout, idx, rep, kv207Prefix*kv207TokenBytes, time.Since(start), time.Since(start))
					}
				}
			}
			p, e := s.Verify(true)
			if e != nil || !p.OK() {
				t.Fatal(e, p.Issues)
			}
		})
	}
}
