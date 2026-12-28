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

func TestBacklogNativeTileDBDenseTiles2991(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	type tileRow struct {
		Attr       string
		Tile       [2]int
		ByteRange  [2]int64 `json:"byte_range"`
		DecodedSHA string   `json:"decoded_sha"`
	}
	var rows []struct {
		Fragment, Schema string
		Tiles            []tileRow
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/2990/out/result.json")
	must(e)
	must(json.Unmarshal(b, &rows))
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	root, e := s.FileTreeCreate()
	must(e)
	w, e := s.FileTreeOpen(root.Tree, root.Gen)
	must(e)
	src := "/workspace/scratch/59970b1bf780/zs-tiledb-schema2965/__fragments"
	for _, v := range rows {
		must(w.MkdirAll("/"+v.Fragment, 0755))
		files, e := os.ReadDir(filepath.Join(src, v.Fragment))
		must(e)
		for _, d := range files {
			if d.IsDir() {
				continue
			}
			b, e := os.ReadFile(filepath.Join(src, v.Fragment, d.Name()))
			must(e)
			f, e := w.OpenFile("/"+v.Fragment+"/"+d.Name(), os.O_CREATE|os.O_WRONLY, 0600)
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
	count, zcount, rawCount := 0, 0, 0
	var wire, plain int64
	for _, v := range rows {
		for _, row := range v.Tiles {
			attr := "a0.tdb"
			if row.Attr == "q" {
				attr = "a1.tdb"
			}
			f, e := r.Open("/" + v.Fragment + "/" + attr)
			must(e)
			p := make([]byte, row.ByteRange[1]-row.ByteRange[0])
			n, e := f.ReadAt(p, row.ByteRange[0])
			if n != len(p) || e != nil && e != io.EOF {
				t.Fatal(e, n)
			}
			chunks := binary.LittleEndian.Uint64(p)
			pos := 8
			var decoded bytes.Buffer
			var replay bytes.Buffer
			replay.Write(p[:8])
			for j := uint64(0); j < chunks; j++ {
				start := pos
				orig := int(binary.LittleEndian.Uint32(p[pos:]))
				w := int(binary.LittleEndian.Uint32(p[pos+4:]))
				meta := int(binary.LittleEndian.Uint32(p[pos+8:]))
				pos += 12
				m := p[pos : pos+meta]
				pos += meta
				data := p[pos : pos+w]
				pos += w
				replay.Write(p[start : start+12+meta])
				if row.Attr == "q" {
					if meta != 0 || w != orig {
						t.Fatal("actual raw chunk")
					}
					decoded.Write(data)
					replay.Write(data)
					rawCount++
					continue
				}
				if binary.LittleEndian.Uint32(m) != 0 || binary.LittleEndian.Uint32(m[4:]) != 1 {
					t.Fatal("actual zstd compression metadata")
				}
				d, recipe, e := repSSanalyzeZstdFrame(data, int64(orig), repStructuredSSTLimits())
				must(e)
				var inverse bytes.Buffer
				must(repSSreplayZstdFrame(&inverse, recipe, d, repStructuredSSTLimits()))
				if !bytes.Equal(inverse.Bytes(), data) {
					t.Fatal("native original frame")
				}
				decoded.Write(d)
				replay.Write(inverse.Bytes())
				zcount++
			}
			if pos != len(p) || !bytes.Equal(replay.Bytes(), p) || fmt.Sprintf("%x", sha256.Sum256(decoded.Bytes())) != row.DecodedSHA {
				t.Fatal("native tile source", v.Fragment, row.Tile)
			}
			count++
			wire += int64(len(p))
			plain += int64(decoded.Len())
		}
	}
	if count != 74 || zcount != 73 || rawCount != 1 {
		t.Fatal("actual panel count", count, zcount, rawCount)
	}
	t.Logf("actual dense tiles=%d exact zstd frames=%d raw=%d wire=%d decoded=%d", count, zcount, rawCount, wire, plain)
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
