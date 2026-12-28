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

func TestBacklogNativeArrowIPCFileStream3248(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	sha := func(b []byte) string { return fmt.Sprintf("%x", sha256.Sum256(b)) }
	type pair struct {
		File, SHA   string
		Bytes, Rows int64
		StreamSHA   string `json:"stream_sha"`
		StreamBytes int64  `json:"stream_bytes"`
		Deltas      int
	}
	type set struct {
		root string
		rows []pair
	}
	var sets []set
	for _, n := range []string{"3217", "3227"} {
		p, e := os.ReadFile("/tmp/zs-resume/studies/" + n + "/out/result.json")
		must(e)
		var x []pair
		must(json.Unmarshal(p, &x))
		sets = append(sets, set{"zs-ipc-file" + n, x})
	}
	p, e := os.ReadFile("/tmp/zs-resume/studies/3226/out/result.json")
	must(e)
	var small struct {
		Schemas  []pair
		Controls []pair
	}
	must(json.Unmarshal(p, &small))
	sets = append(sets, set{"zs-ipc-schema3222", small.Schemas})
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	root, e := s.FileTreeCreate()
	must(e)
	w, e := s.FileTreeOpen(root.Tree, root.Gen)
	must(e)
	add := func(dir string, x pair) {
		b, e := os.ReadFile(filepath.Join("/workspace/scratch/59970b1bf780", dir, x.File))
		must(e)
		if sha(b) != x.SHA {
			t.Fatal("actual IPC file source")
		}
		h, e := w.OpenFile("/"+x.File, os.O_CREATE|os.O_WRONLY, 0600)
		must(e)
		_, e = h.WriteAt(b, 0)
		must(e)
		must(h.Close())
	}
	for _, set := range sets {
		for _, x := range set.rows {
			add(set.root, x)
		}
	}
	for _, x := range small.Controls {
		add("zs-ipc-filecontrols3226", x)
	}
	root, e = w.Commit()
	must(e)
	must(w.Close())
	lim := ArrowIPCStreamComposeLimits{MaxSourceBytes: 64 << 20, MaxResultBytes: 64 << 20, MaxMetadataBytes: 64 << 20, MaxRows: 1000000, MaxDictionaryValues: 1000000, MaxSources: 1, MaxMessages: 100000, MaxSchemaFields: 10000}
	ctx := context.Background()
	cases := 0
	var last ComposeResult
	hashes := map[[32]byte]bool{}
	for _, set := range sets {
		for _, x := range set.rows {
			source := ArrowIPCStreamSource{Tree: root.Tree, Generation: root.Gen, Commitment: fmt.Sprintf("%x", root.Commitment()), Path: "/" + x.File}
			result, e := s.FileTreeConvertArrowIPCFileToStream(ctx, ComposeInto{Tree: "new", Path: "/converted.arrows", Create: true}, source, lim)
			must(e)
			last = result.Destination
			if result.Source.Commitment != root.Commitment() || result.Source.Generation != root.Gen || result.Source.Tree != root.Tree || result.Bytes != x.StreamBytes || result.DeclaredRows != x.Rows || result.DeltaMessages != x.Deltas || result.Destination.Size != x.StreamBytes || result.SemanticSchemaSHA == ([32]byte{}) {
				t.Fatal("actual file conversion receipt", x.File, result)
			}
			if x.StreamBytes > 1<<20 && result.Destination.Reused < result.Bytes*9/10 {
				t.Fatal("actual coalesced source reuse below90%", x.File, result.Destination.Reused, result.Bytes)
			}

			if x.Rows == 0 {
				if hashes[result.SemanticSchemaSHA] {
					t.Fatal("distinct rich semantic schema hash")
				}
				hashes[result.SemanticSchemaSHA] = true
			}
			rr, e := s.FileTreeOpenReader(last.Tree, last.Generation)
			must(e)
			o, e := rr.Open("/converted.arrows")
			must(e)
			b := make([]byte, result.Bytes)
			must(repPQreadFull(o, b, 0))
			must(rr.Close())
			if sha(b) != x.StreamSHA {
				t.Fatal("actual native converted stream differs from external", x.File)
			}
			t.Logf("actual native file %s rows=%d stream=%d metadata=%d dicts=%d deltas=%d records=%d reused=%d copied=%d", x.File, result.DeclaredRows, result.Bytes, result.MetadataBytes, result.DictionaryMessages, result.DeltaMessages, result.RecordBatches, last.Reused, last.Copied)
			cases++
		}
	}
	dest := ComposeInto{Tree: last.Tree, Path: "/converted.arrows", Expect: last.Generation}
	for _, x := range small.Controls {
		source := ArrowIPCStreamSource{Tree: root.Tree, Generation: root.Gen, Commitment: fmt.Sprintf("%x", root.Commitment()), Path: "/" + x.File}
		if _, e = s.FileTreeConvertArrowIPCFileToStream(ctx, dest, source, lim); e == nil {
			t.Fatal("owned incompatible file accepted", x.File)
		}
	}
	rr, e := s.FileTreeOpenReader(last.Tree, 0)
	must(e)
	if rr.root.Gen != last.Generation || fmt.Sprintf("%x", rr.root.Commitment()) != last.Commitment {
		t.Fatal("invalid conversion changed target")
	}
	must(rr.Close())
	if cases != 10 {
		t.Fatal("actual file coverage", cases)
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
