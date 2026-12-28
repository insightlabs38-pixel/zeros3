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

func TestBacklogNativeTileDBTypedFilter3040(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var oracle []struct {
		Field string
		Width int
		Tiles []struct {
			ByteRange [2]int64 `json:"byte_range"`
			SHA       string   `json:"decoded_sha"`
			Chunks    []struct {
				Original, Wire, Metadata int
				Prior                    string
				SHA                      string `json:"decoded_sha"`
			}
		}
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/3038/out/result.json")
	must(e)
	must(json.Unmarshal(b, &oracle))
	src, e := filepath.Glob("/workspace/scratch/59970b1bf780/zs-tiledb-filter3037/__fragments/*")
	must(e)
	if len(src) != 1 {
		t.Fatal("source fixture")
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
		p, e := os.ReadFile(filepath.Join(src[0], n))
		must(e)
		h, e := w.OpenFile("/"+n, os.O_CREATE|os.O_WRONLY, 0600)
		must(e)
		_, e = h.WriteAt(p, 0)
		must(e)
		must(h.Close())
	}
	root, e = w.Commit()
	must(e)
	must(w.Close())
	r, e := s.FileTreeOpenReader(root.Tree, root.Gen)
	must(e)
	defer r.Close()
	zstd := func(p []byte, n int) []byte {
		v, recipe, e := repSSanalyzeZstdFrame(p, int64(n), repStructuredSSTLimits())
		must(e)
		var out bytes.Buffer
		must(repSSreplayZstdFrame(&out, recipe, v, repStructuredSSTLimits()))
		if !bytes.Equal(out.Bytes(), p) {
			t.Fatal("native exact Zstd")
		}
		return v
	}
	sha := func(p []byte) string { return fmt.Sprintf("%x", sha256.Sum256(p)) }
	partsZstd := func(m, d []byte) ([]byte, []byte) {
		if len(m) != 24 || binary.LittleEndian.Uint32(m) != 1 || binary.LittleEndian.Uint32(m[4:]) != 1 {
			t.Fatal("filter parts")
		}
		a, c, x, y := int(binary.LittleEndian.Uint32(m[8:])), int(binary.LittleEndian.Uint32(m[12:])), int(binary.LittleEndian.Uint32(m[16:])), int(binary.LittleEndian.Uint32(m[20:]))
		if c+y != len(d) {
			t.Fatal("part extent")
		}
		return zstd(d[:c], a), zstd(d[c:], x)
	}
	total := 0
	checks := 0
	for i, f := range oracle {
		h, e := r.Open(fmt.Sprintf("/a%d.tdb", i))
		must(e)
		for _, tile := range f.Tiles {
			p := make([]byte, tile.ByteRange[1]-tile.ByteRange[0])
			n, e := h.ReadAt(p, tile.ByteRange[0])
			if n != len(p) || e != nil && e != io.EOF {
				t.Fatal("native read")
			}
			count := binary.LittleEndian.Uint64(p)
			if count != uint64(len(tile.Chunks)) {
				t.Fatal("chunk count")
			}
			pos := 8
			var logical bytes.Buffer
			for _, q := range tile.Chunks {
				orig, wire, meta := int(binary.LittleEndian.Uint32(p[pos:])), int(binary.LittleEndian.Uint32(p[pos+4:])), int(binary.LittleEndian.Uint32(p[pos+8:]))
				pos += 12
				if orig != q.Original || wire != q.Wire || meta != q.Metadata {
					t.Fatal("actual extent")
				}
				m, d := p[pos:pos+meta], p[pos+meta:pos+meta+wire]
				pos += meta + wire
				var raw, prior []byte
				switch f.Field {
				case "raw32", "raw64":
					if meta != 0 {
						t.Fatal("raw metadata")
					}
					raw = d
				case "byte32", "byte64":
					var shuffled []byte
					prior, shuffled = partsZstd(m, d)
					raw = make([]byte, orig)
					cells := orig / f.Width
					for j := 0; j < cells; j++ {
						for k := 0; k < f.Width; k++ {
							raw[j*f.Width+k] = shuffled[k*cells+j]
						}
					}
				case "bit32", "bit64":
					var shuffled []byte
					prior, shuffled = partsZstd(m, d)
					raw = make([]byte, orig)
					for off := 0; off < orig; off += 8192 {
						n := min(8192, orig-off)
						full := n / (f.Width * 8) * (f.Width * 8)
						cells := full / f.Width
						for j := 0; j < cells; j++ {
							for bit := 0; bit < f.Width*8; bit++ {
								v := (shuffled[off+bit*(cells/8)+j/8] >> uint(j%8)) & 1
								raw[off+j*f.Width+bit/8] |= v << uint(bit%8)
							}
						}
						copy(raw[off+full:off+n], shuffled[off+full:off+n])
					}
				case "sha_zstd":
					prior, raw = partsZstd(m, d)
					if len(prior) != 48 || binary.LittleEndian.Uint32(prior) != 0 || binary.LittleEndian.Uint32(prior[4:]) != 1 || binary.LittleEndian.Uint64(prior[8:]) != uint64(orig) {
						t.Fatal("raw checksum metadata")
					}
					digest := sha256.Sum256(raw)
					if !bytes.Equal(digest[:], prior[16:]) {
						t.Fatal("raw producer checksum")
					}
					checks++
				case "zstd_sha":
					if len(m) != 104 || binary.LittleEndian.Uint32(m) != 1 || binary.LittleEndian.Uint32(m[4:]) != 1 || binary.LittleEndian.Uint64(m[8:]) != 16 || binary.LittleEndian.Uint64(m[48:]) != uint64(len(d)) {
						t.Fatal("compressed checksum metadata")
					}
					prior = m[88:]
					a, c := sha256.Sum256(prior), sha256.Sum256(d)
					if !bytes.Equal(a[:], m[16:48]) || !bytes.Equal(c[:], m[56:88]) {
						t.Fatal("producer compressed metadata/data checksums")
					}
					checks += 2
					raw = zstd(d, orig)
				default:
					t.Fatal(f.Field)
				}
				if fmt.Sprintf("%x", prior) != q.Prior || len(raw) != orig || sha(raw) != q.SHA {
					t.Fatal("actual typed inverse", f.Field)
				}
				logical.Write(raw)
				total++
			}
			if pos != len(p) || sha(logical.Bytes()) != tile.SHA {
				t.Fatal("physical tile SHA", f.Field)
			}
		}
	}
	if total != 21 || checks != 9 {
		t.Fatal("qualification scope", total, checks)
	}
	t.Logf("actual typed shuffle/checksum physical chunks=%d independent checksum parts=%d", total, checks)
}
