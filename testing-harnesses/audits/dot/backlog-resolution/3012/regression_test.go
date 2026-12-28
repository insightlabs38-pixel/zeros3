package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"testing"
)

func TestBacklogNativeTileDBVarNullable3012(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	type col struct {
		ByteRange [2]int64 `json:"byte_range"`
		SHA       string   `json:"decoded_sha"`
		Bytes     int      `json:"decoded_bytes"`
	}
	type fixture struct {
		Root, Fragment string
		Tiles          []struct {
			Tile, Cells int
			Columns     map[string]col
		}
	}
	data, e := os.ReadFile("/tmp/zs-resume/studies/3011/out/result.json")
	must(e)
	var fixtures []fixture
	must(json.Unmarshal(data, &fixtures))
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	root, e := s.FileTreeCreate()
	must(e)
	w, e := s.FileTreeOpen(root.Tree, root.Gen)
	must(e)
	names := []string{"a0", "a0_validity", "a1", "a1_var", "d0", "d0_var", "d1"}
	for i, f := range fixtures {
		dest := fmt.Sprintf("/case%d", i)
		must(w.MkdirAll(dest, 0755))
		for _, n := range names {
			b, e := os.ReadFile(filepath.Join(f.Root, "__fragments", f.Fragment, n+".tdb"))
			must(e)
			h, e := w.OpenFile(dest+"/"+n, os.O_CREATE|os.O_WRONLY, 0600)
			must(e)
			_, e = h.WriteAt(b, 0)
			must(e)
			must(h.Close())
		}
	}
	root, e = w.Commit()
	must(e)
	must(w.Close())
	r, e := s.FileTreeOpenReader(root.Tree, root.Gen)
	must(e)
	defer r.Close()
	for i, f := range fixtures {
		var items [][]any
		for _, tile := range f.Tiles {
			by := map[string][]byte{}
			for _, name := range names {
				c := tile.Columns[name]
				p := make([]byte, c.ByteRange[1]-c.ByteRange[0])
				h, e := r.Open(fmt.Sprintf("/case%d/%s", i, name))
				must(e)
				n, e := h.ReadAt(p, c.ByteRange[0])
				if n != len(p) || e != nil && e != io.EOF {
					t.Fatal("native read", n, e)
				}
				chunks := binary.LittleEndian.Uint64(p)
				pos := 8
				var decoded, replay bytes.Buffer
				replay.Write(p[:8])
				for j := uint64(0); j < chunks; j++ {
					start := pos
					orig, wire, meta := int(binary.LittleEndian.Uint32(p[pos:])), int(binary.LittleEndian.Uint32(p[pos+4:])), int(binary.LittleEndian.Uint32(p[pos+8:]))
					pos += 12
					m := p[pos : pos+meta]
					pos += meta
					d := p[pos : pos+wire]
					pos += wire
					replay.Write(p[start : start+12+meta])
					if name == "a0" || name == "a1_var" {
						if meta != 0 || wire != orig {
							t.Fatal("raw")
						}
						decoded.Write(d)
						replay.Write(d)
						continue
					}
					if len(m) != 16 || binary.LittleEndian.Uint32(m) != 0 || binary.LittleEndian.Uint32(m[4:]) != 1 || int(binary.LittleEndian.Uint32(m[8:])) != orig || int(binary.LittleEndian.Uint32(m[12:])) != wire {
						t.Fatal("framing")
					}
					if name == "a0_validity" {
						if len(d)%3 != 0 {
							t.Fatal("RLE")
						}
						count := 0
						for k := 0; k < len(d); k += 3 {
							num := int(binary.BigEndian.Uint16(d[k+1:]))
							if num == 0 || d[k] > 1 || num > orig-count {
								t.Fatal("validity span")
							}
							decoded.Write(bytes.Repeat(d[k:k+1], num))
							count += num
						}
						if count != orig {
							t.Fatal("validity count")
						}
						replay.Write(d)
					} else {
						raw, recipe, e := repSSanalyzeZstdFrame(d, int64(orig), repStructuredSSTLimits())
						must(e)
						var z bytes.Buffer
						must(repSSreplayZstdFrame(&z, recipe, raw, repStructuredSSTLimits()))
						if !bytes.Equal(z.Bytes(), d) {
							t.Fatal("exact zstd wire")
						}
						decoded.Write(raw)
						replay.Write(z.Bytes())
					}
				}
				if pos != len(p) || !bytes.Equal(replay.Bytes(), p) || decoded.Len() != c.Bytes || fmt.Sprintf("%x", sha256.Sum256(decoded.Bytes())) != c.SHA {
					t.Fatal("exact physical data", name, tile.Tile)
				}
				by[name] = decoded.Bytes()
			}
			split := func(o, d []byte) []string {
				if len(o) != 8*tile.Cells {
					t.Fatal("offset extent")
				}
				out := make([]string, tile.Cells)
				last := uint64(0)
				for j := 0; j < tile.Cells; j++ {
					a := binary.LittleEndian.Uint64(o[j*8:])
					z := uint64(len(d))
					if j+1 < tile.Cells {
						z = binary.LittleEndian.Uint64(o[(j+1)*8:])
					}
					if a != last || z < a || z > uint64(len(d)) {
						t.Fatal("relative offsets")
					}
					out[j] = string(d[a:z])
					last = z
				}
				return out
			}
			st, la := split(by["d0"], by["d0_var"]), split(by["a1"], by["a1_var"])
			if len(by["a0"]) != 2*tile.Cells || len(by["d1"]) != 4*tile.Cells || len(by["a0_validity"]) != tile.Cells {
				t.Fatal("cell shape")
			}
			for j := 0; j < tile.Cells; j++ {
				var v any
				if by["a0_validity"][j] == 1 {
					v = float64(int16(binary.LittleEndian.Uint16(by["a0"][j*2:])))
				}
				items = append(items, []any{st[j], float64(int32(binary.LittleEndian.Uint32(by["d1"][j*4:]))), v, la[j]})
			}
		}
		sort.Slice(items, func(a, b int) bool {
			if items[a][0] != items[b][0] {
				return items[a][0].(string) < items[b][0].(string)
			}
			return items[a][1].(float64) < items[b][1].(float64)
		})
		var oracle struct{ Items [][]any }
		p, e := os.ReadFile(fmt.Sprintf("/tmp/zs-resume/studies/%d/out/result.json", 3009+i))
		must(e)
		must(json.Unmarshal(p, &oracle))
		if !reflect.DeepEqual(items, oracle.Items) {
			t.Fatal("exact external values", i)
		}
		t.Logf("real producer=%d tiles=%d cells=%d columns=%d", 3009+i, len(f.Tiles), len(items), len(names))
	}
}
