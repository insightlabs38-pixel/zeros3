package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"hash"
	"os"
	"path/filepath"
	"testing"
)

type streamHash2555 struct {
	h           hash.Hash
	n           int64
	max, writes int
	cancel      context.CancelFunc
}

func (w *streamHash2555) Write(b []byte) (int, error) {
	n, e := w.h.Write(b)
	w.n += int64(n)
	w.max = max(w.max, n)
	w.writes++
	if w.cancel != nil {
		w.cancel()
	}
	return n, e
}
func TestBacklogNativeB2NDStreaming2555(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var large struct {
		Path, SHA, LogicalSHA string
		Shape                 []int64
		Logical, FileBytes    int64
		Virtual, Physical     int
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/2555/large.json")
	must(e)
	must(json.Unmarshal(b, &large))
	if large.Logical <= arrayMaxRead || large.Physical != 0 || large.Virtual == 0 {
		t.Fatal("actual huge producer geometry")
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	root, e := s.FileTreeCreate()
	must(e)
	put := func(w *FileTree, path string, raw []byte) {
		f, e := w.OpenFile(path, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0600)
		must(e)
		n, e := f.WriteAt(raw, 0)
		must(e)
		if n != len(raw) {
			t.Fatal("native source write")
		}
		must(f.Close())
	}
	raw, e := os.ReadFile(large.Path)
	must(e)
	if int64(len(raw)) != large.FileBytes || fmt.Sprintf("%x", sha256.Sum256(raw)) != large.SHA {
		t.Fatal("source pin")
	}
	w, e := s.FileTreeOpen(root.Tree, root.Gen)
	must(e)
	put(w, "/huge.b2nd", raw)
	root, e = w.Commit()
	must(e)
	must(w.Close())
	info, e := s.B2NDInspect(root.Tree, root.Gen, "/huge.b2nd")
	must(e)
	if info.MetadataBytes > large.FileBytes || info.LogicalChunks != large.Virtual {
		t.Fatal("metadata geometry", info)
	}
	if _, _, e = s.B2NDRead(rootContext2555(), root.Tree, root.Gen, "/huge.b2nd", "", false); e == nil {
		t.Fatal("existing buffered resource limit unexpectedly removed")
	}
	sink := &streamHash2555{h: sha256.New()}
	st, e := s.B2NDReadTo(context.Background(), root.Tree, root.Gen, "/huge.b2nd", "", false, sink)
	must(e)
	if sink.n != large.Logical || st.Bytes != large.Logical || fmt.Sprintf("%x", sink.h.Sum(nil)) != large.LogicalSHA || sink.max > 4<<20 || st.SourceBytes > large.FileBytes {
		t.Fatal("exact bounded native >2GiB output", st, sink.n, sink.max)
	}
	t.Logf("actual virtual producer file=%d logical=%d streamed=%d calls=%d maxWrite=%d selectedSource=%d sha=%s", large.FileBytes, large.Logical, sink.n, sink.writes, sink.max, st.SourceBytes, large.LogicalSHA)
	ctx, cancel := context.WithCancel(context.Background())
	cut := &streamHash2555{h: sha256.New(), cancel: cancel}
	partial, e := s.B2NDReadTo(ctx, root.Tree, root.Gen, "/huge.b2nd", "", false, cut)
	if e == nil || cut.writes != 1 || partial.Bytes != cut.n || cut.n > 4<<20 {
		t.Fatal("actual cancellation boundary", e, partial, cut.n)
	}
	// Actual nonzero contiguous weather and sparse weather data in same tree.
	var fixture struct {
		Rows []struct {
			Name, Mode, Path string
			Stage            int
			Files            map[string]struct {
				SHA   string
				Bytes int64
			}
		}
	}
	b, e = os.ReadFile("/tmp/zs-resume/studies/2539/fixtures.json")
	must(e)
	must(json.Unmarshal(b, &fixture))
	w, e = s.FileTreeOpen(root.Tree, root.Gen)
	must(e)
	must(w.MkdirAll("/sparse", 0755))
	for _, r := range fixture.Rows {
		if r.Name != "air" || r.Stage != 1 {
			continue
		}
		for name, f := range r.Files {
			src, dest := r.Path, "/real.b2nd"
			if r.Mode == "sparse" {
				src = filepath.Join(src, name)
				dest = "/sparse/" + name
			}
			x, e := os.ReadFile(src)
			must(e)
			if int64(len(x)) != f.Bytes || fmt.Sprintf("%x", sha256.Sum256(x)) != f.SHA {
				t.Fatal("source fixture identity")
			}
			put(w, dest, x)
		}
	}
	root, e = w.Commit()
	must(e)
	must(w.Close())
	s.sealSegments()
	outDir := "/workspace/scratch/59970b1bf780/zs-b2nd2555-out"
	must(os.MkdirAll(outDir, 0700))
	run, e := os.MkdirTemp(outDir, "native-")
	must(e)
	type result struct {
		Path, SHA, Dtype string
		Shape            []int64
	}
	var results []result
	for _, path := range []string{"/real.b2nd", "/sparse"} {
		for i, region := range []string{"", "1:50:3,2:23:2,1:50:2"} {
			raw, st, e := s.B2NDRead(context.Background(), root.Tree, root.Gen, path, region, false)
			must(e)
			dst := filepath.Join(run, fmt.Sprintf("%s-%d.npy", filepath.Base(path), i))
			must(os.WriteFile(dst, []byte("prior destination"), 0600))
			if _, e = s.arrayB2NDWriteFile(context.Background(), root.Tree, root.Gen, path, "999999:1000000", true, dst); e == nil {
				t.Fatal("invalid write accepted")
			}
			old, e := os.ReadFile(dst)
			must(e)
			if !bytes.Equal(old, []byte("prior destination")) {
				t.Fatal("failed atomic write changed prior file")
			}
			outStats, e := s.arrayB2NDWriteFile(context.Background(), root.Tree, root.Gen, path, region, true, dst)
			must(e)
			if outStats.Bytes != int64(len(raw)) || outStats.Info.Commitment != st.Info.Commitment {
				t.Fatal("streaming receipt", outStats, st)
			}
			fi, e := os.Stat(dst)
			must(e)
			if fi.Mode().Perm() != 0600 {
				t.Fatal("atomic output mode changed")
			}
			results = append(results, result{dst, fmt.Sprintf("%x", sha256.Sum256(raw)), st.Info.DType, st.Shape})
		}
	}
	b, e = json.MarshalIndent(results, "", "  ")
	must(e)
	must(os.WriteFile(filepath.Join(run, "external.json"), b, 0600))
	t.Logf("actual streamed native NPY run %s", run)
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
func rootContext2555() context.Context { return context.Background() }
