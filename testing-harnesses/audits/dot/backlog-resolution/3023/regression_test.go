package main

import (
	"bytes"
	"compress/bzip2"
	"compress/zlib"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogNativeTileDBFilterPanel3023(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var oracle []struct {
		Field string
		Tiles []struct {
			ByteRange   [2]int64 `json:"byte_range"`
			Decoded     int      `json:"decoded_bytes"`
			SHA         string   `json:"expected_sha"`
			Status      string
			Prior       string `json:"prior_metadata"`
			Transformed string `json:"transformed_sha"`
		}
	}
	p, e := os.ReadFile("/tmp/zs-resume/studies/3021/out/result.json")
	must(e)
	must(json.Unmarshal(p, &oracle))
	sources, e := filepath.Glob("/workspace/scratch/59970b1bf780/zs-tiledb-filter3020/__fragments/*")
	must(e)
	if len(sources) != 1 {
		t.Fatal("fixture identity")
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	root, e := s.FileTreeCreate()
	must(e)
	w, e := s.FileTreeOpen(root.Tree, root.Gen)
	must(e)
	for i := range oracle {
		n := fmt.Sprintf("a%d.tdb", i)
		b, e := os.ReadFile(filepath.Join(sources[0], n))
		must(e)
		h, e := w.OpenFile("/"+n, os.O_CREATE|os.O_WRONLY, 0600)
		must(e)
		_, e = h.WriteAt(b, 0)
		must(e)
		must(h.Close())
	}
	root, e = w.Commit()
	must(e)
	must(w.Close())
	r, e := s.FileTreeOpenReader(root.Tree, root.Gen)
	must(e)
	defer r.Close()
	zstd := func(d []byte, n int) []byte {
		raw, recipe, e := repSSanalyzeZstdFrame(d, int64(n), repStructuredSSTLimits())
		must(e)
		var z bytes.Buffer
		must(repSSreplayZstdFrame(&z, recipe, raw, repStructuredSSTLimits()))
		if !bytes.Equal(z.Bytes(), d) {
			t.Fatal("native exact zstd")
		}
		return raw
	}
	exact, held := 0, 0
	for i, f := range oracle {
		h, e := r.Open(fmt.Sprintf("/a%d.tdb", i))
		must(e)
		for _, x := range f.Tiles {
			b := make([]byte, x.ByteRange[1]-x.ByteRange[0])
			n, e := h.ReadAt(b, x.ByteRange[0])
			if n != len(b) || e != nil && e != io.EOF {
				t.Fatal("native read", n, e)
			}
			if binary.LittleEndian.Uint64(b) != 1 {
				t.Fatal("chunk geometry")
			}
			orig, wire, meta := int(binary.LittleEndian.Uint32(b[8:])), int(binary.LittleEndian.Uint32(b[12:])), int(binary.LittleEndian.Uint32(b[16:]))
			if orig != x.Decoded || 20+meta+wire != len(b) {
				t.Fatal("extent")
			}
			m, d := b[20:20+meta], b[20+meta:]
			var raw []byte
			switch f.Field {
			case "raw":
				if meta != 0 {
					t.Fatal("raw meta")
				}
				raw = d
			case "gzip":
				z, e := zlib.NewReader(bytes.NewReader(d))
				must(e)
				raw, e = io.ReadAll(z)
				must(e)
				must(z.Close())
				repDFinitFixed()
				st := &repDFStream{}
				p := repDFparser{br: repDFbitReader{data: d[2 : len(d)-4]}, opt: repDFOptions{MaxOutput: orig, MaxBlocks: 4096}.norm(), s: st}
				must(p.run())
				replay, e := st.Bytes()
				must(e)
				if !bytes.Equal(replay, d[2:len(d)-4]) || !bytes.Equal(st.Plain, raw) {
					t.Fatal("native zlib inverse")
				}
			case "zstd":
				raw = zstd(d, orig)
			case "lz4":
				lim := hcLz4z3Limits{MaxDecoded: orig, MaxSeqs: orig/4 + 1}
				plain, seq, e := hcLz4z3Decode(d, orig, lim)
				must(e)
				raw = plain
				replay, e := hcLz4z3Build(raw, seq)
				must(e)
				if !bytes.Equal(replay, d) {
					t.Fatal("native raw LZ4 inverse")
				}
			case "rle":
				if len(d)%4 != 0 {
					t.Fatal("RLE extent")
				}
				for j := 0; j < len(d); j += 4 {
					n := int(binary.BigEndian.Uint16(d[j+2:]))
					if n == 0 || n > (orig-len(raw))/2 {
						t.Fatal("RLE run")
					}
					raw = append(raw, bytes.Repeat(d[j:j+2], n)...)
				}
			case "bzip2":
				raw, e = io.ReadAll(bzip2.NewReader(bytes.NewReader(d)))
				must(e)
			case "byte_zstd", "bit_zstd", "delta_zstd":
				if len(m) != 24 || binary.LittleEndian.Uint32(m) != 1 || binary.LittleEndian.Uint32(m[4:]) != 1 {
					t.Fatal("chain metadata")
				}
				ml, mw, dl, dw := int(binary.LittleEndian.Uint32(m[8:])), int(binary.LittleEndian.Uint32(m[12:])), int(binary.LittleEndian.Uint32(m[16:])), int(binary.LittleEndian.Uint32(m[20:]))
				if mw+dw != len(d) {
					t.Fatal("chain extent")
				}
				prior, transformed := zstd(d[:mw], ml), zstd(d[mw:], dl)
				if fmt.Sprintf("%x", prior) != x.Prior || fmt.Sprintf("%x", sha256.Sum256(transformed)) != x.Transformed {
					t.Fatal("outer chain")
				}
				if f.Field == "delta_zstd" {
					if x.Status != "outer-zstd-only" {
						t.Fatal("scope")
					}
					held++
					continue
				}
				raw = make([]byte, orig)
				if f.Field == "byte_zstd" {
					for j := 0; j < orig/2; j++ {
						raw[2*j], raw[2*j+1] = transformed[j], transformed[j+orig/2]
					}
				} else if orig%16 == 0 {
					cells := orig / 2
					for j := 0; j < cells; j++ {
						for bit := 0; bit < 16; bit++ {
							v := (transformed[bit*(cells/8)+j/8] >> uint(j%8)) & 1
							raw[j*2+bit/8] |= v << uint(bit%8)
						}
					}
				} else {
					if orig != 2 {
						t.Fatal("partial control")
					}
					copy(raw, transformed)
				}
			default:
				t.Fatal(f.Field)
			}
			if len(raw) != orig || fmt.Sprintf("%x", sha256.Sum256(raw)) != x.SHA || x.Status != "exact" {
				t.Fatal("exact producer value", f.Field)
			}
			exact++
		}
	}
	if exact != 40 || held != 5 {
		t.Fatal("panel scope", exact, held)
	}
	t.Logf("actual producer filter panel=%d exact physical logical tiles, %d outer-only double delta", exact, held)
}
