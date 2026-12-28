package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestBacklogNativeParquetPandasRich3276(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	base := "/workspace/scratch/59970b1bf780"
	root := filepath.Join(base, "zs-pq-pandas-rich3274")
	out := filepath.Join(base, "zs-pq-pandas-rich-native3276")
	must(os.MkdirAll(out, 0700))
	var xs []struct {
		Mode, File, SHA string
		Groups          int
	}
	p, e := os.ReadFile("/tmp/zs-resume/studies/3274/out/result.json")
	must(e)
	must(json.Unmarshal(p, &xs))
	count, expanded := 0, 0
	for _, x := range xs {
		b, e := os.ReadFile(filepath.Join(root, x.File))
		must(e)
		if fmt.Sprintf("%x", sha256.Sum256(b)) != x.SHA {
			t.Fatal("actual source")
		}
		orig, e := repPQOpen(bytes.NewReader(b), int64(len(b)), repPQLimits{})
		must(e)
		all := make([]int, x.Groups)
		for j := range all {
			all[j] = j
		}
		for i, sel := range [][]int{{}, {2, 3}, {0, 2, 5}, {3, 1}, all} {
			rs, n, e := pqProject(int64(len(b)), func(off, n int64) ([]byte, error) { return slices.Clone(b[off : off+n]), nil }, nil, sel)
			must(e)
			var v []byte
			for _, r := range rs {
				if r.Source == nil {
					v = append(v, r.Data...)
				} else {
					v = append(v, b[r.Offset:r.Offset+*r.Length]...)
				}
			}
			if int64(len(v)) != n {
				t.Fatal("projection length")
			}
			f, e := repPQOpen(bytes.NewReader(v), n, repPQLimits{})
			must(e)
			mat := i == 2 || i == 3
			cols := len(orig.Columns)
			if mat {
				cols++
				expanded++
				if f.Columns[cols-1].Name != "__index_level_0__" || f.Columns[cols-1].Phys != 2 {
					t.Fatal("collision-safe physical index", f.Columns[cols-1])
				}
			}
			if len(f.Columns) != cols || len(f.RowGroups) != len(sel) {
				t.Fatal("actual geometry", x.Mode, sel)
			}
			for j, gi := range sel {
				for k, c := range orig.RowGroups[gi].Chunks {
					z := f.RowGroups[j].Chunks[k]
					if !bytes.Equal(b[c.Start:c.End], v[z.Start:z.End]) {
						t.Fatal("original page changed", x.Mode, sel, k)
					}
				}
			}
			must(os.WriteFile(filepath.Join(out, fmt.Sprintf("%s-%d.parquet", x.Mode, i)), v, 0600))
			count++
		}
	}
	if count != 10 || expanded != 4 {
		t.Fatal("actual rich holdout", count, expanded)
	}
}
