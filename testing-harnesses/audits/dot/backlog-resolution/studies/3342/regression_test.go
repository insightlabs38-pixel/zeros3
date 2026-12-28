package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"testing"
)

type countedPlane3339 struct {
	r io.ReaderAt
	n int64
}

func (r *countedPlane3339) ReadAt(p []byte, o int64) (n int, e error) {
	n, e = r.r.ReadAt(p, o)
	r.n += int64(n)
	return
}
func TestBacklogNativeVectorPlane3339(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	ctx := context.Background()
	l := VectorPlaneLimits{MaxRows: 8192, MaxElements: 1 << 24, MaxRawBytes: 64 << 20, MaxBlockBytes: 8 << 20, MaxFrameBytes: 8 << 20, MaxDirectoryBytes: 4 << 20, MaxEncodedBytes: 128 << 20}
	var manifest []struct {
		Name, File, SHA        string
		Rows, Dimension, Bytes int64
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/3339/out/source.json")
	must(e)
	must(json.Unmarshal(b, &manifest))
	if len(manifest) != 3 {
		t.Fatal("actual source manifest")
	}
	for _, m := range manifest {
		raw, e := os.ReadFile(filepath.Join("/workspace/scratch/59970b1bf780/zs-vector-raw3337", m.File))
		must(e)
		sha := sha256.Sum256(raw)
		if len(raw) != int(m.Bytes) || fmt.Sprintf("%x", sha) != m.SHA {
			t.Fatal("actual source pin")
		}
		kind, w, explicit := "uint8", 1, 4
		if m.Name == "HAR-f32" {
			kind, w, explicit = "float32", 4, 8
		} else if m.Name == "HAR-f64" {
			kind, w, explicit = "float64", 8, 16
		}
		for _, high := range []int{0, explicit} {
			spec := VectorPlaneSpec{Rows: m.Rows, Dimension: m.Dimension, BlockRows: 64, ElementType: kind, HighBits: high}
			f, e := os.CreateTemp(t.TempDir(), "plane-*.native")
			must(e)
			receipt, e := BuildVectorPlaneArchive(ctx, f, bytes.NewReader(raw), spec, l)
			must(e)
			info, e := f.Stat()
			must(e)
			if receipt.EncodedBytes != info.Size() || receipt.SourceSHA256 != m.SHA || receipt.RawBytes != int64(len(raw)) {
				t.Fatal("native build receipt", receipt)
			}
			must(f.Sync())
			must(f.Close())
			file, e := os.Open(f.Name())
			must(e)
			r := &countedPlane3339{r: file}
			a, e := OpenVectorPlaneArchive(r, info.Size(), l)
			must(e)
			if a.Receipt() != receipt {
				t.Fatal("native reopen receipt")
			}
			headerRead := r.n
			var selected bytes.Buffer
			must(a.ReadRows(ctx, &selected, m.Rows/2-1, 3))
			rowBytes := m.Dimension * int64(w)
			if !bytes.Equal(selected.Bytes(), raw[(m.Rows/2-1)*rowBytes:(m.Rows/2+2)*rowBytes]) {
				t.Fatal("cross-block random native rows")
			}
			randomRead := r.n
			must(a.Verify(ctx, &sha))
			var all bytes.Buffer
			must(a.ReadRows(ctx, &all, 0, m.Rows))
			if !bytes.Equal(all.Bytes(), raw) {
				t.Fatal("native full raw replay")
			}
			wrong := sha
			wrong[0] ^= 1
			if a.Verify(ctx, &wrong) == nil {
				t.Fatal("wrong trusted source accepted")
			}
			if a.ReadRows(ctx, io.Discard, m.Rows, 1) == nil {
				t.Fatal("range beyond rows")
			}
			if randomRead >= info.Size() || headerRead >= randomRead {
				t.Fatal("native selective physical reads", headerRead, randomRead, info.Size())
			}
			base := int64(vectorPlaneHeader) + int64(len(a.blocks))*vectorPlaneEntry
			for i := int64(0); i < m.Rows; i += 64 {
				base += int64(len(arrayZstd(raw[i*rowBytes:min(i+64, m.Rows)*rowBytes], true)))
			}
			if high == 0 && receipt.EncodedBytes > base {
				t.Fatal("automatic storage expanded against same native framing", receipt, base)
			}
			if high == 0 && (m.Name == "HAR-f32" || m.Name == "HAR-f64") && receipt.SplitBlocks == 0 {
				t.Fatal("real scientific planes not selected", receipt)
			}
			t.Logf("actual %s high=%d raw=%d baseline=%d encoded=%d split=%d ordinary=%d random/header logical=%d/%d", m.Name, high, len(raw), base, info.Size(), receipt.SplitBlocks, receipt.RawBlocks, randomRead, headerRead)
			// An accessed payload and directory corruption must refuse; unrelated
			// damage is not claimed verified by a selective read.
			wire, e := os.ReadFile(f.Name())
			must(e)
			for _, off := range []int64{36, vectorPlaneHeader + 12, a.blocks[0].a + 5} {
				bad := slicesClone3339(wire)
				bad[off] ^= 1
				z, e := OpenVectorPlaneArchive(bytes.NewReader(bad), int64(len(bad)), l)
				if e == nil {
					if e = z.ReadRows(ctx, io.Discard, 0, 1); e == nil {
						t.Fatal("accessed corrupted block accepted", off)
					}
				}
			}
			last := a.blocks[len(a.blocks)-1]
			bad := slicesClone3339(wire)
			bad[last.a+5] ^= 1
			z, e := OpenVectorPlaneArchive(bytes.NewReader(bad), int64(len(bad)), l)
			must(e)
			must(z.ReadRows(ctx, io.Discard, 0, 1))
			if z.Verify(ctx, &sha) == nil {
				t.Fatal("full verification accepted unrelated damage")
			}
			if len(a.blocks) > 0 && a.blocks[0].high != 0 {
				bad := slicesClone3339(wire)
				bad[a.blocks[0].b+5] ^= 1
				z, e := OpenVectorPlaneArchive(bytes.NewReader(bad), int64(len(bad)), l)
				must(e)
				if z.ReadRows(ctx, io.Discard, 0, 1) == nil {
					t.Fatal("residual damage accepted")
				}
			}
			must(file.Close())
		}
	}
	// Exact odd-bit padding, signed extrema, negative zero and empty geometry.
	cases := []struct {
		kind string
		w    int
		raw  []byte
	}{{"uint8", 1, []byte{0, 255, 3}}, {"int8", 1, []byte{128, 127, 0}}, {"uint16", 2, []byte{0, 0, 255, 255, 123, 0}}, {"int16", 2, []byte{0, 128, 255, 127, 0, 0}}, {"uint32", 4, []byte{0, 0, 0, 0, 255, 255, 255, 255, 1, 0, 0, 0}}, {"int32", 4, []byte{0, 0, 0, 128, 255, 255, 255, 127, 0, 0, 0, 0}}, {"float16", 2, []byte{0, 128, 1, 0, 255, 123}}, {"float32", 4, []byte{0, 0, 0, 128, 1, 0, 0, 0, 255, 255, 127, 127}}, {"boolean", 1, []byte{1, 0, 1}}}
	for _, c := range cases {
		f, e := os.CreateTemp(t.TempDir(), "tiny")
		must(e)
		s := VectorPlaneSpec{Rows: 3, Dimension: 1, BlockRows: 2, ElementType: c.kind, HighBits: 3}
		r, e := BuildVectorPlaneArchive(ctx, f, bytes.NewReader(c.raw), s, l)
		must(e)
		a, e := OpenVectorPlaneArchive(f, r.EncodedBytes, l)
		must(e)
		var out bytes.Buffer
		must(a.ReadRows(ctx, &out, 0, 3))
		if !bytes.Equal(out.Bytes(), c.raw) {
			t.Fatal("tiny exact bits", c.kind)
		}
		must(f.Close())
	}
	for _, tc := range []struct {
		spec VectorPlaneSpec
		raw  []byte
	}{{VectorPlaneSpec{Rows: 1, Dimension: 1, BlockRows: 1, ElementType: "float32"}, binary.LittleEndian.AppendUint32(nil, math.Float32bits(float32(math.Inf(1))))}, {VectorPlaneSpec{Rows: 1, Dimension: 1, BlockRows: 1, ElementType: "uint8"}, []byte{}}, {VectorPlaneSpec{Rows: 1, Dimension: 1, BlockRows: 1, ElementType: "uint8"}, []byte{1, 2}}, {VectorPlaneSpec{Rows: math.MaxInt64, Dimension: math.MaxInt64, BlockRows: 1, ElementType: "float64"}, nil}, {VectorPlaneSpec{Rows: 1, Dimension: 1, BlockRows: 1, ElementType: "boolean"}, []byte{2}}} {
		f, e := os.CreateTemp(t.TempDir(), "bad")
		must(e)
		if _, e = BuildVectorPlaneArchive(ctx, f, bytes.NewReader(tc.raw), tc.spec, l); e == nil {
			t.Fatal("bad source accepted", tc.spec)
		}
		must(f.Close())
	}
	f, e := os.CreateTemp(t.TempDir(), "empty")
	must(e)
	s := VectorPlaneSpec{Rows: 0, Dimension: 13, BlockRows: 4, ElementType: "float64"}
	r, e := BuildVectorPlaneArchive(ctx, f, bytes.NewReader(nil), s, l)
	must(e)
	a, e := OpenVectorPlaneArchive(f, r.EncodedBytes, l)
	must(e)
	must(a.Verify(ctx, nil))
	must(f.Close())
}
func slicesClone3339(b []byte) []byte { return append([]byte(nil), b...) }

func TestBacklogPagedVectorPlane3342(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	ctx := context.Background()
	raw, e := os.ReadFile("/workspace/scratch/59970b1bf780/zs-vector-raw3337/fashion-u8.raw")
	must(e)
	sha := sha256.Sum256(raw)
	if len(raw) != 4096*784 {
		t.Fatal("real vector source size")
	}
	var source []struct{ Name, SHA string }
	b, e := os.ReadFile("/tmp/zs-resume/studies/3339/out/source.json")
	must(e)
	must(json.Unmarshal(b, &source))
	if len(source) != 3 || source[0].Name != "fashion-u8" || fmt.Sprintf("%x", sha) != source[0].SHA {
		t.Fatal("real vector source pin")
	}
	spec := VectorPlaneSpec{Rows: 4096, Dimension: 784, BlockRows: 1, ElementType: "uint8", HighBits: 4}
	l := VectorPlaneLimits{MaxRows: 8192, MaxElements: 1 << 24, MaxRawBytes: 64 << 20, MaxBlockBytes: 1 << 20, MaxFrameBytes: 1 << 20, MaxDirectoryBytes: 4 << 20, MaxEncodedBytes: 64 << 20}
	build := func(l VectorPlaneLimits) ([]byte, VectorPlaneReceipt) {
		f, e := os.CreateTemp(t.TempDir(), "plane")
		must(e)
		r, e := BuildVectorPlaneArchive(ctx, f, bytes.NewReader(raw), spec, l)
		must(e)
		must(f.Close())
		b, e := os.ReadFile(f.Name())
		must(e)
		if int64(len(b)) != r.EncodedBytes {
			t.Fatal("real archive length")
		}
		return b, r
	}
	paged, rp := build(l)
	low := l
	low.MaxDirectoryBytes = 4096 * vectorPlaneEntry
	flat, rf := build(low)
	if !bytes.Equal(paged[:8], vectorPlaneMagicPaged[:]) || !bytes.Equal(flat[:8], vectorPlaneMagic[:]) || rp.SourceSHA256 != rf.SourceSHA256 || rp.EncodedBytes-rf.EncodedBytes != 32*vectorPlanePageEntry {
		t.Fatal("native paged selection/fallback", rp, rf)
	}
	for i, wire := range [][]byte{flat, paged} {
		r := &countedPlane3339{r: bytes.NewReader(wire)}
		a, e := OpenVectorPlaneArchive(r, int64(len(wire)), l)
		must(e)
		if a.blockCount() != 4096 {
			t.Fatal("block count")
		}
		open := r.n
		var out bytes.Buffer
		must(a.ReadRows(ctx, &out, 2028, 1))
		if !bytes.Equal(out.Bytes(), raw[2028*784:2029*784]) {
			t.Fatal("exact real random row")
		}
		one := r.n
		out.Reset()
		must(a.ReadRows(ctx, &out, 127, 3))
		if !bytes.Equal(out.Bytes(), raw[127*784:130*784]) {
			t.Fatal("cross-page rows exact")
		}
		must(a.Verify(ctx, &sha))
		if a.Receipt().SplitBlocks != 4096 {
			t.Fatal("split count")
		}
		t.Logf("actual %s wire=%d cold-open=%d plus single real row=%d", []string{"flat", "paged"}[i], len(wire), open, one)
		if i == 1 && (open >= rf.EncodedBytes/10 || one >= 4096*vectorPlaneEntry/4) {
			t.Fatal("paged metadata amplification not reduced", open, one)
		}
	}
	a, e := OpenVectorPlaneArchive(bytes.NewReader(paged), int64(len(paged)), l)
	must(e)
	if len(a.pages) != 32 {
		t.Fatal("actual page count")
	}
	corrupt := slicesClone3339(paged)
	corrupt[a.pages[31].off+7] ^= 1
	z, e := OpenVectorPlaneArchive(bytes.NewReader(corrupt), int64(len(corrupt)), l)
	must(e)
	must(z.ReadRows(ctx, io.Discard, 0, 1))
	if z.ReadRows(ctx, io.Discard, 4095, 1) == nil || z.Verify(ctx, &sha) == nil {
		t.Fatal("unrelated damaged page not caught when selected or fully verified")
	}
	corrupt = slicesClone3339(paged)
	corrupt[vectorPlaneHeader+8] ^= 1
	if _, e = OpenVectorPlaneArchive(bytes.NewReader(corrupt), int64(len(corrupt)), l); e == nil {
		t.Fatal("top table damage")
	}
	// Self-consistent digests cannot justify malformed local extent geometry.
	corrupt = slicesClone3339(paged)
	p := a.pages[0]
	at := p.off + 16
	binary.LittleEndian.PutUint64(corrupt[at:], uint64(p.start+1))
	h := sha256.Sum256(corrupt[p.off : p.off+p.n])
	copy(corrupt[vectorPlaneHeader+56:], h[:])
	top := sha256.Sum256(corrupt[vectorPlaneHeader : vectorPlaneHeader+int64(len(a.pages))*vectorPlanePageEntry])
	copy(corrupt[80:112], top[:])
	hh := sha256.Sum256(corrupt[:112])
	copy(corrupt[112:144], hh[:])
	z, e = OpenVectorPlaneArchive(bytes.NewReader(corrupt), int64(len(corrupt)), l)
	must(e)
	if z.ReadRows(ctx, io.Discard, 0, 1) == nil {
		t.Fatal("digest-consistent invalid page extent accepted")
	}
}
