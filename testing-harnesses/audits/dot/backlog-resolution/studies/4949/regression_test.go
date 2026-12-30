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
	"sort"
	"strconv"
	"strings"
	"testing"
)

func TestSparseTriangleTileArchive4949(t *testing.T) {
	var inputs []struct {
		Name, File, WireSHA, Mode, SourceSHA, LowerSHA, SourceSet string
		Width, Stored, Expanded, Rows, Dim                        uint64
		WireBytes                                                 int64
	}
	p, e := os.ReadFile("/tmp/zs-resume/studies/4949/out/reference.json")
	if e != nil || json.Unmarshal(p, &inputs) != nil {
		t.Fatal(e)
	}
	ctx := context.Background()
	l := SparseTriangleTileLimits{SparseFloatArchiveLimits: SparseFloatArchiveLimits{MaxRows: 1 << 50, MaxDimensions: 1 << 50, MaxGroups: 100000, MaxEntries: 2000000, MaxRawFrameBytes: 16 << 20, MaxFrameBytes: 32 << 20, MaxDirectoryBytes: 16 << 20, MaxArchiveBytes: 128 << 20}, MaxTileRowRawBytes: 32 << 20}
	for _, x := range inputs {
		root := os.Getenv("ZS4942_ROOT")
		if x.SourceSet == "wide" {
			root = os.Getenv("ZS4946_ROOT")
		}
		src, e := os.ReadFile(filepath.Join(root, x.File))
		if e != nil {
			t.Fatal(e)
		}
		digest := sha256.Sum256(src)
		if hex.EncodeToString(digest[:]) != x.WireSHA {
			t.Fatal("source wire")
		}
		sc := bufio.NewScanner(bytes.NewReader(src))
		if !sc.Scan() {
			t.Fatal("header")
		}
		shape := false
		var lower []SparseFloatArchiveRow
		by := map[uint64][]SparseFloatArchiveValue{}
		want := map[uint64][]SparseFloatArchiveValue{}
		skew := x.Mode == "skew-symmetric"
		for sc.Scan() {
			s := strings.TrimSpace(sc.Text())
			if s == "" || strings.HasPrefix(s, "%") {
				continue
			}
			if !shape {
				shape = true
				continue
			}
			v := strings.Fields(s)
			r, e := strconv.ParseUint(v[0], 10, 64)
			if e != nil {
				t.Fatal(e)
			}
			c, e := strconv.ParseUint(v[1], 10, 64)
			if e != nil {
				t.Fatal(e)
			}
			fv, e := strconv.ParseFloat(v[2], int(x.Width*8))
			if e != nil {
				t.Fatal(e)
			}
			z := math.Float64bits(fv)
			if x.Width == 4 {
				z = uint64(math.Float32bits(float32(fv)))
			}
			r--
			c--
			by[r] = append(by[r], SparseFloatArchiveValue{c, z})
			want[r] = append(want[r], SparseFloatArchiveValue{c, z})
			if r != c {
				if skew {
					z ^= uint64(1) << (x.Width*8 - 1)
				}
				want[c] = append(want[c], SparseFloatArchiveValue{r, z})
			}
		}
		if e = sc.Err(); e != nil {
			t.Fatal(e)
		}
		for r, v := range by {
			sort.Slice(v, func(i, j int) bool { return v[i].Coordinate < v[j].Coordinate })
			lower = append(lower, SparseFloatArchiveRow{r, v})
		}
		sort.Slice(lower, func(i, j int) bool { return lower[i].Row < lower[j].Row })
		for _, v := range want {
			sort.Slice(v, func(i, j int) bool { return v[i].Coordinate < v[j].Coordinate })
		}
		var expected, lowerSHA [32]byte
		b, e := hex.DecodeString(x.SourceSHA)
		if e != nil {
			t.Fatal(e)
		}
		copy(expected[:], b)
		b, e = hex.DecodeString(x.LowerSHA)
		if e != nil {
			t.Fatal(e)
		}
		copy(lowerSHA[:], b)
		for _, span := range []uint64{16, 64, 128} {
			f, e := os.CreateTemp(t.TempDir(), "tile")
			if e != nil {
				t.Fatal(e)
			}
			at := 0
			rec, e := BuildSparseTriangleTileArchive(ctx, f, SparseTriangleTileSpec{x.Dim, x.Width, span, skew}, l, func() (SparseFloatArchiveRow, error) {
				if at == len(lower) {
					return SparseFloatArchiveRow{}, io.EOF
				}
				r := lower[at]
				at++
				return r, nil
			})
			if e != nil || rec.LowerSHA != lowerSHA || rec.LowerEntries != x.Stored || rec.ExpandedEntries != x.Expanded {
				t.Fatal(x.Name, span, rec, e)
			}
			a, e := OpenSparseTriangleTileArchive(f, rec.Bytes, l)
			if e != nil {
				t.Fatal(e)
			}
			proof, verifyBytes, e := a.VerifyExpanded(ctx, &expected, 1000000, 2000000, 1<<40)
			if e != nil || proof != expected {
				t.Fatal(x.Name, span, proof, e)
			}
			var req []uint64
			var n uint64
			for i := 0; i < 32; i++ {
				r := uint64(i*7919) % x.Rows
				req = append(req, r)
				n += uint64(len(want[r]))
			}
			q, e := a.ReadRows(ctx, req, 32, 100000, n, 1<<40)
			if e != nil || len(q.Rows) != len(req) {
				t.Fatal(x.Name, span, e)
			}
			for i, r := range req {
				v := want[r]
				if len(q.Rows[i].Values) != len(v) {
					t.Fatal("selected len", r)
				}
				for j, z := range v {
					if q.Rows[i].Values[j] != z {
						t.Fatal("selected identity", r, j)
					}
				}
			}
			if q.PhysicalBytes > 0 {
				if _, e = a.ReadRows(ctx, req, 32, 100000, n, q.PhysicalBytes-1); e == nil {
					t.Fatal("physical budget")
				}
			}
			if len(a.frames) > 0 {
				bad, e := os.ReadFile(f.Name())
				if e != nil {
					t.Fatal(e)
				}
				bad[a.frames[0].off] ^= 1
				z, e := OpenSparseTriangleTileArchive(bytes.NewReader(bad), int64(len(bad)), l)
				if e != nil {
					t.Fatal(e)
				}
				if _, _, e = z.VerifyExpanded(ctx, &expected, 1000000, 2000000, 1<<40); e == nil {
					t.Fatal("source corruption")
				}
			}
			f.Close()
			t.Logf("%s/%s span=%d lower=%d expanded=%d tiles=%d total=%d verify=%d sample32=%d", x.SourceSet, x.Name, span, x.Stored, x.Expanded, rec.Tiles, rec.Bytes, verifyBytes, q.PhysicalBytes)
		}
	}
}
func TestSparseTriangleTileLimits4949(t *testing.T) {
	ctx := context.Background()
	l := SparseTriangleTileLimits{SparseFloatArchiveLimits: SparseFloatArchiveLimits{MaxRows: 1 << 55, MaxDimensions: 1 << 55, MaxGroups: 20, MaxEntries: 12, MaxRawFrameBytes: 4096, MaxFrameBytes: 4096, MaxDirectoryBytes: 3040, MaxArchiveBytes: 65536}, MaxTileRowRawBytes: 4096}
	s := SparseTriangleTileSpec{Dimension: 1 << 40, Width: 8, Span: 128}
	build := func(rows []SparseFloatArchiveRow, lim SparseTriangleTileLimits) (SparseTriangleTileReceipt, error, *os.File) {
		t.Helper()
		f, e := os.CreateTemp(t.TempDir(), "tri")
		if e != nil {
			t.Fatal(e)
		}
		t.Cleanup(func() { f.Close() })
		i := 0
		r, e := BuildSparseTriangleTileArchive(ctx, f, s, lim, func() (SparseFloatArchiveRow, error) {
			if i == len(rows) {
				return SparseFloatArchiveRow{}, io.EOF
			}
			z := rows[i]
			i++
			return z, nil
		})
		return r, e, f
	}
	rows := []SparseFloatArchiveRow{{Row: 127, Values: []SparseFloatArchiveValue{{0, 0}, {127, 0x8000000000000000}}}, {Row: (1 << 40) - 1, Values: []SparseFloatArchiveValue{{127, 0x7ff8000000000042}, {(1 << 40) - 1, 0}}}}
	r, e, f := build(rows, l)
	if e != nil || r.LowerEntries != 4 || r.ExpandedEntries != 6 || r.Tiles != 3 {
		t.Fatal(r, e)
	}
	a, e := OpenSparseTriangleTileArchive(f, r.Bytes, l)
	if e != nil {
		t.Fatal(e)
	}
	if _, _, e = a.VerifyExpanded(ctx, nil, 100, 10, 65536); e != nil {
		t.Fatal(e)
	}
	q, e := a.ReadRows(ctx, []uint64{127, 0, 127, (1 << 40) - 1}, 4, 20, 10, 65536)
	if e != nil || len(q.Rows[0].Values) != 3 || len(q.Rows[1].Values) != 1 || len(q.Rows[3].Values) != 2 {
		t.Fatal(q, e)
	}
	old := q.Rows[2].Values[0]
	q.Rows[0].Values[0].Bits ^= 1
	if q.Rows[2].Values[0] != old {
		t.Fatal("duplicate alias")
	}
	for _, bad := range [][]SparseFloatArchiveRow{{{Row: 0, Values: []SparseFloatArchiveValue{{1, 1}}}}, {{Row: 1, Values: []SparseFloatArchiveValue{{0, 1}, {0, 2}}}}} {
		if _, e, _ := build(bad, l); e == nil {
			t.Fatal("noncanonical triangle")
		}
	}
	lim := l
	lim.MaxEntries = 5
	if _, e, _ := build(rows, lim); e == nil {
		t.Fatal("expanded budget")
	}
	lim = l
	lim.MaxTileRowRawBytes = 1
	if _, e, _ := build(rows, lim); e == nil {
		t.Fatal("tile row scratch budget")
	}
	if _, e = a.ReadRows(ctx, []uint64{127}, 1, 0, 10, 65536); e == nil {
		t.Fatal("tile selection budget")
	}
	if _, e = a.ReadRows(ctx, []uint64{127}, 1, 10, 2, 65536); e == nil {
		t.Fatal("entry budget")
	}
	// Empty dimension has no physical tiles but a valid canonical source.
	s.Dimension = 0
	r, e, f = build(nil, l)
	if e != nil || r.Tiles != 0 {
		t.Fatal(r, e)
	}
	a, e = OpenSparseTriangleTileArchive(f, r.Bytes, l)
	if e != nil {
		t.Fatal(e)
	}
	if _, _, e = a.VerifyExpanded(ctx, nil, 0, 0, 0); e != nil {
		t.Fatal(e)
	}
}

