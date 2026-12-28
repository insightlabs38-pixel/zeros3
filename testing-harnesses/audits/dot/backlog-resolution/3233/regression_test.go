package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestBacklogNativeArrowIPCSelection3233(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	sha := func(b []byte) string { return fmt.Sprintf("%x", sha256.Sum256(b)) }
	var xs []struct {
		SourceGroup  string `json:"source_group"`
		Source, File string
		SourceSHA    string `json:"source_sha"`
		WireSHA      string `json:"wire_sha"`
		WireBytes    int64  `json:"wire_bytes"`
		Rows         int64
		Selected     []int
		Case         int
		AllMessages  int `json:"all_dictionary_history_messages"`
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/3232/out/result.json")
	must(e)
	must(json.Unmarshal(b, &xs))
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	root, e := s.FileTreeCreate()
	must(e)
	w, e := s.FileTreeOpen(root.Tree, root.Gen)
	must(e)
	seen := map[string]bool{}
	for _, x := range xs {
		if seen[x.Source] {
			continue
		}
		seen[x.Source] = true
		b, e := os.ReadFile(filepath.Join("/workspace/scratch/59970b1bf780", "zs-ipc"+x.SourceGroup, x.Source))
		must(e)
		if sha(b) != x.SourceSHA {
			t.Fatal("actual source")
		}
		h, e := w.OpenFile("/"+x.Source, os.O_CREATE|os.O_WRONLY, 0600)
		must(e)
		_, e = h.WriteAt(b, 0)
		must(e)
		must(h.Close())
	}
	root, e = w.Commit()
	must(e)
	must(w.Close())
	ctx := context.Background()
	lim := ArrowIPCStreamComposeLimits{MaxSourceBytes: 64 << 20, MaxResultBytes: 64 << 20, MaxMetadataBytes: 64 << 20, MaxRows: 1000000, MaxDictionaryValues: 1000000, MaxSources: 1, MaxMessages: 100000, MaxSchemaFields: 10000}
	pin := func(x string) ArrowIPCStreamSource {
		return ArrowIPCStreamSource{Tree: root.Tree, Path: "/" + x, Generation: root.Gen, Commitment: fmt.Sprintf("%x", root.Commitment())}
	}
	var rows, bytes, reused, copied int64
	var last ComposeResult
	for _, x := range xs {
		res, e := s.FileTreeSelectArrowIPCRecordBatches(ctx, ComposeInto{Tree: "new", Path: "/selection.arrows", Create: true}, pin(x.Source), x.Selected, lim)
		must(e)
		last = res.Destination
		if res.Source.Commitment != root.Commitment() || res.SelectedRows != x.Rows || res.Bytes != x.WireBytes || res.SelectedDictionaryMessages != x.AllMessages-len(x.Selected) || !slices.Equal(res.SelectedBatches, x.Selected) {
			t.Fatal("actual native sparse selection receipt", x.Source, x.Case, res, x)
		}
		r, e := s.FileTreeOpenReader(last.Tree, last.Generation)
		must(e)
		f, e := r.Open("/selection.arrows")
		must(e)
		b := make([]byte, res.Bytes)
		must(repPQreadFull(f, b, 0))
		must(r.Close())
		if sha(b) != x.WireSHA {
			t.Fatal("actual sparse Arrow bytes differ", x.Source, x.Case)
		}
		rows += res.SelectedRows
		bytes += res.Bytes
		reused += last.Reused
		copied += last.Copied
	}
	if len(xs) != 34 || rows != 66450 || bytes != 2453616 {
		t.Fatal("actual sparse coverage", len(xs), rows, bytes)
	}
	dest := ComposeInto{Tree: last.Tree, Path: "/selection.arrows", Expect: last.Generation}
	for _, bad := range [][]int{{-1}, {0, 0}, {1, 0}, {999999}} {
		if _, e := s.FileTreeSelectArrowIPCRecordBatches(ctx, dest, pin(xs[0].Source), bad, lim); e == nil {
			t.Fatal("invalid selection")
		}
	}
	low := lim
	low.MaxRows = 0
	if _, e = s.FileTreeSelectArrowIPCRecordBatches(ctx, dest, pin(xs[0].Source), []int{0}, low); e == nil {
		t.Fatal("selected rows budget")
	}
	r, e := s.FileTreeOpenReader(last.Tree, 0)
	must(e)
	if r.root.Gen != last.Generation {
		t.Fatal("invalid selection changed target")
	}
	must(r.Close())
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	t.Logf("actual sparse IPC cases=%d rows=%d bytes=%d reused=%d copied=%d, coalesced adjacent spans", len(xs), rows, bytes, reused, copied)
}
