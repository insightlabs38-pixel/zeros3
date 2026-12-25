package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"hash"
	"io"
	"os"
	"runtime"
	"sync/atomic"
	"testing"
	"time"
)

type realSink1057 struct {
	n, desc int64
	sha     hash.Hash
	units   [][]byte
}

func (s *realSink1057) Plain(p []byte) error {
	if int64(len(p)) > 512<<20-s.n {
		return fmt.Errorf("preregistered bounded local corpus decoded budget")
	}
	s.n += int64(len(p))
	s.sha.Write(p)
	return nil
}
func (s *realSink1057) Unit(i int, b []byte) error {
	if i != len(s.units) || i >= 65536 || len(b) > 1<<20 || int64(len(b)) > 64<<20-s.desc {
		return fmt.Errorf("preregistered bounded local recipe budget")
	}
	s.desc += int64(len(b))
	s.units = append(s.units, bytes.Clone(b))
	return nil
}

type realCount1057 struct {
	n int64
	h hash.Hash
}

func (c *realCount1057) Write(b []byte) (int, error) { c.n += int64(len(b)); return c.h.Write(b) }
func TestBacklogRealGzip1057(t *testing.T) {
	filename := "/tmp/zs-oci1057-corpus/a77ffc89b04d40ee726adf82bcd567d10582fca827895f83b20bda61043c4ae7.gz"
	f, e := os.Open(filename)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	st, e := f.Stat()
	if e != nil {
		t.Fatal(e)
	}
	if st.Size() != 102611776 {
		t.Fatal("compressed length")
	}
	h := sha256.New()
	if _, e = io.Copy(h, f); e != nil || fmt.Sprintf("%x", h.Sum(nil)) != "a77ffc89b04d40ee726adf82bcd567d10582fca827895f83b20bda61043c4ae7" {
		t.Fatal("compressed content proof", e)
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
	runtime.GC()
	var a, z runtime.MemStats
	runtime.ReadMemStats(&a)
	var peak atomic.Uint64
	peak.Store(a.HeapAlloc)
	done := make(chan struct{})
	stopped := make(chan struct{})
	go func() {
		defer close(stopped)
		tick := time.NewTicker(20 * time.Millisecond)
		defer tick.Stop()
		for {
			select {
			case <-done:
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
	defer func() { close(done); <-stopped }()
	sink := &realSink1057{sha: sha256.New()}
	start := time.Now()
	stats, rest, e := repIREncodeStream(io.NewSectionReader(f, int64(len(head)), rawLen), repIRStreamConfig{Target: 64 << 10, Profile: repIRAutoProfile, Mode: "fast", Workers: 1, ProbeFirst: 1, ProbeEvery: 256}, sink)
	enc := time.Since(start)
	if e != nil {
		t.Fatalf("native IR returned %v (plain so far %d, units=%d, bytes=%d)", e, sink.n, len(sink.units), sink.desc)
	}
	if len(rest) != 0 || stats.StreamLen != rawLen || sink.n != stats.PlainLen || fmt.Sprintf("%x", sink.sha.Sum(nil)) != "56d999ca053fe00efedf6a3d6f09fc87eb3897b0883adc7c35cdf6d007b17aa6" {
		t.Fatalf("native parse exact geometry plain=%d raw=%d/%d rest=%d digest=%x", sink.n, stats.StreamLen, rawLen, len(rest), sink.sha.Sum(nil))
	}
	// Independent standard-library gzip reader verifies CRC/ISIZE over the original
	// full member as it supplies replay plaintext, not a generated substitute.
	fr := bufio.NewReaderSize(io.NewSectionReader(f, 0, st.Size()), 64<<10)
	gz, e := gzip.NewReader(fr)
	if e != nil {
		t.Fatal(e)
	}
	defer gz.Close()
	gz.Multistream(false)
	count := &realCount1057{h: sha256.New()}
	plain := io.TeeReader(io.LimitReader(gz, (512<<20)+1), count)
	out := &realCount1057{h: sha256.New()}
	if _, e = out.Write(head); e != nil {
		t.Fatal(e)
	}
	start = time.Now()
	e = repIRReconstructStream(out, stats.Skeleton, func(i int) ([]byte, error) {
		if i < 0 || i >= len(sink.units) {
			return nil, fmt.Errorf("unit bounds")
		}
		return sink.units[i], nil
	}, plain, repIRStreamDecodeOptions{Workers: 1})
	dec := time.Since(start)
	if e != nil {
		t.Fatal("exact native replay", e)
	}
	if n, e := io.Copy(io.Discard, plain); e != nil || n != 0 {
		t.Fatalf("independent gzip completion %d %v", n, e)
	}
	if _, e = fr.Peek(1); e != io.EOF {
		t.Fatalf("not a single complete gzip member: %v", e)
	}
	if count.n != sink.n || !bytes.Equal(count.h.Sum(nil), sink.sha.Sum(nil)) {
		t.Fatal("independent actual DiffID")
	}
	if _, e = out.Write(trailer); e != nil {
		t.Fatal(e)
	}
	if out.n != st.Size() || fmt.Sprintf("%x", out.h.Sum(nil)) != "a77ffc89b04d40ee726adf82bcd567d10582fca827895f83b20bda61043c4ae7" {
		t.Fatal("complete native original gzip proof")
	}
	runtime.ReadMemStats(&z)
	t.Logf("realgzip1057 compressed=%d plain=%d units=%d blocks=%d unit_bytes=%d skeleton=%d index=%d ring=%d encode_ns=%d reconstruct_ns=%d heap_start=%d heap_peak_sampled=%d alloc=%d original_sha=%x diffid=%x", st.Size(), sink.n, stats.Units, stats.Blocks, sink.desc, len(stats.Skeleton), len(stats.RangeIndexData), stats.RingBytes, enc, dec, a.HeapAlloc, peak.Load(), z.TotalAlloc-a.TotalAlloc, out.h.Sum(nil), sink.sha.Sum(nil))
}
