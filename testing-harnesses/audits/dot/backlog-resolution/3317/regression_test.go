package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
)

func TestBacklogOnePassSemanticColumn3317(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	path := "/tmp/zs-resume/studies/3316"
	b, e := os.ReadFile(filepath.Join(path, "expected.json"))
	must(e)
	var vectors []struct {
		Name                string
		Dim, MaxDef, MaxRep int
		Levels              []int
		Values              []string
	}
	must(json.Unmarshal(b, &vectors))
	for i, name := range []string{"finite_vector_v1.parquet", "finite_vector_v2.parquet"} {
		b, e := os.ReadFile(filepath.Join(path, name))
		must(e)
		pin := []string{"32b921b33aa197e3a7e40e0850389964725fd0f706ce3aa6ef21cb4e2ee79f36", "d681ff24121e1f2dec67fecfcfab9bf91938b1c0ec69fe10c00ec385be340e1e"}[i]
		if fmt.Sprintf("%x", sha256.Sum256(b)) != pin {
			t.Fatal("official source pin")
		}
		rd := bytes.NewReader(b)
		f, e := repPQOpen(rd, int64(len(b)), repPQLimits{})
		must(e)
		if len(f.Columns) != 14 || len(f.RowGroups) != 1 {
			t.Fatal("official geometry")
		}
		for j, c := range f.Columns {
			want := vectors[j]
			if c.MaxDef != want.MaxDef || c.MaxRep != want.MaxRep || c.Path[0] != want.Name {
				t.Fatal("actual vector leaf")
			}
			var levels []int
			var vals []string
			e = pqSemanticColumn(rd, f, &f.RowGroups[0].Chunks[j], 6, repPQLimits{}, func(rep, def int, b []byte) error {
				levels = append(levels, rep*(c.MaxDef+1)+def)
				if def == c.MaxDef {
					if b == nil {
						return fmt.Errorf("missing value")
					}
					vals = append(vals, hex.EncodeToString(b))
				} else if b != nil {
					return fmt.Errorf("absent value payload")
				}
				return nil
			})
			must(e)
			if !slices.Equal(levels, want.Levels) || !slices.Equal(vals, want.Values) {
				t.Fatal("actual official one-pass values", name, c.Path, levels, vals)
			}
		}
		t.Logf("actual %s all14 vector leaf semantic streams exact", name)
	}
	var deep struct {
		File, SHA            string
		Bytes                int64
		Rows, MaxDef, MaxRep int
		Groups               []struct {
			Rows   int64
			Levels [][]int
			Values []string
		}
	}
	b, e = os.ReadFile("/tmp/zs-resume/studies/3318/out/result.json")
	must(e)
	must(json.Unmarshal(b, &deep))
	b, e = os.ReadFile(filepath.Join("/workspace/scratch/59970b1bf780/zs-pq-deep3318", deep.File))
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(b)) != deep.SHA || int64(len(b)) != deep.Bytes {
		t.Fatal("actual nested source")
	}
	rd := bytes.NewReader(b)
	f, e := repPQOpen(rd, int64(len(b)), repPQLimits{})
	must(e)
	if len(f.Columns) != 1 || len(f.RowGroups) != len(deep.Groups) || f.Columns[0].MaxDef != deep.MaxDef || f.Columns[0].MaxRep != deep.MaxRep || repPQnestOK(deep.MaxDef, deep.MaxRep) {
		t.Fatal("actual deeper geometry", f.Columns)
	}
	for i, g := range f.RowGroups {
		want := deep.Groups[i]
		var levels [][]int
		var vals []string
		e = pqSemanticColumn(rd, f, &g.Chunks[0], want.Rows, repPQLimits{}, func(r, d int, b []byte) error {
			levels = append(levels, []int{r, d})
			if d == deep.MaxDef {
				vals = append(vals, hex.EncodeToString(b))
			} else if b != nil {
				return fmt.Errorf("unexpected value")
			}
			return nil
		})
		must(e)
		if !reflect.DeepEqual(levels, want.Levels) || !slices.Equal(vals, want.Values) {
			t.Fatal("actual deeply nested stream", i, levels, want.Levels, vals, want.Values)
		}
	}
	t.Logf("actual Zstd V2 maxdef=%d maxrep=%d, %d rows and %d groups, exact separate level streams beyond replay symbol capacity", deep.MaxDef, deep.MaxRep, deep.Rows, len(deep.Groups))
}
