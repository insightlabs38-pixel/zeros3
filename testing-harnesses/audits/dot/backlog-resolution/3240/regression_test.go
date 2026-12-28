package main

import (
	"context"
	"crypto/sha256"

	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogNativeArrowIPCSemanticSchemas3240(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	sha := func(b []byte) string { return fmt.Sprintf("%x", sha256.Sum256(b)) }
	var xs []struct {
		Group, First, Second, SHA string
		Bytes, Rows               int64
		SchemaSource              int    `json:"schema_source"`
		SchemaVersion             int    `json:"schema_version"`
		SchemaSHA                 string `json:"schema_sha"`
	}
	p, e := os.ReadFile("/tmp/zs-resume/studies/3238/out/result.json")
	must(e)
	must(json.Unmarshal(p, &xs))
	type source struct {
		Name, SHA string
		Bytes     int64
	}
	var all []struct {
		Group   string
		Sources []source
	}
	for _, g := range []string{"3236", "3237"} {
		p, e = os.ReadFile("/tmp/zs-resume/studies/" + g + "/out/result.json")
		must(e)
		var q struct {
			Group   string
			Sources []source
		}
		must(json.Unmarshal(p, &q))
		q.Group = g
		all = append(all, q)
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	root, e := s.FileTreeCreate()
	must(e)
	w, e := s.FileTreeOpen(root.Tree, root.Gen)
	must(e)
	for _, q := range all {
		dir := map[string]string{"3236": "zs-ipc-schema-mix3236", "3237": "zs-ipc-union3237"}[q.Group]
		for _, f := range q.Sources {
			b, e := os.ReadFile(filepath.Join("/workspace/scratch/59970b1bf780", dir, f.Name))
			must(e)
			if sha(b) != f.SHA || int64(len(b)) != f.Bytes {
				t.Fatal("actual source")
			}
			h, e := w.OpenFile("/"+f.Name, os.O_CREATE|os.O_WRONLY, 0600)
			must(e)
			_, e = h.WriteAt(b, 0)
			must(e)
			must(h.Close())
		}
	}
	root, e = w.Commit()
	must(e)
	must(w.Close())
	lim := ArrowIPCStreamComposeLimits{MaxSourceBytes: 64 << 20, MaxResultBytes: 64 << 20, MaxMetadataBytes: 64 << 20, MaxRows: 1000000, MaxDictionaryValues: 1000000, MaxSources: 2, MaxMessages: 100000, MaxSchemaFields: 10000}
	ctx := context.Background()
	count := 0
	for _, x := range xs {
		pin := func(name string) ArrowIPCStreamSource {
			return ArrowIPCStreamSource{Tree: root.Tree, Generation: root.Gen, Commitment: fmt.Sprintf("%x", root.Commitment()), Path: "/" + name}
		}
		res, e := s.FileTreeComposeArrowIPCStreams(ctx, ComposeInto{Tree: "new", Path: "/merged.arrows", Create: true}, []ArrowIPCStreamSource{pin(x.First), pin(x.Second)}, lim)
		must(e)
		if res.SchemaSource != x.SchemaSource || int(res.RequiredMetadataVersion) != x.SchemaVersion || fmt.Sprintf("%x", res.SchemaSHA) != x.SchemaSHA || res.Bytes != x.Bytes || res.DeclaredRows != x.Rows {
			t.Fatal("actual semantic-equivalent native receipt", x, res)
		}
		rr, e := s.FileTreeOpenReader(res.Destination.Tree, res.Destination.Generation)
		must(e)
		f, e := rr.Open("/merged.arrows")
		must(e)
		b := make([]byte, res.Bytes)
		must(repPQreadFull(f, b, 0))
		must(rr.Close())
		if sha(b) != x.SHA {
			t.Fatal("actual native output differs", x)
		}
		count++
	}

	if count != 41 {
		t.Fatal("actual pair coverage", count)
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	t.Logf("actual semantic-compatible mixed Arrow IPC pairs=%d exact native extent output", count)
}
