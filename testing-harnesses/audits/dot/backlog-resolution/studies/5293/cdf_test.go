package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

type oracleAttr5293 struct {
	Name  string
	Type  uint32
	Count int64
	Raw   string
}
type oracleVar5293 struct {
	Name                       string
	IDs                        []int64
	Type                       uint32
	Attrs                      []oracleAttr5293
	Raw, Padded, Begin, Stride int64
	Record                     bool
	Shape                      []int64
	Dimensions                 []string
}
type oracleQuery5293 struct {
	Point         []int64
	Offset, Bytes int64
	SHA256        string
}
type oracleFile5293 struct {
	File         string
	Version      byte
	HeaderBytes  int64 `json:"header_bytes"`
	Records      int64
	RecordStride int64 `json:"record_stride"`
	Dimensions   [][]json.RawMessage
	Attrs        []oracleAttr5293
	Padding      []struct {
		Kind   string
		Offset int64
		Bytes  string
	} `json:"nonzero_header_padding"`
	Variables []struct {
		Schema  oracleVar5293
		Queries []oracleQuery5293
	}
	Queries int
}

func must5293(t *testing.T, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}
func attrs5293(t *testing.T, a []CDFAttribute, b []oracleAttr5293) {
	t.Helper()
	if len(a) != len(b) {
		t.Fatal("attributes")
	}
	for i, v := range a {
		w := b[i]
		if v.Name != w.Name || v.Type != w.Type || v.Count != w.Count || hex.EncodeToString(v.Raw) != w.Raw {
			t.Fatal("attribute", v, w)
		}
	}
}

type counted5293 struct {
	r            io.ReaderAt
	calls, bytes int64
}

func (r *counted5293) ReadAt(p []byte, off int64) (int, error) {
	n, e := r.r.ReadAt(p, off)
	r.calls++
	r.bytes += int64(n)
	return n, e
}
func TestClassicCDFOracle5293(t *testing.T) {
	root := os.Getenv("ZS_CDF_ROOT5293")
	a, e := os.Open(filepath.Join(root, "studies/5292/out/oracle.json.gz"))
	must5293(t, e)
	defer a.Close()
	z, e := gzip.NewReader(a)
	must5293(t, e)
	defer z.Close()
	var files []oracleFile5293
	must5293(t, json.NewDecoder(z).Decode(&files))
	total := 0
	for _, w := range files {
		path := filepath.Join("/tmp/zs-netcdf5292-originals", w.File)
		if _, e := os.Stat(path); os.IsNotExist(e) {
			path = filepath.Join("/tmp/zs-netcdf5292-produced", w.File)
		}
		f, e := os.Open(path)
		must5293(t, e)
		st, e := f.Stat()
		must5293(t, e)
		r := &counted5293{r: f}
		m, e := ParseClassicCDF(r, st.Size(), w.HeaderBytes)
		must5293(t, e)
		if m.Version != w.Version || m.HeaderBytes != w.HeaderBytes || m.Records != w.Records || m.RecordStride != w.RecordStride || len(m.Dimensions) != len(w.Dimensions) || len(m.Variables) != len(w.Variables) || len(m.NonzeroPadding) != len(w.Padding) || r.bytes != w.HeaderBytes {
			t.Fatal("metadata", w.File, m.HeaderBytes, w.HeaderBytes, r.bytes)
		}
		for i, d := range m.Dimensions {
			var n string
			var v int64
			must5293(t, json.Unmarshal(w.Dimensions[i][0], &n))
			must5293(t, json.Unmarshal(w.Dimensions[i][1], &v))
			if d.Name != n || d.Length != v {
				t.Fatal("dimension")
			}
		}
		for i, p := range m.NonzeroPadding {
			q := w.Padding[i]
			if p.Kind != q.Kind || p.Offset != q.Offset || hex.EncodeToString(p.Bytes) != q.Bytes {
				t.Fatal("padding")
			}
		}
		attrs5293(t, m.Attributes, w.Attrs)
		n := 0
		for i, v := range m.Variables {
			want := w.Variables[i].Schema
			if v.Name != want.Name || v.Type != want.Type || v.Raw != want.Raw || v.Padded != want.Padded || v.Begin != want.Begin || v.Stride != want.Stride || v.Record != want.Record || !slices.Equal(v.IDs, want.IDs) || !slices.Equal(v.Shape, want.Shape) || !slices.Equal(v.Dimensions, want.Dimensions) {
				t.Fatalf("%s var %+v != %+v", w.File, v, want)
			}
			attrs5293(t, v.Attrs, want.Attrs)
			for _, q := range w.Variables[i].Queries {
				off, lenB, e := v.PointExtent(m.Version, q.Point)
				must5293(t, e)
				if off != q.Offset || lenB != q.Bytes {
					t.Fatal("selected extent")
				}
				b, e := ReadCDFPoint(f, st.Size(), m.Version, v, q.Point)
				must5293(t, e)
				if fmt.Sprintf("%x", sha256.Sum256(b)) != q.SHA256 {
					t.Fatal("point SHA", w.File, v.Name, q.Point)
				}
				n++
			}
			if len(v.Shape) > 0 {
				p := make([]int64, len(v.Shape))
				p[len(p)-1] = v.Shape[len(p)-1]
				if _, _, e = v.PointExtent(m.Version, p); e == nil {
					t.Fatal("bounds")
				}
			}
		}
		if n != w.Queries {
			t.Fatal("query count")
		}
		total += n
		if _, e := ParseClassicCDF(f, st.Size(), m.HeaderBytes-1); e == nil {
			t.Fatal("header cap")
		}
		must5293(t, f.Close())
		t.Logf("%s v%d records=%d stride=%d vars=%d header=%d calls=%d queries=%d", w.File, m.Version, m.Records, m.RecordStride, len(m.Variables), m.HeaderBytes, r.calls, n)
	}
	if len(files) != 26 || total != 14880 {
		t.Fatal("fixture count", len(files), total)
	}
}
func TestClassicCDFFiniteControls5293(t *testing.T) {
	// Exact empty CDF1 source: finite immutable no variables.
	b := make([]byte, 32)
	copy(b, "CDF\x01")
	m, e := ParseClassicCDF(bytes.NewReader(b), int64(len(b)), 32)
	must5293(t, e)
	if m.HeaderBytes != 32 || len(m.Variables) != 0 {
		t.Fatal(m)
	}
	for n := 0; n < len(b); n++ {
		if _, e := ParseClassicCDF(bytes.NewReader(b[:n]), int64(n), 32); e == nil {
			t.Fatal("truncated header", n)
		}
	}
}
