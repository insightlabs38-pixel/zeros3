package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"strconv"
	"testing"
	"time"
)

type countedCARWriter2274 struct {
	w     io.Writer
	calls int
	bytes int64
}

func (w *countedCARWriter2274) Write(p []byte) (int, error) {
	w.calls++
	n, e := w.w.Write(p)
	w.bytes += int64(n)
	return n, e
}

type capCARWriter2274 struct {
	b    bytes.Buffer
	left int64
}

var errCARStop2274 = errors.New("controlled recipient stop")

func (w *capCARWriter2274) Write(p []byte) (int, error) {
	n := int(min(int64(len(p)), w.left))
	w.b.Write(p[:n])
	w.left -= int64(n)
	if n < len(p) {
		return n, errCARStop2274
	}
	return n, nil
}

// The alternative uses only already-verified, request-owned bytes returned by
// rep.block. No store-level alias, no asynchronous retention, no reduced proof.
func carHandoff2274(ctx context.Context, c *repCall, rep *carRep, w io.Writer, split int) error {
	var buf []byte
	if rep.v2 {
		h := rep.v2Header()
		for _, p := range [][]byte{carV2Pragma, h[:], rep.padBefore} {
			if _, e := w.Write(p); e != nil {
				return e
			}
		}
	}
	buf = binary.AppendUvarint(buf, uint64(len(rep.header)))
	buf = append(buf, rep.header...)
	if _, e := w.Write(buf); e != nil {
		return e
	}
	for i := range rep.refs {
		if e := ctx.Err(); e != nil {
			return e
		}
		if i%32 == 0 {
			rep.prefetchBlocks(c, i, 32)
		}
		r := &rep.refs[i]
		if split <= 0 || r.length < int64(split) {
			var e error
			buf, e = rep.writeSection(c, w, buf, r)
			if e != nil {
				return e
			}
			continue
		}
		d, e := rep.block(c, r)
		if e != nil {
			return e
		}
		buf = binary.AppendUvarint(buf[:0], uint64(rep.cidLen(r))+uint64(len(d)))
		buf = rep.appendCID(buf, r)
		if n, e := w.Write(buf); e != nil {
			return e
		} else if n != len(buf) {
			return io.ErrShortWrite
		}
		if n, e := w.Write(d); e != nil {
			return e
		} else if n != len(d) {
			return io.ErrShortWrite
		}
	}
	if rep.v2 {
		for _, p := range [][]byte{rep.padAfter, rep.indexBytesOrRebuilt()} {
			if _, e := w.Write(p); e != nil {
				return e
			}
		}
	}
	return nil
}

