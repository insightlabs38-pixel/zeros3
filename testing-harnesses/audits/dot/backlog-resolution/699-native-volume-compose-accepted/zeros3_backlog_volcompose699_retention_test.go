package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogVolumeComposeRetention699(t *testing.T) {
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	raw, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_699_ROOT"), "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt"))
	if e != nil || len(raw) < 2<<20 {
		t.Fatal("actual source", e)
	}
	a, b := raw[:1<<20], raw[1<<20:2<<20]
	g := VolumeGeometry{Block: 4096, Fanout: 64}
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	done := s.beginOp()
	in, e := s.ingestStream(bytes.NewReader(a), true, ingestOptions{size: int64(len(a)), overlapFlush: true})
	if e == nil {
		_, e = s.commitIngested("b", "src", in, "application/octet-stream", nil, putCondition{})
	}
	done()
	if e != nil {
		t.Fatal(e)
	}
	old, e := s.VolumeImport(bytes.NewReader(b), int64(len(b)), g)
	if e != nil {
		t.Fatal(e)
	}
	wr, e := s.VolumeOpenWriter(old.Volume, old.Gen)
	if e != nil {
		t.Fatal(e)
	}
	if n, e := wr.WriteAt(a[:4096], 0); e != nil || n != 4096 {
		t.Fatal(e, n)
	}
	current, e := wr.Commit()
	if e != nil {
		t.Fatal(e)
	}
	if e = wr.Close(); e != nil {
		t.Fatal(e)
	}
	if current.Gen <= old.Gen {
		t.Fatal("source generations")
	}
	va, vb := 0, 1
	n0, n1 := int64(len(a)-321), int64(len(b)-139)
	want := append(bytes.Clone(a[13:13+n0]), b[29:29+n1]...)
	sum := sha256.Sum256(want)
	result, e := s.VolumeCompose(t.Context(), VolumeComposeRequest{Version: 1, Sources: []ComposeSource{{Bucket: "b", Key: "src"}, {Volume: old.Volume, Generation: old.Gen}}, Ranges: []ComposeRange{{Source: &va, Offset: 13, Length: &n0}, {Source: &vb, Offset: 29, Length: &n1}}, SHA256: hex.EncodeToString(sum[:])}, g)
	if e != nil || result.Root == nil || result.Sources[1].Generation != old.Gen || result.Mapped == 0 {
		t.Fatal("exact pinned old source", result, e)
	}
	if e = s.DeleteObject("b", "src"); e != nil {
		t.Fatal(e)
	}
	if e = s.VolumeDelete(old.Volume); e != nil {
		t.Fatal(e)
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	zero := 0
	if _, e = pruneHistoryStore(dir, historyPruneOptions{Bucket: "b", KeepLast: &zero}, true); e != nil {
		t.Fatal(e)
	}
	if _, e = gcCollect(dir, true); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	rd, e := s.VolumeOpenReader(result.Root.Volume, result.Root.Gen)
	if e != nil {
		t.Fatal(e)
	}
	defer rd.Close()
	got := make([]byte, len(want))
	n, e := rd.ReadAt(got, 0)
	if e != nil && e != io.EOF || n != len(want) || !bytes.Equal(got, want) {
		t.Fatal("committed destination does not own shared source content after source deletion", n, e)
	}
	if v, e := s.Verify(true); e != nil || !v.OK() {
		t.Fatal("native recovery after source deletion", e, v.Issues)
	}
	t.Logf("native retained=%d mapped=%d copied=%d exact after old-source deletion, history prune, GC and reopen", len(want), result.Mapped, result.Copied)
}
