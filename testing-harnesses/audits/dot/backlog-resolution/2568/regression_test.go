package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"hash"
	"io"
	"os"
	"path/filepath"
	"testing"
)

type n5Sink2568 struct {
	h           hash.Hash
	n           int64
	max, writes int
	cancel      context.CancelFunc
}

func (w *n5Sink2568) Write(b []byte) (int, error) {
	n, e := w.h.Write(b)
	w.n += int64(n)
	w.max = max(w.max, n)
	w.writes++
	if w.cancel != nil {
		w.cancel()
	}
	return n, e
}

type n5Short2568 struct{}

func (n5Short2568) Write(p []byte) (int, error) { return len(p) - 1, nil }
func TestBacklogNativeN5Stream2568(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	type file struct {
		SHA   string
		Bytes int64
	}
	var fixture struct {
		Path, LogicalSHA string
		Shape, Chunk     []int64
		Logical          int64
		Files            map[string]file
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/2565/fixtures.json")
	must(e)
	must(json.Unmarshal(b, &fixture))
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	r, e := s.FileTreeCreate()
	must(e)
	w, e := s.FileTreeOpen(r.Tree, r.Gen)
	must(e)
	put := func(src, dst string, files map[string]file) {
		for path, expected := range files {
			b, e := os.ReadFile(filepath.Join(src, path))
			must(e)
			if int64(len(b)) != expected.Bytes || fmt.Sprintf("%x", sha256.Sum256(b)) != expected.SHA {
				t.Fatal("source pin", path)
			}
			name := dst + "/" + path
			must(w.MkdirAll(filepath.Dir(name), 0700))
			f, e := w.OpenFile(name, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0600)
			must(e)
			n, e := f.WriteAt(b, 0)
			must(e)
			if n != len(b) {
				t.Fatal("source write")
			}
			must(f.Close())
		}
	}
	put(fixture.Path, "/large", fixture.Files)
	var rows []struct {
		Name, Path string
		Files      map[string]file
	}
	b, e = os.ReadFile("/tmp/zs-resume/studies/2564/fixtures.json")
	must(e)
	must(json.Unmarshal(b, &rows))
	for _, row := range rows {
		if row.Name == "large-raw" {
			put(row.Path, "/raw", row.Files)
		}
	}
	r, e = w.Commit()
	must(e)
	must(w.Close())
	s.sealSegments()
	if _, _, e = s.N5Read(context.Background(), r.Tree, r.Gen, "/large", "", false); e == nil {
		t.Fatal("buffer cap unexpectedly removed")
	}
	sink := &n5Sink2568{h: sha256.New()}
	st, e := s.N5ReadTo(context.Background(), r.Tree, r.Gen, "/large", "", false, sink)
	must(e)
	if sink.n != fixture.Logical || st.Bytes != fixture.Logical || fmt.Sprintf("%x", sink.h.Sum(nil)) != fixture.LogicalSHA || sink.max > 4<<20 || st.SourceFiles != 3 || st.MissingBlocks != 511 {
		t.Fatal("large exact streaming", st, sink.n, sink.max, sink.writes)
	}
	t.Logf("actual sparse producer %d logical bytes written=%d max=%d writes=%d selected source bytes=%d files=%d missing=%d", fixture.Logical, sink.n, sink.max, sink.writes, st.SourceBytes, st.SourceFiles, st.MissingBlocks)
	ctx, cancel := context.WithCancel(context.Background())
	sink = &n5Sink2568{h: sha256.New(), cancel: cancel}
	if _, e = s.N5ReadTo(ctx, r.Tree, r.Gen, "/large", "", false, sink); e == nil || sink.writes != 1 {
		t.Fatal("cancellation", e, sink.writes)
	}
	if _, e = s.N5ReadTo(context.Background(), r.Tree, r.Gen, "/raw", "", false, n5Short2568{}); e != io.ErrShortWrite {
		t.Fatal("short writer", e)
	}
	for _, q := range []string{"", "1:128:3,2:25:2,0:53:4", "0:0,:,:,", "64:65,12:13,26:27"} {
		if q == "0:0,:,:," {
			if _, e = s.N5ReadTo(context.Background(), r.Tree, r.Gen, "/raw", q, true, io.Discard); e == nil {
				t.Fatal("bad selection")
			}
			continue
		}
		original, _, e := s.N5Read(context.Background(), r.Tree, r.Gen, "/raw", q, true)
		must(e)
		var dst bytes.Buffer
		_, e = s.N5ReadTo(context.Background(), r.Tree, r.Gen, "/raw", q, true, &dst)
		must(e)
		if !bytes.Equal(original, dst.Bytes()) {
			t.Fatal("NPY streamed equality", q)
		}
	}
	dst := filepath.Join(t.TempDir(), "array.npy")
	must(os.WriteFile(dst, []byte("prior"), 0600))
	if _, e = s.arrayN5WriteFile(context.Background(), r.Tree, r.Gen, "/raw", "999:1000", true, dst); e == nil {
		t.Fatal("bad atomic query")
	}
	b, e = os.ReadFile(dst)
	must(e)
	if string(b) != "prior" {
		t.Fatal("prior file changed")
	}
	st, e = s.arrayN5WriteFile(context.Background(), r.Tree, r.Gen, "/raw", "1:128:3,2:25:2,0:53:4", true, dst)
	must(e)
	b, e = os.ReadFile(dst)
	must(e)
	expected, _, e := s.N5Read(context.Background(), r.Tree, r.Gen, "/raw", "1:128:3,2:25:2,0:53:4", true)
	must(e)
	if !bytes.Equal(b, expected) || st.Bytes != int64(43*12*14*2) {
		t.Fatal("atomic NPY", st)
	}
	fi, e := os.Stat(dst)
	must(e)
	if fi.Mode().Perm() != 0600 {
		t.Fatal("output mode")
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
