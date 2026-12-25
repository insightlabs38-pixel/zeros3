package main

import (
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"testing"
)

func TestBacklogObjectTreeLifecycle729Paged(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if e = s.CreateBucket("src"); e != nil {
		t.Fatal(e)
	}
	const size int64 = 129 << 20
	h := sha256.New()
	release := s.beginOp()
	ing, e := s.ingestStream(io.TeeReader(io.LimitReader(zeroReader{}, size), h), true, ingestOptions{size: size, overlapFlush: true})
	if e == nil {
		_, e = s.commitIngested("src", "paged", ing, "application/octet-stream", nil, putCondition{})
	}
	release()
	if e != nil {
		t.Fatal(e)
	}
	_, sm, e := s.headServed("src", "paged")
	if e != nil {
		t.Fatal(e)
	}
	if sm.list == nil {
		t.Fatal("no actual paged root", sm.chunkCount())
	}
	want := fmt.Sprintf("%x", h.Sum(nil))
	res, e := s.FileTreeImportObjects(context.Background(), FileTreeObjectImportRequest{Version: 1, Entries: []FileTreeObjectImportEntry{{Path: "paged", Source: ComposeSource{Bucket: "src", Key: "paged"}, SHA256: want}}})
	if e != nil || res.Root == nil || res.Mapped != 0 || res.Copied != size {
		t.Fatal(res, e)
	}
	tree729Read(t, s, res.Root, []tree729Input{{"paged", want, size}})
	if v, e := s.Verify(true); e != nil || !v.OK() {
		t.Fatal(v, e)
	}
	t.Logf("real paged list rows=%d tail=%d streamed=%d SHA=%s", sm.list.rows, sm.chunkCount(), res.Copied, want)
}