func TestBacklogCARWholeHandoff2274(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base227/zeros3.go")
	must(e)
	for _, kind := range []int{0, 1, 2} {
		t.Run(strconv.Itoa(kind), func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			must(e)
			defer s.Close()
			pack := s.newPackSink(16 << 20)
			pack.flushMin = 1
			pack.hold = true
			defer pack.Abort()
			var archive []byte
			var blocks [][]byte
			sizes := [][]int{{128, 1024, 4096}, {64 << 10, 128 << 10, 256 << 10}, {128, 4096, 64 << 10, 256 << 10}}[kind]
			for i := 0; i < 72; i++ {
				n := sizes[i%len(sizes)]
				at := (i * 130031) % (len(raw) - n)
				b := raw[at : at+n]
				blocks = append(blocks, b)
				sum := sha256.Sum256(b)
				must(pack.Put(sum, b))
			}
			must(pack.Flush())
			// Real CARv1 DAG-CBOR header, one root CID, actual source bytes in blocks.
			first := sha256.Sum256(blocks[0])
			cid := append([]byte{1, 0x55, 0x12, 0x20}, first[:]...)
			h := []byte{0xa2, 0x65, 'r', 'o', 'o', 't', 's', 0x81, 0xd8, 0x2a, 0x58, 37, 0}
			h = append(h, cid...)
			h = append(h, 0x67, 'v', 'e', 'r', 's', 'i', 'o', 'n', 1)
			archive = binary.AppendUvarint(archive, uint64(len(h)))
			archive = append(archive, h...)
			for _, b := range blocks {
				sum := sha256.Sum256(b)
				archive = binary.AppendUvarint(archive, uint64(36+len(b)))
				archive = append(archive, 1, 0x55, 0x12, 0x20)
				archive = append(archive, sum[:]...)
				archive = append(archive, b...)
			}
			if kind == 2 {
				pad := bytes.Repeat([]byte{0}, 39)
				char := make([]byte, 16)
				hdr := carDeriveHeader(char, len(pad), int64(len(archive)), 0, false)
				archive = append(append(append(bytes.Clone(carV2Pragma), hdr[:]...), pad...), archive...)
			}
			rep, e := buildCAR(bytes.NewReader(archive), int64(len(archive)))
			must(e)
			want := sha256.Sum256(archive)
			var oldStats repReadStats
			for run := 0; run < 3; run++ {
				for j := 0; j < 3; j++ {
					arm := (run + j) % 3
					limit := []int{0, 32 << 10, 128 << 10}[arm]
					src := s.newRepSource(nil, nil)
					c := &repCall{env: &repEnv{Src: src}}
					runtime.GC()
					var before, after runtime.MemStats
					runtime.ReadMemStats(&before)
					hash := sha256.New()
					w := &countedCARWriter2274{w: hash}
					start := time.Now()
					must(carHandoff2274(context.Background(), c, rep, w, limit))
					elapsed := time.Since(start)
					runtime.ReadMemStats(&after)
					stats := src.stats
					src.close()
					if !bytes.Equal(hash.Sum(nil), want[:]) || w.bytes != int64(len(archive)) {
						t.Fatal("exact archive")
					}
					if stats.Chunks == 0 || len(stats.Packs) == 0 {
						t.Fatal("expected actual verified packed source", stats)
					}
					if run == 0 && j == 0 {
						oldStats = stats
					} else if stats.Chunks != oldStats.Chunks || stats.StoredBytes != oldStats.StoredBytes || stats.LogicalBytes != oldStats.LogicalBytes {
						t.Fatal("read geometry changed", stats, oldStats)
					}
					t.Logf("kind=%d rep=%d threshold=%d bytes=%d calls=%d physical=%d chunks=%d alloc=%d wall=%s", kind, run, limit, w.bytes, w.calls, stats.StoredBytes, stats.Chunks, after.TotalAlloc-before.TotalAlloc, elapsed)
				}
			}
			for _, limit := range []int{0, 32 << 10, 128 << 10} {
				for _, stop := range []int64{1, 49, int64(len(archive)) / 2, int64(len(archive)) - 1} {
					src := s.newRepSource(nil, nil)
					c := &repCall{env: &repEnv{Src: src}}
					w := &capCARWriter2274{left: stop}
					e := carHandoff2274(context.Background(), c, rep, w, limit)
					src.close()
					if !errors.Is(e, errCARStop2274) || !bytes.Equal(w.b.Bytes(), archive[:stop]) {
						t.Fatal("recipient error exact prefix", limit, stop, e)
					}
				}
			}
			// Actual HTTP stream, slow reads, and cancellation. Native pack proof remains
			// in the handler; the local harness itself is not a native S3 route.
			done := make(chan error, 1)
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
				src := s.newRepSource(nil, nil)
				defer src.close()
				c := &repCall{env: &repEnv{Src: src}}
				w.Header().Set("Content-Length", fmt.Sprint(len(archive)))
				done <- carHandoff2274(r.Context(), c, rep, w, limit)
			}))
			defer srv.Close()
			for _, limit := range []int{0, 32 << 10, 128 << 10} {
				resp, e := srv.Client().Get(srv.URL + "?limit=" + strconv.Itoa(limit))
				must(e)
				var received int64
				hash := sha256.New()
				b := make([]byte, 4096)
				for {
					n, e := resp.Body.Read(b)
					if n > 0 {
						hash.Write(b[:n])
						received += int64(n)
						if received%(128<<10) < int64(n) {
							time.Sleep(100 * time.Microsecond)
						}
					}
					if e == io.EOF {
						break
					}
					must(e)
				}
				must(resp.Body.Close())
				must(<-done)
				if received != int64(len(archive)) || !bytes.Equal(hash.Sum(nil), want[:]) {
					t.Fatal("slow HTTP exact")
				}
				if kind != 0 {
					ctx, cancel := context.WithCancel(context.Background())
					req, e := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL+"?limit="+strconv.Itoa(limit), nil)
					must(e)
					resp, e := srv.Client().Do(req)
					must(e)
					p := make([]byte, 64<<10)
					_, e = io.ReadFull(resp.Body, p)
					must(e)
					if !bytes.Equal(p, archive[:len(p)]) {
						t.Fatal("cancel prefix")
					}
					cancel()
					resp.Body.Close()
					select {
					case e := <-done:
						t.Logf("actual HTTP cancelled limit=%d write_result=%v", limit, e)
					case <-time.After(5 * time.Second):
						t.Fatal("cancel did not release handler")
					}
				}
			}
		})
	}
}
