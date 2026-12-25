package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"syscall"
	"testing"
	"time"
)

type tarSpan824 struct{ off, n int64 }

func tarScan824(src io.ReaderAt, size int64) ([]tarSpan824, error) {
	var spans []tarSpan824
	hdr := make([]byte, tarBlock)
	pos, entries := int64(0), 0
	for {
		if pos+tarBlock > size {
			return nil, fmt.Errorf("%w: tar ends inside a header at %d", errRepUnsupported, pos)
		}
		if e := repReadFullAt(src, hdr, pos); e != nil {
			return nil, e
		}
		if allZero(hdr) {
			if pos == 0 {
				return nil, fmt.Errorf("%w: tar without entries", errRepUnsupported)
			}
			return spans, nil
		}
		if !tarHeaderOK(hdr) {
			return nil, fmt.Errorf("%w: tar header checksum at %d", errRepUnsupported, pos)
		}
		n, ok := tarEntrySize(hdr)
		if !ok {
			return nil, fmt.Errorf("%w: tar entry at %d has no octal size", errRepUnsupported, pos)
		}
		pad := (n + tarBlock - 1) / tarBlock * tarBlock
		if size-pos-tarBlock < pad {
			return nil, fmt.Errorf("%w: tar entry at %d is truncated", errRepUnsupported, pos)
		}
		entries++
		if entries > repMaxTarEntries {
			return nil, fmt.Errorf("%w: more than %d tar entries", errRepLimit, repMaxTarEntries)
		}
		if n >= splMinUnit && (hdr[156] == '0' || hdr[156] == 0) {
			spans = append(spans, tarSpan824{pos + tarBlock, n})
		}
		pos += tarBlock + pad
	}
}
func nested824(ra io.ReaderAt, size int64) ([][32]byte, int, error) {
	spans, e := tarScan824(ra, size)
	if e != nil {
		return nil, 0, e
	}
	var out [][32]byte
	for _, sp := range spans {
		var head [4]byte
		if e = repReadFullAt(ra, head[:], sp.off); e != nil {
			return nil, 0, e
		}
		if !(head[0] == 0x1f && head[1] == 0x8b && head[2] == 8) && !bytes.Equal(head[:], []byte{0x28, 0xb5, 0x2f, 0xfd}) && !bytes.Equal(head[:], []byte("PK\x03\x04")) {
			continue
		}
		h := sha256.New()
		if _, e = io.Copy(h, io.NewSectionReader(ra, sp.off, sp.n)); e != nil {
			return nil, 0, e
		}
		out = append(out, [32]byte(h.Sum(nil)))
	}
	return out, cap(spans) * 16, nil
}

type traced824 struct {
	r            io.ReaderAt
	calls, bytes int64
}

