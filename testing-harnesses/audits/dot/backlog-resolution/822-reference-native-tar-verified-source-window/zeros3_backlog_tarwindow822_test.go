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

type tarSpan822 struct{ off, n int64 }

func tarScan822(src io.ReaderAt, size int64) ([]tarSpan822, error) {
	var spans []tarSpan822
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
			spans = append(spans, tarSpan822{pos + tarBlock, n})
		}
		pos += tarBlock + pad
	}
}
func nested822(ra io.ReaderAt, size int64) ([][32]byte, int, error) {
	spans, e := tarScan822(ra, size)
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

type traced822 struct {
	r            io.ReaderAt
	calls, bytes int64
}

func (c *traced822) ReadAt(p []byte, o int64) (int, error) {
	c.calls++
	n, e := c.r.ReadAt(p, o)
	c.bytes += int64(n)
	return n, e
}

// Reference source-window only on the actual immutable native manifest.
type window822 struct {
	r        io.ReaderAt
	size, lo int64
	window   int
	buf      []byte
}

func (c *window822) ReadAt(p []byte, off int64) (int, error) {
	if len(p) == 0 {
		return c.r.ReadAt(p, off)
	}
	if off < 0 || off >= c.size || len(p) > 512 || int64(len(p)) > c.size-off {
		return c.r.ReadAt(p, off)
	}
	if off >= c.lo && off+int64(len(p)) <= c.lo+int64(len(c.buf)) {
		return copy(p, c.buf[off-c.lo:]), nil
	}
	lo := off / int64(c.window) * int64(c.window)
	n := int(min(int64(c.window), c.size-lo))
	if off+int64(len(p)) > lo+int64(n) {
		return c.r.ReadAt(p, off)
	}
	if cap(c.buf) < n {
		c.buf = make([]byte, n)
	} else {
		c.buf = c.buf[:n]
	}
	if got, e := c.r.ReadAt(c.buf, lo); got != n || e != nil {
		c.buf = c.buf[:0]
		return c.r.ReadAt(p, off)
	}
	c.lo = lo
	return copy(p, c.buf[off-lo:]), nil
}
func cpu822() time.Duration {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		panic(e)
	}
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}
func TestBacklogTarWindow822(t *testing.T) {
	data, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_822_ROOT"), "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt"))
	if e != nil || len(data) < 1<<20 {
		t.Fatal(e)
	}
	for _, shape := range [][2]int{{128, 128}, {4096, 128}, {512, 4096}} {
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
			t.Logf("tar822 shape=%v archive=%d nested=%d", shape, len(raw), len(want))
			for rep := 0; rep < 4; rep++ {
				for j := 0; j < 6; j++ {
					mode := (j + rep) % 6
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					tr := &packTrace{}
					s.packTrace = tr
					actual := s.newManifestReaderAt(man)
					trace := &traced822{r: actual}
					at := time.Now()
					cpu := cpu822()
					var got [][32]byte
					cap := 0
					var reader io.ReaderAt = trace
					window := 0
					switch mode {
					case 2:
						window = 4096
					case 3, 5:
						window = 65536
					case 4:
						window = 256 << 10
					}
					if window != 0 {
						reader = &window822{r: trace, size: int64(len(raw)), lo: -1, window: window}
					}
					if mode == 1 || mode == 5 {
						got, cap, e = nested822(reader, int64(len(raw)))
					} else {
						got, e = tarNested(reader, int64(len(raw)))
					}

					elapsed, used := time.Since(at), cpu822()-cpu
					actual.close()
					s.packTrace = nil
					runtime.ReadMemStats(&b)
					if e != nil || !reflect.DeepEqual(got, want) {
						t.Fatal("native nested sequence", mode, e, len(got), len(want))
					}
					t.Logf("tar822 entries=%d ordinary=%d rep=%d mode=%d calls=%d bytes=%d pack_calls=%d pack_chunks=%d pack_stored=%d tape=%d window=%d alloc=%d wall=%s cpu=%s", shape[0], shape[1], rep, mode, trace.calls, trace.bytes, tr.ReadAts.Load(), tr.Chunks.Load(), tr.StoredBytes.Load(), cap, window, b.TotalAlloc-a.TotalAlloc, elapsed, used)
				}
			}
		})
	}
}
