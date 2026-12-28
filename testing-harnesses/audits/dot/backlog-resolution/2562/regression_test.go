package main

import (
	"bytes"
	"compress/bzip2"
	"compress/gzip"
	"compress/zlib"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

type n5Meta2557 struct {
	Dimensions, BlockSize []int64
	DataType              string
	Compression           struct {
		Type    string
		UseZlib bool
	}
}
type n5View2557 struct {
	root                 string
	m                    n5Meta2557
	dt                   arrayDType
	read, calls, missing int64
}

func openN52557(root string) (*n5View2557, error) {
	b, e := os.ReadFile(filepath.Join(root, "attributes.json"))
	if e != nil {
		return nil, e
	}
	v := &n5View2557{root: root}
	if e = json.Unmarshal(b, &v.m); e != nil {
		return nil, e
	}
	if len(v.m.Dimensions) == 0 || len(v.m.Dimensions) != len(v.m.BlockSize) {
		return nil, fmt.Errorf("N5 dimensions")
	}
	dt, e := parseArrayDType(json.RawMessage(strconv.Quote(v.m.DataType)))
	if e != nil {
		return nil, e
	}
	v.dt = dt
	if arrayProd(v.m.BlockSize) > arrayMaxChunk/int64(dt.size) {
		return nil, fmt.Errorf("N5 block resource bound")
	}
	for i, n := range v.m.Dimensions {
		if n < 0 || v.m.BlockSize[i] < 1 {
			return nil, fmt.Errorf("N5 geometry")
		}
	}
	return v, nil
}

type n5Block2557 struct {
	shape   []int64
	data    []byte
	missing bool
}

func (v *n5View2557) block(coord []int64) (*n5Block2557, error) {
	path := v.root
	for _, n := range coord {
		path = filepath.Join(path, strconv.FormatInt(n, 10))
	}
	r, e := os.ReadFile(path)
	if os.IsNotExist(e) {
		v.missing++
		return &n5Block2557{missing: true}, nil
	}
	if e != nil {
		return nil, e
	}
	v.read += int64(len(r))
	v.calls++
	if len(r) < 4 || binary.BigEndian.Uint16(r[:2]) != 0 || int(binary.BigEndian.Uint16(r[2:4])) != len(coord) || len(r) < 4+4*len(coord) {
		return nil, fmt.Errorf("N5 regular block header")
	}
	sh := make([]int64, len(coord))
	for i, c := range coord {
		sh[i] = int64(binary.BigEndian.Uint32(r[4+i*4:]))
		visible := min(v.m.BlockSize[i], v.m.Dimensions[i]-c*v.m.BlockSize[i])
		if sh[i] < visible || sh[i] > v.m.BlockSize[i] {
			return nil, fmt.Errorf("N5 block edge geometry")
		}
	}
	n := arrayProd(sh) * int64(v.dt.size)
	if n > arrayMaxChunk {
		return nil, fmt.Errorf("N5 block size")
	}
	p := r[4+4*len(coord):]
	var out []byte
	switch v.m.Compression.Type {
	case "raw":
		out = append([]byte(nil), p...)
	case "lz4":
		out, e = javaLZ42562(p, n)
	case "zstd":
		out, e = arrayUnzstd(p, n)
	case "blosc":
		out, e = arrayBloscDecode(p, n)
	case "gzip", "bzip2":
		src := bytes.NewReader(p)
		var dec io.Reader
		var closer io.Closer
		if v.m.Compression.Type == "bzip2" {
			dec = bzip2.NewReader(src)
		} else if v.m.Compression.UseZlib {
			z, e := zlib.NewReader(src)
			if e != nil {
				return nil, e
			}
			dec, closer = z, z
		} else {
			z, e := gzip.NewReader(src)
			if e != nil {
				return nil, e
			}
			z.Multistream(false)
			dec, closer = z, z
		}
		out, e = io.ReadAll(io.LimitReader(dec, n+1))
		if closer != nil {
			if ce := closer.Close(); e == nil {
				e = ce
			}
		}
		if e == nil && src.Len() != 0 {
			e = fmt.Errorf("N5 compressed stream tail")
		}
	default:
		return nil, fmt.Errorf("N5 codec not tested: %s", v.m.Compression.Type)
	}
	if e != nil || int64(len(out)) != n {
		return nil, fmt.Errorf("N5 decode %s: %v exact bytes %d/%d", v.m.Compression.Type, e, len(out), n)
	}
	// N5 raw values use big endian and the first dimension runs fastest.
	arraySwap(out, v.dt.unit())
	return &n5Block2557{shape: sh, data: out}, nil
}
func (v *n5View2557) query(region string) ([]byte, error) {
	s, e := parseArraySel(region, v.m.Dimensions, true)
	if e != nil {
		return nil, e
	}
	n := arrayProd(s.count) * int64(v.dt.size)
	if n > arrayMaxRead {
		return nil, fmt.Errorf("N5 result resource bound")
	}
	out := make([]byte, n)
	if n == 0 {
		return out, nil
	}
	dims := len(v.m.Dimensions)
	pos, c, at := make([]int64, dims), make([]int64, dims), make([]int64, dims)
	cache := map[string]*n5Block2557{}
	for i := 0; i < len(out); i += v.dt.size {
		key := ""
		for j, k := range pos {
			x := s.start[j] + k*s.step[j]
			c[j] = x / v.m.BlockSize[j]
			at[j] = x % v.m.BlockSize[j]
			key += "/" + strconv.FormatInt(c[j], 10)
		}
		d := cache[key]
		if d == nil {
			d, e = v.block(c)
			if e != nil {
				return nil, e
			}
			cache[key] = d
		}
		if !d.missing {
			var src int64
			stride := int64(1)
			for j, x := range at {
				src += x * stride
				stride *= d.shape[j]
			}
			src *= int64(v.dt.size)
			copy(out[i:i+v.dt.size], d.data[src:src+int64(v.dt.size)])
		}
		pos[dims-1]++
		for j := dims - 1; j > 0 && pos[j] == s.count[j]; j-- {
			pos[j] = 0
			pos[j-1]++
		}
	}
	return out, nil
}

// Legacy Java LZ4Block stream, distinct from standard LZ4F. The reference
// writer's XXH32 Checksum view defines a 28-bit value, not a full 32-bit field.
func javaLZ42562(src []byte, want int64) ([]byte, error) {
	if want < 0 || want > arrayMaxChunk {
		return nil, fmt.Errorf("Java LZ4 output budget")
	}
	out := make([]byte, 0, min(want, 1<<20))
	for at := 0; at < len(src); {
		if len(src)-at < 21 || string(src[at:at+8]) != "LZ4Block" {
			return nil, fmt.Errorf("Java LZ4 header")
		}
		tag := src[at+8]
		coded, plain, checksum := int64(binary.LittleEndian.Uint32(src[at+9:])), int64(binary.LittleEndian.Uint32(src[at+13:])), binary.LittleEndian.Uint32(src[at+17:])
		at += 21
		method := tag & 0xf0
		if method != 0x10 && method != 0x20 {
			return nil, fmt.Errorf("Java LZ4 method")
		}
		if coded == 0 && plain == 0 {
			if method != 0x10 || checksum != 0 || at != len(src) || int64(len(out)) != want {
				return nil, fmt.Errorf("Java LZ4 terminator")
			}
			return out, nil
		}
		if coded <= 0 || plain <= 0 || plain > int64(1)<<(10+uint(tag&15)) || plain > want-int64(len(out)) || coded > int64(len(src)-at) || method == 0x10 && coded != plain || method == 0x20 && coded >= plain {
			return nil, fmt.Errorf("Java LZ4 block geometry")
		}
		p := src[at : at+int(coded)]
		at += int(coded)
		dec := p
		if method == 0x20 {
			var e error
			dec, _, e = hcLz4z3Decode(p, int(plain), hcLz4z3Limits{MaxDecoded: int(plain)})
			if e != nil {
				return nil, e
			}
		}
		if int64(len(dec)) != plain || hcLz4z3XXH32(dec, 0x9747b28c)&0x0fffffff != checksum {
			return nil, fmt.Errorf("Java LZ4 actual checksum")
		}
		out = append(out, dec...)
	}
	return nil, fmt.Errorf("Java LZ4 missing terminator")
}
func TestBacklogNativeJavaLZ42562(t *testing.T) {
	type stream struct {
		Name, Path, SHA, PlainSHA string
		Offset                    int
		Plain                     int64
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/2562/fixtures.json")
	if e != nil {
		t.Fatal(e)
	}
	var rows []stream
	if e = json.Unmarshal(b, &rows); e != nil {
		t.Fatal(e)
	}
	var n int64
	for _, r := range rows {
		b, e := os.ReadFile(r.Path)
		if e != nil || fmt.Sprintf("%x", sha256.Sum256(b)) != r.SHA {
			t.Fatal("actual Java producer pin", r.Name)
		}
		p, e := javaLZ42562(b[r.Offset:], r.Plain)
		if e != nil || fmt.Sprintf("%x", sha256.Sum256(p)) != r.PlainSHA {
			t.Fatal("actual Java stream decode", r.Name, e)
		}
		n += int64(len(p))
	}
	t.Logf("actual Java writer streams=%d decoded=%d", len(rows), n)
	type query struct{ Kind, Region, SHA string }
	type frame struct {
		Name, Path string
		Stage      int
		Files      map[string]struct {
			SHA   string
			Bytes int64
		}
		Queries []query
	}
	b, e = os.ReadFile("/tmp/zs-resume/studies/2562/datasets.json")
	if e != nil {
		t.Fatal(e)
	}
	var frames []frame
	if e = json.Unmarshal(b, &frames); e != nil {
		t.Fatal(e)
	}
	for _, r := range frames {
		t.Run(fmt.Sprintf("%s-%d", r.Name, r.Stage), func(t *testing.T) {
			for name, f := range r.Files {
				b, e := os.ReadFile(filepath.Join(r.Path, name))
				if e != nil || int64(len(b)) != f.Bytes || fmt.Sprintf("%x", sha256.Sum256(b)) != f.SHA {
					t.Fatal("actual N5 Java block source pin")
				}
			}
			v, e := openN52557(r.Path)
			if e != nil {
				t.Fatal(e)
			}
			for _, q := range r.Queries {
				b, e := v.query(q.Region)
				if e != nil || fmt.Sprintf("%x", sha256.Sum256(b)) != q.SHA {
					t.Fatal("actual numeric N5 Java LZ4 query", q.Kind, e)
				}
			}
			t.Logf("actual Java N5 queries=%d requested bytes=%d block files=%d", len(r.Queries), v.read, v.calls)
		})
	}
}