func (c *traced824) ReadAt(p []byte, o int64) (int, error) {
	c.calls++
	n, e := c.r.ReadAt(p, o)
	c.bytes += int64(n)
	return n, e
}
func cpu824() time.Duration {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		panic(e)
	}
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}
func TestBacklogTarNestedProbe824(t *testing.T) {
	data, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_824_ROOT"), "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt"))
	if e != nil || len(data) < 1<<20 {
		t.Fatal(e)
	}
	for _, shape := range [][2]int{{128, 128}, {4096, 128}, {512, 4096}} {
		if os.Getenv("ZEROS3_824_RACE_SMALL") != "" && shape[0] > 512 {
			continue
		}
		t.Run(fmt.Sprint(shape), func(t *testing.T) {
			var buf bytes.Buffer
			tw := tar.NewWriter(&buf)
			var want [][32]byte
			for i := 0; i < shape[0]; i++ {
				var body []byte
				n := shape[1]
				off := (i * 19391) % (len(data) - n)
				body = data[off : off+n]
				if i%64 == 0 {
					var compressed bytes.Buffer
					z := gzip.NewWriter(&compressed)
					at := (i * 2017) % (len(data) - (128 << 10))
					if _, e = z.Write(data[at : at+(128<<10)]); e != nil {
						t.Fatal(e)
					}
					if e = z.Close(); e != nil {
						t.Fatal(e)
					}
					body = compressed.Bytes()
					if len(body) < splMinUnit {
						t.Fatal("fixture nested below threshold")
					}
					want = append(want, sha256.Sum256(body))
				}
				if e = tw.WriteHeader(&tar.Header{Name: fmt.Sprintf("source/%06d", i), Mode: 0600, Size: int64(len(body)), Typeflag: tar.TypeReg}); e != nil {
					t.Fatal(e)
				}
				if _, e = tw.Write(body); e != nil {
					t.Fatal(e)
				}
			}
			if e = tw.Close(); e != nil {
				t.Fatal(e)
			}
			raw := buf.Bytes()
			root := t.TempDir()
			s, e := OpenStore(root)
			if e != nil {
				t.Fatal(e)
			}
			s.setRepMode(repModeOff)
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			done := s.beginOp()
			ing, e := s.ingestStream(bytes.NewReader(raw), true, ingestOptions{size: int64(len(raw)), overlapFlush: true})
			if e == nil {
				_, e = s.commitIngested("b", "series.tar", ing, "application/x-tar", nil, putCondition{})
			}
			done()
			if e != nil {
				t.Fatal(e)
			}
			s.sealSegments()
			if q, e := s.Verify(true); e != nil || !q.OK() {
				t.Fatal(e, q.Issues)
			}
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			s, e = OpenStoreShared(root)
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			_, man, e := s.HeadObject("b", "series.tar")
			if e != nil {
				t.Fatal(e)
			}
			actual := s.newManifestReaderAt(man)
			h := sha256.New()
			if _, e = io.Copy(h, io.NewSectionReader(actual, 0, int64(len(raw)))); e != nil || [32]byte(h.Sum(nil)) != sha256.Sum256(raw) {
				t.Fatal("whole native identity", e)
			}
			actual.close()
			t.Logf("tar824 shape=%v archive=%d nested=%d", shape, len(raw), len(want))
			ordinary, err := tarNested(bytes.NewReader(raw), int64(len(raw)))
			if err != nil || !reflect.DeepEqual(ordinary, want) {
				t.Fatal("generic source stock", err)
			}
			probeSource := s.newManifestReaderAt(man)
			s.rep.stopping.Store(true)
			_, err = tarNested(probeSource, int64(len(raw)))
			s.rep.stopping.Store(false)
			probeSource.close()
			if err != errRepBuildStopped {
				t.Fatal("native stop boundary", err)
			}
			for rep := 0; rep < 5 && os.Getenv("ZEROS3_824_RACE_SMALL") == ""; rep++ {
				for j := 0; j < 2; j++ {
					mode := (j + rep) % 2
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					tr := &packTrace{}
					s.packTrace = tr
					actual := s.newManifestReaderAt(man)
					trace := &traced824{r: actual}
					at := time.Now()
					cpu := cpu824()
					var got [][32]byte
					cap := 0
					if mode == 0 {
						got, e = tarNested(trace, int64(len(raw)))
					} else {
						got, e = tarNested(actual, int64(len(raw)))
					}
					elapsed, used := time.Since(at), cpu824()-cpu
					actual.close()
					s.packTrace = nil
					runtime.ReadMemStats(&b)
					if e != nil || !reflect.DeepEqual(got, want) {
						t.Fatal("native nested sequence", mode, e, len(got), len(want))
					}
					t.Logf("tar824 entries=%d ordinary=%d rep=%d mode=%d calls=%d bytes=%d pack_calls=%d pack_chunks=%d pack_stored=%d tape=%d alloc=%d wall=%s cpu=%s", shape[0], shape[1], rep, mode, trace.calls, trace.bytes, tr.ReadAts.Load(), tr.Chunks.Load(), tr.StoredBytes.Load(), cap, b.TotalAlloc-a.TotalAlloc, elapsed, used)
				}
			}
		})
	}
}

// A speculative read may fail beyond the requested bytes; fallback must match the exact read.
type failLarge824 struct {
	data  []byte
	calls int
}

func (f *failLarge824) ReadAt(p []byte, off int64) (int, error) {
	f.calls++
	if len(p) > 512 {
		return 0, io.ErrUnexpectedEOF
	}
	return bytes.NewReader(f.data).ReadAt(p, off)
}
func TestBacklogTarProbeFallback824(t *testing.T) {
	data := bytes.Repeat([]byte("native source test"), 8192)
	f := &failLarge824{data: data}
	c := &tarNestedProbe{ra: f, size: int64(len(data)), lo: -1}
	b := make([]byte, 512)
	n, e := c.ReadAt(b, 127)
	if e != nil || n != 512 || !bytes.Equal(b, data[127:639]) || len(c.buf) != 0 || f.calls != 2 {
		t.Fatal(n, e, f.calls)
	}
	stopped := false
	r := &traced824{r: bytes.NewReader(data)}
	d := &tarNestedProbe{ra: r, size: int64(len(data)), lo: -1, stopped: func() bool { return stopped }}
	if n, e = d.ReadAt(b, 128); n != 512 || e != nil {
		t.Fatal(n, e)
	}
	if n, e = d.ReadAt(b, 640); n != 512 || e != nil || r.calls != 1 {
		t.Fatal(n, e, r.calls)
	}
	stopped = true
	if n, e = d.ReadAt(b, 640); n != 512 || e != nil || r.calls != 2 {
		t.Fatal("stopped must delegate", n, e, r.calls)
	}
}
