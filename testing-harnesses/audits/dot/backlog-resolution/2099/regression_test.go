package main

import (
	"bytes"
	"compress/zlib"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// Actual Blosc1 version2 reference for the LZ4/Zstd fixture subset.
// Every buffer extent is checked before use; no production parser or
// claim of support for other versions, filters or compressor libraries.
func bloscRead2099(b []byte, want int) ([]byte, error) {
	bad := func(s string) ([]byte, error) { return nil, fmt.Errorf("Blosc reference: %s", s) }
	if len(b) < 16 || b[0] != 2 || b[1] != 1 || b[3] == 0 || b[2]&8 != 0 || b[2]&5 == 5 {
		return bad("header")
	}
	flags, ts := b[2], int(b[3])
	n, block, cbytes := int(binary.LittleEndian.Uint32(b[4:])), int(binary.LittleEndian.Uint32(b[8:])), int(binary.LittleEndian.Uint32(b[12:]))
	if n != want || n <= 0 || n > arrayMaxChunk || block <= 0 || block > n || cbytes != len(b) {
		return bad("size")
	}
	if flags&2 != 0 {
		if len(b) != 16+n {
			return bad("memcpy size")
		}
		return bytes.Clone(b[16:]), nil
	}
	blocks := (n + block - 1) / block
	if blocks > (len(b)-16)/4 {
		return bad("block table")
	}
	type pos struct{ at, i int }
	order := make([]pos, blocks)
	for i := range order {
		at := int(binary.LittleEndian.Uint32(b[16+4*i:]))
		if at < 16+4*blocks || at >= len(b) {
			return bad("block offset")
		}
		order[i] = pos{at, i}
	}
	slices.SortFunc(order, func(a, b pos) int { return a.at - b.at })
	out := make([]byte, n)
	for k, x := range order {
		end := len(b)
		if k+1 < len(order) {
			end = order[k+1].at
		}
		if x.at >= end {
			return bad("block overlap")
		}
		lenBlock := min(block, n-x.i*block)
		splits := 1
		if flags&0x10 == 0 && ts <= 16 && lenBlock/ts >= 128 && lenBlock == block {
			splits = ts
		}
		if lenBlock%splits != 0 {
			return bad("split geometry")
		}
		each := lenBlock / splits
		plain := make([]byte, lenBlock)
		at := x.at
		for j := 0; j < splits; j++ {
			if end-at < 4 {
				return bad("split header")
			}
			size := int(binary.LittleEndian.Uint32(b[at:]))
			at += 4
			if size < 0 || size > end-at {
				return bad("split size")
			}
			raw := b[at : at+size]
			at += size
			dest := plain[j*each : (j+1)*each]
			if size == each {
				copy(dest, raw)
				continue
			}
			var v []byte
			var err error
			switch flags >> 5 {
			case 1:
				v, _, err = hcLz4z3Decode(raw, each, hcLz4z3Limits{MaxDecoded: each})
			case 4:
				v, err = arrayUnzstd(raw, int64(each))
			default:
				return bad("compressor")
			}
			if err != nil || len(v) != each {
				return bad(fmt.Sprintf("decode split: %v", err))
			}
			copy(dest, v)
		}
		if at != end {
			return bad("block tail")
		}
		dest := out[x.i*block : x.i*block+lenBlock]
		elems := lenBlock / ts
		switch {
		case flags&1 != 0 && ts > 1:
			for i := 0; i < elems; i++ {
				for j := 0; j < ts; j++ {
					dest[i*ts+j] = plain[j*elems+i]
				}
			}
			copy(dest[elems*ts:], plain[elems*ts:])
		case flags&4 != 0 && elems%8 == 0:
			for j := 0; j < ts; j++ {
				for bit := 0; bit < 8; bit++ {
					for i := 0; i < elems/8; i++ {
						v := plain[(j*8+bit)*(elems/8)+i]
						for k := 0; k < 8; k++ {
							dest[(i*8+k)*ts+j] |= (v >> k & 1) << bit
						}
					}
				}
			}
			copy(dest[elems*ts:], plain[elems*ts:])
		default:
			copy(dest, plain)
		}
	}
	return out, nil
}

func TestBacklogZarrV2NativeReference2099(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	dir := "/tmp/zs-resume/studies/2099"
	type meta struct {
		Dtype, Order  string
		Shape, Chunks []int64
		Separator     string `json:"dimension_separator"`
		Compressor    struct{ ID string }
		Fill          json.RawMessage `json:"fill_value"`
	}
	var manifest struct {
		Arrays map[string]struct {
			Metadata meta
			Logical  string `json:"logical_sha256"`
			Bytes    int64  `json:"logical_bytes"`
			Files    int    `json:"chunk_files"`
		}
		Files []struct {
			Path   string
			Size   int
			SHA256 string
		}
	}
	b, e := os.ReadFile(filepath.Join(dir, "fixture.json"))
	must(e)
	must(json.Unmarshal(b, &manifest))
	for _, f := range manifest.Files {
		v, e := os.ReadFile(filepath.Join(dir, "v2", f.Path))
		must(e)
		h := sha256.Sum256(v)
		if len(v) != f.Size || hex.EncodeToString(h[:]) != f.SHA256 {
			t.Fatal("exact producer file", f.Path)
		}
	}
	for name, r := range manifest.Arrays {
		t.Run(name, func(t *testing.T) {
			m := r.Metadata
			n, e := strconv.Atoi(m.Dtype[2:])
			must(e)
			kind := m.Dtype[1]
			dtype := arrayDType{name: fmt.Sprintf("%c%d", kind, n*8), kind: kind, size: n}
			fill, e := parseArrayFill(m.Fill, dtype)
			must(e)
			node := &arrayNode{shape: m.Shape, chunk: m.Chunks, dtype: dtype, sep: m.Separator, v2: true, fill: fill}
			if node.sep == "" {
				node.sep = "."
			}
			ch := &arrayChain{ab: arrayCodec{name: "bytes", big: m.Dtype[0] == '>'}}
			if m.Order == "F" {
				order := make([]int, len(m.Shape))
				for i := range order {
					order[i] = len(order) - 1 - i
				}
				ch.aa = []arrayCodec{{name: "transpose", order: order}}
			}
			switch m.Compressor.ID {
			case "gzip", "zstd":
				ch.bb = []arrayCodec{{name: m.Compressor.ID}}
			case "", "zlib", "blosc":
			default:
				t.Fatal("fixture codec", m.Compressor.ID)
			}
			node.chain = ch
			files := &arrayFiles{over: map[string]*arrayFile{}}
			root := filepath.Join(dir, "v2", name)
			count := 0
			must(filepath.WalkDir(root, func(p string, d fs.DirEntry, e error) error {
				if e != nil {
					return e
				}
				if d.IsDir() || strings.HasPrefix(d.Name(), ".") {
					return nil
				}
				rel, e := filepath.Rel(root, p)
				must(e)
				rel = filepath.ToSlash(rel)
				raw, e := os.ReadFile(p)
				must(e)
				switch m.Compressor.ID {
				case "zlib":
					rd, e := zlib.NewReader(bytes.NewReader(raw))
					must(e)
					raw, e = io.ReadAll(rd)
					must(e)
					must(rd.Close())
				case "blosc":
					raw, e = bloscRead2099(raw, int(arrayProd(m.Chunks))*n)
					must(e)
				}
				files.over[rel] = &arrayFile{b: raw}
				count++
				return nil
			}))
			if count != r.Files {
				t.Fatal("actual chunk count")
			}
			box := arrayBox{make([]int64, len(m.Shape)), m.Shape}
			got, st, e := files.readSel(node, box.sel())
			must(e)
			h := sha256.Sum256(got)
			if int64(len(got)) != r.Bytes || hex.EncodeToString(h[:]) != r.Logical {
				t.Fatalf("external logical identity %s got%x want%s", name, h, r.Logical)
			}
			t.Logf("actual v2 reference %s codec=%s dtype=%s order=%s sep=%q chunks=%d missing=%d logical=%d SHA exact", name, m.Compressor.ID, m.Dtype, m.Order, node.sep, count, st.Missing, len(got))
		})
	}
}
