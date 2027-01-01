package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"testing"
)

func TestParquetSchemaFieldIDs5073(t *testing.T) {
	f, e := os.Open(os.Getenv("ZS_PQIDS5073"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	var count, columns, parts int
	for sc.Scan() {
		var x struct {
			Path        string
			SHA256      string
			Bytes, Rows int64
			Columns     []struct {
				Path []string
				IDs  []*int32
			}
		}
		if e := json.Unmarshal(sc.Bytes(), &x); e != nil {
			t.Fatal(e)
		}
		p := x.Path
		if !filepath.IsAbs(p) {
			p = filepath.Join(os.Getenv("ZS_ROOT5073"), p)
		}
		b, e := os.ReadFile(p)
		if e != nil {
			t.Fatal(e)
		}
		h := sha256.Sum256(b)
		if int64(len(b)) != x.Bytes || hex.EncodeToString(h[:]) != x.SHA256 {
			t.Fatal("fixture pin", p)
		}
		m, e := repPQOpen(bytes.NewReader(b), int64(len(b)), repStructuredParquetLimits())
		if e != nil || m.NumRows != x.Rows || len(m.Columns) != len(x.Columns) {
			t.Fatal(p, e)
		}
		for i, c := range m.Columns {
			w := x.Columns[i]
			if !slices.Equal(c.Path, w.Path) {
				t.Fatal("path", p, c.Path, w.Path)
			}
			noIDs := true
			for _, id := range w.IDs {
				if id != nil {
					noIDs = false
				}
			}
			if noIDs {
				if c.PathIDs != nil {
					t.Fatal("all identifiers absent", p, c)
				}
				continue
			}
			if len(c.PathIDs) != len(w.IDs) {
				t.Fatal("path ID cardinality", p, c)
			}
			for j, x := range c.PathIDs {
				want := w.IDs[j]
				if want == nil {
					if x.State != 0 {
						t.Fatal("absent", p, c)
					}
				} else if x.State != 1 || x.ID != *want {
					t.Fatal("field id", p, c, *want)
				}
				parts++
			}
		}
		count++
		columns += len(m.Columns)
	}
	if e := sc.Err(); e != nil {
		t.Fatal(e)
	}
	if count != 23 {
		t.Fatal("source inventory", count)
	}
	t.Logf("actual files=%d leaf columns=%d path ID components=%d, exact external PyArrow metadata", count, columns, parts)
	t.Run("actual-spark-rewrite", nativeParquetLineage5073)
}
func TestSchemaFieldIDAmbiguity5073(t *testing.T) {
	for _, x := range []struct {
		raw   []byte
		state uint8
		id    int32
	}{
		{[]byte{0}, 0, 0},
		{[]byte{0x95, 0, 0}, 1, 0},
		{[]byte{0x95, 13, 0}, 1, -7},            // ZigZag -7
		{[]byte{0x95, 2, 0x05, 18, 4, 0}, 2, 0}, // same field tag twice
		{[]byte{0x98, 1, 'x', 0}, 2, 0},         // wrong field type, safely skip
	} {
		q, e := repPQparseSchemaElem(repTCNewReader(x.raw, repTCLimits{}))
		if e != nil || q.fieldID.State != x.state || q.fieldID.ID != x.id {
			t.Fatal(x, q, e)
		}
	}
}

type lineageFile5073 struct {
	uri                  string
	rows, size, seq, rid int64
}
type lineageRow5073 struct{ i, id, seq int64 }

func nativeParquetLineage5073(t *testing.T) {
	root := filepath.Join(os.Getenv("ZS_ROOT5073"), "fixtures/impala5072/iceberg_v3_row_lineage")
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
			ID, Seq int64
			List    string
		}
	}
	// Explicit JSON names for the metadata fields.
	var wire struct {
		Version   int    `json:"format-version"`
		Location  string `json:"location"`
		Snapshots []struct {
			ID   int64  `json:"snapshot-id"`
			Seq  int64  `json:"sequence-number"`
			List string `json:"manifest-list"`
		} `json:"snapshots"`
	}
	mb := read("metadata/v5.metadata.json")
	if e := json.Unmarshal(mb, &wire); e != nil || wire.Version != 3 || len(wire.Snapshots) != 4 {
		t.Fatal(e)
	}
	meta.Version, meta.Location = wire.Version, wire.Location
	if _, e := parseTableMetadata(mb); e == nil {
		t.Fatal("ordinary V2 parser should still refuse V3")
	}
	origin, e := url.Parse(meta.Location)
	if e != nil {
		t.Fatal(e)
	}
	local := func(uri string) string {
		u, e := url.Parse(uri)
		if e != nil || u.Scheme != origin.Scheme || u.Host != origin.Host || !strings.HasPrefix(u.Path, strings.TrimRight(origin.Path, "/")+"/") {
			t.Fatal("fixture URI", uri, e)
		}
		p := strings.TrimPrefix(u.Path, strings.TrimRight(origin.Path, "/")+"/")
		v := strings.Split(p, "/")
		if len(v) != 2 || (v[0] != "metadata" && v[0] != "data") || v[1] == "" || v[1] == ".." || v[1] == "." {
			t.Fatal(p)
		}
		return p
	}
	for _, s := range wire.Snapshots {
		files := map[string]lineageFile5073{}
		e := bergList(read(local(s.List)), nil, func(m *bergManifest, r *bergAvroRecord) error {
			seq, ok := r.long(515, "sequence_number")
			rid, has := r.long(520, "first_row_id")
			if !ok || !has || m.deletes || m.spec != 0 || seq > s.Seq {
				return fmt.Errorf("manifest metadata")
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
				status, ok := r.long(0, "status")
				if !ok || status < 0 || status > 2 {
					return fmt.Errorf("status")
				}
				if status == 2 {
					return nil
				}
				dseq, ok := r.long(3, "sequence_number")
				if !ok {
					dseq = seq
				}
				fseq, ok := r.long(4, "file_sequence_number")
				if !ok {
					fseq = seq
				}
				if dseq < 0 || dseq > fseq || fseq > s.Seq {
					return fmt.Errorf("sequence")
				}
				typ, raw, _ := r.value(2, "data_file")
				if typ == nil {
					return fmt.Errorf("data file")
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
				first, h := q.long(142, "first_row_id")
				if !a || !b || !c || !d || !f || content != 0 || format != "PARQUET" || rows < 0 || size < 0 {
					return fmt.Errorf("file")
				}
				if !h {
					first = rid
					rid += rows
				}
				if _, ok := files[name]; ok {
					return fmt.Errorf("duplicate")
				}
				files[name] = lineageFile5073{name, rows, size, dseq, first}
				return nil
			})
		})
		if e != nil {
			t.Fatal(e)
		}
		var got []lineageRow5073
		physical := 0
		for uri, x := range files {
			b := read(local(uri))
			if int64(len(b)) != x.size {
				t.Fatal("data size")
			}
			rd := bytes.NewReader(b)
			m, e := repPQOpen(rd, int64(len(b)), repStructuredParquetLimits())
			if e != nil || m.NumRows != x.rows {
				t.Fatal(e)
			}
			idx := [3]int{-1, -1, -1}
			wanted := [3]int32{1, 2147483540, 2147483539}
			for i, c := range m.Columns {
				if len(c.Path) != 1 || len(c.PathIDs) != 1 || c.PathIDs[0].State != 1 {
					continue
				}
				for j, id := range wanted {
					if c.PathIDs[0].ID == id {
						if idx[j] != -1 {
							t.Fatal("duplicate physical id")
						}
						idx[j] = i
					}
				}
			}
			if idx[0] < 0 {
				t.Fatal("value field")
			}
			var pos int64
			for _, g := range m.RowGroups {
				var flat [3]*pqFlat
				var ats [3]int
				for j, i := range idx {
					if i < 0 {
						continue
					}
					flat[j], e = pqDecodeFlat(rd, m, &g.Chunks[i])
					if e != nil || int64(flat[j].rows) != g.NumRows {
						t.Fatal(e)
					}
				}
				for i := 0; i < int(g.NumRows); i++ {
					v := flat[0].value(i, &ats[0])
					if len(v) != 4 {
						t.Fatal("value")
					}
					a := lineageRow5073{i: int64(int32(binary.LittleEndian.Uint32(v))), id: x.rid + pos, seq: x.seq}
					if flat[1] != nil {
						v = flat[1].value(i, &ats[1])
						if v != nil {
							if len(v) != 8 {
								t.Fatal("physical row id")
							}
							a.id = int64(binary.LittleEndian.Uint64(v))
							physical++
						}
					}
					if flat[2] != nil {
						v = flat[2].value(i, &ats[2])
						if v != nil {
							if len(v) != 8 {
								t.Fatal("physical sequence")
							}
							a.seq = int64(binary.LittleEndian.Uint64(v))
						}
					}
					got = append(got, a)
					pos++
				}
			}
			if pos != x.rows {
				t.Fatal("rows")
			}
		}
		sort.Slice(got, func(i, j int) bool { return got[i].i < got[j].i })
		if int64(len(got)) != min(s.Seq, 3) {
			t.Fatal("rows", got)
		}
		for i, r := range got {
			if r.i != int64(i+1) || r.id != int64(i) || r.seq != int64(i+1) {
				t.Fatal("lineage", r)
			}
		}
		if s.Seq == 4 && physical != 3 || s.Seq < 4 && physical != 0 {
			t.Fatal("physical lineage counts", s.Seq, physical)
		}
		t.Logf("genuine Spark snapshot sequence=%d rows=%d physical row IDs=%d exact values and original lineage", s.Seq, len(got), physical)
	}
}
