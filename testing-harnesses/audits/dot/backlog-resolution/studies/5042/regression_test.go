package main

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func integralLimits5042() SparseFloatArchiveLimits {
	return SparseFloatArchiveLimits{MaxRows: 1 << 42, MaxDimensions: 1 << 42, MaxGroups: 100000, MaxEntries: 1000000, MaxRawFrameBytes: 16 << 20, MaxFrameBytes: 32 << 20, MaxDirectoryBytes: 8 << 20, MaxArchiveBytes: 64 << 20}
}
func TestSparseIntegralArchive5042(t *testing.T) {
	ctx := context.Background()
	root := os.Getenv("ZS_INTEGRAL5042")
	f, e := os.Open(os.Getenv("ZS_INTEGRAL5042_ORACLE"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	type sample struct {
		Row, Entries uint64
		Sha          string
	}
	type ref struct {
		File, Label                            string
		Rows, Dimensions, Kind, Width, Entries uint64
		WireSHA                                string `json:"wire_sha"`
		LogicalSHA                             string `json:"logical_sha"`
		Sample                                 []sample
	}
	sc := bufio.NewScanner(f)
	var refs []ref
	for sc.Scan() {
		var x ref
		if e = json.Unmarshal(sc.Bytes(), &x); e != nil {
			t.Fatal(e)
		}
		refs = append(refs, x)
	}
	if sc.Err() != nil || len(refs) != 11 {
		t.Fatal(sc.Err(), len(refs))
	}
	lim := integralLimits5042()
	for _, x := range refs {
		t.Run(x.Label, func(t *testing.T) {
			src, e := os.Open(filepath.Join(root, x.File))
			if e != nil {
				t.Fatal(e)
			}
			defer src.Close()
			h := sha256.New()
			if _, e = io.Copy(h, src); e != nil || hex.EncodeToString(h.Sum(nil)) != x.WireSHA {
				t.Fatal("source", e)
			}
			if _, e = src.Seek(0, io.SeekStart); e != nil {
				t.Fatal(e)
			}
			rd := bufio.NewReader(src)
			var rec [24]byte
			var pending bool
			var row, col, bits uint64
			load := func() error {
				_, e := io.ReadFull(rd, rec[:])
				if e != nil {
					return e
				}
				row = binary.LittleEndian.Uint64(rec[:])
				col = binary.LittleEndian.Uint64(rec[8:])
				bits = binary.LittleEndian.Uint64(rec[16:])
				pending = true
				return nil
			}
			next := func() (SparseIntegralArchiveRow, error) {
				if !pending {
					if e := load(); e != nil {
						return SparseIntegralArchiveRow{}, e
					}
				}
				out := SparseIntegralArchiveRow{Row: row}
				for pending && row == out.Row {
					out.Values = append(out.Values, SparseIntegralArchiveValue{col, bits})
					pending = false
					if e := load(); e == io.EOF {
						break
					} else if e != nil {
						return SparseIntegralArchiveRow{}, e
					}
				}
				return out, nil
			}
			stage, e := os.CreateTemp(t.TempDir(), "typed-*.bin")
			if e != nil {
				t.Fatal(e)
			}
			defer stage.Close()
			spec := SparseIntegralArchiveSpec{Rows: x.Rows, Dimensions: x.Dimensions, Kind: x.Kind, Width: x.Width, GroupSpan: 64}
			receipt, e := BuildSparseIntegralArchive(ctx, stage, spec, lim, next)
			if e != nil {
				t.Fatal(e)
			}
			if receipt.Entries != x.Entries || hex.EncodeToString(receipt.SourceSHA[:]) != x.LogicalSHA {
				t.Fatal("typed identity", receipt)
			}
			a, e := OpenSparseIntegralArchive(stage, receipt.Bytes, lim)
			if e != nil {
				t.Fatal(e)
			}
			if a.Receipt() != receipt {
				t.Fatal("receipt")
			}
			if e = a.Verify(ctx, &receipt.SourceSHA); e != nil {
				t.Fatal(e)
			}
			wrong := receipt.SourceSHA
			wrong[0] ^= 1
			if e = a.Verify(ctx, &wrong); e == nil {
				t.Fatal("different typed commitment accepted")
			}
			for _, q := range x.Sample {
				row, e := a.ReadRow(ctx, q.Row, lim.MaxEntries)
				if e != nil || uint64(len(row.Values)) != q.Entries {
					t.Fatal(q, e, len(row.Values))
				}
				hh := sha256.New()
				var b [16]byte
				for _, v := range row.Values {
					binary.LittleEndian.PutUint64(b[:], v.Coordinate)
					binary.LittleEndian.PutUint64(b[8:], v.Bits)
					hh.Write(b[:])
				}
				if hex.EncodeToString(hh.Sum(nil)) != q.Sha {
					t.Fatal("selected row", q)
				}
			}
			raw := make([]byte, receipt.Bytes)
			if _, e = stage.ReadAt(raw, 0); e != nil {
				t.Fatal(e)
			}
			bad := bytes.Clone(raw)
			bad[16] ^= 1
			if _, e = OpenSparseIntegralArchive(bytes.NewReader(bad), int64(len(bad)), lim); e == nil {
				t.Fatal("outer checksum")
			}
			tight := lim
			tight.MaxArchiveBytes = receipt.Bytes - 1
			if _, e = OpenSparseIntegralArchive(stage, receipt.Bytes, tight); e == nil {
				t.Fatal("outer bytes budget")
			}
			t.Logf("profile=%s width=%d kind=%d entries=%d archive_bytes=%d source_sha=%x exact=true", x.Label, x.Width, x.Kind, x.Entries, receipt.Bytes, receipt.SourceSHA)
		})
	}
}
func TestSparseIntegralControls5042(t *testing.T) {
	ctx := context.Background()
	lim := integralLimits5042()
	build := func(s SparseIntegralArchiveSpec, row SparseIntegralArchiveRow) (SparseIntegralArchiveReceipt, error) {
		f, e := os.CreateTemp(t.TempDir(), "control-*.bin")
		if e != nil {
			t.Fatal(e)
		}
		defer f.Close()
		once := false
		return BuildSparseIntegralArchive(ctx, f, s, lim, func() (SparseIntegralArchiveRow, error) {
			if once {
				return SparseIntegralArchiveRow{}, io.EOF
			}
			once = true
			return row, nil
		})
	}
	r := SparseIntegralArchiveRow{Row: 0, Values: []SparseIntegralArchiveValue{{Coordinate: 0, Bits: 255}}}
	signed := SparseIntegralArchiveSpec{Rows: 3, Dimensions: 3, Kind: SparseIntegralSigned, Width: 1, GroupSpan: 64}
	a, e := build(signed, r)
	if e != nil {
		t.Fatal(e)
	}
	unsigned := signed
	unsigned.Kind = SparseIntegralUnsigned
	b, e := build(unsigned, r)
	if e != nil {
		t.Fatal(e)
	}
	if a.SourceSHA == b.SourceSHA || a.InnerSourceSHA != b.InnerSourceSHA {
		t.Fatal("typed domain not distinct")
	}
	for _, x := range []struct {
		s SparseIntegralArchiveSpec
		r SparseIntegralArchiveRow
	}{
		{signed, SparseIntegralArchiveRow{Row: 0, Values: []SparseIntegralArchiveValue{{0, 256}}}},
		{SparseIntegralArchiveSpec{Rows: 3, Dimensions: 3, Kind: SparseIntegralPattern, Width: 0}, r},
		{SparseIntegralArchiveSpec{Rows: 3, Dimensions: 3, Kind: SparseIntegralSigned, Width: 0}, r},
		{SparseIntegralArchiveSpec{Rows: 3, Dimensions: 3, Kind: 9, Width: 8}, r},
	} {
		if _, e = build(x.s, x.r); e == nil {
			t.Fatal("invalid geometry accepted", x.s)
		}
	}
	giant := SparseIntegralArchiveSpec{Rows: 1 << 40, Dimensions: 1 << 38, Kind: SparseIntegralUnsigned, Width: 8, GroupSpan: 64}
	f, e := os.CreateTemp(t.TempDir(), "giant-*.bin")
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	once := false
	rr, e := BuildSparseIntegralArchive(ctx, f, giant, lim, func() (SparseIntegralArchiveRow, error) {
		if once {
			return SparseIntegralArchiveRow{}, io.EOF
		}
		once = true
		return SparseIntegralArchiveRow{Row: 1 << 39, Values: []SparseIntegralArchiveValue{{1 << 37, ^uint64(0)}}}, nil
	})
	if e != nil {
		t.Fatal(e)
	}
	g, e := OpenSparseIntegralArchive(f, rr.Bytes, lim)
	if e != nil {
		t.Fatal(e)
	}
	if e = g.Verify(ctx, &rr.SourceSHA); e != nil {
		t.Fatal(e)
	}
	q, e := g.ReadRow(ctx, 1<<39, 1)
	if e != nil || len(q.Values) != 1 || q.Values[0].Bits != ^uint64(0) {
		t.Fatal(fmt.Sprint(e, q))
	}
	empty, e := g.ReadRow(ctx, 1<<39+1, 1)
	if e != nil || len(empty.Values) != 0 {
		t.Fatal(e, empty)
	}
}
