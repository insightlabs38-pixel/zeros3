package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

type fileReferenceGolden3305 struct {
	ID   int            `json:"id"`
	File map[string]any `json:"file"`
}

func TestBacklogActualAnnotatedParquetFile3305(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	d := "/tmp/zs-resume/studies/3305"
	raw, e := os.ReadFile(filepath.Join(d, "file_reference.parquet"))
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != "135eb2c90319a4c01798c7b8f8e381a696f6ba5333e78a1ed0d379351a0de243" {
		t.Fatal("official source pin")
	}
	var expect []fileReferenceGolden3305
	ex, e := os.ReadFile(filepath.Join(d, "expected.json"))
	must(e)
	must(json.Unmarshal(ex, &expect))
	if len(expect) != 15 {
		t.Fatal("golden rows")
	}
	reader := func(b []byte) func(int64, int64) ([]byte, error) {
		return func(o, n int64) ([]byte, error) {
			if o < 0 || n < 0 || o > int64(len(b)) || n > int64(len(b))-o {
				return nil, fmt.Errorf("range")
			}
			return b[o : o+n], nil
		}
	}
	validate := func(b []byte, selectFile, selectID bool) {
		t.Helper()
		m, e := pqReadMeta(int64(len(b)), reader(b), 0)
		must(e)
		must(m.check())
		n := 0
		if selectFile {
			c, ok := m.have["file"]
			if !ok || c.leaves != 6 {
				t.Fatal("FILE group lost")
			}
			q, ok := tcGet[*tcFields](m.schema[c.from], 10)
			if !ok || len(*q) != 1 || (*q)[0].id != 19 {
				t.Fatal("FILE annotation lost")
			}
			n += 6
		}
		if selectID {
			n++
		}
		if m.leaf != n {
			t.Fatal(m.leaf, n)
		}
		rd := bytes.NewReader(b)
		f, e := repPQOpen(rd, int64(len(b)), repPQLimits{})
		must(e)
		if len(f.Columns) != n || f.NumRows != 15 {
			t.Fatal("native physical schema/rows")
		}
		for gi, rg := range f.RowGroups {
			if rg.NumRows != 15 || gi != 0 {
				t.Fatal("actual golden group geometry")
			}
			for ord, col := range f.Columns {
				a := repPQNewAnalyzer(rd, f, repPQLimits{})
				var vals [][]byte
				var levels []int
				lv := func(p []byte, items int) error {
					u, k := binary.Uvarint(p)
					if k != len(p) || int(u>>4) != items || int(u&15) > col.MaxDef || items > int(rg.NumRows)-len(levels) {
						return fmt.Errorf("level run")
					}
					for i := 0; i < items; i++ {
						levels = append(levels, int(u&15))
					}
					return nil
				}
				opaque, e := a.Content(&rg.Chunks[ord], func(p []byte) error { vals = append(vals, bytes.Clone(p)); return nil }, lv)
				must(e)
				if opaque {
					t.Fatal("actual native opaque", col.Path)
				}
				must(a.FinishColumn(ord, lv))
				if col.MaxRep != 0 {
					t.Fatal(col.Path)
				}
				if len(col.Path) == 1 && col.Path[0] == "id" {
					if col.MaxDef != 0 || len(vals) != 15 {
						t.Fatal("id geometry")
					}
					for i, v := range vals {
						if len(v) != 4 || binary.LittleEndian.Uint32(v) != uint32(i) {
							t.Fatal("actual id", i)
						}
					}
					continue
				}
				if len(col.Path) != 2 || col.Path[0] != "file" || col.MaxDef != 2 || len(levels) != 15 {
					t.Fatal("actual nested levels", col.Path, col.MaxDef, len(levels))
				}
				name := col.Path[1]
				vi := 0
				for i, row := range expect {
					want := 0
					var x any
					if row.File != nil {
						want = 1
						x = row.File[name]
						if x != nil {
							want = 2
						}
					}
					if levels[i] != want {
						t.Fatal("group null/child null/value distinction", name, i, levels[i], want)
					}
					if want != 2 {
						continue
					}
					if vi >= len(vals) {
						t.Fatal("value count", name)
					}
					v := vals[vi]
					vi++
					if name == "offset" || name == "size" {
						if len(v) != 8 || int64(binary.LittleEndian.Uint64(v)) != int64(x.(float64)) {
							t.Fatal("actual range coordinate", name, i)
						}
						continue
					}
					if len(v) < 4 || int(binary.LittleEndian.Uint32(v)) != len(v)-4 {
						t.Fatal("binary length", name)
					}
					q := v[4:]
					var w []byte
					if name == "inline" {
						w, e = hex.DecodeString(x.(string))
						must(e)
					} else {
						w = []byte(x.(string))
					}
					if !bytes.Equal(q, w) {
						t.Fatal("native physical value", name, i)
					}
				}
				if vi != len(vals) {
					t.Fatal("unconsumed values", name, vi, len(vals))
				}
			}
		}
	}
	validate(raw, true, true)
	desc, e := pqDescribe(int64(len(raw)), reader(raw))
	must(e)
	t.Logf("existing dataset schema description is physical: %s", desc.root.String())
	out := filepath.Join(d, "native-outputs")
	must(os.MkdirAll(out, 0700))
	for _, p := range []struct {
		name     string
		cols     []string
		file, id bool
	}{{"full", nil, true, true}, {"file", []string{"file"}, true, false}, {"id", []string{"id"}, false, true}} {
		ranges, size, e := pqProject(int64(len(raw)), reader(raw), p.cols, nil)
		must(e)
		var got []byte
		var reused int64
		for _, r := range ranges {
			if r.Source == nil {
				got = append(got, r.Data...)
			} else {
				a, e := reader(raw)(r.Offset, *r.Length)
				must(e)
				got = append(got, a...)
				reused += *r.Length
			}
		}
		if int64(len(got)) != size {
			t.Fatal("projection size")
		}
		validate(got, p.file, p.id)
		must(os.WriteFile(filepath.Join(out, p.name+".parquet"), got, 0600))
		t.Logf("actual annotated golden %s rows=15 bytes=%d original ranges=%d", p.name, size, reused)
	}
}
