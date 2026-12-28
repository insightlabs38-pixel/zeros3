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
func TestBacklogNativeN52557(t *testing.T) {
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
	b, e := os.ReadFile("/tmp/zs-resume/studies/2557/fixtures.json")
	if e != nil {
		t.Fatal(e)
	}
	var rows []frame
	if e = json.Unmarshal(b, &rows); e != nil {
		t.Fatal(e)
	}
	for _, r := range rows {
		t.Run(fmt.Sprintf("%s-%d", r.Name, r.Stage), func(t *testing.T) {
			for name, x := range r.Files {
				b, e := os.ReadFile(filepath.Join(r.Path, name))
				if e != nil || int64(len(b)) != x.Bytes || fmt.Sprintf("%x", sha256.Sum256(b)) != x.SHA {
					t.Fatal("actual TensorStore producer pin", name, e)
				}
			}
			v, e := openN52557(r.Path)
			if e != nil {
				t.Fatal(e)
			}
			if v.m.Compression.Type == "xz" {
				t.Log("external XZ fixture retained, native full XZ container decoder not qualified")
				return
			}
			for _, q := range r.Queries {
				start, c0, m0 := v.read, v.calls, v.missing
				out, e := v.query(q.Region)
				if e != nil {
					t.Fatalf("%s %s: %v", q.Kind, q.Region, e)
				}
				if fmt.Sprintf("%x", sha256.Sum256(out)) != q.SHA {
					t.Fatal("native N5 selected differs", q.Kind, q.Region)
				}
				if q.Kind == "full" || q.Kind == "point" {
					t.Logf("actual %s output=%d read=%d files=%d missing blocks=%d", q.Kind, len(out), v.read-start, v.calls-c0, v.missing-m0)
				}
			}
			t.Logf("actual codec=%s queries=%d selected read=%d files=%d virtual missing=%d", v.m.Compression.Type, len(r.Queries), v.read, v.calls, v.missing)
		})
	}
}
