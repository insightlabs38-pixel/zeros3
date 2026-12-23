package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"testing"
	"time"
)

const kv206Tokens = 512
const kv206Layers = 16
const kv206Heads = 8
const kv206Width = 256
const kv206Rows = kv206Tokens * kv206Layers * kv206Heads

func kv206Canonical(token, layer, head int) int { return (token*kv206Layers+layer)*kv206Heads + head }
func kv206Physical(layout string, token, layer, head int) (int, int) {
	switch layout {
	case "token":
		return 0, kv206Canonical(token, layer, head)
	case "layer":
		return 0, (layer*kv206Tokens+token)*kv206Heads + head
	case "head":
		return 0, (layer*kv206Heads+head)*kv206Tokens + token
	case "layer-sharded":
		return layer, token*kv206Heads + head
	case "tile-layer":
		return 0, (((token/64)*kv206Layers+layer)*64+token%64)*kv206Heads + head
	case "tile-head":
		return 0, (((token/64)*kv206Layers+layer)*kv206Heads+head)*64 + token%64
	}
	panic("unknown layout")
}

type kv206Row struct{ object, row, canon int }
type kv206Run struct {
	object, off, n int
	rows           []kv206Row
}

func TestBacklogKV206Selective(t *testing.T) {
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
	var raw []byte
	for _, p := range paths {
		d, e := os.ReadFile(p)
		if e != nil {
			t.Fatal(e)
		}
		raw = append(raw, d...)
		if len(raw) >= kv206Rows*kv206Width {
			break
		}
	}
	if len(raw) < kv206Rows*kv206Width {
		t.Fatal("no enough fixture bytes")
	}
	raw = raw[:kv206Rows*kv206Width]
	for _, layout := range []string{"token", "layer", "head", "layer-sharded", "tile-layer", "tile-head"} {
		t.Run(layout, func(t *testing.T) {
			objects := 1
			if layout == "layer-sharded" {
				objects = kv206Layers
			}
			bodies := make([][]byte, objects)
			for i := range bodies {
				bodies[i] = make([]byte, len(raw)/objects)
			}
			for token := 0; token < kv206Tokens; token++ {
				for layer := 0; layer < kv206Layers; layer++ {
					for head := 0; head < kv206Heads; head++ {
						c := kv206Canonical(token, layer, head)
						o, r := kv206Physical(layout, token, layer, head)
						copy(bodies[o][r*kv206Width:(r+1)*kv206Width], raw[c*kv206Width:(c+1)*kv206Width])
					}
				}
			}
			dir := t.TempDir()
			s, e := OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			for i, b := range bodies {
				if _, e = seal199Put(s, "b", fmt.Sprintf("%03d", i), b, "application/octet-stream", nil); e != nil {
					t.Fatal(e)
				}
			}
			s.sealSegments()
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			s, e = OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			refs := make([]*servedManifest, objects)
			for i := range refs {
				_, m, e := s.headServed("b", fmt.Sprintf("%03d", i))
				if e != nil {
					t.Fatal(e)
				}
				refs[i] = m
			}
			var packBytes, physical int64
			files, _, _, e := handoffList(dir, false)
			if e != nil {
				t.Fatal(e)
			}
			for _, f := range files {
				if f.pack != "" {
					packBytes += f.size
				}
				physical += allocatedBytes(filepath.Join(dir, f.rel))
			}
			t.Logf("layout=%s pack_bytes=%d file_allocated=%d objects=%d", layout, packBytes, physical, objects)
			for _, work := range []string{"full", "layers", "heads", "recent"} {
				var selected []kv206Row
				for token := 0; token < kv206Tokens; token++ {
					for layer := 0; layer < kv206Layers; layer++ {
						for head := 0; head < kv206Heads; head++ {
							if work == "layers" && layer != 2 && layer != 11 {
								continue
							}
							if work == "heads" && (layer != 2 && layer != 11 || head != 1 && head != 6) {
								continue
							}
							if work == "recent" && token < kv206Tokens-32 {
								continue
							}
							c := kv206Canonical(token, layer, head)
							o, r := kv206Physical(layout, token, layer, head)
							selected = append(selected, kv206Row{o, r, c})
						}
					}
				}
				sort.Slice(selected, func(i, j int) bool {
					a, b := selected[i], selected[j]
					if a.object != b.object {
						return a.object < b.object
					}
					return a.row < b.row
				})
				lastCount := -1
				for _, factor := range []int{1, 4, 16} {
					var runs []kv206Run
					for _, x := range selected {
						if len(runs) > 0 {
							r := &runs[len(runs)-1]
							nextEnd := x.row*kv206Width + kv206Width
							span := nextEnd - r.off
							if r.object == x.object && (r.off+r.n == x.row*kv206Width || (factor > 1 && span <= 1<<20 && span <= factor*(len(r.rows)+1)*kv206Width)) {
								r.n = span
								r.rows = append(r.rows, x)
								continue
							}
						}
						runs = append(runs, kv206Run{x.object, x.row * kv206Width, kv206Width, []kv206Row{x}})
					}
					if len(runs) == lastCount {
						continue
					}
					lastCount = len(runs)
					requested := 0
					for _, r := range runs {
						requested += r.n
					}
					for rep := 0; rep < 3; rep++ {
						at := time.Now()
						for _, r := range runs {
							got, e := s.readServedRange(refs[r.object], int64(r.off), int64(r.off+r.n))
							if e != nil || len(got) != r.n {
								t.Fatal(e, len(got), r.n)
							}
							for _, x := range r.rows {
								at := x.row*kv206Width - r.off
								if !bytes.Equal(got[at:at+kv206Width], raw[x.canon*kv206Width:(x.canon+1)*kv206Width]) {
									t.Fatal("selected bytes differ", layout, work, x)
								}
							}
						}
						t.Logf("layout=%s work=%s factor=%d rep=%d logical_bytes=%d requested_bytes=%d native_ranges=%d wall=%s", layout, work, factor, rep, len(selected)*kv206Width, requested, len(runs), time.Since(at))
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
