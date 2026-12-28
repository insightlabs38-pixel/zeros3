package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogNativeTileDBDoubleDelta3028(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	type tile struct {
		ByteRange [2]int64 `json:"byte_range"`
		RawSHA    string   `json:"raw_sha"`
		InnerSHA  string   `json:"inner_sha"`
	}
	var typed []struct {
		Width int
		Tiles []tile
	}
	p, e := os.ReadFile("/tmp/zs-resume/studies/3025/out/result.json")
	must(e)
	must(json.Unmarshal(p, &typed))
	var weather []struct {
		ByteRange [2]int64 `json:"byte_range"`
		SHA       string   `json:"decoded_sha"`
		InnerSHA  string   `json:"inner_sha"`
	}
	p, e = os.ReadFile("/tmp/zs-resume/studies/3024/out/result.json")
	must(e)
	must(json.Unmarshal(p, &weather))
	type file struct {
		Src   string
		Width int
		Tiles []tile
	}
	var cases []file
	src, e := filepath.Glob("/workspace/scratch/59970b1bf780/zs-tiledb-filter3020/__fragments/*")
	must(e)
	if len(src) != 1 {
		t.Fatal("weather source")
	}
	f := file{Src: filepath.Join(src[0], "a8.tdb"), Width: 2}
	for _, x := range weather {
		f.Tiles = append(f.Tiles, tile{x.ByteRange, x.SHA, x.InnerSHA})
	}
	cases = append(cases, f)
	src, e = filepath.Glob("/workspace/scratch/59970b1bf780/zs-tiledb-delta3025/__fragments/*")
	must(e)
	if len(src) != 1 {
		t.Fatal("typed source")
	}
	for i, x := range typed {
		cases = append(cases, file{filepath.Join(src[0], fmt.Sprintf("a%d.tdb", i)), x.Width, x.Tiles})
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	root, e := s.FileTreeCreate()
	must(e)
	w, e := s.FileTreeOpen(root.Tree, root.Gen)
	must(e)
	for i, f := range cases {
		b, e := os.ReadFile(f.Src)
		must(e)
		h, e := w.OpenFile(fmt.Sprintf("/case%d", i), os.O_CREATE|os.O_WRONLY, 0600)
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
			t.Fatal("outer wire")
		}
		return raw
	}
	count, fallback := 0, 0
	for i, f := range cases {
		h, e := r.Open(fmt.Sprintf("/case%d", i))
		must(e)
		for _, x := range f.Tiles {
			b := make([]byte, x.ByteRange[1]-x.ByteRange[0])
			n, e := h.ReadAt(b, x.ByteRange[0])
			if n != len(b) || e != nil && e != io.EOF {
				t.Fatal("native source")
			}
			orig, wire, meta := int(binary.LittleEndian.Uint32(b[8:])), int(binary.LittleEndian.Uint32(b[12:])), int(binary.LittleEndian.Uint32(b[16:]))
			if binary.LittleEndian.Uint64(b) != 1 || meta != 24 || 20+meta+wire != len(b) {
				t.Fatal("outer extent")
			}
			m, d := b[20:44], b[44:]
			ml, mw, dl, dw := int(binary.LittleEndian.Uint32(m[8:])), int(binary.LittleEndian.Uint32(m[12:])), int(binary.LittleEndian.Uint32(m[16:])), int(binary.LittleEndian.Uint32(m[20:]))
			if binary.LittleEndian.Uint32(m) != 1 || binary.LittleEndian.Uint32(m[4:]) != 1 || mw+dw != len(d) {
				t.Fatal("outer parts")
			}
			prior, payload := zstd(d[:mw], ml), zstd(d[mw:], dl)
			if len(prior) != 16 || binary.LittleEndian.Uint32(prior) != 0 || binary.LittleEndian.Uint32(prior[4:]) != 1 || int(binary.LittleEndian.Uint32(prior[8:])) != orig || int(binary.LittleEndian.Uint32(prior[12:])) != len(payload) || fmt.Sprintf("%x", sha256.Sum256(payload)) != x.InnerSHA {
				t.Fatal("inner source")
			}
			width := int(payload[0])
			cells := int(binary.LittleEndian.Uint64(payload[1:]))
			if cells*f.Width != orig || cells <= 0 {
				t.Fatal("inner count")
			}
			var raw []byte
			if width >= 8*f.Width {
				raw = payload[9:]
				fallback++
			} else {
				heads := min(cells, 2)
				head := 9 + heads*f.Width
				raw = append(raw, payload[9:head]...)
				body := payload[head:]
				if len(body)%8 != 0 || len(body)/8 != (max(0, cells-heads)*(width+1)+63)/64 {
					t.Fatal("word extent")
				}
				replay := make([]byte, len(body))
				bitPos := 0
				number := func(p []byte) *big.Int {
					switch f.Width {
					case 2:
						return big.NewInt(int64(int16(binary.LittleEndian.Uint16(p))))
					case 4:
						return big.NewInt(int64(int32(binary.LittleEndian.Uint32(p))))
					case 8:
						return big.NewInt(int64(binary.LittleEndian.Uint64(p)))
					}
					t.Fatal("type width")
					return nil
				}
				appendValue := func(v *big.Int) {
					if !v.IsInt64() {
						t.Fatal("typed overflow")
					}
					n := v.Int64()
					if f.Width == 2 {
						if n != int64(int16(n)) {
							t.Fatal("int16 overflow")
						}
						raw = binary.LittleEndian.AppendUint16(raw, uint16(n))
					} else if f.Width == 4 {
						if n != int64(int32(n)) {
							t.Fatal("int32 overflow")
						}
						raw = binary.LittleEndian.AppendUint32(raw, uint32(n))
					} else {
						raw = binary.LittleEndian.AppendUint64(raw, uint64(n))
					}
				}
				bit := func() uint64 {
					word := binary.LittleEndian.Uint64(body[(bitPos/64)*8:])
					v := (word >> uint(63-bitPos%64)) & 1
					bitPos++
					return v
				}
				for j := heads; j < cells; j++ {
					sign := bit()
					mag := uint64(0)
					for k := 0; k < width; k++ {
						mag = mag<<1 | bit()
					}
					delta := big.NewInt(int64(mag))
					if sign != 0 {
						delta.Neg(delta)
					}
					last, prev := number(raw[len(raw)-f.Width:]), number(raw[len(raw)-2*f.Width:])
					want := new(big.Int).Sub(new(big.Int).Lsh(last, 1), prev)
					want.Add(want, delta)
					appendValue(want)
					symbol := mag | sign<<uint(width)
					pos := bitPos - width - 1
					for k := 0; k < width+1; k++ {
						v := (symbol >> uint(width-k)) & 1
						off := (pos + k) / 64 * 8
						word := binary.LittleEndian.Uint64(replay[off:])
						word |= v << uint(63-(pos+k)%64)
						binary.LittleEndian.PutUint64(replay[off:], word)
					}
				}
				if !bytes.Equal(replay, body) {
					t.Fatal("exact inner bit replay")
				}
			}
			if len(raw) != orig || fmt.Sprintf("%x", sha256.Sum256(raw)) != x.RawSHA {
				t.Fatal("actual producer typed values")
			}
			count++
		}
	}
	if count != 20 || fallback != 2 {
		t.Fatal("scope", count, fallback)
	}
	t.Logf("actual typed DoubleDelta native outer and test-only inner exact tiles=%d raw fallback=%d", count, fallback)
}
