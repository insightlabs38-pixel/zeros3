package main

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

type complexRow4999 struct{ row, col, re, im uint64 }
type complexReader4999 struct {
	r     io.ReaderAt
	n     int64
	calls int
}

func (r *complexReader4999) ReadAt(b []byte, at int64) (int, error) {
	n, e := r.r.ReadAt(b, at)
	r.n += int64(n)
	r.calls++
	return n, e
}
func complexParse4999(t *testing.T, path string) (uint64, uint64, []complexRow4999) {
	t.Helper()
	f, e := os.Open(path)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	if !sc.Scan() {
		t.Fatal("header")
	}
	h := strings.Fields(strings.ToLower(sc.Text()))
	if len(h) != 5 || strings.Join(h[:4], " ") != "%%matrixmarket matrix coordinate complex" {
		t.Fatal(h)
	}
	sym := h[4]
	var rows, cols, count uint64
	var out []complexRow4999
	seen := false
	var declared uint64
	for sc.Scan() {
		l := strings.TrimSpace(sc.Text())
		if l == "" || strings.HasPrefix(l, "%") {
			continue
		}
		p := strings.Fields(l)
		if !seen {
			if n, e := fmt.Sscan(l, &rows, &cols, &declared); e != nil || n != 3 {
				t.Fatal(n, e)
			}
			seen = true
			continue
		}
		if len(p) != 4 {
			t.Fatal(l)
		}
		i, e := strconv.ParseUint(p[0], 10, 64)
		if e != nil {
			t.Fatal(e)
		}
		j, e := strconv.ParseUint(p[1], 10, 64)
		if e != nil {
			t.Fatal(e)
		}
		r, e := strconv.ParseFloat(strings.NewReplacer("D", "E", "d", "e").Replace(p[2]), 64)
		if e != nil {
			t.Fatal(e)
		}
		im, e := strconv.ParseFloat(strings.NewReplacer("D", "E", "d", "e").Replace(p[3]), 64)
		if e != nil {
			t.Fatal(e)
		}
		if i == 0 || j == 0 || i > rows || j > cols || sym != "general" && i < j {
			t.Fatal("coordinate")
		}
		v := complexRow4999{i - 1, j - 1, math.Float64bits(r), math.Float64bits(im)}
		if sym == "hermitian" && i == j && im != 0 {
			t.Fatal("diagonal")
		}
		out = append(out, v)
		count++
		if sym != "general" && i != j {
			v.row, v.col = v.col, v.row
			if sym == "hermitian" || sym == "skew-symmetric" {
				v.im ^= 1 << 63
			}
			if sym == "skew-symmetric" {
				v.re ^= 1 << 63
			}
			out = append(out, v)
		}
	}
	if e := sc.Err(); e != nil {
		t.Fatal(e)
	}
	if count != declared {
		t.Fatal(count, declared)
	}
	slices.SortFunc(out, func(a, b complexRow4999) int {
		if a.row < b.row {
			return -1
		}
		if a.row > b.row {
			return 1
		}
		if a.col < b.col {
			return -1
		}
		if a.col > b.col {
			return 1
		}
		return 0
	})
	for i := 1; i < len(out); i++ {
		if out[i].row == out[i-1].row && out[i].col == out[i-1].col {
			t.Fatal("duplicate")
		}
	}
	return rows, cols, out
}
func complexDigest4999(rows, cols uint64, v []complexRow4999) string {
	h := sha256.New()
	h.Write([]byte("ZeroS3 complex coordinate reference v1\x00"))
	var b [32]byte
	binary.LittleEndian.PutUint64(b[:], rows)
	binary.LittleEndian.PutUint64(b[8:], cols)
	h.Write(b[:16])
	for _, x := range v {
		binary.LittleEndian.PutUint64(b[:], x.row)
		binary.LittleEndian.PutUint64(b[8:], x.col)
		binary.LittleEndian.PutUint64(b[16:], x.re)
		binary.LittleEndian.PutUint64(b[24:], x.im)
		h.Write(b[:])
	}
	return hex.EncodeToString(h.Sum(nil))
}
func TestComplexArchiveGeometry4999(t *testing.T) {
	ctx := context.Background()
	root := os.Getenv("ZS_COMPLEX4998")
	f, e := os.Open(os.Getenv("ZS_COMPLEX4998_ORACLE"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	oracle := map[string]string{}
	for sc.Scan() {
		var v struct{ Kind, File, Source_bits_sha string }
		if e := json.Unmarshal(sc.Bytes(), &v); e != nil {
			t.Fatal(e)
		}
		if v.Kind == "identity" {
			oracle[v.File] = v.Source_bits_sha
		}
	}
	if e := sc.Err(); e != nil {
		t.Fatal(e)
	}
	if len(oracle) != 3 {
		t.Fatal(oracle)
	}
	lim := SparseFloatArchiveLimits{MaxRows: 1 << 30, MaxDimensions: 1 << 30, MaxGroups: 100000, MaxEntries: 1000000, MaxRawFrameBytes: 32 << 20, MaxFrameBytes: 64 << 20, MaxDirectoryBytes: 8 << 20, MaxArchiveBytes: 128 << 20}
	for _, name := range []string{"conf5_0-4x4-10.source.mtx", "mhd1280b.source.mtx", "qc324.source.mtx"} {
		t.Run(name, func(t *testing.T) {
			m, n, v := complexParse4999(t, filepath.Join(root, name))
			if complexDigest4999(m, n, v) != oracle[name] {
				t.Fatal("independent source mismatch")
			}
			for _, span := range []uint64{8, 64, 512} {
				var totals [2]int64
				var readCharge [2]int64
				var openCharge [2]int64
				var verifyCharge [2]int64
				var buildNS [2]int64
				for arm := 0; arm < 2; arm++ {
					var sets [][]SparseFloatArchiveRow
					if arm == 0 {
						sets = make([][]SparseFloatArchiveRow, 2)
					} else {
						sets = make([][]SparseFloatArchiveRow, 1)
					}
					for i := 0; i < len(v); {
						j := i + 1
						for j < len(v) && v[j].row == v[i].row {
							j++
						}
						for k := range sets {
							row := SparseFloatArchiveRow{Row: v[i].row}
							for _, x := range v[i:j] {
								if arm == 0 {
									bits := x.re
									if k == 1 {
										bits = x.im
									}
									row.Values = append(row.Values, SparseFloatArchiveValue{x.col, bits})
								} else {
									row.Values = append(row.Values, SparseFloatArchiveValue{2 * x.col, x.re}, SparseFloatArchiveValue{2*x.col + 1, x.im})
								}
							}
							sets[k] = append(sets[k], row)
						}
						i = j
					}
					var recovered [][]SparseFloatArchiveRow
					for lane, rs := range sets {
						fd, e := os.CreateTemp(t.TempDir(), "lane")
						if e != nil {
							t.Fatal(e)
						}
						dim := n
						if arm == 1 {
							dim *= 2
						}
						at := 0
						beg := time.Now()
						rec, e := BuildSparseFloatArchive(ctx, fd, SparseFloatArchiveSpec{Rows: m, Dimensions: dim, Width: 8, GroupSpan: span}, lim, func() (SparseFloatArchiveRow, error) {
							if at == len(rs) {
								return SparseFloatArchiveRow{}, io.EOF
							}
							x := rs[at]
							at++
							return x, nil
						})
						buildNS[arm] += time.Since(beg).Nanoseconds()
						if e != nil {
							t.Fatal(e)
						}
						totals[arm] += rec.Bytes
						meter := &complexReader4999{r: fd}
						a, e := OpenSparseFloatArchive(meter, rec.Bytes, lim)
						if e != nil {
							t.Fatal(e)
						}
						openCharge[arm] += meter.n
						meter.n = 0
						if e = a.Verify(ctx, &rec.SourceSHA); e != nil {
							t.Fatal(e)
						}
						verifyCharge[arm] += meter.n
						var full []SparseFloatArchiveRow
						for _, fr := range a.frames {
							e = a.eachFrame(ctx, fr, func(row, col, bits uint64) error {
								if len(full) == 0 || full[len(full)-1].Row != row {
									full = append(full, SparseFloatArchiveRow{Row: row})
								}
								i := len(full) - 1
								full[i].Values = append(full[i].Values, SparseFloatArchiveValue{col, bits})
								return nil
							})
							if e != nil {
								t.Fatal(e)
							}
						}
						if len(full) != len(rs) {
							t.Fatal("row count")
						}
						for i, r := range rs {
							if r.Row != full[i].Row || !slices.Equal(r.Values, full[i].Values) {
								t.Fatal("complete lane mismatch")
							}
						}
						recovered = append(recovered, full)
						meter.n = 0
						for z := 0; z < 32; z++ {
							i := uint64(z*7919) % m
							got, e := a.ReadRow(ctx, i, lim.MaxEntries)
							if e != nil {
								t.Fatal(e)
							}
							var expected []SparseFloatArchiveValue
							idx, ok := slices.BinarySearchFunc(rs, i, func(r SparseFloatArchiveRow, target uint64) int {
								if r.Row < target {
									return -1
								}
								if r.Row > target {
									return 1
								}
								return 0
							})
							if ok {
								expected = rs[idx].Values
							}
							if !slices.Equal(got.Values, expected) {
								t.Fatal("selected", lane, i)
							}
						}
						readCharge[arm] += meter.n
						if e = fd.Close(); e != nil {
							t.Fatal(e)
						}
					}
					var decoded []complexRow4999
					for i, r := range recovered[0] {
						if arm == 0 {
							other := recovered[1][i]
							if other.Row != r.Row || len(other.Values) != len(r.Values) {
								t.Fatal("lane coordinate count")
							}
							for j, x := range r.Values {
								y := other.Values[j]
								if x.Coordinate != y.Coordinate {
									t.Fatal("lane coordinate mismatch")
								}
								decoded = append(decoded, complexRow4999{r.Row, x.Coordinate, x.Bits, y.Bits})
							}
						} else {
							if len(r.Values)%2 != 0 {
								t.Fatal("pair boundary")
							}
							for j := 0; j < len(r.Values); j += 2 {
								x, y := r.Values[j], r.Values[j+1]
								if x.Coordinate%2 != 0 || y.Coordinate != x.Coordinate+1 {
									t.Fatal("pair coordinate")
								}
								decoded = append(decoded, complexRow4999{r.Row, x.Coordinate / 2, x.Bits, y.Bits})
							}
						}
					}
					if complexDigest4999(m, n, decoded) != oracle[name] {
						t.Fatal("complex source digest")
					}
				}
				t.Logf("source=%s rows=%d entries=%d span=%d separate_wire=%d pair_wire=%d separate_open=%d pair_open=%d separate_verify=%d pair_verify=%d separate_selected32=%d pair_selected32=%d separate_build_ns=%d pair_build_ns=%d exact=true", name, m, len(v), span, totals[0], totals[1], openCharge[0], openCharge[1], verifyCharge[0], verifyCharge[1], readCharge[0], readCharge[1], buildNS[0], buildNS[1])
			}
		})
	}
}
