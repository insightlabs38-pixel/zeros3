package main

import (
	"bytes"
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

// Test-only TIFF early-change LZW inverse; fixed dictionary and stack avoid
// per-code allocations. Bound both dictionary traversal and output by tile size.
func tiffLZW3070(data []byte, expected int) ([]byte, error) {
	var prefix [4096]uint16
	var suffix [4096]byte
	var stack [4096]byte
	for i := 0; i < 256; i++ {
		suffix[i] = byte(i)
	}
	next, width, prev, pos := 258, 9, -1, 0
	out := make([]byte, 0, expected)
	read := func() (int, error) {
		if pos+width > len(data)*8 {
			return 0, io.ErrUnexpectedEOF
		}
		v := 0
		for k := 0; k < width; k++ {
			v = v<<1 | int((data[pos/8]>>uint(7-pos%8))&1)
			pos++
		}
		return v, nil
	}
	expand := func(code int) (int, byte, error) {
		n := 0
		for code >= 256 {
			if code < 258 || code >= next || n >= len(stack)-1 {
				return 0, 0, fmt.Errorf("LZW dictionary")
			}
			stack[n] = suffix[code]
			n++
			code = int(prefix[code])
		}
		stack[n] = byte(code)
		n++
		return n, byte(code), nil
	}
	for {
		c, e := read()
		if e != nil {
			return nil, e
		}
		if c == 256 {
			next, width, prev = 258, 9, -1
			continue
		}
		if c == 257 {
			break
		}
		special := c == next && prev >= 0
		d := c
		if special {
			d = prev
		}
		n, first, e := expand(d)
		if e != nil {
			return nil, e
		}
		need := n
		if special {
			need++
		}
		if need > expected-len(out) {
			return nil, fmt.Errorf("LZW output")
		}
		for j := n - 1; j >= 0; j-- {
			out = append(out, stack[j])
		}
		if special {
			out = append(out, first)
		}
		if prev >= 0 && next < 4096 {
			prefix[next] = uint16(prev)
			suffix[next] = first
			next++
			if width < 12 && next == (1<<width)-1 {
				width++
			}
		}
		prev = c
	}
	if len(out) != expected {
		return nil, fmt.Errorf("LZW length")
	}
	return out, nil
}
func TestBacklogNativeTIFFDecode3070(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	type file struct {
		File    string
		WireSHA string `json:"wire_sha"`
		IFDs    []struct {
			Kind, Width, Height, Samples, Compression, Predictor int
			TileWidth                                            int `json:"tile_width"`
			TileHeight                                           int `json:"tile_height"`
			Tiles                                                []struct {
				ByteRange    [2]int64 `json:"byte_range"`
				RawSHA       string   `json:"decoded_sha"`
				VisibleSHA   string   `json:"visible_sha"`
				VisibleShape [3]int   `json:"visible_shape"`
				Present      *bool
			}
		}
	}
	var cases []file
	b, e := os.ReadFile("/tmp/zs-resume/studies/3065/out/result.json")
	must(e)
	must(json.Unmarshal(b, &cases))
	b, e = os.ReadFile("/tmp/zs-resume/studies/3068/out/result.json")
	must(e)
	var sparse []file
	must(json.Unmarshal(b, &sparse))
	cases = append(cases, sparse...)
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	root, e := s.FileTreeCreate()
	must(e)
	w, e := s.FileTreeOpen(root.Tree, root.Gen)
	must(e)
	for _, x := range cases {
		b, e := os.ReadFile(filepath.Join("/workspace/scratch/59970b1bf780/zs-cog3062", x.File))
		must(e)
		if fmt.Sprintf("%x", sha256.Sum256(b)) != x.WireSHA {
			t.Fatal("actual source")
		}
		h, e := w.OpenFile("/"+x.File, os.O_CREATE|os.O_WRONLY, 0600)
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
	sha := func(p []byte) string { return fmt.Sprintf("%x", sha256.Sum256(p)) }
	present, absent := 0, 0
	by := map[int]int{}
	for _, x := range cases {
		h, e := r.Open("/" + x.File)
		must(e)
		for _, d := range x.IFDs {
			mask := d.Kind&4 != 0
			expected := d.TileWidth * d.TileHeight * d.Samples * 2
			if mask {
				expected = (d.TileWidth + 7) / 8 * d.TileHeight
			}
			for _, v := range d.Tiles {
				if v.Present != nil && !*v.Present {
					if v.ByteRange != [2]int64{} {
						t.Fatal("absent slot")
					}
					absent++
					continue
				}
				p := make([]byte, v.ByteRange[1]-v.ByteRange[0])
				n, e := h.ReadAt(p, v.ByteRange[0])
				if n != len(p) || e != nil && e != io.EOF {
					t.Fatal("native physical read")
				}
				var raw []byte
				switch d.Compression {
				case 8:
					z, e := zlib.NewReader(bytes.NewReader(p))
					must(e)
					raw, e = io.ReadAll(z)
					must(e)
					must(z.Close())
					if len(p) < 6 {
						t.Fatal("zlib frame")
					}
					repDFinitFixed()
					st := &repDFStream{}
					parser := repDFparser{br: repDFbitReader{data: p[2 : len(p)-4]}, opt: repDFOptions{MaxOutput: expected, MaxBlocks: 4096}.norm(), s: st}
					must(parser.run())
					wire, e := st.Bytes()
					must(e)
					if !bytes.Equal(wire, p[2:len(p)-4]) || !bytes.Equal(st.Plain, raw) {
						t.Fatal("existing native raw deflate exact inverse")
					}
				case 50000:
					plain, recipe, e := repSSanalyzeZstdFrame(p, int64(expected), repStructuredSSTLimits())
					must(e)
					var z bytes.Buffer
					must(repSSreplayZstdFrame(&z, recipe, plain, repStructuredSSTLimits()))
					if !bytes.Equal(z.Bytes(), p) {
						t.Fatal("existing native Zstd exact inverse")
					}
					raw = plain
				case 5:
					raw, e = tiffLZW3070(p, expected)
					must(e)
				default:
					t.Fatal("compression", d.Compression)
				}
				if len(raw) != expected || sha(raw) != v.RawSHA {
					t.Fatal("producer physical decoded SHA", x.File, d.Compression)
				}
				vh, vw, vs := v.VisibleShape[0], v.VisibleShape[1], v.VisibleShape[2]
				var visible []byte
				if mask {
					stride := (d.TileWidth + 7) / 8
					for y := 0; y < vh; y++ {
						for x := 0; x < vw; x++ {
							if raw[y*stride+x/8]&(1<<uint(7-x%8)) != 0 {
								visible = append(visible, 255)
							} else {
								visible = append(visible, 0)
							}
						}
					}
				} else {
					if d.Predictor != 2 {
						t.Fatal("actual predictor")
					}
					stride := d.TileWidth * d.Samples * 2
					plain := bytes.Clone(raw)
					for y := 0; y < d.TileHeight; y++ {
						for x := 1; x < d.TileWidth; x++ {
							for k := 0; k < d.Samples; k++ {
								at := y*stride + (x*d.Samples+k)*2
								prev := at - d.Samples*2
								a := binary.LittleEndian.Uint16(plain[at:])
								b := binary.LittleEndian.Uint16(plain[prev:])
								binary.LittleEndian.PutUint16(plain[at:], a+b)
							}
						}
					}
					for y := 0; y < vh; y++ {
						visible = append(visible, plain[y*stride:y*stride+vw*vs*2]...)
					}
				}
				if sha(visible) != v.VisibleSHA {
					t.Fatal("exact visible tile", x.File, d.Kind)
				}
				present++
				by[d.Compression]++
			}
		}
	}
	if present != 508 || absent != 2 {
		t.Fatal("actual scope", present, absent)
	}
	t.Logf("actual source visible blocks=%d absent=%d compression=%v", present, absent, by)
}
