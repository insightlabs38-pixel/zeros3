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

func TestBacklogNativeTIFFPlanarStripDecode3081(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var cases []struct {
		File, Order string
		WireSHA     string `json:"wire_sha"`
		IFDs        []struct {
			Kind, Compression, Predictor int
			Blocks                       []struct {
				ByteRange     [2]int64 `json:"byte_range"`
				RawSHA        string   `json:"decoded_sha"`
				VisibleSHA    string   `json:"visible_sha"`
				PhysicalShape [2]int   `json:"physical_shape"`
				VisibleShape  [3]int   `json:"visible_shape"`
			}
		}
	}
	p, e := os.ReadFile("/tmp/zs-resume/studies/3077/out/result.json")
	must(e)
	must(json.Unmarshal(p, &cases))
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	root, e := s.FileTreeCreate()
	must(e)
	w, e := s.FileTreeOpen(root.Tree, root.Gen)
	must(e)
	for _, x := range cases {
		b, e := os.ReadFile(filepath.Join("/workspace/scratch/59970b1bf780/zs-tiff-layout3076", x.File))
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
	sha := func(b []byte) string { return fmt.Sprintf("%x", sha256.Sum256(b)) }
	total := 0
	for _, x := range cases {
		var order binary.ByteOrder = binary.LittleEndian
		if x.Order == ">" {
			order = binary.BigEndian
		}
		h, e := r.Open("/" + x.File)
		must(e)
		for _, d := range x.IFDs {
			if d.Compression != 8 {
				t.Fatal("actual DEFLATE")
			}
			mask := d.Kind&4 != 0
			for _, v := range d.Blocks {
				p := make([]byte, v.ByteRange[1]-v.ByteRange[0])
				n, e := h.ReadAt(p, v.ByteRange[0])
				if n != len(p) || e != nil && e != io.EOF {
					t.Fatal("native raw source")
				}
				ph, pw := v.PhysicalShape[0], v.PhysicalShape[1]
				expected := ph * pw * 2
				if mask {
					expected = ph * ((pw + 7) / 8)
				}
				z, e := zlib.NewReader(bytes.NewReader(p))
				must(e)
				raw, e := io.ReadAll(z)
				must(e)
				must(z.Close())
				repDFinitFixed()
				st := &repDFStream{}
				parser := repDFparser{br: repDFbitReader{data: p[2 : len(p)-4]}, opt: repDFOptions{MaxOutput: expected, MaxBlocks: 4096}.norm(), s: st}
				must(parser.run())
				wire, e := st.Bytes()
				must(e)
				if len(raw) != expected || sha(raw) != v.RawSHA || !bytes.Equal(st.Plain, raw) || !bytes.Equal(wire, p[2:len(p)-4]) {
					t.Fatal("exact native deflate source", x.File)
				}
				vh, vw := v.VisibleShape[0], v.VisibleShape[1]
				var visible []byte
				if mask {
					stride := (pw + 7) / 8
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
					for y := 0; y < ph; y++ {
						var value uint16
						for x := 0; x < pw; x++ {
							value += order.Uint16(raw[(y*pw+x)*2:])
							if y < vh && x < vw {
								visible = binary.LittleEndian.AppendUint16(visible, value)
							}
						}
					}
				}
				if sha(visible) != v.VisibleSHA {
					t.Fatal("actual visible planar/strip source", x.File, d.Kind)
				}
				total++
			}
		}
	}
	if total != 264 {
		t.Fatal(total)
	}
	t.Logf("actual additional planar endian/strip native raw deflate and test-only predictor decoded blocks=%d", total)
}
