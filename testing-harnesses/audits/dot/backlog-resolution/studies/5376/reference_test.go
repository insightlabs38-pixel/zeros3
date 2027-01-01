package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"testing"
	"time"
)

type tensorPage5376 struct {
	Family, Tensor, Split, SHA string
	Page                       int
	Bytes                      int
}
type tensorHeader5376 struct {
	Dtype       string
	DataOffsets []int64 `json:"data_offsets"`
	Shape       []int
}

func readModelPage5376(f *os.File, p tensorPage5376) ([]byte, error) {
	var head [8]byte
	if _, e := f.ReadAt(head[:], 0); e != nil {
		return nil, e
	}
	n := binary.LittleEndian.Uint64(head[:])
	if n > 16<<20 {
		return nil, fmt.Errorf("header")
	}
	b := make([]byte, n)
	if _, e := f.ReadAt(b, 8); e != nil {
		return nil, e
	}
	var h map[string]json.RawMessage
	if e := json.Unmarshal(b, &h); e != nil {
		return nil, e
	}
	var info tensorHeader5376
	if e := json.Unmarshal(h[p.Tensor], &info); e != nil {
		return nil, e
	}
	if info.Dtype != "F32" || len(info.DataOffsets) != 2 || p.Page < 0 || p.Bytes <= 0 {
		return nil, fmt.Errorf("tensor")
	}
	off := info.DataOffsets[0] + int64(p.Page)*65536
	end := off + int64(p.Bytes)
	if end > info.DataOffsets[1] {
		return nil, fmt.Errorf("extent")
	}
	b = make([]byte, p.Bytes)
	if _, e := f.ReadAt(b, int64(8+n)+off); e != nil {
		return nil, e
	}
	return b, nil
}
func bitplane5376(raw []byte) []byte {
	n := len(raw) / 4
	w := (n + 7) / 8
	b := make([]byte, 32*w)
	for i := 0; i < n; i++ {
		v := binary.LittleEndian.Uint32(raw[i*4:])
		for j := 0; j < 32; j++ {
			if v&(uint32(1)<<j) != 0 {
				b[j*w+i/8] |= byte(1) << uint(i%8)
			}
		}
	}
	return b
}
func unbitplane5376(b []byte, n int) []byte {
	w := (n + 7) / 8
	out := make([]byte, n*4)
	for i := 0; i < n; i++ {
		var v uint32
		for j := 0; j < 32; j++ {
			if b[j*w+i/8]&(byte(1)<<uint(i%8)) != 0 {
				v |= 1 << j
			}
		}
		binary.LittleEndian.PutUint32(out[i*4:], v)
	}
	return out
}
func shuffle5376(raw []byte) []byte {
	n := len(raw) / 4
	b := make([]byte, len(raw))
	for i := 0; i < n; i++ {
		for j := 0; j < 4; j++ {
			b[j*n+i] = raw[4*i+j]
		}
	}
	return b
}
func unshuffle5376(raw []byte) []byte {
	n := len(raw) / 4
	b := make([]byte, len(raw))
	for i := 0; i < n; i++ {
		for j := 0; j < 4; j++ {
			b[4*i+j] = raw[j*n+i]
		}
	}
	return b
}
func TestNativeTrainedTensorTransforms5376(t *testing.T) {
	root := os.Getenv("ZS_ROOT5376")
	b, e := os.ReadFile(filepath.Join(root, "studies/5375/out/search.json"))
	if e != nil {
		t.Fatal(e)
	}
	var o struct{ Pages []tensorPage5376 }
	if e = json.Unmarshal(b, &o); e != nil {
		t.Fatal(e)
	}
	for _, family := range []string{"bert-tiny", "minilm"} {
		f, e := os.Open("/tmp/zs-model5375/" + family + ".safetensors")
		if e != nil {
			t.Fatal(e)
		}
		var selected []tensorPage5376
		for _, p := range o.Pages {
			if p.Family == family && p.Split == "holdout" {
				selected = append(selected, p)
			}
		}
		sort.Slice(selected, func(i, j int) bool { return selected[i].SHA < selected[j].SHA })
		if len(selected) > 64 {
			selected = selected[:64]
		}
		if len(selected) < 32 {
			t.Fatal("heldout")
		}
		for _, cold := range []bool{false, true} {
			c := newPackCompressor()
			c.static = packStaticRecords
			c.num = packNumeric
			c.tab = packTables
			c.code = packCode
			c.native = cold
			var totals [3]int
			var enc, dec [3]time.Duration
			var codecs [3]map[byte]int
			for i := range codecs {
				codecs[i] = map[byte]int{}
			}
			var rawTotal int
			for _, p := range selected {
				raw, e := readModelPage5376(f, p)
				if e != nil || fmt.Sprintf("%x", sha256.Sum256(raw)) != p.SHA {
					t.Fatal("actual heldout identity", p, e)
				}
				rawTotal += len(raw)
				for mode := 0; mode < 3; mode++ {
					start := time.Now()
					body := raw
					if mode == 1 {
						body = bitplane5376(raw)
					} else if mode == 2 {
						body = shuffle5376(raw)
					}
					sum := sha256.Sum256(body)
					stored, codec := c.encode(body)
					enc[mode] += time.Since(start)
					cost := len(stored)
					if mode > 0 {
						cost++
					}
					totals[mode] += cost
					codecs[mode][codec]++
					start = time.Now()
					got, e := decodePackPayload(codec, stored, uint32(len(body)), sum, nil)
					if e != nil {
						t.Fatal("native payload", codec, e)
					}
					if mode == 1 {
						got = unbitplane5376(got, len(raw)/4)
					} else if mode == 2 {
						got = unshuffle5376(got)
					}
					dec[mode] += time.Since(start)
					if !bytes.Equal(got, raw) {
						t.Fatal("native exact roundtrip", family, mode, p.Tensor, p.Page)
					}
				}
			}
			t.Logf("%s cold%v pages%d actual raw%d native/bitplane/shuffle %v encode%v decode%v codecs%v", family, cold, len(selected), rawTotal, totals, enc, dec, codecs)
		}
		if e = f.Close(); e != nil {
			t.Fatal(e)
		}
	}
}