func TestSparseTriangleTileVerifiedView4949(t *testing.T) {
	ctx := context.Background()
	l := SparseTriangleTileLimits{SparseFloatArchiveLimits: SparseFloatArchiveLimits{MaxRows: 128, MaxDimensions: 128, MaxGroups: 20, MaxEntries: 12, MaxRawFrameBytes: 4096, MaxFrameBytes: 4096, MaxDirectoryBytes: 3040, MaxArchiveBytes: 65536}, MaxTileRowRawBytes: 4096}
	s := SparseTriangleTileSpec{Dimension: 16, Width: 4, Span: 8}
	f, e := os.CreateTemp(t.TempDir(), "view")
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	rows := []SparseFloatArchiveRow{{Row: 0, Values: []SparseFloatArchiveValue{{0, 1}}}, {Row: 1, Values: []SparseFloatArchiveValue{{0, 2}, {1, 3}}}, {Row: 9, Values: []SparseFloatArchiveValue{{0, 4}, {8, 5}}}}
	i := 0
	r, e := BuildSparseTriangleTileArchive(ctx, f, s, l, func() (SparseFloatArchiveRow, error) {
		if i == len(rows) {
			return SparseFloatArchiveRow{}, io.EOF
		}
		q := rows[i]
		i++
		return q, nil
	})
	if e != nil {
		t.Fatal(e)
	}
	a, e := OpenSparseTriangleTileArchive(f, r.Bytes, l)
	if e != nil {
		t.Fatal(e)
	}
	expected, n, e := a.VerifyExpanded(ctx, nil, 100, 12, 65536)
	if e != nil {
		t.Fatal(e)
	}
	raw, e := os.ReadFile(f.Name())
	if e != nil {
		t.Fatal(e)
	}
	view, e := OpenVerifiedSparseTriangleTileArchive(ctx, bytes.NewReader(raw), r.Bytes, l, expected, 100, 12, n)
	if e != nil {
		t.Fatal(e)
	}
	sourceSHA, physical := view.Proof()
	if sourceSHA != expected || physical != n {
		t.Fatal(view, e)
	}
	q, e := view.ReadRows(ctx, []uint64{0, 9}, 2, 100, 12, 65536)
	if e != nil || len(q.Rows[0].Values) != 3 || len(q.Rows[1].Values) != 2 {
		t.Fatal(q, e)
	}
	// Deliberately self-consistent directory metadata cannot establish source
	// truth. Change one nonempty occupancy mask without changing frame bytes,
	// rehash directory and header, then require complete source view refusal.
	bad := append([]byte(nil), raw...)
	off := int(binary.LittleEndian.Uint64(bad[64:72]))
	bad[off+120] ^= 0x04
	ds := sha256.Sum256(bad[off:])
	copy(bad[112:144], ds[:])
	hs := sha256.Sum256(bad[:160])
	copy(bad[160:192], hs[:])
	if z, e := OpenSparseTriangleTileArchive(bytes.NewReader(bad), int64(len(bad)), l); e != nil || z == nil {
		t.Fatal("control header should be structurally valid", e)
	}
	if _, e = OpenVerifiedSparseTriangleTileArchive(ctx, bytes.NewReader(bad), int64(len(bad)), l, expected, 100, 12, 65536); e == nil {
		t.Fatal("self-consistent incorrect occupancy admitted")
	}
}
