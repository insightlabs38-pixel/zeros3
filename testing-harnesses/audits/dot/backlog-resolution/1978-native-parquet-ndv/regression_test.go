package main

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogNativeParquetNDV1978(t *testing.T) {
	t.Setenv("ZEROS3_PLAN_CACHE", "64")
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	type fixture struct {
		Name, Field, Kind, SHA string
		Rows, Nulls, Empty     int64
		StreamSHA              string `json:"stream_sha"`
		Dir                    string
	}
	var all []fixture
	for _, dir := range []string{"/tmp/zs-resume/studies/1974/data", "/tmp/zs-resume/studies/1978/data"} {
		b, e := os.ReadFile(filepath.Join(dir, "manifest.json"))
		ok(e)
		var rows []fixture
		ok(json.Unmarshal(b, &rows))
		for _, r := range rows {
			r.Dir = dir
			if r.Kind == "fixed" {
				r.Kind = "fixed:16"
			}
			all = append(all, r)
		}
	}
	root := t.TempDir()
	s, e := OpenStore(root)
	ok(e)
	defer func() { s.Close() }()
	ok(s.CreateBucket("src"))
	files := map[string]bool{}
	var ops []FileTreeOp
	for _, r := range all {
		p := r.Name + ".parquet"
		if files[p] {
			continue
		}
		files[p] = true
		b, e := os.ReadFile(filepath.Join(r.Dir, p))
		ok(e)
		if fmt.Sprintf("%x", sha256.Sum256(b)) != r.SHA {
			t.Fatal("source identity")
		}
		_, e = s.PutObject("src", p, b, "application/octet-stream", nil)
		ok(e)
		from := ComposeSource{Bucket: "src", Key: p}
		ops = append(ops, FileTreeOp{Op: "compose", Path: p, All: true, From: &from, SHA256: r.SHA})
	}
	id := newUUIDv7()
	ap, e := s.FileTreeApply(id, FileTreeApplyOptions{Create: true}, func(fn func(int, *FileTreeOp) error) error {
		for i := range ops {
			if e := fn(i+1, &ops[i]); e != nil {
				return e
			}
		}
		return nil
	})
	ok(e)
	if ap.Status != "committed" {
		t.Fatal("source root")
	}
	read := func(r fixture) []byte {
		n := r.Name + "-" + r.Field + ".bin"
		if r.Dir == "/tmp/zs-resume/studies/1978/data" {
			n = r.Name + ".bin"
		}
		b, e := os.ReadFile(filepath.Join(r.Dir, n))
		ok(e)
		if fmt.Sprintf("%x", sha256.Sum256(b)) != r.StreamSHA {
			t.Fatal("Arrow raw source")
		}
		return b
	}
	update := func(v *ndvSketchNative, b []byte) {
		for len(b) > 0 {
			if len(b) < 4 {
				t.Fatal("raw length")
			}
			n := int(binary.LittleEndian.Uint32(b))
			b = b[4:]
			if n > len(b) {
				t.Fatal("raw bound")
			}
			v.add(b[:n])
			b = b[n:]
		}
	}
	const lg = 8
	out := []ParquetNDVResult{}
	var union []string
	u := newNDVNative(1 << lg)
	for _, r := range all {
		field, idField := r.Field, int64(-1)
		if r.Dir == "/tmp/zs-resume/studies/1978/data" {
			field, idField = "", 7
		}
		p := r.Name + ".parquet"
		v := newNDVNative(1 << lg)
		update(v, read(r))
		a, e := s.ParquetNDV(t.Context(), id, 1, []string{p}, field, r.Kind, idField, lg)
		ok(e)
		if a.CompactV3 != base64.StdEncoding.EncodeToString(v.encode()) || a.Rows != r.Rows || a.Nulls != r.Nulls || a.Empty != r.Empty || a.ReadBytes <= 0 {
			t.Fatal("exact native Arrow raw", r, a)
		}
		b, e := s.ParquetNDV(t.Context(), id, 1, []string{p}, field, r.Kind, idField, lg)
		ok(e)
		if b.CompactV3 != a.CompactV3 || b.CacheHits != 1 || b.ReadBytes != 0 {
			t.Fatal("native exact cache", r, b)
		}
		out = append(out, a, b)
		if r.Kind == "binary" && r.Field == "line" {
			union = append(union, p)
			update(u, read(r))
		}
		t.Logf("actual native %s/%s rows=%d ndv=%.2f read=%d warm=%d", r.Name, r.Field, r.Rows, a.Estimate, a.ReadBytes, b.ReadBytes)
	}
	x, e := s.ParquetNDV(t.Context(), id, 1, union, "line", "binary", -1, lg)
	ok(e)
	if x.CacheHits != len(union) || x.ReadBytes != 0 || x.CompactV3 != base64.StdEncoding.EncodeToString(u.encode()) {
		t.Fatal("exact native multi-file union", x)
	}
	// Generation2 rename stable original and replace one actual edited source. Exact retained old generation remains readable.
	b, e := os.ReadFile("/tmp/zs-resume/studies/1978/data/edit.parquet")
	ok(e)
	ap, e = s.FileTreeApply(id, FileTreeApplyOptions{Expect: 1}, func(fn func(int, *FileTreeOp) error) error {
		if e := fn(1, &FileTreeOp{Op: "rename", Path: "stable.parquet", To: "stable-alias.parquet"}); e != nil {
			return e
		}
		return fn(2, &FileTreeOp{Op: "put", Path: "renamed.parquet", Data: b})
	})
	ok(e)
	if ap.Root.Gen != 2 {
		t.Fatal("generation")
	}
	a, e := s.ParquetNDV(t.Context(), id, 2, []string{"stable-alias.parquet"}, "", "int", 7, lg)
	ok(e)
	if a.CacheHits != 1 || a.ReadBytes != 0 {
		t.Fatal("renamed file reuse", a)
	}
	old, e := s.ParquetNDV(t.Context(), id, 1, []string{"renamed.parquet"}, "", "int", 7, lg)
	ok(e)
	fresh, e := s.ParquetNDV(t.Context(), id, 2, []string{"renamed.parquet"}, "", "int", 7, lg)
	ok(e)
	editWant := newNDVNative(1 << lg)
	for _, r := range all {
		if r.Name == "edit" {
			update(editWant, read(r))
		}
	}
	if fresh.CompactV3 != base64.StdEncoding.EncodeToString(editWant.encode()) || old.CompactV3 == fresh.CompactV3 {
		t.Fatal("generation typed edit")
	}
	if _, e = s.ParquetNDV(t.Context(), id, 2, []string{"stable-alias.parquet"}, "", "binary", 7, lg); e == nil {
		t.Fatal("wrong logical kind")
	}
	if _, e = s.ParquetNDV(t.Context(), id, 2, []string{"stable-alias.parquet"}, "", "int", 77, lg); e == nil {
		t.Fatal("wrong field ID")
	}
	if _, e = s.ParquetNDV(t.Context(), id, 2, []string{"stable-alias.parquet", "stable-alias.parquet"}, "", "int", 7, lg); e == nil {
		t.Fatal("duplicate file")
	}
	ok(s.Close())
	s, e = OpenStore(root)
	ok(e)
	warm, e := s.ParquetNDV(t.Context(), id, 2, []string{"stable-alias.parquet"}, "", "int", 7, lg)
	ok(e)
	if warm.CacheHits != 1 || warm.CompactV3 != a.CompactV3 || warm.ReadBytes != 0 {
		t.Fatal("reopen cache")
	}
	v, e := s.Verify(true)
	ok(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	out = append(out, x, a, old, fresh, warm)
	raw, e := json.MarshalIndent(out, "", "  ")
	ok(e)
	ok(os.WriteFile("/tmp/zs-resume/studies/1978/out/native-results.json", raw, 0600))
	t.Logf("exact %d selected cells, %d-file union, generation change, reopen", len(all), len(union))
}
