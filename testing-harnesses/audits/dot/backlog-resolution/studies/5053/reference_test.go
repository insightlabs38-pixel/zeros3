package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"
)

type v3line5053 struct {
	ID    int64 `json:"id"`
	RowID int64 `json:"row_id"`
	Seq   int64 `json:"last_updated_sequence_number"`
}
type v3row5053 struct {
	ID    string  `json:"1"`
	Data  *string `json:"2"`
	Count *int32  `json:"3"`
}
type v3file5053 struct {
	uri                  string
	rows, size, seq, rid int64
}
type v3dv5053 struct {
	uri, ref                string
	card, size, off, n, seq int64
}

func TestJavaV3ReadReference5053(t *testing.T) {
	root := os.Getenv("ZS_ICEBERG5053")
	read := func(p string) []byte {
		b, e := os.ReadFile(filepath.Join(root, p))
		if e != nil {
			t.Fatal(p, e)
		}
		return b
	}
	var meta struct {
		Version   int    `json:"format-version"`
		Location  string `json:"location"`
		Snapshots []struct {
			ID   int64  `json:"snapshot-id"`
			Seq  int64  `json:"sequence-number"`
			List string `json:"manifest-list"`
		} `json:"snapshots"`
	}
	mb := read("metadata/v3.metadata.json")
	if e := json.Unmarshal(mb, &meta); e != nil || meta.Version != 3 || len(meta.Snapshots) != 2 {
		t.Fatal(e)
	}
	// This is a bounded reference, not permission to enable V3 in the ordinary
	// V2 table engine without writer, lineage and partition semantics.
	if _, e := parseTableMetadata(mb); e == nil {
		t.Fatal("unexpected ordinary V3 adoption")
	}
	origin, e := url.Parse(meta.Location)
	if e != nil {
		t.Fatal(e)
	}
	local := func(uri string) string {
		u, e := url.Parse(uri)
		if e != nil || u.Scheme != "file" || u.Host != "" || !strings.HasPrefix(u.Path, strings.TrimRight(origin.Path, "/")+"/") {
			t.Fatalf("unexpected fixture URI %s %v", uri, e)
		}
		p := strings.TrimPrefix(u.Path, strings.TrimRight(origin.Path, "/")+"/")
		parts := strings.Split(p, "/")
		if len(parts) != 2 || (parts[0] != "data" && parts[0] != "metadata") || parts[1] == "" || parts[1] == ".." || parts[1] == "." {
			t.Fatal(p)
		}
		return p
	}
	var want struct {
		Snapshots []struct {
			ID   string      `json:"snapshot-id"`
			Rows []v3row5053 `json:"rows"`
		} `json:"snapshots"`
	}
	if e = json.Unmarshal(read("expected/scan.json"), &want); e != nil {
		t.Fatal(e)
	}
	for si, s := range meta.Snapshots {
		files := map[string]v3file5053{}
		dvs := map[string]v3dv5053{}
		ml := read(local(s.List))
		e = bergList(ml, nil, func(m *bergManifest, r *bergAvroRecord) error {
			seq, ok := r.long(515, "sequence_number")
			if !ok || seq > s.Seq || m.spec != 0 {
				return fmt.Errorf("manifest sequence/spec")
			}
			rid, has := r.long(520, "first_row_id")
			if has == m.deletes {
				return fmt.Errorf("first row ID manifest content")
			}
			b := read(local(m.path))
			if int64(len(b)) != m.size {
				return fmt.Errorf("manifest size")
			}
			af, e := bergAvroOpen(b)
			if e != nil {
				return e
			}
			return af.each(nil, func(r *bergAvroRecord) error {
				stat, ok := r.long(0, "status")
				if !ok || stat != 1 {
					return fmt.Errorf("only actual added entries")
				}
				rowSeq, hasSeq := r.long(3, "sequence_number")
				if !hasSeq {
					rowSeq = seq
				}
				fsq, hasFSQ := r.long(4, "file_sequence_number")
				if !hasFSQ {
					fsq = seq
				}
				if rowSeq < 0 || rowSeq > fsq || fsq > s.Seq {
					return fmt.Errorf("entry sequences")
				}
				typ, raw, _ := r.value(2, "data_file")
				if typ == nil {
					return fmt.Errorf("missing data file")
				}
				q, e := typ.cut(raw)
				if e != nil {
					return e
				}
				name, a := q.text(100, "file_path")
				format, b := q.text(101, "file_format")
				content, c := q.long(134, "content")
				rows, d := q.long(103, "record_count")
				size, f := q.long(104, "file_size_in_bytes")
				if !a || !b || !c || !d || !f || rows < 0 || size < 0 {
					return fmt.Errorf("required file fields")
				}
				first, h := q.long(142, "first_row_id")
				if !m.deletes {
					if content != 0 || format != "PARQUET" {
						return fmt.Errorf("data file")
					}
					if !h {
						first = rid
						rid += rows
					}
					if _, ok := files[name]; ok {
						return fmt.Errorf("duplicate file")
					}
					files[name] = v3file5053{name, rows, size, rowSeq, first}
				} else {
					ref, a := q.text(143, "referenced_data_file")
					off, b := q.long(144, "content_offset")
					n, c := q.long(145, "content_size_in_bytes")
					if h || content != 1 || format != "PUFFIN" || !a || !b || !c || n <= 0 || off < 4 {
						return fmt.Errorf("DV entry")
					}
					if _, ok := dvs[ref]; ok {
						return fmt.Errorf("duplicate DV")
					}
					dvs[ref] = v3dv5053{name, ref, rows, size, off, n, rowSeq}
				}
				return nil
			})
		})
		if e != nil {
			t.Fatal(e)
		}
		if len(files) != 2 || len(dvs) != si {
			t.Fatal("actual manifest counts", len(files), len(dvs))
		}
		for ref := range dvs {
			if _, ok := files[ref]; !ok {
				t.Fatal("missing bound data file")
			}
		}
		var got []v3row5053
		var lineage []v3line5053
		for uri, x := range files {
			b := read(local(uri))
			if int64(len(b)) != x.size {
				t.Fatal("data size")
			}
			r := bytes.NewReader(b)
			p, e := repPQOpen(r, int64(len(b)), repStructuredParquetLimits())
			if e != nil || p.NumRows != x.rows {
				t.Fatal(e)
			}
			var dv *PuffinDeletionVector
			if v, ok := dvs[uri]; ok {
				db := read(local(v.uri))
				if int64(len(db)) != v.size || x.seq > v.seq {
					t.Fatal("DV binding")
				}
				dv, e = OpenPuffinDeletionVector(bytes.NewReader(db), v.size, PuffinDVReference{DataFile: uri, Offset: v.off, Length: v.n, Cardinality: uint64(v.card)}, PuffinDVLimits{MaxBlobBytes: 1 << 20, MaxFooterBytes: 1 << 20, MaxContainers: 1024, MaxPositions: 10000, MaxBlobs: 100})
				if e != nil {
					t.Fatal("actual Java full Puffin", e)
				}
				var positions []uint64
				if e = dv.VisitRange(context.Background(), 0, 1<<63, 10000, func(v uint64) error { positions = append(positions, v); return nil }); e != nil || !slices.Equal(positions, []uint64{0, 3}) {
					t.Fatal(positions, e)
				}
			}
			var pos int64
			for _, g := range p.RowGroups {
				var q [3]*pqFlat
				var ats [3]int
				for i, name := range []string{"id", "data", "count"} {
					j := slices.IndexFunc(p.Columns, func(c repPQColumn) bool { return len(c.Path) == 1 && c.Name == name })
					if j < 0 {
						t.Fatal(name)
					}
					q[i], e = pqDecodeFlat(r, p, &g.Chunks[j])
					if e != nil || int64(q[i].rows) != g.NumRows {
						t.Fatal(name, e)
					}
				}
				for i := 0; i < int(g.NumRows); i++ {
					a, b, c := q[0].value(i, &ats[0]), q[1].value(i, &ats[1]), q[2].value(i, &ats[2])
					if len(a) != 8 {
						t.Fatal("id value")
					}
					id := int64(binary.LittleEndian.Uint64(a))
					row := v3row5053{ID: strconv.FormatInt(id, 10)}
					if b != nil {
						if len(b) < 4 {
							t.Fatal("string")
						}
						v := string(b[4:])
						row.Data = &v
					}
					if c != nil {
						if len(c) != 4 {
							t.Fatal("count")
						}
						v := int32(binary.LittleEndian.Uint32(c))
						row.Count = &v
					}
					if dv == nil || !dv.Contains(uint64(pos)) {
						got = append(got, row)
						lineage = append(lineage, v3line5053{id, x.rid + pos, x.seq})
					}
					pos++
				}
			}
			if pos != x.rows {
				t.Fatal("row count")
			}
		}
		sort.Slice(got, func(i, j int) bool { return got[i].ID < got[j].ID })
		sort.Slice(lineage, func(i, j int) bool { return lineage[i].ID < lineage[j].ID })
		actual, _ := json.Marshal(got)
		expect, _ := json.Marshal(want.Snapshots[si].Rows)
		if !bytes.Equal(actual, expect) {
			t.Fatal(string(actual), string(expect))
		}
		if si == 0 && len(lineage) != 7 || si == 1 && len(lineage) != 5 {
			t.Fatal("lineage count")
		}
		for _, x := range lineage {
			if x.RowID != x.ID-1 || x.Seq != 1 {
				t.Fatal("lineage", x)
			}
		}
		t.Logf("snapshot=%d physical=7 visible=%d vectors=%d row_lineage_exact=true", s.ID, len(got), len(dvs))
	}
}
