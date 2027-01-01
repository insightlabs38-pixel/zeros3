package main

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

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
		}) bool { return x.ID == want.Snapshot })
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
