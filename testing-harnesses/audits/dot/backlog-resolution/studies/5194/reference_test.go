package main

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

type planFile5194 struct {
	File    string            `json:"file"`
	Status  int64             `json:"status"`
	DataSeq int64             `json:"data_seq"`
	FileSeq int64             `json:"file_seq"`
	Spec    int64             `json:"spec"`
	Part    map[string]*int64 `json:"partition"`
	Rows    int64             `json:"rows"`
	Size    int64             `json:"size"`
	Format  string            `json:"format"`
}
type planData5194 struct {
	planFile5194
	First *int64 `json:"first"`
}
type planDV5194 struct {
	planFile5194
	Ref    string `json:"ref"`
	Offset int64  `json:"offset"`
	Length int64  `json:"length"`
}
type planManifest5194 struct {
	File     string `json:"file"`
	Seq      int64  `json:"seq"`
	Spec     int64  `json:"spec"`
	Content  int64  `json:"content"`
	First    *int64 `json:"first"`
	Statuses [3]int `json:"statuses"`
}
type plan5194 struct {
	Case     string             `json:"case"`
	Snapshot int64              `json:"snapshot"`
	Seq      int64              `json:"seq"`
	Schema   int64              `json:"schema"`
	Data     []planData5194     `json:"data"`
	DVs      []planDV5194       `json:"dvs"`
	Man      []planManifest5194 `json:"man"`
}

