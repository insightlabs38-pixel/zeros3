package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"hash/crc32"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestBacklogNativeParquetPandasRangeProjection3272(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	base := "/workspace/scratch/59970b1bf780"
	root := filepath.Join(base, "zs-pq-pandas3266")
	out := filepath.Join(base, "zs-pq-pandas-native3272")
	must(os.MkdirAll(out, 0700))
	var manifest struct {
		Sources []struct {
			Mode, File, SHA string
			Rows, Groups    int
		}
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/3266/out/result.json")
	must(e)
	must(json.Unmarshal(b, &manifest))
	cases, expanded := 0, 0
	for _, s := range manifest.Sources {
		raw, e := os.ReadFile(filepath.Join(root, s.File))
		must(e)
		if fmt.Sprintf("%x", sha256.Sum256(raw)) != s.SHA {
			t.Fatal("actual source")
		}
		orig, e := repPQOpen(bytes.NewReader(raw), int64(len(raw)), repPQLimits{})
		must(e)
		sourceRead := func(off, n int64) ([]byte, error) {
			if off < 0 || n < 0 || off > int64(len(raw)) || n > int64(len(raw))-off {
				return nil, fmt.Errorf("range")
			}
			return slices.Clone(raw[off : off+n]), nil
		}
		all := make([]int, s.Groups)
		for j := range all {
			all[j] = j
		}
		for i, sel := range [][]int{{}, {2, 3}, {0, 2, 5}, {3, 1}, all} {
			rs, n, e := pqProject(int64(len(raw)), sourceRead, nil, sel)
			must(e)
			var v []byte
			for _, q := range rs {
				if q.Source == nil {
					v = append(v, q.Data...)
				} else {
					v = append(v, raw[q.Offset:q.Offset+*q.Length]...)
				}
			}
			if int64(len(v)) != n {
				t.Fatal("output length")
			}
			rr := bytes.NewReader(v)
			f, e := repPQOpen(rr, n, repPQLimits{})
			must(e)
			virt := s.Mode == "default" || s.Mode == "positive" || s.Mode == "negative"
			mat := virt && (i == 2 || i == 3)
			expectedCols := len(orig.Columns)
			if mat {
				expectedCols++
				expanded++
			}
			if len(f.Columns) != expectedCols || len(f.RowGroups) != len(sel) {
				t.Fatal("output schema/rows", s.Mode, sel, len(f.Columns), len(f.RowGroups))
			}
			var added int64
			for j, gi := range sel {
				a, z := orig.RowGroups[gi], f.RowGroups[j]
				if a.NumRows != z.NumRows {
					t.Fatal("rowgroup rows")
				}
				for k, c := range a.Chunks {
					d := z.Chunks[k]
					if !bytes.Equal(raw[c.Start:c.End], v[d.Start:d.End]) {
						t.Fatal("original column page bytes changed", s.Mode, sel, k)
					}
				}
				if mat {
					col := f.Columns[len(orig.Columns)]
					if col.Phys != 2 || col.MaxDef != 0 || col.MaxRep != 0 {
						t.Fatal("new column physical type", col)
					}
					chunk := z.Chunks[len(orig.Columns)]
					added += chunk.TotalComp
					var start, step int64
					switch s.Mode {
					case "default":
						start, step = 0, 1
					case "positive":
						start, step = -200, 3
					case "negative":
						start, step = 10000, -5
					}
					pos := int64(0)
					must(f.Pages(rr, &chunk, func(p *repPQPage, _ []byte) error {
						body, e := repPQReadPayload(rr, p)
						if e != nil {
							return e
						}
						if !p.HasCRC || uint32(p.CRC) != crc32.ChecksumIEEE(body) {
							return fmt.Errorf("new index CRC")
						}
						used, e := pqDeltas(body, int(p.NumValues), false, func(x int64) error {
							want := start + (int64(gi)*256+pos)*step
							if x != want {
								return fmt.Errorf("index value %d != %d", x, want)
							}
							pos++
							return nil
						})
						if e != nil || used != len(body) {
							return fmt.Errorf("delta consumption %d/%d: %v", used, len(body), e)
						}
						return nil
					}))
					if pos != z.NumRows {
						t.Fatal("new index count", pos, z.NumRows)
					}
				}
			}
			if mat && (added <= 0 || added >= 512) {
				t.Fatal("arithmetic index failed to remain compact", added)
			}
			must(os.WriteFile(filepath.Join(out, fmt.Sprintf("%s-%d.parquet", s.Mode, i)), v, 0600))
			cases++
			t.Logf("actual pandas %s groups=%v rows=%d output=%d materialized=%v added=%d", s.Mode, sel, f.NumRows, n, mat, added)
		}
		if _, _, e = pqProject(int64(len(raw)), sourceRead, nil, []int{0, 0}); e == nil {
			t.Fatal("duplicate rowgroup silently accepted")
		}
	}
	if cases != 25 || expanded != 6 {
		t.Fatal("actual coverage", cases, expanded)
	}
}
