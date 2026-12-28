package main

import (
	"archive/tar"
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math/rand"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
)

type measuredArchive2613 struct {
	r        io.ReaderAt
	calls, b int64
}

func (m *measuredArchive2613) ReadAt(p []byte, off int64) (int, error) {
	n, e := m.r.ReadAt(p, off)
	m.calls++
	m.b += int64(n)
	return n, e
}

func TestBacklogNativeArchiveForward2613(t *testing.T) {
	for _, binary := range []bool{false, true} {
		label := "gzip-source"
		if binary {
			label = "raw-ELF"
		}
		t.Run(label, func(t *testing.T) { nativeArchiveForward2613(t, binary) })
	}
}
func nativeArchiveForward2613(t *testing.T, binary bool) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	// Real source bytes, deterministic ordering, retaining a manifest of source names/hashes.
	bankCount := 160
	if binary {
		bankCount = 192
	}
	const bankSize = 384 << 10
	var raw []byte
	sourceHash := sha256.New()
	files := 0
	dirs := []string{"src"}
	if binary {
		dirs = []string{"bin", "pkg/tool"}
	}
	for _, sub := range dirs {
		e := filepath.WalkDir(filepath.Join(runtime.GOROOT(), sub), func(p string, d fs.DirEntry, e error) error {
			if e != nil {
				return e
			}
			if len(raw) >= bankCount*bankSize {
				return fs.SkipAll
			}
			if d.IsDir() || !d.Type().IsRegular() {
				return nil
			}
			b, e := os.ReadFile(p)
			if e != nil {
				return e
			}
			if binary && (len(b) < 4 || !bytes.Equal(b[:4], []byte{0x7f, 69, 76, 70})) {
				return nil
			}
			rel, e := filepath.Rel(runtime.GOROOT(), p)
			if e != nil {
				return e
			}
			fmt.Fprintf(sourceHash, "%s %x\n", rel, sha256.Sum256(b))
			files++
			raw = append(raw, b...)
			return nil
		})
		must(e)
	}
	if len(raw) < bankCount*bankSize {
		t.Fatal("insufficient genuine source", len(raw))
	}
	raw = raw[:bankCount*bankSize]
	t.Logf("actual Go corpus files=%d corpus sha=%x source inventory=%x bytes=%d", files, sha256.Sum256(raw), sourceHash.Sum(nil), len(raw))
	dir := t.TempDir()
	s, e := OpenStore(filepath.Join(dir, "source"))
	must(e)
	defer s.Close()
	must(s.CreateBucket("bank"))
	must(s.CreateBucket("restore"))
	for i := 0; i < bankCount; i++ {
		_, e = s.PutObject("bank", fmt.Sprintf("part-%04d", i), raw[i*bankSize:(i+1)*bankSize], "", nil)
		must(e)
	}
	snapshot := func(bucket string) string {
		ss, e := s.createSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: bucket}, s.publishSnapshotData)
		must(e)
		return ss.SnapshotID
	}
	baseID := snapshot("bank")
	codec := uint8(archGzip)
	if binary {
		codec = archRaw
	}
	write := func(path, id string, base *Store) {
		f, e := os.Create(path)
		must(e)
		st, e := writeArchive(s, base, []archiveRoot{{Kind: "snapshot", ID: id}}, f, archiveOptions{codec: codec, workers: 2})
		must(e)
		must(f.Close())
		fi, e := os.Stat(path)
		must(e)
		t.Logf("actual archive %s records=%d external=%d bytes=%d", filepath.Base(path), st.Records, st.External, fi.Size())
	}
	basePath := filepath.Join(dir, "base.tar")
	write(basePath, baseID, nil)
	base, e := openBundles([]string{basePath}, false)
	must(e)
	a := base.bundles.archives[0]
	byBlock := map[int][]int{}
	for i := 0; i < bankCount; i++ {
		f, e := base.SnapshotOpenFile(baseID, fmt.Sprintf("part-%04d", i))
		must(e)
		if f.sm.chunkCount() == 0 {
			t.Fatal("empty bank")
		}
		sum := f.sm.sum(0)
		k, ok := a.find(&sum)
		if !ok {
			t.Fatal("body missing")
		}
		block := a.blockOf(k)
		byBlock[block] = append(byBlock[block], i)
	}
	if len(byBlock) <= archiveCacheBlocks {
		t.Fatal("insufficient physical fragmentation control", len(byBlock))
	}
	var blocks []int
	for b := range byBlock {
		blocks = append(blocks, b)
	}
	slices.Sort(blocks)
	var concentrated, fragmented []int
	for _, b := range blocks {
		concentrated = append(concentrated, byBlock[b]...)
	}
	for j := 0; len(fragmented) < bankCount; j++ {
		for _, b := range blocks {
			if j < len(byBlock[b]) {
				fragmented = append(fragmented, byBlock[b][j])
			}
		}
	}
	shuffled := slices.Clone(concentrated)
	rand.New(rand.NewSource(12613)).Shuffle(len(shuffled), func(i, j int) { shuffled[i], shuffled[j] = shuffled[j], shuffled[i] })
	cases := []struct {
		name  string
		order []int
	}{{"concentrated", concentrated}, {"fragmented", fragmented}, {"random", shuffled}, {"repeat-local", append(slices.Clone(concentrated[:24]), concentrated[:24]...)}, {"short", concentrated[:2]}}
	expected := map[string][32]byte{}
	for _, c := range cases {
		req := ComposeRequest{Version: 2, Bucket: "restore", Key: c.name + "/body", CutAtRanges: true}
		h := sha256.New()
		for rep := 0; rep < 2; rep++ {
			for _, i := range c.order {
				req.Sources = append(req.Sources, ComposeSource{Bucket: "bank", Key: fmt.Sprintf("part-%04d", i)})
				h.Write(raw[i*bankSize : (i+1)*bankSize])
			}
		}
		var digest [32]byte
		copy(digest[:], h.Sum(nil))
		expected[c.name] = digest
		req.SHA256 = fmt.Sprintf("%x", digest)
		cr, e := s.Compose(t.Context(), req)
		must(e)
		if cr.Reused != int64(2*len(c.order)*bankSize) {
			t.Fatal("fixture did not preserve native chunks", cr.Reused, len(c.order)*bankSize)
		}
	}
	deltaID := snapshot("restore")
	deltaPath := filepath.Join(dir, "thin.tar")
	write(deltaPath, deltaID, base)
	must(closeBundles(base))
	// Archives must remain sufficient after original owned scratch source is closed and removed.
	must(s.Close())
	must(os.RemoveAll(filepath.Join(dir, "source")))
	for _, c := range cases {
		v, e := openBundles([]string{deltaPath, basePath}, false)
		must(e)
		f, e := v.SnapshotOpenFile(deltaID, c.name+"/body")
		must(e)
		stock, forward, eligible := f.archiveForwardCosts()
		var counters []*measuredArchive2613
		for _, a := range v.bundles.archives {
			m := &measuredArchive2613{r: a.f}
			a.f = m
			counters = append(counters, m)
		}
		start := time.Now()
		h := sha256.New()
		var n int64
		var maxWrite int
		used, e := f.tryArchiveForward(func(p []byte, off int64) error {
			if off != n {
				return fmt.Errorf("nonsequential output")
			}
			n += int64(len(p))
			maxWrite = max(maxWrite, len(p))
			_, e := h.Write(p)
			return e
		})
		must(e)
		expectedUsed := c.name == "fragmented" || c.name == "random"
		if used != expectedUsed {
			t.Fatalf("unexpected native path %s used=%v eligible=%v modeled=%d/%d", c.name, used, eligible, stock, forward)
		}
		if !used {
			n, e = io.CopyBuffer(h, io.NewSectionReader(f, 0, f.Size), make([]byte, 4<<20))
			must(e)
		}
		digest := expected[c.name]
		if n != f.Size || !bytes.Equal(digest[:], h.Sum(nil)) {
			t.Fatal("output", c.name, n, f.Size)
		}
		var calls, requested int64
		for _, m := range counters {
			calls += m.calls
			requested += m.b
		}
		t.Logf("actual native case=%s binary=%v used=%v window=%d bytes=%d sha=%x member calls=%d requested=%d modeled=%d/%d wall=%s", c.name, binary, used, maxWrite, n, digest, calls, requested, stock, forward, time.Since(start))
		if c.name == "fragmented" {
			v.bundles.forwardBusy.Store(true)
			used, e = f.tryArchiveForward(func([]byte, int64) error { t.Fatal("busy fallback emitted"); return nil })
			must(e)
			v.bundles.forwardBusy.Store(false)
			if used {
				t.Fatal("busy fallback selected")
			}
			sentinel := errors.New("fixture writer stopped")
			count := 0
			used, e = f.tryArchiveForward(func([]byte, int64) error { count++; return sentinel })
			if !used || !errors.Is(e, sentinel) || count != 1 || v.bundles.forwardBusy.Load() {
				t.Fatal("writer failure/lease", used, e, count)
			}
		}
		must(closeBundles(v))
	}
	// Public ordinary archive extraction path, actual staged local directory.
	v, e := openBundles([]string{deltaPath, basePath}, false)
	must(e)
	dest := filepath.Join(dir, "extracted")
	result, e := v.SnapshotExport(deltaID, dest, SnapshotExportOptions{Prefix: "fragmented"})
	must(e)
	if result.Files != 1 {
		t.Fatal(result)
	}
	fd, e := os.Open(filepath.Join(dest, "body"))
	must(e)
	h := sha256.New()
	n, e := io.Copy(h, fd)
	must(e)
	must(fd.Close())
	digest := expected["fragmented"]
	if n != int64(2*bankCount*bankSize) || !bytes.Equal(digest[:], h.Sum(nil)) {
		t.Fatal("native staged file")
	}
	must(os.RemoveAll(dest))
	must(closeBundles(v))
	// Public tar path streams into a genuine independent archive/tar parser.
	v, e = openBundles([]string{deltaPath, basePath}, false)
	must(e)
	pr, pw := io.Pipe()
	done := make(chan error, 1)
	go func() {
		_, e := v.SnapshotTar(deltaID, SnapshotExportOptions{Prefix: "random"}, pw, nil)
		pw.CloseWithError(e)
		done <- e
	}()
	tr := tar.NewReader(pr)
	seenTar := false
	for {
		header, e := tr.Next()
		if e == io.EOF {
			break
		}
		if e != nil {
			pr.CloseWithError(e)
			t.Fatal(e)
		}
		if header.Name == "body" {
			h := sha256.New()
			n, e := io.Copy(h, tr)
			must(e)
			digest := expected["random"]
			if n != int64(2*bankCount*bankSize) || !bytes.Equal(digest[:], h.Sum(nil)) {
				t.Fatal("native tar")
			}
			seenTar = true
		}
	}
	must(pr.Close())
	must(<-done)
	if !seenTar {
		t.Fatal("missing tar body")
	}
	must(closeBundles(v))
	t.Logf("ordinary native archive extraction and streaming tar exact, original source removed, binary=%v", binary)
}
