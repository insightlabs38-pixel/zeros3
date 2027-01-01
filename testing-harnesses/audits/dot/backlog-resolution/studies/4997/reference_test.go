package main

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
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
	"time"
)

func TestTriangleProofCacheTight4997(t *testing.T) {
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
		if x.SourceSet != "wide" {
			continue
		}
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
		for _, span := range []uint64{64} {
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
			var verifyBytes int64
			for rep := 0; rep < 3; rep++ {
				for arm := 0; arm < 5; arm++ {
					mode := (rep + arm) % 5
					cap := []int64{0, 256 << 10, 256 << 10, 1 << 20, 1 << 20}[mode]
					trim := mode == 2 || mode == 4
					cache := &triangleProofCache4986{max: cap, trim: trim}
					t0 := time.Now()
					var proof [32]byte
					var n int64
					if cap == 0 {
						proof, n, e = a.VerifyExpanded(ctx, &expected, 1000000, 2000000, 1<<40)
						verifyBytes = n
					} else {
						proof, n, e = a.verifyCached4986(ctx, &expected, 1000000, 2000000, 1<<40, cache)
					}
					if e != nil || proof != expected || cache.peak > cap {
						t.Fatal(x.Name, cap, proof, e, cache.peak)
					}
					t.Logf("matrix=%s cap=%d trim=%t rep=%d verify_wire=%d hits=%d peak=%d copied=%d ns=%d", x.Name, cap, trim, rep, n, cache.hits, cache.peak, cache.copied, time.Since(t0).Nanoseconds())
					if cap != 0 && rep == 0 {
						proof, n2, e := a.verifyCached4986(ctx, &expected, 1000000, 2000000, n, &triangleProofCache4986{max: cap, trim: trim})
						if e != nil || n2 != n || proof != expected {
							t.Fatal("actual budget", n, n2, e)
						}
						if n > 0 {
							if _, _, e = a.verifyCached4986(ctx, &expected, 1000000, 2000000, n-1, &triangleProofCache4986{max: cap, trim: trim}); e == nil {
								t.Fatal("cache physical budget underflow")
							}
						}
					}
				}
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
				if _, _, e = z.verifyCached4986(ctx, &expected, 1000000, 2000000, 1<<40, &triangleProofCache4986{max: 1 << 20}); e == nil {
					t.Fatal("cached proof accepted bad first read")
				}
			}
			f.Close()
			t.Logf("%s/%s span=%d lower=%d expanded=%d tiles=%d total=%d verify=%d sample32=%d", x.SourceSet, x.Name, span, x.Stored, x.Expanded, rec.Tiles, rec.Bytes, verifyBytes, q.PhysicalBytes)
		}
	}
}
