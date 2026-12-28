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

func TestBacklogNativeParquetColumnRenameMetadata3289(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	base := "/workspace/scratch/59970b1bf780"
	out := filepath.Join(base, "zs-pq-columnrename-native3289")
	must(os.MkdirAll(out, 0700))
	var cases []struct {
		ID, Family, Dir, File, SHA string
		Columns                    []string
		Rename                     map[string]string
		Groups                     []int
		All, Materialized          bool
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/3289/cases.json")
	must(e)
	must(json.Unmarshal(b, &cases))
	mat := 0
	for _, x := range cases {
		b, e := os.ReadFile(filepath.Join(base, x.Dir, x.File))
		must(e)
		if fmt.Sprintf("%x", sha256.Sum256(b)) != x.SHA {
			t.Fatal("actual source")
		}
		orig, e := repPQOpen(bytes.NewReader(b), int64(len(b)), repPQLimits{})
		must(e)
		read := func(off, n int64) ([]byte, error) {
			if off < 0 || n < 0 || off > int64(len(b)) || n > int64(len(b))-off {
				return nil, fmt.Errorf("range")
			}
			return slices.Clone(b[off : off+n]), nil
		}
		m, e := pqReadMeta(int64(len(b)), read, 0)
		must(e)
		m.rename = x.Rename
		gs := x.Groups
		if x.All {
			gs = nil
		}
		rs, n, e := m.project(read, x.Columns, gs)
		must(e)
		var v []byte
		for _, q := range rs {
			if q.Source == nil {
				v = append(v, q.Data...)
			} else {
				v = append(v, b[q.Offset:q.Offset+*q.Length]...)
			}
		}
		if int64(len(v)) != n {
			t.Fatal("actual result extent")
		}
		f, e := repPQOpen(bytes.NewReader(v), n, repPQLimits{})
		must(e)
		selected := []int{}
		for k, c := range orig.Columns {
			if len(c.Path) == 0 {
				t.Fatal("source path")
			}
			if len(x.Columns) == 0 || slices.Contains(x.Columns, c.Path[0]) {
				selected = append(selected, k)
			}
		}
		wanted := len(selected)
		if x.Materialized {
			wanted++
			mat++
			if f.Columns[wanted-1].Phys != 2 || f.Columns[wanted-1].MaxDef != 0 {
				t.Fatal("new index physical")
			}
		}
		if len(f.Columns) != wanted {
			t.Fatal("selected physical columns", x.ID, len(f.Columns), wanted)
		}
		if gs == nil {
			gs = make([]int, len(orig.RowGroups))
			for i := range gs {
				gs[i] = i
			}
		}
		if len(f.RowGroups) != len(gs) {
			t.Fatal("selected rowgroups", x.ID)
		}
		for k, old := range selected {
			path := slices.Clone(orig.Columns[old].Path)
			if to := x.Rename[path[0]]; to != "" {
				path[0] = to
			}
			if !slices.Equal(path, f.Columns[k].Path) {
				t.Fatal("renamed column path", x.ID, path, f.Columns[k].Path)
			}
			for j, gi := range gs {
				a, z := orig.RowGroups[gi].Chunks[old], f.RowGroups[j].Chunks[k]
				if !bytes.Equal(b[a.Start:a.End], v[z.Start:z.End]) {
					t.Fatal("original physical page changed", x.ID, gi, k)
				}
			}
		}
		must(os.WriteFile(filepath.Join(out, x.ID+".parquet"), v, 0600))
		t.Logf("actual %s rows=%d cols=%d bytes=%d materialized=%v", x.ID, f.NumRows, len(f.Columns), n, x.Materialized)
	}
	if len(cases) != 33 || mat != 4 {
		t.Fatal("actual coverage", len(cases), mat)
	}
	// Two different selected columns cannot be renamed to the same physical name.
	p := filepath.Join(base, "zs-pq-pandas3266", "positive.parquet")
	b, e = os.ReadFile(p)
	must(e)
	read := func(off, n int64) ([]byte, error) { return slices.Clone(b[off : off+n]), nil }
	m, e := pqReadMeta(int64(len(b)), read, 0)
	must(e)
	m.rename = map[string]string{"iata": "state"}
	if _, _, e = m.project(read, nil, nil); e == nil {
		t.Fatal("duplicate shown column name accepted")
	}
}
