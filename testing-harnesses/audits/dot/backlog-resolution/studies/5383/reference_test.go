package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"testing"
	"time"
)

type page5383 struct {
	Family, SHA256                    string
	Page, Width, Offset, Size, Openzl int
}
type stat5383 struct {
	rows, raw, external int
	bytes               map[string]int
	encode, decode      map[string]time.Duration
	codec               map[string]map[byte]int
}

func be5383(b []byte, w int) []byte {
	out := make([]byte, len(b))
	for i := 0; i < len(b); i += w {
		for j := 0; j < w; j++ {
			out[i+j] = b[i+w-1-j]
		}
	}
	return out
}
func byteLane5383(b []byte) ([]byte, bool) {
	out := make([]byte, len(b)/4)
	for i := range out {
		u := binary.LittleEndian.Uint32(b[4*i:])
		x := math.Float32frombits(u)
		v := int32(x)
		if v < 0 || v > 255 || math.Float32bits(float32(v)) != u {
			return nil, false
		}
		out[i] = byte(v)
	}
	return out, true
}
func unbyte5383(b []byte) []byte {
	out := make([]byte, 0, 4*len(b))
	for _, x := range b {
		out = binary.LittleEndian.AppendUint32(out, math.Float32bits(float32(x)))
	}
	return out
}
func TestNativeOpenZLNumericHoldout5383(t *testing.T) {
	root := os.Getenv("ZS_ROOT5383")
	m, e := os.ReadFile(filepath.Join(root, "studies/5383/out/manifest.json"))
	if e != nil {
		t.Fatal(e)
	}
	var manifest struct {
		Rows       []page5383
		PayloadSHA string `json:"payload_sha"`
	}
	if e = json.Unmarshal(m, &manifest); e != nil || len(manifest.Rows) != 120 {
		t.Fatal("actual input", e)
	}
	body, e := os.ReadFile("/tmp/zs-frontier5383/pages.bin")
	if e != nil || fmt.Sprintf("%x", sha256.Sum256(body)) != manifest.PayloadSHA {
		t.Fatal("source corpus", e)
	}
	cs := map[string]*packCompressor{}
	for _, mode := range []string{"warm", "cold", "warm-be", "cold-be", "warm-u8", "cold-u8"} {
		c := newPackCompressor()
		c.static = packStaticRecords
		c.num = packNumeric
		c.tab = packTables
		c.code = packCode
		c.native = mode == "cold" || mode == "cold-be" || mode == "cold-u8"
		cs[mode] = c
	}
	result := map[string]*stat5383{}
	for _, p := range manifest.Rows {
		if p.Offset < 0 || p.Size <= 0 || p.Offset > len(body) || p.Size > len(body)-p.Offset {
			t.Fatal("span")
		}
		raw := body[p.Offset : p.Offset+p.Size]
		if fmt.Sprintf("%x", sha256.Sum256(raw)) != p.SHA256 {
			t.Fatal("actual SHA")
		}
		a := result[p.Family]
		if a == nil {
			a = &stat5383{bytes: map[string]int{}, encode: map[string]time.Duration{}, decode: map[string]time.Duration{}, codec: map[string]map[byte]int{}}
			result[p.Family] = a
		}
		a.rows++
		a.raw += len(raw)
		a.external += p.Openzl
		names := []string{"warm", "cold"}
		if p.Family == "sift" || p.Family == "mnist" {
			names = append(names, "warm-u8", "cold-u8")
		} else {
			names = append(names, "warm-be", "cold-be")
		}
		for _, mode := range names {
			start := time.Now()
			b := raw
			if mode == "warm-be" || mode == "cold-be" {
				b = be5383(raw, p.Width)
			}
			if mode == "warm-u8" || mode == "cold-u8" {
				var ok bool
				b, ok = byteLane5383(raw)
				if !ok {
					t.Fatal("actual input not U8 exact")
				}
			}
			h := sha256.Sum256(b)
			enc, code := cs[mode].encode(b)
			a.encode[mode] += time.Since(start)
			size := len(enc)
			if mode != "warm" && mode != "cold" {
				size++
			}
			a.bytes[mode] += size
			if a.codec[mode] == nil {
				a.codec[mode] = map[byte]int{}
			}
			a.codec[mode][code]++
			start = time.Now()
			restored, e := decodePackPayload(code, enc, uint32(len(b)), h, nil)
			if e != nil {
				t.Fatal("native payload", mode, e)
			}
			if mode == "warm-be" || mode == "cold-be" {
				restored = be5383(restored, p.Width)
			}
			if mode == "warm-u8" || mode == "cold-u8" {
				restored = unbyte5383(restored)
			}
			a.decode[mode] += time.Since(start)
			if !bytes.Equal(restored, raw) {
				t.Fatal("native exact source", p.Family, mode)
			}
		}
		start := time.Now()
		nx, ok := nxRecord(nil, raw, len(raw))
		a.encode["numeric-only"] += time.Since(start)
		if ok {
			a.bytes["numeric-only"] += len(nx)
			start = time.Now()
			out := make([]byte, len(raw))
			if !nxDecode(out, nx) || !bytes.Equal(out, raw) {
				t.Fatal("numeric exact")
			}
			a.decode["numeric-only"] += time.Since(start)
		} else {
			a.bytes["numeric-only"] += len(raw)
		}
	}
	var names []string
	for n := range result {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		a := result[n]
		t.Logf("%s rows%d raw%d openzl%d native%s encode%s decode%s codec%v", n, a.rows, a.raw, a.external, fmt.Sprint(a.bytes), fmt.Sprint(a.encode), fmt.Sprint(a.decode), a.codec)
	}
}
