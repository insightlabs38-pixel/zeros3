package main

import (
	"bytes"
	"crypto/sha256"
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

type measuredArchive2609 struct {
	r        io.ReaderAt
	calls, b int64
}

func (m *measuredArchive2609) ReadAt(p []byte, off int64) (int, error) {
	n, e := m.r.ReadAt(p, off)
	m.calls++
	m.b += int64(n)
	return n, e
}

type scatterRecord2609 struct {
	a                  *archiveFile
	block, index       int
	start, length, src int
	sum                [32]byte
}

func scatterArchive2609(s *Store, f *SnapshotFile, w io.Writer, window int) (int64, int, error) {
	if f.sm.list != nil || f.sm.base != 0 {
		return 0, 0, fmt.Errorf("reference needs flat verified manifest")
	}
	var written int64
	maxBlock := 0
	for off := int64(0); off < f.Size; {
		n := int(min(int64(window), f.Size-off))
		buf := make([]byte, n)
		var want []scatterRecord2609
		for i := f.sm.locate(off); i < f.sm.chunkCount() && f.sm.start(i) < off+int64(n); i++ {
			sum := f.sm.sum(i)
			start := f.sm.start(i)
			end := f.sm.ends[i]
			lo, hi := max(start, off), min(end, off+int64(n))
			if lo == hi {
				continue
			}
			var a *archiveFile
			var idx int
			for _, ar := range s.bundles.archives {
				if k, ok := ar.find(&sum); ok {
					a, idx = ar, k
					break
				}
			}
			if a == nil {
				return written, maxBlock, fmt.Errorf("no local archive record")
			}
			if int64(a.recLen(idx)) != end-start {
				return written, maxBlock, fmt.Errorf("record extent")
			}
			want = append(want, scatterRecord2609{a, a.blockOf(idx), idx, int(lo - off), int(hi - lo), int(lo - start), sum})
		}
		slices.SortFunc(want, func(a, b scatterRecord2609) int {
			if a.a.name < b.a.name {
				return -1
			}
			if a.a.name > b.a.name {
				return 1
			}
			return a.block - b.block
		})
		copied := 0
		for k := 0; k < len(want); {
			a, block := want[k].a, want[k].block
			body, offsets, e := a.decode(block)
			if e != nil {
				return written, maxBlock, e
			}
			maxBlock = max(maxBlock, len(body))
			for k < len(want) && want[k].a == a && want[k].block == block {
				r := want[k]
				j := r.index - int(a.blocks[block].first)
				data := body[offsets[j]:offsets[j+1]]
				if sha256.Sum256(data) != r.sum {
					return written, maxBlock, fmt.Errorf("record digest")
				}
				copied += copy(buf[r.start:r.start+r.length], data[r.src:r.src+r.length])
				k++
			}
		}
		if copied != n {
			return written, maxBlock, fmt.Errorf("window has %d/%d bytes", copied, n)
		}
		m, e := w.Write(buf)
		written += int64(m)
		if e != nil {
			return written, maxBlock, e
		}
		if m != n {
			return written, maxBlock, io.ErrShortWrite
		}
		off += int64(n)
	}
	return written, maxBlock, nil
}

func TestBacklogArchiveForwardAssembly2609(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	// Real source bytes, deterministic ordering, retaining a manifest of source names/hashes.
	const bankCount = 160
	const bankSize = 384 << 10
	var raw []byte
	sourceHash := sha256.New()
	files := 0
	e := filepath.WalkDir(filepath.Join(runtime.GOROOT(), "src"), func(p string, d fs.DirEntry, e error) error {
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
	if len(raw) < bankCount*bankSize {
		t.Fatal("insufficient genuine source", len(raw))
	}
	raw = raw[:bankCount*bankSize]
	t.Logf("actual Go source files=%d corpus sha=%x source inventory=%x bytes=%d", files, sha256.Sum256(raw), sourceHash.Sum(nil), len(raw))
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
	write := func(path, id string, base *Store) {
		f, e := os.Create(path)
		must(e)
		st, e := writeArchive(s, base, []archiveRoot{{Kind: "snapshot", ID: id}}, f, archiveOptions{codec: archGzip, workers: 2})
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
	rand.New(rand.NewSource(2609)).Shuffle(len(shuffled), func(i, j int) { shuffled[i], shuffled[j] = shuffled[j], shuffled[i] })
	cases := []struct {
		name  string
		order []int
	}{{"concentrated", concentrated}, {"fragmented", fragmented}, {"random", shuffled}}
	expected := map[string][32]byte{}
	for _, c := range cases {
		req := ComposeRequest{Version: 2, Bucket: "restore", Key: c.name, CutAtRanges: true}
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
		if cr.Reused != int64(2*len(raw)) {
			t.Fatal("fixture did not preserve native chunks", cr.Reused, len(raw))
		}
	}
	deltaID := snapshot("restore")
	deltaPath := filepath.Join(dir, "thin.tar")
	write(deltaPath, deltaID, base)
	must(closeBundles(base))
	// Use entirely independent open/cache per case/arm. Manifest metadata read before counters start.
	for _, c := range cases {
		for _, window := range []int{0, 4 << 20, 16 << 20, 32 << 20} {
			v, e := openBundles([]string{deltaPath, basePath}, false)
			must(e)
			f, e := v.SnapshotOpenFile(deltaID, c.name)
			must(e)
			var counters []*measuredArchive2609
			for _, a := range v.bundles.archives {
				m := &measuredArchive2609{r: a.f}
				a.f = m
				counters = append(counters, m)
			}
			start := time.Now()
			h := sha256.New()
			var n int64
			maxBlock := 0
			if window == 0 {
				n, e = io.CopyBuffer(h, io.NewSectionReader(f, 0, f.Size), make([]byte, 4<<20))
			} else {
				n, maxBlock, e = scatterArchive2609(v, f, h, window)
			}
			must(e)
			elapsed := time.Since(start)
			digest := expected[c.name]
			if n != f.Size || !bytes.Equal(digest[:], h.Sum(nil)) {
				t.Fatal("exact output mismatch", c.name, window, n, f.Size)
			}
			var calls, read int64
			for _, m := range counters {
				calls += m.calls
				read += m.b
			}
			t.Logf("case=%s window=%d bytes=%d sha=%x member calls=%d requested=%d max decoded block=%d wall=%s", c.name, window, n, digest, calls, read, maxBlock, elapsed)
			must(closeBundles(v))
		}
	}
}
