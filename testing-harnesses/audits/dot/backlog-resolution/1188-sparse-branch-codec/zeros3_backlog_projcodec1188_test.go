package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"syscall"
	"testing"
	"time"
)

func cpu1188() int64 {
	var r syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return 1e9*(r.Utime.Sec+r.Stime.Sec) + (r.Utime.Usec+r.Stime.Usec)*1e3
}
func bitmap1188(dst, src []byte, w int) []byte {
	n := len(src) / w
	head := (n + 7) / 8
	dst = append(dst[:0], make([]byte, head)...)
	var zero [32]byte
	for i := 0; i < n; i++ {
		x := src[i*w : (i+1)*w]
		if !bytes.Equal(x, zero[:w]) {
			dst[i/8] |= 1 << uint(i%8)
			dst = append(dst, x...)
		}
	}
	return dst
}
func unbitmap1188(dst, src []byte, n, w int) []byte {
	h := (n + 7) / 8
	dst = append(dst[:0], make([]byte, n*w)...)
	at := h
	for i := 0; i < n; i++ {
		if src[i/8]&(1<<uint(i%8)) != 0 {
			copy(dst[i*w:(i+1)*w], src[at:at+w])
			at += w
		}
	}
	if at != len(src) {
		panic("exact known reference length")
	}
	return dst
}
func TestBacklogProjectionCodec1188(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_1188_ROOT")
	fixtures := []string{"wholetrace47/corpus/410606201f1b97f87b007ecedd0cd6629031b185.go.txt", "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt", "dex111-corpus/calendar-23.dex", "dex111-corpus/calendar-25.dex", "dex111-corpus/loop-20300.dex", "dex111-corpus/loop-20302.dex", "clr112-corpus/newtonsoft.json-13.0.2.dll", "clr112-corpus/newtonsoft.json-13.0.4.dll", "ckshard700-native/base-qkv.safetensors", "ckshard700-native/instruct-qkv.safetensors", "pq245-study/fixtures/wide-1024-stats.parquet", "pq245-study/fixtures/wide-1024-nostats.parquet"}
	var sums [][32]byte
	for _, p := range fixtures {
		b, e := os.ReadFile(filepath.Join(root, p))
		if e != nil {
			t.Fatal(e)
		}
		s := sha256.Sum256(b)
		id, e := projectionIdentity(syncIdentity{sha: s, known: true, size: int64(len(b)), contentType: "application/octet-stream"})
		if e != nil {
			t.Fatal(e)
		}
		sums = append(sums, id)
		t.Logf("input1188 file=%s bytes=%d sha=%x", p, len(b), s)
	}
	boundary := sha256.Sum256([]byte("zero-owned-projection-1188"))
	for _, n := range []int{256, 4096, 65536, 131072} {
		rows := make([]projectionRow, n)
		for i := range rows {
			rows[i] = newProjectionRow(boundary, fmt.Sprintf("path/%08d", i), sums[i%len(sums)])
		}
		a, e := newProjectionTree(boundary, rows)
		if e != nil {
			t.Fatal(e)
		}
		for _, changes := range []int{1, 16, 128, min(n, 1024)} {
			if changes > n {
				continue
			}
			rng := rand.New(rand.NewPCG(uint64(n), uint64(changes)))
			edited := slices.Clone(rows)
			for i, k := range rng.Perm(n)[:changes] {
				key := rows[k].key
				if i%3 == 1 {
					key = fmt.Sprintf("new/%08d", k)
				}
				edited[k] = newProjectionRow(boundary, key, sums[(k+1)%len(sums)])
			}
			b, e := newProjectionTree(boundary, edited)
			if e != nil {
				t.Fatal(e)
			}
			for _, width := range []int{4, 32} {
				ids := []int{0}
				var responses [][]byte
				for level := 0; level < namespaceProjectionDepth && len(ids) > 0; level++ {
					req := projectionAppendIDs([]byte{byte(level), byte(width)}, ids)
					l, e := projectionQuery(&projectionCacheEntry{tree: a}, projectionBranchesRequest, req)
					if e != nil {
						t.Fatal(e)
					}
					r, e := projectionQuery(&projectionCacheEntry{tree: b}, projectionBranchesRequest, req)
					if e != nil {
						t.Fatal(e)
					}
					if len(l) != len(r) || len(l) != len(ids)*namespaceProjectionWidth*width {
						t.Fatal("actual native branch geometry")
					}
					responses = append(responses, l, r)
					var next []int
					at := 0
					for _, id := range ids {
						for child := 0; child < namespaceProjectionWidth; child++ {
							if !bytes.Equal(l[at:at+width], r[at:at+width]) {
								next = append(next, id*namespaceProjectionWidth+child)
							}
							at += width
						}
					}
					ids = next
				}
				var actual []int
				for i, x := range a.levels[namespaceProjectionDepth] {
					if x != b.levels[namespaceProjectionDepth][i] {
						actual = append(actual, i)
					}
				}
				if width == 32 && !slices.Equal(ids, actual) {
					t.Fatal("full native leaf traversal exact")
				}
				if width == 4 && !slices.Equal(ids, actual) {
					t.Log("hint branch requires ordinary strict fallback")
				}
				var buf bytes.Buffer
				gz, _ := gzip.NewWriterLevel(&buf, gzip.BestSpeed)
				var bm, rest []byte
				raw, bitmapBytes, gzipBytes := 0, 0, 0
				for _, x := range responses {
					raw += len(x)
					bm = bitmap1188(bm, x, width)
					if !bytes.Equal(x, unbitmap1188(rest, bm, len(x)/width, width)) {
						t.Fatal("exact bitmap branch bytes")
					}
					bitmapBytes += min(len(x), len(bm)+1)
					buf.Reset()
					gz.Reset(&buf)
					gz.Write(x)
					gz.Close()
					g, e := gzip.NewReader(bytes.NewReader(buf.Bytes()))
					if e != nil {
						t.Fatal(e)
					}
					dec, e := io.ReadAll(g)
					g.Close()
					if e != nil || !bytes.Equal(dec, x) {
						t.Fatal("exact gzip")
					}
					gzipBytes += min(len(x), buf.Len()+1)
				}
				for rot := 0; rot < 5; rot++ {
					for j := 0; j < 2; j++ {
						arm := (rot + j) % 2
						var m0, m1 runtime.MemStats
						runtime.ReadMemStats(&m0)
						cpu, start := cpu1188(), time.Now()
						for k := 0; k < 10; k++ {
							for _, x := range responses {
								if arm == 0 {
									buf.Reset()
									gz.Reset(&buf)
									gz.Write(x)
									gz.Close()
								} else {
									bm = bitmap1188(bm, x, width)
								}
							}
						}
						elapsed, cp := time.Since(start), cpu1188()-cpu
						runtime.ReadMemStats(&m1)
						t.Logf("codec1188 rows=%d changed=%d width=%d rot=%d arm=%d native_bodies=%d raw=%d bitmap=%d gzip=%d cpu_ns=%d wall_ns=%d alloc=%d", n, changes, width, rot, arm, len(responses), raw, bitmapBytes, gzipBytes, cp, elapsed.Nanoseconds(), m1.TotalAlloc-m0.TotalAlloc)
					}
				}
			}
		}
	}
}
