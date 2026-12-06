package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

func lr107PressureFence(t *testing.T, early bool) {
	t.Setenv("ZEROS3_JOURNAL_FORMAT", "j2")
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	const bucket = "fence"
	if e = s.CreateBucket(bucket); e != nil {
		t.Fatal(e)
	}
	if e = s.enablePartBatch169(); e != nil {
		t.Fatal(e)
	}
	id, e := s.CreateMultipartUpload(bucket, "part", "text/plain", nil)
	if e != nil {
		t.Fatal(e)
	}
	abortID, e := s.CreateMultipartUpload(bucket, "terminal", "text/plain", nil)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.UploadPart(bucket, "part", id, 1, []byte("authentic source")); e != nil {
		t.Fatal(e)
	}
	source, e := s.ListParts(bucket, "part", id)
	if e != nil || len(source) != 1 {
		t.Fatal(e, len(source))
	}
	makeReq := func(n int) *rootCommitReq {
		part := *source[0]
		part.partNumber = n
		b, e := encodeUploadPartPayload(journalUploadPartPayload{UploadID: id, ETag: part.etag, PartNumber: n, Size: part.size, Chunks: part.chunks, UploadedAt: part.uploadedAt})
		if e != nil {
			t.Fatal(e)
		}
		return &rootCommitReq{part169: &partCommit169{bucket: bucket, key: "part", upload: id, part: &part, payload: b}}
	}
	first, following, last := makeReq(2), makeReq(3), makeReq(4)
	live, gate, done := make(chan struct{}), make(chan struct{}), make(chan struct{})
	terminal := &rootCommitReq{serial: func() error {
		close(live)
		<-gate
		return s.abortMultipartUpload(bucket, "terminal", abortID)
	}}
	go func() { defer close(done); s.submitRootCommits([]*rootCommitReq{first, following, terminal, last}) }()
	var signal sync.Once
	drain := func() { signal.Do(func() { close(gate) }); <-done }
	defer drain()
	select {
	case <-live:
	case <-time.After(3 * time.Second):
		t.Fatal("serial fence never entered")
	}
	selectedReady := false
	select {
	case <-following.done:
		selectedReady = true
	default:
	}
	if selectedReady != early {
		t.Fatal("follower close at fence", selectedReady, "want", early)
	}
	// Journal and namespace are already ready; the serial fence has not
	// started any write. The two earlier parts must already be durable.
	parts, e := s.ListParts(bucket, "part", id)
	if e != nil || len(parts) != 3 {
		t.Fatal(e, len(parts))
	}
	if _, e = s.ListParts(bucket, "terminal", abortID); e != nil {
		t.Fatal(e)
	}
	b, e := os.ReadFile(filepath.Join(dir, "journal", "visibility.log"))
	if e != nil {
		t.Fatal(e)
	}
	_, p, e := journalGroupHeader(bytes.NewReader(b))
	if e != nil {
		t.Fatal(e)
	}
	count := 0
	for p.end < int64(len(b)) {
		n, rows, ok := journalGroupGeometry(b[p.end:], p)
		if !ok {
			t.Fatal("group structure")
		}
		p, ok = journalCheckGroup(b[p.end:p.end+int64(n)], p, rows)
		if !ok {
			t.Fatal("group proof")
		}
		count = rows
	}
	if count != 2 {
		t.Fatal("expected last authenticated group to contain both parts", count)
	}
	drain()
	for _, r := range []*rootCommitReq{first, following, terminal, last} {
		if r.err != nil {
			t.Fatal(r.err)
		}
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	read, e := OpenStoreShared(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer read.Close()
	if rows, e := read.ListParts(bucket, "part", id); e != nil || len(rows) != 4 {
		t.Fatal(e, len(rows))
	}
	if _, e = read.ListParts(bucket, "terminal", abortID); !errors.Is(e, errNoSuchUpload) {
		t.Fatal(e)
	}
	fmt.Printf("LR107FENCE authenticated-before-ack=%t queued-follower-ready=%t replay-parts=4 terminal-replayed=true\n", !early, selectedReady)
}
func TestLR107FenceAfterApply(t *testing.T) { lr107PressureFence(t, false) }
