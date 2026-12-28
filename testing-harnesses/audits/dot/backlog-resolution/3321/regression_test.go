package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestBacklogNativeParquetAnnotationDescription3321(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	read := func(b []byte) func(int64, int64) ([]byte, error) {
		return func(o, n int64) ([]byte, error) {
			if o < 0 || n < 0 || o > int64(len(b)) || n > int64(len(b))-o {
				return nil, fmt.Errorf("range")
			}
			return b[o : o+n], nil
		}
	}
	open := func(path, sha string) []byte {
		b, e := os.ReadFile(path)
		must(e)
		if fmt.Sprintf("%x", sha256.Sum256(b)) != sha {
			t.Fatal("actual source pin", path)
		}
		return b
	}
	dir := "/tmp/zs-resume/studies/3316"
	pins := []string{"32b921b33aa197e3a7e40e0850389964725fd0f706ce3aa6ef21cb4e2ee79f36", "d681ff24121e1f2dec67fecfcfab9bf91938b1c0ec69fe10c00ec385be340e1e"}
	dims := []int64{5, 3, 2, 2, 1, 1, 1, 1, 1, 1, 2, 2, 2, 2}
	for i, n := range []string{"finite_vector_v1.parquet", "finite_vector_v2.parquet"} {
		b := open(filepath.Join(dir, n), pins[i])
		f, e := pqDescribe(int64(len(b)), read(b))
		must(e)
		var got []int64
		var walk func(*dsType)
		walk = func(q *dsType) {
			if q.fixedVector > 0 {
				if q.name != "list" || len(q.sub) != 1 || q.sub[0].optional {
					t.Fatal("not canonical physical fallback", q.String())
				}
				got = append(got, q.fixedVector)
			}
			for _, x := range q.sub {
				walk(x.typ)
			}
		}
		walk(f.root)
		if !slices.Equal(got, dims) {
			t.Fatal("actual vector dimensions", got, f.root.String())
		}
		if strings.Count(f.root.String(), "finite_vector(") != 14 {
			t.Fatal("actual schema description", f.root.String())
		}
		// A compatible single integer vector may still use the explicit physical
		// list fallback in a format-2 Iceberg schema; do not claim its dimension.
		parts, nbytes, e := pqProject(int64(len(b)), read(b), []string{"vector_i32"}, nil)
		must(e)
		var out []byte
		for _, p := range parts {
			if p.Source == nil {
				out = append(out, p.Data...)
			} else {
				v, e := read(b)(p.Offset, *p.Length)
				must(e)
				out = append(out, v...)
			}
		}
		if int64(len(out)) != nbytes {
			t.Fatal("projection size")
		}
		v, e := pqDescribe(nbytes, read(out))
		must(e)
		if len(v.root.sub) != 1 || v.root.sub[0].typ.fixedVector != 1 {
			t.Fatal("annotated dataset schema")
		}
		ice := newIceColumns()
		_, e = ice.add(v.root)
		must(e)
		q := ice.root.sub[0].typ
		if q.name != "list" || q.fixedVector != 0 {
			t.Fatal("v2 falsely retained vector promise", q)
		}
		j, e := json.Marshal(ice.root.json())
		must(e)
		if strings.Contains(string(j), "finite_vector") {
			t.Fatal("v2 logical promise")
		}
		t.Logf("actual %s all14 dimensions described; explicit physical format2 fallback=%s", n, string(j))
	}
	b := open("/tmp/zs-resume/studies/3305/file_reference.parquet", "135eb2c90319a4c01798c7b8f8e381a696f6ba5333e78a1ed0d379351a0de243")
	f, e := pqDescribe(int64(len(b)), read(b))
	must(e)
	if len(f.root.sub) != 2 || !f.root.sub[1].typ.logicalFile || f.root.sub[1].typ.name != "struct" || !strings.Contains(f.root.String(), "file<") {
		t.Fatal("actual FILE metadata", f.root.String())
	}
	ice := newIceColumns()
	_, e = ice.add(f.root)
	must(e)
	if ice.root.sub[1].typ.logicalFile || ice.root.sub[1].typ.name != "struct" {
		t.Fatal("v2 FILE promise")
	}
	base := "/workspace/scratch/59970b1bf780"
	b = open(filepath.Join(base, "zs-file-reference3138/locator.parquet"), "fc705fd7ea7097332c149bf768ffa5092f39c7760cdb8e59642f1d92764da501")
	f, e = pqDescribe(int64(len(b)), read(b))
	must(e)
	if f.root.sub[1].typ.logicalFile {
		t.Fatal("plain struct reinterpreted as FILE")
	}
	var corpus struct {
		Receipts []struct{ Mode, File, SHA string }
	}
	b, e = os.ReadFile("/tmp/zs-resume/studies/3319/out/result.json")
	must(e)
	must(json.Unmarshal(b, &corpus))
	for _, x := range corpus.Receipts {
		if x.Mode != "bad-schema" && x.Mode != "u8" {
			continue
		}
		b = open(filepath.Join(base, "zs-fv-fashion3319", x.File), x.SHA)
		f, e = pqDescribe(int64(len(b)), read(b))
		must(e)
		q := f.root.sub[0].typ
		if q.name != "list" || x.Mode == "u8" && q.fixedVector != 784 || x.Mode == "bad-schema" && q.fixedVector != 0 {
			t.Fatal("actual shaped/invalid schema fallback", x.Mode, q.String())
		}
	}
}
