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
	"testing"
)

func TestBacklogNativeTileDBSparseTiles2997(t *testing.T) {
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
	var rows []struct {
		Fragment string
		Tiles    []struct {
			Tile, Cells int
			Columns     map[string]column
		}
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/2996/out/result.json")
	must(e)
	must(json.Unmarshal(b, &rows))
	src := "/workspace/scratch/59970b1bf780/zs-tiledb-history2918/sparse/__fragments"
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	root, e := s.FileTreeCreate()
	must(e)
	w, e := s.FileTreeOpen(root.Tree, root.Gen)
	must(e)
	for _, v := range rows {
		must(w.MkdirAll("/"+v.Fragment, 0755))
		for _, name := range []string{"a0.tdb", "d0.tdb", "d1.tdb", "__fragment_metadata.tdb"} {
			b, e := os.ReadFile(filepath.Join(src, v.Fragment, name))
			must(e)
			f, e := w.OpenFile("/"+v.Fragment+"/"+name, os.O_CREATE|os.O_WRONLY, 0600)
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
	checked, cells := 0, 0
	for _, v := range rows {
		for _, tile := range v.Tiles {
			cells += tile.Cells
			for _, name := range []string{"a0", "d0", "d1"} {
				x := tile.Columns[name]
				f, e := r.Open("/" + v.Fragment + "/" + name + ".tdb")
				must(e)
				b := make([]byte, x.ByteRange[1]-x.ByteRange[0])
				n, e := f.ReadAt(b, x.ByteRange[0])
				if n != len(b) || e != nil && e != io.EOF {
					t.Fatal(e)
				}
				count := binary.LittleEndian.Uint64(b)
				pos := 8
				var decoded, replay bytes.Buffer
				replay.Write(b[:8])
				for i := uint64(0); i < count; i++ {
					start := pos
					orig := int(binary.LittleEndian.Uint32(b[pos:]))
					w := int(binary.LittleEndian.Uint32(b[pos+4:]))
					meta := int(binary.LittleEndian.Uint32(b[pos+8:]))
					pos += 12
					m := b[pos : pos+meta]
					pos += meta
					d := b[pos : pos+w]
					pos += w
					if binary.LittleEndian.Uint32(m) != 0 || binary.LittleEndian.Uint32(m[4:]) != 1 {
						t.Fatal("actual zstd metadata")
					}
					p, recipe, e := repSSanalyzeZstdFrame(d, int64(orig), repStructuredSSTLimits())
					must(e)
					var raw bytes.Buffer
					must(repSSreplayZstdFrame(&raw, recipe, p, repStructuredSSTLimits()))
					if !bytes.Equal(raw.Bytes(), d) {
						t.Fatal("exact zstd")
					}
					decoded.Write(p)
					replay.Write(b[start : start+12+meta])
					replay.Write(raw.Bytes())
				}
				width := 4
				if name == "a0" {
					width = 2
				}
				if pos != len(b) || decoded.Len() != tile.Cells*width || !bytes.Equal(replay.Bytes(), b) || fmt.Sprintf("%x", sha256.Sum256(decoded.Bytes())) != x.DecodedSHA {
					t.Fatal("actual sparse tile", v.Fragment, tile.Tile, name)
				}
				checked++
			}
		}
	}
	if checked != 99 || cells != 16325 {
		t.Fatal(checked, cells)
	}
	t.Logf("actual sparse physical tile streams=%d independently checked coordinate/value tuples=%d", checked, cells)
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
