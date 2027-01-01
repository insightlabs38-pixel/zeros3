package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func selectV3Deletes5201(in []*tableFile, target string) ([]*tableFile, error) {
	var dv *tableFile
	for _, x := range in {
		if x.content == 1 && x.format == "PUFFIN" {
			if x.ref != target || dv != nil {
				return nil, fmt.Errorf("ambiguous or foreign vector")
			}
			dv = x
		}
	}
	if dv == nil {
		return in, nil
	}
	out := []*tableFile{dv}
	for _, x := range in {
		if x.content == 2 {
			out = append(out, x)
		}
	}
	return out, nil
}
func TestNativeDVPrecedence5201(t *testing.T) {
	root := os.Getenv("ZS_ROOT5194")
	p := filepath.Join(root, "fixtures/iceberg5200/dv_precedence")
	origin := "memory://warehouse/proof/dv_precedence/"
	read := func(u string) []byte {
		rel, ok := strings.CutPrefix(u, origin)
		parts := strings.Split(rel, "/")
		if !ok || len(parts) != 2 || parts[0] != "metadata" && parts[0] != "data" || parts[1] == "" || parts[1] == ".." || parts[1] == "." {
			t.Fatal("fixture location")
		}
		b, e := os.ReadFile(filepath.Join(p, filepath.FromSlash(rel)))
		if e != nil {
			t.Fatal(e)
		}
		return b
	}
	pointer, e := os.ReadFile(filepath.Join(p, "metadata/current.txt"))
	if e != nil {
		t.Fatal(e)
	}
	b := read(origin + "metadata/" + strings.TrimSpace(string(pointer)))
	if _, e := parseTableMetadata(b); e == nil {
		t.Fatal("V2 widened")
	}
	var m struct {
		Snapshots []struct {
			ID   int64  `json:"snapshot-id"`
			Seq  int64  `json:"sequence-number"`
			List string `json:"manifest-list"`
		} `json:"snapshots"`
	}
	if e = json.Unmarshal(b, &m); e != nil {
		t.Fatal(e)
	}
	f, e := os.Open(filepath.Join(root, "studies/5200/out/verify.jsonl"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	count := 0
	for sc.Scan() {
		var w struct {
			Snapshot   int64                        `json:"snapshot"`
			Seq        int64                        `json:"seq"`
			Candidates map[string][]json.RawMessage `json:"candidates"`
			DV         []struct {
				File      string   `json:"file"`
				Ref       string   `json:"ref"`
				DS        int64    `json:"ds"`
				Offset    int64    `json:"offset"`
				Length    int64    `json:"length"`
				Size      int64    `json:"size"`
				Positions []uint64 `json:"positions"`
			} `json:"dv"`
		}
		if e := json.Unmarshal(sc.Bytes(), &w); e != nil {
			t.Fatal(e)
		}
		si := slices.IndexFunc(m.Snapshots, func(x struct {
			ID   int64  `json:"snapshot-id"`
			Seq  int64  `json:"sequence-number"`
			List string `json:"manifest-list"`
		}) bool { return x.ID == w.Snapshot })
		if si < 0 {
			t.Fatal("snapshot")
		}
		s := m.Snapshots[si]
		ix := &tableDeleteIndex{pos: map[string][]*tableFile{}, eq: map[string][]*tableFile{}}
		var data []legacyData5199
		dvcount := 0
		e := bergList(read(s.List), nil, func(mm *bergManifest, r *bergAvroRecord) error {
			seq, ok := r.long(515, "sequence_number")
			if !ok || mm.spec != 0 {
				return fmt.Errorf("manifest")
			}
			first, ok := r.long(520, "first_row_id")
			var assigned *int64
			if ok {
				assigned = &first
			}
			raw := read(mm.path)
			if int64(len(raw)) != mm.size {
				return fmt.Errorf("length")
			}
			a, e := bergAvroOpen(raw)
			if e != nil {
				return e
			}
			return a.each(nil, func(r *bergAvroRecord) error {
				status, ok := r.long(0, "status")
				if !ok || status != 1 {
					return fmt.Errorf("status")
				}
				ds, ok := r.long(3, "sequence_number")
				if !ok {
					ds = seq
				}
				fs, ok := r.long(4, "file_sequence_number")
				if !ok {
					fs = seq
				}
				if ds < 0 || ds > fs || fs > s.Seq {
					return fmt.Errorf("sequence")
				}
				tt, rb, _ := r.value(2, "data_file")
				if tt == nil {
					return fmt.Errorf("file")
				}
				q, e := tt.cut(rb)
				if e != nil {
					return e
				}
				uri, a := q.text(100, "file_path")
				fmtp, b := q.text(101, "file_format")
				rows, c := q.long(103, "record_count")
				size, d := q.long(104, "file_size_in_bytes")
				kind, k := q.long(134, "content")
				if !a || !b || !c || !d || !k || size != int64(len(read(uri))) || rows < 0 {
					return fmt.Errorf("actual physical fields")
				}
				f := tableFile{path: uri, format: fmtp, content: int(kind), seq: ds, fsq: fs, rows: rows, size: size}
				if kind == 0 {
					first, ok := q.long(142, "first_row_id")
					var rid *int64
					if ok {
						rid = &first
					} else if assigned != nil {
						tmp := *assigned
						rid = &tmp
						*assigned += rows
					}
					data = append(data, legacyData5199{f, rid})
				} else if kind == 1 {
					f.ref, _ = q.text(143, "referenced_data_file")
					if fmtp == "PUFFIN" {
						dvcount++
						off, a := q.long(144, "content_offset")
						length, b := q.long(145, "content_size_in_bytes")
						if len(w.DV) != 1 || !a || !b || off < 4 || length <= 0 || size-off < length {
							return fmt.Errorf("vector range")
						}
						v := w.DV[0]
						if filepath.Base(uri) != v.File || f.ref != v.Ref || ds != v.DS || off != v.Offset || length != v.Length || size != v.Size || rows != int64(len(v.Positions)) {
							return fmt.Errorf("external exact vector reference")
						}
					} else if fmtp != "PARQUET" {
						return fmt.Errorf("legacy format")
					}
					ix.pos[tableDeleteKey(0, nil)] = append(ix.pos[tableDeleteKey(0, nil)], &f)
				} else {
					return fmt.Errorf("unexpected content")
				}
				return nil
			})
		})
		if e != nil {
			t.Fatal(e)
		}
		if len(data) != len(w.Candidates) || dvcount != len(w.DV) {
			t.Fatal("actual counts")
		}
		for _, d := range data {
			n := filepath.Base(d.f.path)
			raw := w.Candidates[n]
			if len(raw) != 4 {
				t.Fatal("candidate identity")
			}
			var rid *int64
			var ds, fs int64
			var names []string
			for i, x := range []any{&rid, &ds, &fs, &names} {
				if e := json.Unmarshal(raw[i], x); e != nil {
					t.Fatal(e)
				}
			}
			if !(rid == nil && d.rid == nil || rid != nil && d.rid != nil && *rid == *d.rid) || ds != d.f.seq || fs != d.f.fsq {
				t.Fatal("lineage")
			}
			old := ix.apply(0, &d.f)
			got, e := selectV3Deletes5201(old, d.f.path)
			if e != nil {
				t.Fatal(e)
			}
			actual := []string{}
			for _, x := range got {
				actual = append(actual, filepath.Base(x.path))
			}
			slices.Sort(actual)
			if !slices.Equal(actual, names) {
				t.Fatal(actual, names)
			}
			if s.Seq == 4 && n == "a.parquet" {
				if len(old) != 2 || len(got) != 1 || got[0].format != "PUFFIN" {
					t.Fatal("actual V2 distinction")
				}
				eq := &tableFile{content: 2}
				extra, e := selectV3Deletes5201(append(slices.Clone(old), eq), d.f.path)
				if e != nil || len(extra) != 2 || extra[1] != eq {
					t.Fatal("equality must remain")
				}
				if _, e := selectV3Deletes5201(append(slices.Clone(old), got[0]), d.f.path); e == nil {
					t.Fatal("ambiguous vectors")
				}
				if _, e := selectV3Deletes5201(got, "foreign"); e == nil {
					t.Fatal("foreign vector")
				}
			}
		}
		count++
		t.Logf("actual seq=%d data=%d vectors=%d native plan exact Java candidates", s.Seq, len(data), dvcount)
	}
	if e := sc.Err(); e != nil || count != 4 {
		t.Fatal("coverage", count, e)
	}
}
