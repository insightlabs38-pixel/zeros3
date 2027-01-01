package main

import (
	"archive/zip"
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestSparseComplexNPZ5029(t *testing.T) {
	ctx := context.Background()
	root := os.Getenv("ZS_NPZ5029")
	lim := SparseFloatArchiveLimits{MaxRows: 1 << 42, MaxDimensions: 1 << 42, MaxGroups: 100000, MaxEntries: 1000000, MaxRawFrameBytes: 16 << 20, MaxFrameBytes: 32 << 20, MaxDirectoryBytes: 8 << 20, MaxArchiveBytes: 64 << 20}
	type sample struct {
		Row, Entries uint64
		SHA          string
	}
	type ref struct {
		File, SourceSHA, WireSHA, Profile string
		Rows, Dimensions, Entries, Width  uint64
		Sample                            []sample
	}
	f, e := os.Open(os.Getenv("ZS_NPZ5029_ORACLE"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	var refs []ref
	for sc.Scan() {
		var x ref
		if e = json.Unmarshal(sc.Bytes(), &x); e != nil {
			t.Fatal(e)
		}
		refs = append(refs, x)
	}
	if e = sc.Err(); e != nil || len(refs) != 14 {
		t.Fatal(e, len(refs))
	}
	makeFile := func(t *testing.T) *os.File {
		f, e := os.CreateTemp(t.TempDir(), "complex-npz")
		if e != nil {
			t.Fatal(e)
		}
		t.Cleanup(func() { f.Close() })
		return f
	}
	for _, x := range refs {
		t.Run(x.File, func(t *testing.T) {
			raw, e := os.ReadFile(filepath.Join(root, x.File))
			if e != nil {
				t.Fatal(e)
			}
			if d := sha256.Sum256(raw); hex.EncodeToString(d[:]) != x.WireSHA {
				t.Fatal("source wire")
			}
			out := makeFile(t)
			r, e := ImportSparseComplexCSRNPZ(ctx, bytes.NewReader(raw), int64(len(raw)), 16<<20, 64<<20, 65536, out, 64, lim)
			if e != nil || r.Spec.Rows != x.Rows || r.Spec.Dimensions != x.Dimensions || r.Spec.Width != x.Width || r.Entries != x.Entries || hex.EncodeToString(r.SourceSHA[:]) != x.SourceSHA {
				t.Fatal(r, e, x.File)
			}
			a, e := OpenSparseComplexArchive(out, r.Bytes, lim)
			if e != nil || a.Verify(ctx, &r.SourceSHA) != nil {
				t.Fatal(e)
			}
			for _, q := range x.Sample {
				v, e := a.ReadRow(ctx, q.Row, lim.MaxEntries)
				if e != nil || uint64(len(v.Values)) != q.Entries {
					t.Fatal(q, e)
				}
				h := sha256.New()
				var b [24]byte
				for _, z := range v.Values {
					binary.LittleEndian.PutUint64(b[:], z.Coordinate)
					binary.LittleEndian.PutUint64(b[8:], z.RealBits)
					binary.LittleEndian.PutUint64(b[16:], z.ImagBits)
					h.Write(b[:])
				}
				if hex.EncodeToString(h.Sum(nil)) != q.SHA {
					t.Fatal("selected exact", q.Row)
				}
			}
			t.Logf("file=%s profile=%s raw_bytes=%d archive_bytes=%d entries=%d source=%x", x.File, x.Profile, len(raw), r.Bytes, r.Entries, r.SourceSHA)
		})
	}
	for _, name := range []string{"duplicate.npz", "descending.npz", "csc.npz", "bad-pointer.npz"} {
		p, e := os.ReadFile(filepath.Join(root, name))
		if e != nil {
			t.Fatal(e)
		}
		if _, e = ImportSparseComplexCSRNPZ(ctx, bytes.NewReader(p), int64(len(p)), 16<<20, 64<<20, 65536, makeFile(t), 64, lim); e == nil {
			t.Fatal("unsupported profile accepted", name)
		}
	}
	// Known local stored source, alter actual data member after its checksum was recorded.
	for _, x := range refs {
		if x.Profile != "scipy-stored" {
			continue
		}
		raw, e := os.ReadFile(filepath.Join(root, x.File))
		if e != nil {
			t.Fatal(e)
		}
		if _, e = ImportSparseComplexCSRNPZ(ctx, bytes.NewReader(raw), int64(len(raw)), int64(len(raw)-1), 64<<20, 65536, makeFile(t), 64, lim); e == nil {
			t.Fatal("input budget")
		}
		if _, e = ImportSparseComplexCSRNPZ(ctx, bytes.NewReader(raw), int64(len(raw)), 16<<20, 1, 65536, makeFile(t), 64, lim); e == nil {
			t.Fatal("decoded budget")
		}
		z, e := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
		if e != nil {
			t.Fatal(e)
		}
		bad := bytes.Clone(raw)
		for _, p := range z.File {
			if p.Name == "data.npy" {
				at, e := p.DataOffset()
				if e != nil {
					t.Fatal(e)
				}
				bad[at+int64(p.UncompressedSize64)-1] ^= 1
			}
		}
		if _, e = ImportSparseComplexCSRNPZ(ctx, bytes.NewReader(bad), int64(len(bad)), 16<<20, 64<<20, 65536, makeFile(t), 64, lim); e == nil {
			t.Fatal("changed member CRC")
		}
		break
	}
}
func TestSparseComplexNPZHeader5029(t *testing.T) {
	for _, p := range []string{
		"{'descr': '<c16', 'fortran_order': False, 'shape': (3,), }",
		"{ 'shape': (2,3), 'descr': '>c8', 'fortran_order': False, }\n",
		"{'shape': (), 'fortran_order': False, 'descr': '|S3'}",
	} {
		if _, _, e := sparseNPYHeader5029([]byte(p)); e != nil {
			t.Fatal(p, e)
		}
	}
	for _, p := range []string{
		"{'descr':'<c16','descr':'<c8','fortran_order':False,'shape':(3,)}",
		"{'descr':'<c16','fortran_order':True,'shape':(3,)}",
		"{'descr':'<c16','fortran_order':False,'shape':(-1,)}",
		"{'descr':'<c16','fortran_order':False,'shape':(3)}",
		"{'descr':'<c16','fortran_order':False,'shape':(3,), 'extra':False}",
	} {
		if _, _, e := sparseNPYHeader5029([]byte(p)); e == nil {
			t.Fatal("invalid header", p)
		}
	}
}