func TestNativeIcebergV3FilePlan5194(t *testing.T) {
	t.Run("public-fixtures", func(t *testing.T) {
		checkFilePlans5194(t, "fixtures/impala5072", "studies/5194/out/oracle.jsonl", 17, 35, 35, 2, [3]int{0, 37, 6})
	})
	t.Run("java-rewrites", func(t *testing.T) {
		checkFilePlans5194(t, "fixtures/iceberg5195", "studies/5195/out/plan-oracle.jsonl", 12, 18, 26, 0, [3]int{14, 12, 2})
	})
	t.Run("java-branches", func(t *testing.T) {
		checkFilePlans5194(t, "fixtures/iceberg5196", "studies/5196/out/plan-oracle.jsonl", 4, 9, 9, 0, [3]int{0, 9, 0})
	})
	t.Run("legacy-delete-5199", TestNativeInheritedLegacyDeletes5199)
	t.Run("dv-precedence-5201", TestNativeDVPrecedence5201)
}
func checkFilePlans5194(t *testing.T, fixture, oracle string, wantCount, wantMan, wantData, wantDV int, wantStatuses [3]int) {
	root := os.Getenv("ZS_ROOT5194")
	f, e := os.Open(filepath.Join(root, oracle))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	scan := bufio.NewScanner(f)
	scan.Buffer(make([]byte, 4096), 1<<20)
	count, manCount, dataCount, dvCount := 0, 0, 0, 0
	var statuses [3]int
	for scan.Scan() {
		var want plan5194
		if e := json.Unmarshal(scan.Bytes(), &want); e != nil {
			t.Fatal(e)
		}
		count++
		caseRoot := filepath.Join(root, fixture, want.Case)
		var latest string
		if fixture == "fixtures/iceberg5195" || fixture == "fixtures/iceberg5196" {
			pointer, e := os.ReadFile(filepath.Join(caseRoot, "metadata/current.txt"))
			if e != nil {
				t.Fatal(e)
			}
			name := strings.TrimSpace(string(pointer))
			if name == "" || name != filepath.Base(name) || !strings.HasSuffix(name, ".metadata.json") {
				t.Fatal("metadata pointer")
			}
			latest = filepath.Join(caseRoot, "metadata", name)
		} else {
			entries, e := filepath.Glob(filepath.Join(caseRoot, "metadata/v*.metadata.json"))
			if e != nil || len(entries) == 0 {
				t.Fatal(e)
			}
			maxVer := 0
			for _, p := range entries {
				n, e := strconv.Atoi(strings.TrimSuffix(strings.TrimPrefix(filepath.Base(p), "v"), ".metadata.json"))
				if e != nil {
					t.Fatal(e)
				}
				if n > maxVer {
					maxVer = n
					latest = p
				}
			}
		}
		b, e := os.ReadFile(latest)
		if e != nil {
			t.Fatal(e)
		}
		var m struct {
			Version   int    `json:"format-version"`
			Location  string `json:"location"`
			Snapshots []struct {
				ID     int64  `json:"snapshot-id"`
				Seq    int64  `json:"sequence-number"`
				Schema int64  `json:"schema-id"`
				List   string `json:"manifest-list"`
			} `json:"snapshots"`
			Specs []struct {
				ID     int64 `json:"spec-id"`
				Fields []struct {
					ID   int    `json:"field-id"`
					Name string `json:"name"`
				} `json:"fields"`
			} `json:"partition-specs"`
		}
		if e = json.Unmarshal(b, &m); e != nil || m.Version != 3 {
			t.Fatal(e)
		}
		if _, e := parseTableMetadata(b); e == nil {
			t.Fatal("ordinary V2 reader widened without qualification")
		}
		at := slices.IndexFunc(m.Snapshots, func(s struct {
			ID     int64  `json:"snapshot-id"`
			Seq    int64  `json:"sequence-number"`
			Schema int64  `json:"schema-id"`
			List   string `json:"manifest-list"`
		}) bool {
			return s.ID == want.Snapshot
		})
		if at < 0 {
			t.Fatal("snapshot selection")
		}
		snap := m.Snapshots[at]
		orig, e := url.Parse(m.Location)
		if e != nil {
			t.Fatal(e)
		}
		prefix := strings.TrimRight(orig.Path, "/") + "/"
		local := func(uri string) (string, error) {
			u, e := url.Parse(uri)
			if e != nil || !strings.HasPrefix(u.Path, prefix) || (orig.Scheme != "" && (u.Scheme != orig.Scheme || u.Host != orig.Host)) {
				return "", fmt.Errorf("outside source location")
			}
			p := strings.TrimPrefix(u.Path, prefix)
			parts := strings.Split(p, "/")
			if len(parts) < 2 || parts[0] != "metadata" && parts[0] != "data" || strings.Contains(p, "\\") {
				return "", fmt.Errorf("bad fixture path")
			}
			for _, component := range parts {
				if component == "" || component == "." || component == ".." {
					return "", fmt.Errorf("bad fixture component")
				}
			}
			return filepath.Join(caseRoot, filepath.FromSlash(p)), nil
		}
		read := func(uri string) ([]byte, error) {
			p, e := local(uri)
			if e != nil {
				return nil, e
			}
			return os.ReadFile(p)
		}
		got := plan5194{Case: want.Case, Snapshot: snap.ID, Seq: snap.Seq, Schema: snap.Schema, Data: []planData5194{}, DVs: []planDV5194{}, Man: []planManifest5194{}}
		ml, e := read(snap.List)
		if e != nil {
			t.Fatal(e)
		}
		e = bergList(ml, nil, func(mm *bergManifest, r *bergAvroRecord) error {
			seq, a := r.long(515, "sequence_number")
			content, b := r.long(517, "content")
			if !a || !b || seq < 0 || seq > snap.Seq || content < 0 || content > 1 || mm.deletes != (content == 1) {
				return fmt.Errorf("manifest sequence/content")
			}
			first, has := r.long(520, "first_row_id")
			var assigned *int64
			if has {
				tmp := first
				assigned = &tmp
			}
			mr := planManifest5194{File: filepath.Base(mm.path), Seq: seq, Spec: mm.spec, Content: content}
			if has {
				tmp := first
				mr.First = &tmp
			}
			si := slices.IndexFunc(m.Specs, func(v struct {
				ID     int64 `json:"spec-id"`
				Fields []struct {
					ID   int    `json:"field-id"`
					Name string `json:"name"`
				} `json:"fields"`
			}) bool {
				return v.ID == mm.spec
			})
			if si < 0 {
				return fmt.Errorf("partition spec")
			}
			mf, e := read(mm.path)
			if e != nil || int64(len(mf)) != mm.size {
				return fmt.Errorf("manifest exact length: %v", e)
			}
			af, e := bergAvroOpen(mf)
			if e != nil {
				return e
			}
			e = af.each(nil, func(r *bergAvroRecord) error {
				status, ok := r.long(0, "status")
				if !ok || status < 0 || status > 2 {
					return fmt.Errorf("entry status")
				}
				mr.Statuses[status]++
				ds, has := r.long(3, "sequence_number")
				if !has {
					ds = seq
				}
				fs, has := r.long(4, "file_sequence_number")
				if !has {
					fs = seq
				}
				if ds < 0 || ds > fs || fs > snap.Seq {
					return fmt.Errorf("entry sequence")
				}
				if status == 2 {
					return nil
				}
				typ, raw, _ := r.value(2, "data_file")
				if typ == nil {
					return fmt.Errorf("data_file")
				}
				q, e := typ.cut(raw)
				if e != nil {
					return e
				}
				uri, a := q.text(100, "file_path")
				format, b := q.text(101, "file_format")
				rows, c := q.long(103, "record_count")
				size, d := q.long(104, "file_size_in_bytes")
				kind, k := q.long(134, "content")
				if !a || !b || !c || !d || !k || rows < 0 || size < 0 || kind != content {
					return fmt.Errorf("file fields")
				}
				path, e := local(uri)
				if e != nil {
					return e
				}
				fi, e := os.Stat(path)
				if e != nil || fi.Size() != size {
					return fmt.Errorf("file physical length: %v", e)
				}
				part := map[string]*int64{}
				pt, pb, _ := q.value(102, "partition")
				if pt == nil {
					return fmt.Errorf("partition missing")
				}
				pr, e := pt.cut(pb)
				if e != nil {
					return e
				}
				for _, field := range m.Specs[si].Fields {
					if pr.field(field.ID, field.Name) < 0 {
						return fmt.Errorf("partition field absent")
					}
					pv, ok := pr.long(field.ID, field.Name)
					key := strconv.Itoa(field.ID)
					if ok {
						tmp := pv
						part[key] = &tmp
					} else {
						tt, _, _ := pr.value(field.ID, field.Name)
						if tt != nil {
							return fmt.Errorf("unsupported partition value")
						}
						part[key] = nil
					}
				}
				base := planFile5194{File: filepath.Base(path), Status: status, DataSeq: ds, FileSeq: fs, Spec: mm.spec, Part: part, Rows: rows, Size: size, Format: format}
				if kind == 0 {
					first, ok := q.long(142, "first_row_id")
					var actual *int64
					if ok {
						actual = &first
					} else if assigned != nil {
						tmp := *assigned
						actual = &tmp
						*assigned += rows
					}
					got.Data = append(got.Data, planData5194{base, actual})
				} else {
					ref, a := q.text(143, "referenced_data_file")
					off, b := q.long(144, "content_offset")
					n, c := q.long(145, "content_size_in_bytes")
					if format != "PUFFIN" || !a || !b || !c || off < 4 || n <= 0 || n > size-off {
						return fmt.Errorf("DV range")
					}
					p, e := local(ref)
					if e != nil {
						return e
					}
					got.DVs = append(got.DVs, planDV5194{base, filepath.Base(p), off, n})
				}
				return nil
			})
			if e != nil {
				return e
			}
			got.Man = append(got.Man, mr)
			return nil
		})
		if e != nil {
			t.Fatal(want.Case, snap.ID, e)
		}
		slices.SortFunc(got.Data, func(a, b planData5194) int { return strings.Compare(a.File, b.File) })
		slices.SortFunc(got.DVs, func(a, b planDV5194) int { return strings.Compare(a.Ref, b.Ref) })
		slices.SortFunc(got.Man, func(a, b planManifest5194) int { return strings.Compare(a.File, b.File) })
		wb, _ := json.Marshal(want)
		gb, _ := json.Marshal(got)
		if !bytes.Equal(wb, gb) {
			t.Fatalf("%s %d\nwant %s\n got %s", want.Case, snap.ID, wb, gb)
		}
		manCount += len(got.Man)
		dataCount += len(got.Data)
		dvCount += len(got.DVs)
		for _, m := range got.Man {
			for i, n := range m.Statuses {
				statuses[i] += n
			}
		}
	}
	if e := scan.Err(); e != nil || count != wantCount || manCount != wantMan || dataCount != wantData || dvCount != wantDV || statuses != wantStatuses {
		t.Fatal("full actual coverage", count, manCount, dataCount, dvCount, statuses, e)
	}
	t.Logf("actual native plans=%d manifests=%d live_data=%d live_dv=%d statuses=%v exact=true", count, manCount, dataCount, dvCount, statuses)
}

