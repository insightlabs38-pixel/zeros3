package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogNativeDecodedPartitionStats1950(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	root := "/tmp/zs-resume/studies/1933/data"
	raw, e := os.ReadFile(filepath.Join(root, "manifest.json"))
	ok(e)
	var cases []struct {
		Name, SHA256 string
		Bytes        int
	}
	ok(json.Unmarshal(raw, &cases))
	if len(cases) != 6 {
		t.Fatal("actual fixtures")
	}
	dir := t.TempDir()
	s, e := OpenStore(dir)
	ok(e)
	defer func() { s.Close() }()
	ok(s.CreateBucket("source"))
	bodies := map[string][]byte{}
	for _, x := range cases {
		b, e := os.ReadFile(filepath.Join(root, x.Name+".parquet"))
		ok(e)
		if len(b) != x.Bytes || fmt.Sprintf("%x", sha256.Sum256(b)) != x.SHA256 {
			t.Fatal("actual source")
		}
		bodies[x.Name] = b
		_, e = s.PutObject("source", x.Name, b, "application/octet-stream", nil)
		ok(e)
	}
	add := func(name string) TableAdd { return TableAdd{From: ComposeSource{Bucket: "source", Key: name}} }
	part := []TablePartition{{Column: "day", Transform: "identity", Name: "day"}}
	id := newUUIDv7()
	a, e := s.TableChange(t.Context(), TableChange{Table: id, Create: true, Partition: &part, MergeSchema: true, Add: []TableAdd{add("constant-v1")}})
	ok(e)
	if a.Status != "committed" {
		t.Fatal("actual no-stats create", a.Status)
	}
	verify := func(g uint64, n int) {
		x, e := s.TableScan(id, TableScanOptions{Generation: g, Stats: true})
		ok(e)
		if len(x.Files) != n {
			t.Fatal("file count", len(x.Files), n)
		}
		for _, f := range x.Files {
			p, exists := f.Partition["day"]
			if !exists {
				t.Fatal("missing partition")
			}
			day, exists := f.Columns["day"]
			if !exists || day.Nulls == nil {
				t.Fatal("missing actual decoded metrics", f.Path, day)
			}
			if p == nil {
				if *day.Nulls != f.Records || day.Lower != "" || day.Upper != "" {
					t.Fatal("all-null metrics", day)
				}
			} else {
				if *p != "1969-12-29" || *day.Nulls != 0 || day.Lower != "1969-12-29" || day.Upper != "1969-12-29" {
					t.Fatal("actual partition proof", *p, day)
				}
			}
		}
	}
	verify(a.Generation, 1)
	b, e := s.TableChange(t.Context(), TableChange{Table: id, MergeSchema: true, Add: []TableAdd{add("negative-ms-v2"), add("all-null-v2")}})
	ok(e)
	verify(b.Generation, 3)
	for _, name := range []string{"mixed-v2", "null-v1"} {
		if _, e = s.TableChange(t.Context(), TableChange{Table: id, MergeSchema: true, Add: []TableAdd{add(name)}}); e == nil {
			t.Fatal("mixed partition accepted", name)
		}
		live, e := s.TableScan(id, TableScanOptions{})
		ok(e)
		if live.Generation != b.Generation || len(live.Files) != 3 {
			t.Fatal("failed update advanced head")
		}
	}
	x, e := s.TableScan(id, TableScanOptions{Where: []TableTerm{{Column: "day", Op: "=", Value: json.RawMessage("\"1969-12-29\"")}}})
	ok(e)
	if len(x.Files) != 2 {
		t.Fatal("native exact pruning", len(x.Files))
	}
	y, e := s.TableScan(id, TableScanOptions{Where: []TableTerm{{Column: "day", Op: "is_null"}}})
	ok(e)
	if len(y.Files) != 1 {
		t.Fatal("native all-null pruning", len(y.Files))
	}
	trust := add("constant-v1")
	v := "1969-12-29"
	trust.Path = "data/trusted.parquet"
	trust.Trust = true
	trust.Partition = map[string]*string{"day": &v}
	z, e := s.TableChange(t.Context(), TableChange{Table: id, MergeSchema: true, Add: []TableAdd{trust}})
	ok(e)
	all, e := s.TableScan(id, TableScanOptions{Stats: true})
	ok(e)
	found := false
	for _, f := range all.Files {
		if f.Path == trust.Path {
			found = true
			if f.Columns["day"].Nulls != nil {
				t.Fatal("explicit trust unexpectedly decoded")
			}
		}
	}
	if !found || len(all.Files) != 4 {
		t.Fatal("trusted path")
	}
	textPart := []TablePartition{{Column: "text", Transform: "identity", Name: "text"}}
	if _, e = s.TableChange(t.Context(), TableChange{Table: newUUIDv7(), Create: true, Partition: &textPart, MergeSchema: true, Add: []TableAdd{add("long-text-v1")}}); e == nil {
		t.Fatal("long truncated string falsely proven")
	}
	unpaidID := newUUIDv7()
	_, e = s.TableChange(t.Context(), TableChange{Table: unpaidID, Create: true, MergeSchema: true, Add: []TableAdd{add("mixed-v2")}})
	ok(e)
	no, e := s.TableScan(unpaidID, TableScanOptions{Stats: true})
	ok(e)
	if len(no.Files) != 1 || no.Files[0].Columns["day"].Nulls != nil {
		t.Fatal("unpartitioned behavior changed")
	}
	for _, k := range []string{id, unpaidID} {
		q, e := s.TableCheck(k, 0, true)
		ok(e)
		if len(q.Problems) != 0 {
			t.Fatal("actual table deep", q.Problems)
		}
	}
	for name, b := range bodies {
		_, man, e := s.HeadObject("source", name)
		ok(e)
		v, e := s.manifestBytes(man)
		ok(e)
		if !bytes.Equal(v, b) {
			t.Fatal("source original")
		}
	}
	q, e := s.Verify(true)
	ok(e)
	if !q.OK() {
		t.Fatal(q.Issues)
	}
	ok(s.Close())
	s, e = OpenStore(dir)
	ok(e)
	verify(b.Generation, 3)
	live, e := s.TableScan(id, TableScanOptions{})
	ok(e)
	if live.Generation != z.Generation || len(live.Files) != 4 {
		t.Fatal("reopen native table")
	}
	t.Logf("actual no-footer stats: single-date and null partitions certified, mixed and long-string refused; exact date and null pruning, explicit trust and unpartitioned controls, deep/reopen")
}
