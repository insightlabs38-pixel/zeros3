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
	"sort"
	"testing"
)

func TestBacklogNativeTileDBSparseHistory3006(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	type column struct {
		ByteRange  [2]int64 `json:"byte_range"`
		DecodedSHA string   `json:"decoded_sha"`
	}
	type oracle struct {
		Fragment string
		Tiles    []struct {
			Tile, Cells int
			Columns     map[string]column
		}
		Views []struct {
			Timestamp uint64
			Cells     int
			SHA       string
		}
	}
	cases := []struct {
		root, receipt string
		deleted       bool
	}{{"/workspace/scratch/59970b1bf780/zs-tiledb-lifecycle2920/sparse", "/tmp/zs-resume/studies/3002/out/result.json", false}, {"/workspace/scratch/59970b1bf780/zs-tiledb-deletecon3003", "/tmp/zs-resume/studies/3005/out/result.json", true}}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	root, e := s.FileTreeCreate()
	must(e)
	w, e := s.FileTreeOpen(root.Tree, root.Gen)
	must(e)
	var oracles []oracle
	for i, c := range cases {
		b, e := os.ReadFile(c.receipt)
		must(e)
		var o []oracle
		must(json.Unmarshal(b, &o))
		if len(o) != 1 {
			t.Fatal("fixture")
		}
		oracles = append(oracles, o[0])
		dest := fmt.Sprintf("/case%d", i)
		must(w.MkdirAll(dest, 0755))
		names := []string{"a0", "d0", "d1", "t"}
		if c.deleted {
			names = append(names, "dt", "dci")
		}
		for _, name := range names {
			b, e := os.ReadFile(filepath.Join(c.root, "__fragments", o[0].Fragment, name+".tdb"))
			must(e)
			f, e := w.OpenFile(dest+"/"+name, os.O_CREATE|os.O_WRONLY, 0600)
			must(e)
			_, e = f.WriteAt(b, 0)
			must(e)
			must(f.Close())
		}
	}
	root, e = w.Commit()
	must(e)
	must(w.Close())
	r, e := s.FileTreeOpenReader(root.Tree, root.Gen)
	must(e)
	defer r.Close()
	type key struct{ x, y int32 }
	type value struct {
		v    int16
		t, d uint64
	}
	for i, o := range oracles {
		var versions []struct {
			k key
			v value
		}
		names := []string{"a0", "d0", "d1", "t"}
		if cases[i].deleted {
			names = append(names, "dt", "dci")
		}
		for _, tile := range o.Tiles {
			by := map[string][]byte{}
			for _, name := range names {
				col := tile.Columns[name]
				f, e := r.Open(fmt.Sprintf("/case%d/%s", i, name))
				must(e)
				p := make([]byte, col.ByteRange[1]-col.ByteRange[0])
				n, e := f.ReadAt(p, col.ByteRange[0])
				if n != len(p) || e != nil && e != io.EOF {
					t.Fatal(e)
				}
				chunks := binary.LittleEndian.Uint64(p)
				pos := 8
				var dec, replay bytes.Buffer
				replay.Write(p[:8])
				for j := uint64(0); j < chunks; j++ {
					start := pos
					orig := int(binary.LittleEndian.Uint32(p[pos:]))
					wire := int(binary.LittleEndian.Uint32(p[pos+4:]))
					meta := int(binary.LittleEndian.Uint32(p[pos+8:]))
					pos += 12
					m := p[pos : pos+meta]
					pos += meta
					d := p[pos : pos+wire]
					pos += wire
					if binary.LittleEndian.Uint32(m) != 0 || binary.LittleEndian.Uint32(m[4:]) != 1 {
						t.Fatal("actual zstd framing")
					}
					raw, recipe, e := repSSanalyzeZstdFrame(d, int64(orig), repStructuredSSTLimits())
					must(e)
					var z bytes.Buffer
					must(repSSreplayZstdFrame(&z, recipe, raw, repStructuredSSTLimits()))
					if !bytes.Equal(z.Bytes(), d) {
						t.Fatal("exact wire")
					}
					dec.Write(raw)
					replay.Write(p[start : start+12+meta])
					replay.Write(z.Bytes())
				}
				width := 8
				if name == "d0" || name == "d1" {
					width = 4
				} else if name == "a0" {
					width = 2
				}
				if pos != len(p) || dec.Len() != tile.Cells*width || !bytes.Equal(replay.Bytes(), p) || fmt.Sprintf("%x", sha256.Sum256(dec.Bytes())) != col.DecodedSHA {
					t.Fatal("exact column", name, tile.Tile)
				}
				by[name] = dec.Bytes()
			}
			for j := 0; j < tile.Cells; j++ {
				k := key{int32(binary.LittleEndian.Uint32(by["d0"][4*j:])), int32(binary.LittleEndian.Uint32(by["d1"][4*j:]))}
				v := value{int16(binary.LittleEndian.Uint16(by["a0"][2*j:])), binary.LittleEndian.Uint64(by["t"][8*j:]), ^uint64(0)}
				if cases[i].deleted {
					v.d = binary.LittleEndian.Uint64(by["dt"][8*j:])
					idx := binary.LittleEndian.Uint64(by["dci"][8*j:])
					if v.d == ^uint64(0) && idx != ^uint64(0) || v.d != ^uint64(0) && idx != 0 {
						t.Fatal("actual condition index")
					}
				}
				versions = append(versions, struct {
					k key
					v value
				}{k, v})
			}
		}
		for _, q := range o.Views {
			state := map[key]value{}
			// Take latest write first. Filtering tombstones before latest selection
			// would resurrect an earlier value for overwritten coordinates.
			for _, row := range versions {
				if row.v.t > q.Timestamp {
					continue
				}
				if old, ok := state[row.k]; !ok || old.t < row.v.t {
					state[row.k] = row.v
				}
			}
			keys := make([]key, 0, len(state))
			for k, v := range state {
				if v.d > q.Timestamp {
					keys = append(keys, k)
				}
			}
			sort.Slice(keys, func(i, j int) bool {
				if keys[i].x != keys[j].x {
					return keys[i].x < keys[j].x
				}
				return keys[i].y < keys[j].y
			})
			var b bytes.Buffer
			b.WriteByte('[')
			for i, k := range keys {
				if i > 0 {
					b.WriteString(", ")
				}
				fmt.Fprintf(&b, "[[%d, %d], %d]", k.x, k.y, state[k].v)
			}
			b.WriteByte(']')
			if len(keys) != q.Cells || fmt.Sprintf("%x", sha256.Sum256(b.Bytes())) != q.SHA {
				t.Fatal("actual sparse historical view", cases[i].root, q.Timestamp, len(keys), q.Cells)
			}
			t.Logf("case=%d ts=%d exact visible=%d retained physical versions=%d", i, q.Timestamp, len(keys), len(versions))
		}
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
