package main

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"io"
	"math"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestSparseComplexArchive5019(t *testing.T) {
	ctx := context.Background()
	root := os.Getenv("ZS_COMPLEX4998")
	f, e := os.Open(os.Getenv("ZS_COMPLEX5019_ORACLE"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	type ref struct {
		File, SourceSHA, WireSHA         string
		Width, Rows, Dimensions, Entries uint64
	}
	sc := bufio.NewScanner(f)
	refs := []ref{}
	for sc.Scan() {
		var x ref
		if e = json.Unmarshal(sc.Bytes(), &x); e != nil {
			t.Fatal(e)
		}
		refs = append(refs, x)
	}
	if e = sc.Err(); e != nil || len(refs) != 6 {
		t.Fatal(e, refs)
	}
	lim := SparseFloatArchiveLimits{MaxRows: 1 << 52, MaxDimensions: 1 << 42, MaxGroups: 100000, MaxEntries: 1000000, MaxRawFrameBytes: 32 << 20, MaxFrameBytes: 64 << 20, MaxDirectoryBytes: 8 << 20, MaxArchiveBytes: 128 << 20}
	for _, x := range refs {
		t.Run(x.File+string(rune('0'+x.Width)), func(t *testing.T) {
			raw, e := os.ReadFile(filepath.Join(root, x.File))
			if e != nil {
				t.Fatal(e)
			}
			if sum := sha256.Sum256(raw); hex.EncodeToString(sum[:]) != x.WireSHA {
				t.Fatal("raw source")
			}
			m, n, vals := complexParse4999(t, filepath.Join(root, x.File))
			if m != x.Rows || n != x.Dimensions || uint64(len(vals)) != x.Entries {
				t.Fatal("geometry")
			}
			var expected [32]byte
			b, e := hex.DecodeString(x.SourceSHA)
			if e != nil || len(b) != 32 {
				t.Fatal(e)
			}
			copy(expected[:], b)
			var rows []SparseComplexArchiveRow
			for _, v := range vals {
				if len(rows) == 0 || rows[len(rows)-1].Row != v.row {
					rows = append(rows, SparseComplexArchiveRow{Row: v.row})
				}
				re, im := v.re, v.im
				if x.Width == 4 {
					re = uint64(math.Float32bits(float32(math.Float64frombits(re))))
					im = uint64(math.Float32bits(float32(math.Float64frombits(im))))
				}
				k := len(rows) - 1
				rows[k].Values = append(rows[k].Values, SparseComplexArchiveValue{v.col, re, im})
			}
			fd, e := os.CreateTemp(t.TempDir(), "typed-complex")
			if e != nil {
				t.Fatal(e)
			}
			defer fd.Close()
			at := 0
			rec, e := BuildSparseComplexArchive(ctx, fd, SparseComplexArchiveSpec{Rows: m, Dimensions: n, Width: x.Width, GroupSpan: 64}, lim, func() (SparseComplexArchiveRow, error) {
				if at == len(rows) {
					return SparseComplexArchiveRow{}, io.EOF
				}
				r := rows[at]
				at++
				return r, nil
			})
			if e != nil || rec.SourceSHA != expected || rec.Entries != x.Entries || rec.InnerSourceSHA == rec.SourceSHA {
				t.Fatal(rec, e)
			}
			a, e := OpenSparseComplexArchive(fd, rec.Bytes, lim)
			if e != nil || a.Receipt() != rec {
				t.Fatal(e)
			}
			if e = a.Verify(ctx, &expected); e != nil {
				t.Fatal(e)
			}
			wrong := expected
			wrong[0] ^= 1
			if e = a.Verify(ctx, &wrong); e == nil {
				t.Fatal("wrong expected source")
			}
			for i := 0; i < 32; i++ {
				r := uint64(i*7919) % m
				got, e := a.ReadRow(ctx, r, lim.MaxEntries)
				if e != nil {
					t.Fatal(e)
				}
				idx, ok := slices.BinarySearchFunc(rows, r, func(a SparseComplexArchiveRow, b uint64) int {
					if a.Row < b {
						return -1
					}
					if a.Row > b {
						return 1
					}
					return 0
				})
				var want []SparseComplexArchiveValue
				if ok {
					want = rows[idx].Values
				}
				if !slices.Equal(got.Values, want) {
					t.Fatal("selected")
				}
				if len(want) > 0 {
					if _, e = a.ReadRow(ctx, r, uint64(len(want)-1)); e == nil {
						t.Fatal("selection budget")
					}
				}
			}
			p, e := os.ReadFile(fd.Name())
			if e != nil {
				t.Fatal(e)
			}
			bad := slices.Clone(p)
			bad[56] ^= 1
			if _, e = OpenSparseComplexArchive(bytes.NewReader(bad), int64(len(bad)), lim); e == nil {
				t.Fatal("header digest")
			}
			if len(a.inner.frames) > 0 {
				bad = slices.Clone(p)
				bad[sparseComplexArchiveHeader+a.inner.frames[0].off] ^= 1
				y, e := OpenSparseComplexArchive(bytes.NewReader(bad), int64(len(bad)), lim)
				if e != nil || y.Verify(ctx, &expected) == nil {
					t.Fatal("frame identity", e)
				}
			}
			small := lim
			small.MaxArchiveBytes = rec.Bytes - 1
			if _, e = OpenSparseComplexArchive(fd, rec.Bytes, small); e == nil {
				t.Fatal("outer archive budget")
			}
			t.Logf("actual file=%s width=%d entries=%d archive=%d inner=%d source=%x", x.File, x.Width, rec.Entries, rec.Bytes, rec.Bytes-sparseComplexArchiveHeader, rec.SourceSHA)
		})
	}
}
func TestSparseComplexArchiveLimits5019(t *testing.T) {
	ctx := context.Background()
	lim := SparseFloatArchiveLimits{MaxRows: 1 << 52, MaxDimensions: 1 << 42, MaxGroups: 100, MaxEntries: 100, MaxRawFrameBytes: 1 << 20, MaxFrameBytes: 1 << 20, MaxDirectoryBytes: 1 << 20, MaxArchiveBytes: 4 << 20}
	makeFile := func() *os.File {
		f, e := os.CreateTemp(t.TempDir(), "complex-control")
		if e != nil {
			t.Fatal(e)
		}
		t.Cleanup(func() { f.Close() })
		return f
	}
	empty := func() (SparseComplexArchiveRow, error) { return SparseComplexArchiveRow{}, io.EOF }
	f := makeFile()
	rec, e := BuildSparseComplexArchive(ctx, f, SparseComplexArchiveSpec{Rows: 0, Dimensions: 0, Width: 8}, lim, empty)
	if e != nil {
		t.Fatal(e)
	}
	a, e := OpenSparseComplexArchive(f, rec.Bytes, lim)
	if e != nil || a.Verify(ctx, &rec.SourceSHA) != nil {
		t.Fatal("zero axes", e)
	}
	badSpec := SparseComplexArchiveSpec{Rows: 1, Dimensions: math.MaxUint64, Width: 8}
	if _, e = BuildSparseComplexArchive(ctx, makeFile(), badSpec, lim, empty); e == nil {
		t.Fatal("overflow")
	}
	// Preserve all bit patterns including nonfinite, signed zero, and explicit pair values in binary typed archive.
	values := []SparseComplexArchiveValue{{0, 0x8000000000000000, 0}, {1, 0x7ff8000000000042, 0xfff0000000000000}, {(1 << 40) - 1, 0x7ff0000000000000, 0x8000000000000000}}
	f = makeFile()
	at := 0
	rec, e = BuildSparseComplexArchive(ctx, f, SparseComplexArchiveSpec{Rows: 1 << 45, Dimensions: 1 << 40, Width: 8}, lim, func() (SparseComplexArchiveRow, error) {
		if at != 0 {
			return empty()
		}
		at++
		return SparseComplexArchiveRow{Row: 7, Values: values}, nil
	})
	if e != nil {
		t.Fatal(e)
	}
	a, e = OpenSparseComplexArchive(f, rec.Bytes, lim)
	if e != nil || a.Verify(ctx, &rec.SourceSHA) != nil {
		t.Fatal(e)
	}
	got, e := a.ReadRow(ctx, 7, 3)
	if e != nil || !slices.Equal(got.Values, values) {
		t.Fatal(got, e)
	}
	// A structurally valid inner real bit archive need not be a complex pair archive.
	f = makeFile()
	if e = sparseFloatArchivePut(f, make([]byte, sparseComplexArchiveHeader)); e != nil {
		t.Fatal(e)
	}
	at = 0
	s := SparseFloatArchiveSpec{Rows: 1, Dimensions: 4, Width: 8, GroupSpan: 64}
	il := lim
	il.MaxArchiveBytes -= sparseComplexArchiveHeader
	inner, e := BuildSparseFloatArchive(ctx, sparseComplexOffsetWriter{f, sparseComplexArchiveHeader}, s, il, func() (SparseFloatArchiveRow, error) {
		if at != 0 {
			return SparseFloatArchiveRow{}, io.EOF
		}
		at++
		return SparseFloatArchiveRow{Row: 0, Values: []SparseFloatArchiveValue{{0, 1}, {3, 2}}}, nil
	})
	if e != nil {
		t.Fatal(e)
	}
	h := make([]byte, sparseComplexArchiveHeader)
	copy(h[:8], sparseComplexArchiveMagic[:])
	for i, v := range []uint64{1, 2, 8, 64, 1, uint64(inner.Bytes)} {
		binary.LittleEndian.PutUint64(h[8+i*8:], v)
	}
	copy(h[88:120], inner.SourceSHA[:])
	sum := sha256.Sum256(h[:120])
	copy(h[120:], sum[:])
	if _, e = f.Seek(0, io.SeekStart); e != nil {
		t.Fatal(e)
	}
	if e = sparseFloatArchivePut(f, h); e != nil {
		t.Fatal(e)
	}
	a, e = OpenSparseComplexArchive(f, inner.Bytes+sparseComplexArchiveHeader, lim)
	if e != nil {
		t.Fatal("valid nested structure", e)
	}
	if e = a.Verify(ctx, nil); e == nil {
		t.Fatal("invalid pair accepted by proof")
	}
	if _, e = a.ReadRow(ctx, 0, 1); e == nil {
		t.Fatal("invalid pair accepted by selection")
	}
}