type legacyData5199 struct {
	f   tableFile
	rid *int64
}
type legacyRow5199 struct {
	File string `json:"file"`
	I    int64  `json:"i"`
	RID  *int64 `json:"rid"`
}

func TestNativeInheritedLegacyDeletes5199(t *testing.T) {
	root := os.Getenv("ZS_ROOT5194")
	p := filepath.Join(root, "fixtures/iceberg5198/legacy_delete_upgrade")
	origin := "memory://warehouse/proof/legacy_delete_upgrade/"
	read := func(u string) []byte {
		if !strings.HasPrefix(u, origin) {
			t.Fatal("source URI")
		}
		rel := strings.TrimPrefix(u, origin)
		parts := strings.Split(rel, "/")
		if len(parts) != 2 || parts[0] != "metadata" && parts[0] != "data" || parts[1] == "" || parts[1] == ".." || parts[1] == "." {
			t.Fatal("fixture path")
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
	meta := read(origin + "metadata/" + strings.TrimSpace(string(pointer)))
	if _, e := parseTableMetadata(meta); e == nil {
		t.Fatal("V2 reader unexpectedly enabled V3")
	}
	var m struct {
		Snapshots []struct {
			ID   int64  `json:"snapshot-id"`
			Seq  int64  `json:"sequence-number"`
			List string `json:"manifest-list"`
		} `json:"snapshots"`
	}
	if e := json.Unmarshal(meta, &m); e != nil {
		t.Fatal(e)
	}
	f, e := os.Open(filepath.Join(root, "studies/5198/out/verify.jsonl"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 4096), 1<<20)
	count := 0
	decodeI := func(b []byte) int64 {
		r := bytes.NewReader(b)
		p, e := repPQOpen(r, int64(len(b)), repStructuredParquetLimits())
		if e != nil || p.NumRows != 1 || len(p.RowGroups) != 1 || len(p.Columns) != 1 || p.Columns[0].Name != "i" || p.Columns[0].Phys != repPQTInt32 {
			t.Fatal("actual scalar file", e)
		}
		q, e := pqDecodeFlat(r, p, &p.RowGroups[0].Chunks[0])
		if e != nil || q.rows != 1 {
			t.Fatal(e)
		}
		at := 0
		x := q.value(0, &at)
		if len(x) != 4 {
			t.Fatal("actual scalar width")
		}
		return int64(int32(binary.LittleEndian.Uint32(x)))
	}
	for sc.Scan() {
		var want struct {
			Snapshot   int64                        `json:"snapshot"`
			Seq        int64                        `json:"seq"`
			Candidates map[string][]json.RawMessage `json:"candidates"`
			Survivors  []legacyRow5199              `json:"survivors"`
		}
		if e := json.Unmarshal(sc.Bytes(), &want); e != nil {
			t.Fatal(e)
		}
		si := slices.IndexFunc(m.Snapshots, func(x struct {
			ID   int64  `json:"snapshot-id"`
			Seq  int64  `json:"sequence-number"`
			List string `json:"manifest-list"`
		}) bool {
			return x.ID == want.Snapshot
		})
		if si < 0 {
			t.Fatal("snapshot")
		}
		snap := m.Snapshots[si]
		if snap.Seq != want.Seq {
			t.Fatal("seq")
		}
		ix := &tableDeleteIndex{pos: map[string][]*tableFile{}, eq: map[string][]*tableFile{}}
		var data []legacyData5199
		e := bergList(read(snap.List), nil, func(ml *bergManifest, r *bergAvroRecord) error {
			ms, ok := r.long(515, "sequence_number")
			if !ok || ml.spec != 0 {
				return fmt.Errorf("manifest metadata")
			}
			first, ok := r.long(520, "first_row_id")
			var assigned *int64
			if ok {
				assigned = &first
			}
			b := read(ml.path)
			if int64(len(b)) != ml.size {
				return fmt.Errorf("manifest length")
			}
			a, e := bergAvroOpen(b)
			if e != nil {
				return e
			}
			return a.each(nil, func(r *bergAvroRecord) error {
				st, ok := r.long(0, "status")
				if !ok || st != 1 {
					return fmt.Errorf("actual fixture status")
				}
				ds, ok := r.long(3, "sequence_number")
				if !ok {
					ds = ms
				}
				fs, ok := r.long(4, "file_sequence_number")
				if !ok {
					fs = ms
				}
				if ds < 0 || ds > fs || fs > snap.Seq {
					return fmt.Errorf("entry sequence")
				}
				typ, b, _ := r.value(2, "data_file")
				if typ == nil {
					return fmt.Errorf("file")
				}
				q, e := typ.cut(b)
				if e != nil {
					return e
				}
				path, a := q.text(100, "file_path")
				format, bok := q.text(101, "file_format")
				rows, c := q.long(103, "record_count")
				size, d := q.long(104, "file_size_in_bytes")
				kind, k := q.long(134, "content")
				if !a || !bok || !c || !d || !k || format != "PARQUET" || rows != 1 || size != int64(len(read(path))) || kind < 0 || kind > 2 {
					return fmt.Errorf("physical file contract")
				}
				base := tableFile{status: int(st), content: int(kind), seq: ds, fsq: fs, path: path, format: format, rows: rows, size: size}
				switch kind {
				case 0:
					if ml.deletes {
						return fmt.Errorf("data in delete manifest")
					}
					first, ok := q.long(142, "first_row_id")
					var rid *int64
					if ok {
						rid = &first
					} else if assigned != nil {
						tmp := *assigned
						rid = &tmp
						*assigned += rows
					}
					data = append(data, legacyData5199{base, rid})
				case 1:
					if !ml.deletes {
						return fmt.Errorf("positions in data manifest")
					}
					base.ref, _ = q.text(143, "referenced_data_file")
					ix.pos[tableDeleteKey(0, nil)] = append(ix.pos[tableDeleteKey(0, nil)], &base)
				case 2:
					if !ml.deletes {
						return fmt.Errorf("equality in data manifest")
					}
					tt, bb, _ := q.value(135, "equality_ids")
					if tt == nil || tt.kind != "array" {
						return fmt.Errorf("equality IDs")
					}
					n, ok := tt.items(bb, 0, func(x []byte) { v, _ := binary.Varint(x); base.eq = append(base.eq, int(v)) })
					if !ok || n != len(bb) || !slices.Equal(base.eq, []int{1}) {
						return fmt.Errorf("actual equality field IDs")
					}
					ix.global = append(ix.global, &base)
				}
				return nil
			})
		})
		if e != nil {
			t.Fatal(e)
		}
		got := []legacyRow5199{}
		for _, d := range data {
			n := filepath.Base(d.f.path)
			raw, ok := want.Candidates[n]
			if !ok || len(raw) != 4 {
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
			same := rid == nil && d.rid == nil || rid != nil && d.rid != nil && *rid == *d.rid
			if !same || ds != d.f.seq || fs != d.f.fsq {
				t.Fatal("actual lineage")
			}
			deletes := ix.apply(0, &d.f)
			actual := []string{}
			removed := false
			v := decodeI(read(d.f.path))
			for _, del := range deletes {
				actual = append(actual, filepath.Base(del.path))
				b := read(del.path)
				if del.content == 1 {
					pos, e := tableReadPositions(bytes.NewReader(b), int64(len(b)), nil)
					if e != nil || len(pos) != 1 {
						t.Fatal(e)
					}
					for _, x := range pos {
						if x.path == d.f.path && x.pos == 0 {
							removed = true
						}
					}
				} else if decodeI(b) == v {
					removed = true
				}
			}
			slices.Sort(actual)
			if !slices.Equal(actual, names) {
				t.Fatal("Java attachment", actual, names)
			}
			if !removed {
				got = append(got, legacyRow5199{n, v, d.rid})
			}
		}
		if len(data) != len(want.Candidates) {
			t.Fatal("candidate count")
		}
		slices.SortFunc(got, func(a, b legacyRow5199) int { return strings.Compare(a.File, b.File) })
		slices.SortFunc(want.Survivors, func(a, b legacyRow5199) int { return strings.Compare(a.File, b.File) })
		a, _ := json.Marshal(got)
		b, _ := json.Marshal(want.Survivors)
		if !bytes.Equal(a, b) {
			t.Fatal(string(a), string(b))
		}
		count++
		t.Logf("seq=%d data=%d survivors=%d exact native legacy delete attachment and row values", snap.Seq, len(data), len(got))
	}
	if e := sc.Err(); e != nil || count != 5 {
		t.Fatal("coverage", count, e)
	}
}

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
		}) bool {
			return x.ID == w.Snapshot
		})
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
