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

func TestBacklogNativeArrowIPCCompose3221(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	sha := func(b []byte) string { return fmt.Sprintf("%x", sha256.Sum256(b)) }
	type frame struct {
		Type  string
		Delta bool
	}
	type source struct {
		File, SHA              string
		Bytes, SchemaEnd, Rows int64
		SchemaSHA              string `json:"schema_sha"`
		Messages               []frame
	}
	type spec struct {
		Sources     []source
		MergedSHA   string `json:"merged_sha"`
		MergedBytes int64  `json:"merged_bytes"`
		MergedRows  int64  `json:"merged_rows"`
		NoEOS       *struct {
			File, SHA   string
			Bytes, Rows int64
		} `json:"no_eos"`
	}
	var sets []spec
	for _, n := range []string{"3210", "3211"} {
		p, e := os.ReadFile("/tmp/zs-resume/studies/" + n + "/out/result.json")
		must(e)
		var x spec
		must(json.Unmarshal(p, &x))
		sets = append(sets, x)
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	root, e := s.FileTreeCreate()
	must(e)
	w, e := s.FileTreeOpen(root.Tree, root.Gen)
	must(e)
	add := func(dir, file, want string, n int64) {
		b, e := os.ReadFile(filepath.Join("/workspace/scratch/59970b1bf780", dir, file))
		must(e)
		if sha(b) != want || int64(len(b)) != n {
			t.Fatal("actual IPC input")
		}
		h, e := w.OpenFile("/"+file, os.O_CREATE|os.O_WRONLY, 0600)
		must(e)
		_, e = h.WriteAt(b, 0)
		must(e)
		must(h.Close())
	}
	for i, x := range sets {
		base := []string{"zs-ipc3210", "zs-ipc3211"}[i]
		for _, q := range x.Sources {
			add(base, q.File, q.SHA, q.Bytes)
		}
		if x.NoEOS != nil {
			q := x.NoEOS
			add(base, q.File, q.SHA, q.Bytes)
		}
	}
	var controls map[string]struct {
		Bytes int64
		SHA   string
	}
	p, e := os.ReadFile("/tmp/zs-resume/studies/3215/out/result.json")
	must(e)
	must(json.Unmarshal(p, &controls))
	for k, v := range controls {
		add("zs-ipc3215", k, v.SHA, v.Bytes)
	}
	root, e = w.Commit()
	must(e)
	must(w.Close())
	lim := ArrowIPCStreamComposeLimits{MaxSourceBytes: 64 << 20, MaxResultBytes: 64 << 20, MaxMetadataBytes: 64 << 20, MaxRows: 1000000, MaxDictionaryValues: 1000000, MaxSources: 10, MaxMessages: 100000, MaxSchemaFields: 10000}
	ctx := context.Background()
	pin := func(file string) ArrowIPCStreamSource {
		return ArrowIPCStreamSource{Tree: root.Tree, Path: "/" + file, Generation: root.Gen, Commitment: fmt.Sprintf("%x", root.Commitment())}
	}
	var last ComposeResult
	for si, x := range sets {
		variants := 1
		if x.NoEOS != nil {
			variants = 2
		}
		for v := 0; v < variants; v++ {
			var inputs []ArrowIPCStreamSource
			for i, q := range x.Sources {
				file := q.File
				if v == 1 && i == 0 {
					file = x.NoEOS.File
				}
				inputs = append(inputs, pin(file))
			}
			res, e := s.FileTreeComposeArrowIPCStreams(ctx, ComposeInto{Tree: "new", Path: "/merged.arrows", Create: true}, inputs, lim)
			must(e)
			last = res.Destination
			if res.Bytes != x.MergedBytes || res.DeclaredRows != x.MergedRows || fmt.Sprintf("%x", res.SchemaSHA) != x.Sources[0].SchemaSHA || res.Destination.Size != x.MergedBytes || len(res.Sources) != len(x.Sources) {
				t.Fatal("actual native IPC composition receipt", si, v, res)
			}
			for i, q := range x.Sources {
				r := res.Sources[i]
				nd, delta := 0, 0
				for _, m := range q.Messages {
					if m.Type == "dictionary" {
						nd++
						if m.Delta {
							delta++
						}
					}
				}
				if r.Commitment != root.Commitment() || r.Generation != root.Gen || r.Tree != root.Tree || r.DeclaredRows != q.Rows || r.Messages != len(q.Messages) || r.DictionaryMessages != nd || r.DeltaMessages != delta || r.ExplicitEOS != (v == 0 || i != 0) {
					t.Fatal("source receipt", r, q)
				}
			}
			tr, e := s.FileTreeOpenReader(last.Tree, last.Generation)
			must(e)
			f, e := tr.Open("/merged.arrows")
			must(e)
			b := make([]byte, res.Bytes)
			must(repPQreadFull(f, b, 0))
			must(tr.Close())
			if sha(b) != x.MergedSHA {
				t.Fatal("actual native output differs from independent PyArrow")
			}
			t.Logf("actual native IPC set=%d eof=%d rows=%d bytes=%d metadata=%d dictionaries=%d deltas=%d reused=%d copied=%d", si, v, res.DeclaredRows, res.Bytes, res.MetadataBytes, res.DictionaryMessages, res.DeltaMessages, last.Reused, last.Copied)
		}
	}
	// An incompatible or incomplete source must fail before changing a
	// pre-existing destination generation; also test caller pin/budgets.
	dest := ComposeInto{Tree: last.Tree, Path: "/merged.arrows", Expect: last.Generation}
	good := pin(sets[0].Sources[0].File)
	for _, file := range []string{"different-schema.arrows", "missing-initial-dictionary.arrows", "incomplete-frame.arrows"} {
		if _, e = s.FileTreeComposeArrowIPCStreams(ctx, dest, []ArrowIPCStreamSource{good, pin(file)}, lim); e == nil {
			t.Fatal("invalid source accepted", file)
		}
	}
	bad := good
	bad.Commitment = "not-the-root"
	if _, e = s.FileTreeComposeArrowIPCStreams(ctx, dest, []ArrowIPCStreamSource{bad}, lim); e == nil {
		t.Fatal("source commitment mismatch")
	}
	low := lim
	low.MaxMetadataBytes = 4
	if _, e = s.FileTreeComposeArrowIPCStreams(ctx, dest, []ArrowIPCStreamSource{good}, low); e == nil {
		t.Fatal("metadata budget")
	}
	low = lim
	low.MaxResultBytes = 8
	if _, e = s.FileTreeComposeArrowIPCStreams(ctx, dest, []ArrowIPCStreamSource{good}, low); e == nil {
		t.Fatal("result budget")
	}
	tr, e := s.FileTreeOpenReader(last.Tree, 0)
	must(e)
	if tr.root.Gen != last.Generation || fmt.Sprintf("%x", tr.root.Commitment()) != last.Commitment {
		t.Fatal("invalid source changed destination")
	}
	must(tr.Close())
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
