package main

import (
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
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

type cdfWindow5296 struct {
	File, Variable string
	Lo, Hi         []int64
	Bytes          int64
	SHA256         string
}

func cdfLoad5296(t *testing.T, base, path string, d any) {
	t.Helper()
	f, e := os.Open(filepath.Join(base, path))
	must5293(t, e)
	defer f.Close()
	z, e := gzip.NewReader(f)
	must5293(t, e)
	defer z.Close()
	must5293(t, json.NewDecoder(z).Decode(d))
}
func TestClassicCDFNative5296(t *testing.T) {
	base := os.Getenv("ZS_CDF_ROOT5293")
	var files []oracleFile5293
	cdfLoad5296(t, base, "studies/5292/out/oracle.json.gz", &files)
	var windows []cdfWindow5296
	cdfLoad5296(t, base, "studies/5295/out/windows.json.gz", &windows)
	db := t.TempDir()
	s, e := OpenStore(db)
	must5293(t, e)
	root, e := s.FileTreeCreate()
	must5293(t, e)
	w, e := s.FileTreeOpen(root.Tree, root.Gen)
	must5293(t, e)
	_, e = w.SyncDir(os.Getenv("ZS_CDF_NATIVE5296"), "", FileTreeSyncOptions{Checksum: true, NoXattrs: true})
	must5293(t, e)
	root, e = w.Commit()
	must5293(t, e)
	w.Close()
	ctx := context.Background()
	total, win, empty := 0, 0, 0
	var pinned *ClassicCDFReader
	var pinQuery cdfWindow5296
	for _, want := range files {
		c, e := s.FileTreeOpenClassicCDF(ctx, root.Tree, root.Gen, want.File, want.HeaderBytes)
		must5293(t, e)
		info := c.Info()
		m := info.Metadata
		if info.Tree != root.Tree || info.TreeGeneration != root.Gen || info.TreeCommitment != fmt.Sprintf("%x", root.commit) || info.Path != want.File || m.Version != want.Version || m.HeaderBytes != want.HeaderBytes || m.Records != want.Records || m.RecordStride != want.RecordStride || len(m.Dimensions) != len(want.Dimensions) || len(m.Variables) != len(want.Variables) || len(m.NonzeroPadding) != len(want.Padding) {
			t.Fatal("metadata", want.File)
		}
		attrs5293(t, m.Attributes, want.Attrs)
		for i, d := range m.Dimensions {
			var name string
			var n int64
			must5293(t, json.Unmarshal(want.Dimensions[i][0], &name))
			must5293(t, json.Unmarshal(want.Dimensions[i][1], &n))
			if d.Name != name || d.Length != n {
				t.Fatal("dimension")
			}
		}
		for i, p := range m.NonzeroPadding {
			q := want.Padding[i]
			if p.Kind != q.Kind || p.Offset != q.Offset || hex.EncodeToString(p.Bytes) != q.Bytes {
				t.Fatal("padding")
			}
		}
		for i, v := range m.Variables {
			vwant := want.Variables[i].Schema
			if v.Name != vwant.Name || v.Type != vwant.Type || v.Raw != vwant.Raw || v.Padded != vwant.Padded || v.Begin != vwant.Begin || v.Stride != vwant.Stride || v.Record != vwant.Record || !slices.Equal(v.IDs, vwant.IDs) || !slices.Equal(v.Shape, vwant.Shape) || !slices.Equal(v.Dimensions, vwant.Dimensions) {
				t.Fatal("variable", want.File, v.Name)
			}
			attrs5293(t, v.Attrs, vwant.Attrs)
			for _, q := range want.Variables[i].Queries {
				off, n, e := v.PointExtent(m.Version, q.Point)
				must5293(t, e)
				if off != q.Offset || n != q.Bytes {
					t.Fatal("extent")
				}
				hi := append([]int64(nil), q.Point...)
				for k := range hi {
					hi[k]++
				}
				h := sha256.New()
				var read int64
				must5293(t, c.ReadWindow(ctx, v.Name, q.Point, hi, q.Bytes, func(b []byte) error { read += int64(len(b)); _, e := h.Write(b); return e }))
				if read != q.Bytes || fmt.Sprintf("%x", h.Sum(nil)) != q.SHA256 {
					t.Fatal("point", want.File, v.Name, q.Point)
				}
				total++
			}
		}
		for _, q := range windows {
			if q.File != want.File {
				continue
			}
			h := sha256.New()
			var read int64
			must5293(t, c.ReadWindow(ctx, q.Variable, q.Lo, q.Hi, q.Bytes, func(b []byte) error { read += int64(len(b)); _, e := h.Write(b); return e }))
			if read != q.Bytes || fmt.Sprintf("%x", h.Sum(nil)) != q.SHA256 {
				t.Fatal("window", q)
			}
			win++
			if q.Bytes == 0 {
				empty++
			}
			if q.Bytes > 1 {
				calls := 0
				if e = c.ReadWindow(ctx, q.Variable, q.Lo, q.Hi, q.Bytes-1, func([]byte) error { calls++; return nil }); e == nil || calls != 0 {
					t.Fatal("budget precheck")
				}
			}
			if pinned == nil && q.Bytes > 0 {
				pinned = c
				pinQuery = q
			}
		}
		if other, e := s.FileTreeOpenClassicCDF(ctx, root.Tree, root.Gen, want.File, want.HeaderBytes-1); e == nil || other != nil {
			t.Fatal("header cap")
		}
		canceled, cancel := context.WithCancel(ctx)
		cancel()
		if other, e := s.FileTreeOpenClassicCDF(canceled, root.Tree, root.Gen, want.File, 0); e == nil || other != nil {
			t.Fatal("cancel open")
		}
		if len(m.Variables) > 0 {
			v := m.Variables[0]
			if e = c.ReadWindow(canceled, v.Name, make([]int64, len(v.Shape)), v.Shape, 0, func([]byte) error { return nil }); e == nil {
				t.Fatal("canceled window")
			}
			if len(v.Shape) > 0 {
				v.Shape[0] = -1
				if c.Info().Metadata.Variables[0].Shape[0] < 0 {
					t.Fatal("metadata alias")
				}
			}
		}
		if c != pinned {
			must5293(t, c.Close())
		}
		t.Logf("%s v%d records=%d stride=%d source=%d selected=%d header_padding=%d", want.File, m.Version, m.Records, m.RecordStride, info.FileBytes, want.Queries, len(m.NonzeroPadding))
	}
	if len(files) != 26 || total != 14880 || win != 750 || empty != 117 {
		t.Fatal("counts", len(files), total, win, empty)
	}
	if pinned == nil {
		t.Fatal("missing pin")
	}
	sentinel := errors.New("abort")
	if e = pinned.ReadWindow(ctx, pinQuery.Variable, pinQuery.Lo, pinQuery.Hi, 0, func([]byte) error { return sentinel }); e != sentinel {
		t.Fatal("callback", e)
	}
	w, e = s.FileTreeOpen(root.Tree, root.Gen)
	must5293(t, e)
	must5293(t, w.Remove(pinQuery.File))
	head, e := w.Commit()
	must5293(t, e)
	w.Close()
	if other, e := s.FileTreeOpenClassicCDF(ctx, head.Tree, head.Gen, pinQuery.File, 0); e == nil || other != nil {
		t.Fatal("new removed")
	}
	h := sha256.New()
	must5293(t, pinned.ReadWindow(ctx, pinQuery.Variable, pinQuery.Lo, pinQuery.Hi, 0, func(b []byte) error { _, e := h.Write(b); return e }))
	if fmt.Sprintf("%x", h.Sum(nil)) != pinQuery.SHA256 {
		t.Fatal("old pin")
	}
	must5293(t, pinned.Close())
	if e = pinned.ReadWindow(ctx, pinQuery.Variable, pinQuery.Lo, pinQuery.Hi, 0, func([]byte) error { return nil }); e == nil {
		t.Fatal("closed")
	}
	must5293(t, pinned.Close())
	must5293(t, s.Close())
	coords := func(p []int64) string {
		out := ""
		for i, n := range p {
			if i > 0 {
				out += ","
			}
			out += fmt.Sprint(n)
		}
		return out
	}
	cmd := exec.Command(os.Args[0], "-test.run", "^TestClassicCDFCLIHelper5296$", "--", "cdf-read", "--store", db, "--gen", fmt.Sprint(root.Gen), "--var", pinQuery.Variable, "--lo", coords(pinQuery.Lo), "--hi", coords(pinQuery.Hi), root.Tree, pinQuery.File)
	cmd.Env = append(os.Environ(), "ZS_CDF5296_CLI=1")
	b, e := cmd.Output()
	must5293(t, e)
	if fmt.Sprintf("%x", sha256.Sum256(b)) != pinQuery.SHA256 {
		t.Fatal("CLI selection")
	}
}
func TestClassicCDFCLIHelper5296(t *testing.T) {
	if os.Getenv("ZS_CDF5296_CLI") == "" {
		return
	}
	for i, a := range os.Args {
		if a == "--" {
			runTree(os.Args[i+1:])
			os.Exit(0)
		}
	}
	t.Fatal("missing arguments")
}
