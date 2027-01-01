package main

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPhysicalMixedLineage5215(t *testing.T) {
	root := os.Getenv("ZS_ROOT5215")
	dir := filepath.Join(root, "fixtures/iceberg5215/lineage_v3")
	read := func(p string) []byte {
		t.Helper()
		b, e := os.ReadFile(filepath.Join(dir, p))
		if e != nil {
			t.Fatal(e)
		}
		return b
	}
	var meta struct {
		Version   int    `json:"format-version"`
		Location  string `json:"location"`
		Next      int64  `json:"next-row-id"`
		Snapshots []struct {
			ID       int64  `json:"snapshot-id"`
			Sequence int64  `json:"sequence-number"`
			List     string `json:"manifest-list"`
		} `json:"snapshots"`
	}
	if e := json.Unmarshal(read("metadata/"+strings.TrimSpace(string(read("metadata/current.txt")))), &meta); e != nil || meta.Version != 3 || meta.Next != 12 {
		t.Fatal(e)
	}
	local := func(u string) string {
		p, ok := strings.CutPrefix(u, meta.Location+"/")
		if !ok || strings.Count(p, "/") != 1 || strings.Contains(p, "..") {
			t.Fatal("fixture URI", u)
		}
		return p
	}
	f, e := os.Open(filepath.Join(root, "studies/5215/out/verify.jsonl"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	n := 0
	for sc.Scan() {
		var w struct {
			Snapshot, Seq int64
			File          []json.RawMessage
			Rows          [][]json.RawMessage
			Explicit      []int
		}
		if e = json.Unmarshal(sc.Bytes(), &w); e != nil {
			t.Fatal(e)
		}
		var list string
		for _, s := range meta.Snapshots {
			if s.ID == w.Snapshot && s.Sequence == w.Seq {
				list = s.List
			}
		}
		if list == "" {
			t.Fatal("snapshot")
		}
		var name string
		var rows, size, first, ds, fs int64
		e = bergList(read(local(list)), nil, func(m *bergManifest, r *bergAvroRecord) error {
			seq, ok := r.long(515, "sequence_number")
			rid, has := r.long(520, "first_row_id")
			if !ok || !has || m.deletes || m.spec != 0 {
				return fmt.Errorf("manifest metadata")
			}
			b := read(local(m.path))
			if int64(len(b)) != m.size {
				return fmt.Errorf("manifest size")
			}
			a, e := bergAvroOpen(b)
			if e != nil {
				return e
			}
			return a.each(nil, func(x *bergAvroRecord) error {
				st, ok := x.long(0, "status")
				if !ok || st < 0 || st > 2 {
					return fmt.Errorf("status")
				}
				if st == 2 {
					return nil
				}
				if name != "" {
					return fmt.Errorf("multiple live files")
				}
				var a, b bool
				ds, a = x.long(3, "sequence_number")
				fs, b = x.long(4, "file_sequence_number")
				if !a {
					ds = seq
				}
				if !b {
					fs = seq
				}
				typ, rb, _ := x.value(2, "data_file")
				if typ == nil {
					return fmt.Errorf("data file")
				}
				q, e := typ.cut(rb)
				if e != nil {
					return e
				}
				var c, d, z bool
				name, c = q.text(100, "file_path")
				rows, d = q.long(103, "record_count")
				size, z = q.long(104, "file_size_in_bytes")
				first, has = q.long(142, "first_row_id")
				if !has {
					first = rid
				}
				if !c || !d || !z || rows != 4 || ds > fs || fs > w.Seq {
					return fmt.Errorf("data file fields")
				}
				return nil
			})
		})
		if e != nil {
			t.Fatal(e)
		}
		var wantName string
		var wrid, wds, wfs int64
		for i, z := range []any{&wantName, &wrid, &wds, &wfs} {
			if e = json.Unmarshal(w.File[i], z); e != nil {
				t.Fatal(e)
			}
		}
		if filepath.Base(name) != wantName || first != wrid || ds != wds || fs != wfs {
			t.Fatal("file plan", name, first, ds, fs, w.File)
		}
		b := read(local(name))
		rd := bytes.NewReader(b)
		if int64(len(b)) != size {
			t.Fatal("file size")
		}
		m, e := repPQOpen(rd, size, repStructuredParquetLimits())
		if e != nil || m.NumRows != 4 || len(m.RowGroups) != 2 {
			t.Fatal("physical metadata", e)
		}
		idx := [4]int{-1, -1, -1, -1}
		wanted := [4]int32{1, 2, 2147483540, 2147483539}
		for i, c := range m.Columns {
			if len(c.Path) != 1 || len(c.PathIDs) != 1 || c.PathIDs[0].State != 1 {
				continue
			}
			for j, id := range wanted {
				if c.PathIDs[0].ID == id {
					if idx[j] >= 0 {
						t.Fatal("duplicate physical ID")
					}
					idx[j] = i
				}
			}
		}
		if idx[0] < 0 || idx[1] < 0 {
			t.Fatal("source column IDs")
		}
		var pos int64
		explicit := [2]int{}
		for _, g := range m.RowGroups {
			var col [4]*pqFlat
			var ats [4]int
			for j, i := range idx {
				if i >= 0 {
					col[j], e = pqDecodeFlat(rd, m, &g.Chunks[i])
					if e != nil || int64(col[j].rows) != g.NumRows {
						t.Fatal(e)
					}
				}
			}
			for i := 0; i < int(g.NumRows); i++ {
				v, p := col[0].value(i, &ats[0]), col[1].value(i, &ats[1])
				if len(v) != 4 || len(p) < 4 || uint64(binary.LittleEndian.Uint32(p[:4])) != uint64(len(p)-4) {
					t.Fatal("physical value / byte-array framing")
				}
				p = p[4:]
				rid, seq := first+pos, ds
				for j, a := range []*int64{&rid, &seq} {
					if col[j+2] != nil {
						v := col[j+2].value(i, &ats[j+2])
						if v != nil {
							if len(v) != 8 {
								t.Fatal("lineage long")
							}
							*a = int64(binary.LittleEndian.Uint64(v))
							explicit[j]++
						}
					}
				}
				var wi int32
				var wp string
				var wid, ws int64
				for j, x := range []any{&wi, &wp, &wid, &ws} {
					if e = json.Unmarshal(w.Rows[pos][j], x); e != nil {
						t.Fatal(e)
					}
				}
				if int32(binary.LittleEndian.Uint32(v)) != wi || string(p) != wp || rid != wid || seq != ws {
					t.Fatal("row exact", w.Seq, pos, string(p), rid, seq, w.Rows[pos])
				}
				pos++
			}
		}
		if pos != rows || explicit[0] != w.Explicit[0] || explicit[1] != w.Explicit[1] {
			t.Fatal("physical explicit counts", explicit)
		}
		t.Logf("actual Java+PyArrow seq=%d rows=%d rowgroups=%d explicit_ids=%d explicit_sequences=%d exact row order and values", w.Seq, pos, len(m.RowGroups), explicit[0], explicit[1])
		n++
	}
	if sc.Err() != nil || n != 3 {
		t.Fatal("coverage", n, sc.Err())
	}
}
