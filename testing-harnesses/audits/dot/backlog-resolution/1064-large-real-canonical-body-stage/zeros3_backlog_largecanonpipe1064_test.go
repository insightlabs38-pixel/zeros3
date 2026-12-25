package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"sync/atomic"
	"testing"
	"time"
)

type largePipe1064 struct {
	*realSink1057
	w io.Writer
}

func (s *largePipe1064) Plain(p []byte) error {
	if e := s.realSink1057.Plain(p); e != nil {
		return e
	}
	n, e := s.w.Write(p)
	if n != len(p) && e == nil {
		return io.ErrShortWrite
	}
	return e
}

type stage1064 struct {
	ing ingestResult
	err error
}

func TestBacklogLargeCanonPipe1064(t *testing.T) {
	path := "/tmp/zs-oci1057-corpus/a77ffc89b04d40ee726adf82bcd567d10582fca827895f83b20bda61043c4ae7.gz"
	const size = int64(280243712)
	body, e := decodeHexSHA256("56d999ca053fe00efedf6a3d6f09fc87eb3897b0883adc7c35cdf6d007b17aa6")
	if e != nil {
		t.Fatal(e)
	}
	orig, e := decodeHexSHA256("a77ffc89b04d40ee726adf82bcd567d10582fca827895f83b20bda61043c4ae7")
	if e != nil {
		t.Fatal(e)
	}
	f, e := os.Open(path)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	st, e := f.Stat()
	if e != nil || st.Size() != 102611776 {
		t.Fatal("descriptor", e)
	}
	hh := sha256.New()
	if _, e = io.Copy(hh, f); e != nil || [32]byte(hh.Sum(nil)) != orig {
		t.Fatal("original digest", e)
	}
	if _, e = f.Seek(0, 0); e != nil {
		t.Fatal(e)
	}
	head, e := repDFGzipHeader(f)
	if e != nil {
		t.Fatal(e)
	}
	trailer := make([]byte, 8)
	if _, e = f.ReadAt(trailer, st.Size()-8); e != nil {
		t.Fatal(e)
	}
	rawLen := st.Size() - int64(len(head)) - 8
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer func() {
		if s != nil {
			s.Close()
		}
	}()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	reserve, e := s.space.admit(dir, size)
	if e != nil {
		if errors.Is(e, errSpaceFloor) {
			t.Logf("largecanonpipe1064 admission refused: %v", e)
			t.Skip("ordinary native space reserve denied; no floor override")
		}
		t.Fatal(e)
	}
	defer reserve.release()
	end := s.beginOp()
	defer func() {
		if end != nil {
			end()
		}
	}()
	measure := func() int64 {
		var n int64
		if e = filepath.WalkDir(dir, func(_ string, d fs.DirEntry, e error) error {
			if e != nil {
				return e
			}
			if d.Type().IsRegular() {
				i, e := d.Info()
				if e != nil {
					return e
				}
				n += i.Size()
			}
			return nil
		}); e != nil {
			t.Fatal(e)
		}
		return n
	}
	before := measure()
	pr, pw := io.Pipe()
	ch := make(chan stage1064, 1)
	go func() {
		ing, e := s.ingestStream(reserve.wrap(pr), true, ingestOptions{size: size, expected: &xdBaseRef{SHA: body, Size: size}})
		pr.CloseWithError(e)
		ch <- stage1064{ing, e}
	}()
	// Collect original-byte recipe while writing the bounded canonical plaintext directly to existing native staging.
	sink := &largePipe1064{realSink1057: &realSink1057{sha: sha256.New()}, w: pw}
	runtime.GC()
	var a, z runtime.MemStats
	runtime.ReadMemStats(&a)
	var peak atomic.Uint64
	peak.Store(a.HeapAlloc)
	stop := make(chan struct{})
	finished := make(chan struct{})
	go func() {
		defer close(finished)
		tick := time.NewTicker(20 * time.Millisecond)
		defer tick.Stop()
		for {
			select {
			case <-stop:
				return
			case <-tick.C:
				var m runtime.MemStats
				runtime.ReadMemStats(&m)
				for old := peak.Load(); m.HeapAlloc > old; old = peak.Load() {
					if peak.CompareAndSwap(old, m.HeapAlloc) {
						break
					}
				}
			}
		}
	}()
	defer func() { close(stop); <-finished }()
	fail := func(msg string, e error) { pw.CloseWithError(fmt.Errorf("%s: %v", msg, e)); <-ch; t.Fatal(msg, e) }
	start := time.Now()
	stats, rest, e := repIREncodeStream(io.NewSectionReader(f, int64(len(head)), rawLen), repIRStreamConfig{Target: 64 << 10, Profile: repIRAutoProfile, Mode: "fast", Workers: 1, ProbeFirst: 1, ProbeEvery: 256}, sink)
	if e != nil {
		fail("native streaming parse and stage", e)
	}
	gen := time.Since(start)
	if len(rest) != 0 || stats.StreamLen != rawLen || sink.n != size || [32]byte(sink.sha.Sum(nil)) != body {
		fail("native parse identity", nil)
	}
	if _, _, e = s.HeadObject("b", "body"); !errors.Is(e, errNoSuchKey) {
		fail("unexpected visible root before original proof", e)
	}
	staged := measure()
	fr := bufio.NewReaderSize(io.NewSectionReader(f, 0, st.Size()), 64<<10)
	gz, e := gzip.NewReader(fr)
	if e != nil {
		fail("gzip independent oracle", e)
	}
	defer gz.Close()
	gz.Multistream(false)
	count := &realCount1057{h: sha256.New()}
	plain := io.TeeReader(io.LimitReader(gz, (512<<20)+1), count)
	replay := &realCount1057{h: sha256.New()}
	replay.Write(head)
	start = time.Now()
	e = repIRReconstructStream(replay, stats.Skeleton, func(i int) ([]byte, error) {
		if i < 0 || i >= len(sink.units) {
			return nil, fmt.Errorf("unit bounds")
		}
		return sink.units[i], nil
	}, plain, repIRStreamDecodeOptions{Workers: 1})
	replayTime := time.Since(start)
	if e != nil {
		fail("existing original replay", e)
	}
	if n, e := io.Copy(io.Discard, plain); e != nil || n != 0 {
		fail("gzip complete CRC", e)
	}
	if _, e = fr.Peek(1); e != io.EOF {
		fail("gzip single member", e)
	}
	replay.Write(trailer)
	if count.n != size || [32]byte(count.h.Sum(nil)) != body || replay.n != st.Size() || [32]byte(replay.h.Sum(nil)) != orig {
		fail("independent whole original/DiffID", nil)
	}
	pw.Close()
	stage := <-ch
	if stage.err != nil {
		t.Fatal(stage.err)
	}
	if stage.ing.size != size || stage.ing.objSHA256 != body {
		t.Fatal("staged native body identity")
	}
	if _, _, e = s.HeadObject("b", "body"); !errors.Is(e, errNoSuchKey) {
		t.Fatal("unexpected root before commit", e)
	}
	if _, e = s.commitIngested("b", "body", stage.ing, "application/x-tar", nil, putCondition{}); e != nil {
		t.Fatal(e)
	}
	end()
	end = nil
	s.Close()
	s = nil
	after := measure()
	s, e = OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	_, man, e := s.HeadObject("b", "body")
	if e != nil {
		t.Fatal(e)
	}
	rd := s.openObjectReader(man, byteRange{start: 0, end: size - 1})
	check := &realCount1057{h: sha256.New()}
	for {
		b, e := rd.next()
		if e == io.EOF {
			break
		}
		if e != nil {
			rd.close()
			t.Fatal(e)
		}
		check.Write(b)
	}
	rd.close()
	if check.n != size || [32]byte(check.h.Sum(nil)) != body || !bytes.Equal(check.h.Sum(nil), sink.sha.Sum(nil)) {
		t.Fatal("native reopened streamed body")
	}
	v, e := s.Verify(true)
	if e != nil || !v.OK() {
		t.Fatalf("native deep %+v %v", v, e)
	}
	runtime.ReadMemStats(&z)
	t.Logf("largecanonpipe1064 exact compressed=%d decoded=%d chunks=%d rawrecipe=%d before_files=%d staged_files=%d after_files=%d encode_stage_ns=%d replay_ns=%d heap_peak_sampled=%d alloc=%d", st.Size(), size, len(stage.ing.chunks), sink.desc+int64(len(stats.Skeleton)), before, staged, after, gen, replayTime, peak.Load(), z.TotalAlloc-a.TotalAlloc)
}
