package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"slices"
	"testing"
)

func TestBacklogNativeWorkingRootMembership1810(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	dir := t.TempDir()
	s, e := OpenStore(dir)
	ok(e)
	defer func() { s.Close() }()
	ok(s.CreateBucket("fixture"))
	src, e := os.ReadFile("/tmp/zs-base207/zeros3.go")
	ok(e)
	data := src[65536 : 65536+4096]
	_, e = s.PutObject("fixture", "body", data, "", nil)
	ok(e)
	obj, got, e := s.GetObject("fixture", "body")
	ok(e)
	if !bytes.Equal(got, data) {
		t.Fatal("source bytes")
	}
	m, e := s.readVerifiedManifest(obj.manifestUUID, obj.manifestSHA256)
	ok(e)
	sum := sha256.Sum256(data)
	h := hex.EncodeToString(sum[:])
	if len(m.Chunks) != 1 || m.Chunks[0].SHA256 != h {
		t.Fatal("unexpected chunk fixture", m.Chunks)
	}
	q := []string{h}
	own := rootRef{"current", "fixture/body"}
	check := func(label string, want int, other bool) {
		n, b, e := s.queryChunkRootMembership(own, q)
		ok(e)
		if len(n) != 1 || len(b) != 1 || n[0] != want || b[0] != other {
			t.Fatal(label, n, b, want, other)
		}
		t.Logf("%s stock count=%v other=%v", label, n, b)
	}
	check("object-only", 1, false)
	tree, e := s.FileTreeCreate()
	ok(e)
	tw, e := s.FileTreeOpen(tree.Tree, tree.Gen)
	ok(e)
	defer tw.Close()
	f, e := tw.OpenFile("body", os.O_CREATE|os.O_RDWR, 0644)
	ok(e)
	_, e = f.MapChunks([]FileTreePiece{{SHA256: h, Length: int64(len(data))}}, 0)
	ok(e)
	_, e = f.MapChunks([]FileTreePiece{{SHA256: h, Length: int64(len(data))}}, int64(len(data)))
	ok(e)
	cap := s.captureVolumes(nil)
	if !slices.ContainsFunc(cap.blocks, func(x chunkSum) bool { return x.sum == sum }) {
		t.Fatal("expected actual pending mapped native chunk")
	}
	check("after-native-tree-map-before-commit", 2, true)
	v, e := s.Verify(true)
	ok(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	// The registered native working root must not be confused with a committed tree.
	// A diagnostic correction can count it with the exact existing id/uncommitted name.
	count := 0
	at := 0
	for _, sp := range cap.spans {
		if slices.ContainsFunc(cap.blocks[at:sp.end], func(x chunkSum) bool { return x.sum == sum }) {
			count++
			t.Logf("actual pending root id=%s tree=%v spans=%d", sp.id, sp.tree, sp.end-at)
		}
		at = sp.end
	}
	if count != 1 {
		t.Fatal("native pending root count", count)
	}
	ok(f.Close())
	tree, e = tw.Commit()
	ok(e)
	ok(tw.Close())
	check("after-tree-commit", 2, true)
	// Native buffered VolumeWriter flush, the same stage routine invoked by WriteAt
	// when volStageBytes is reached. Not the separate session log Flush API.
	r, e := s.VolumeCreate(1<<20, VolumeGeometry{Block: 4096, Fanout: 64})
	ok(e)
	w, e := s.VolumeOpenWriter(r.Volume, r.Gen)
	ok(e)
	defer w.Close()
	_, e = w.WriteAt(data, 0)
	ok(e)
	w.mu.Lock()
	e = w.flush()
	w.mu.Unlock()
	ok(e)
	cap = s.captureVolumes(nil)
	if !slices.ContainsFunc(cap.blocks, func(x chunkSum) bool { return x.sum == sum }) {
		t.Fatal("expected actual flushed native volume block")
	}
	check("after-native-volume-stage-before-commit", 3, true)
	v, e = s.Verify(true)
	ok(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	r, e = w.Commit()
	ok(e)
	ok(w.Close())
	check("after-volume-commit", 3, true)
	s.Close()
	s, e = OpenStore(dir)
	ok(e)
	check("after-reopen", 3, true)
	v, e = s.Verify(true)
	ok(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
