//go:build linux && amd64

package main

import (
	"bytes"
	"crypto/md5"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestLR603RawScratchIOControl(t *testing.T) {
	const n = 768
	df56Writer(t, false)
	source, e := os.ReadFile(os.Getenv("LR596_CORPUS"))
	mustOK(t, e)
	defer func() { ma1823Mode = false }()
	for _, auth := range []bool{false, true} {
		for pair := range 2 {
			for step := range 4 {
				arm := (pair + step) % 4
				ma1823Mode = arm%2 == 1
				t.Run(fmt.Sprintf("authentic=%v/pair=%d/arm=%d", auth, pair, arm), func(t *testing.T) {
					t.Setenv("ZEROS3_PACK_FDS", "16")
					root := t.TempDir()
					s, e := OpenStore(root)
					mustOK(t, e)
					defer func() {
						if s != nil {
							mustOK(t, s.Close())
						}
					}()
					mustOK(t, s.CreateBucket("b"))
					b, e := s.newPackBuilder(tierHot, nil, n)
					mustOK(t, e)
					var ing ingestResult
					var whole []byte
					for i := range n {
						data := make([]byte, 64<<10)
						if auth {
							off := i * 39877 % (len(source) - len(data))
							copy(data, source[off:off+len(data)])
							binary.LittleEndian.PutUint64(data[:8], uint64(i))
						} else {
							rng := rand.NewChaCha8([32]byte{byte(i), byte(i >> 8), 85})
							_, e := rng.Read(data)
							mustOK(t, e)
						}
						sum := sha256.Sum256(data)
						b.Add(sum, data)
						if i%4 != 0 {
							ing.chunks = append(ing.chunks, chunkRef{SHA256: hex.EncodeToString(sum[:]), Length: int64(len(data))})
							whole = append(whole, data...)
						}
					}
					path, entries, e := b.Finish()
					mustOK(t, e)
					info, e := s.publishPack(tierHot, path, entries)
					mustOK(t, e)
					ing.size = int64(len(whole))
					ing.objSHA256 = sha256.Sum256(whole)
					ing.etagMD5 = md5.Sum(whole)
					_, e = s.commitIngested("b", "visible", ing, "application/octet-stream", nil, putCondition{})
					mustOK(t, e)
					mustOK(t, s.Close())
					s = nil
					if arm >= 2 {
						f, e := os.Open(info.path)
						mustOK(t, e)
						// Only advise on the generated source pack; don't flush global caches.
						_, _, errno := syscall.Syscall6(syscall.SYS_FADVISE64, f.Fd(), 0, 0, 4, 0, 0)
						mustOK(t, f.Close())
						if errno != 0 {
							t.Fatal("per-source cache advice unavailable", errno)
						}
					}
					runtime.GC()
					var a, z runtime.MemStats
					runtime.ReadMemStats(&a)
					old := ma1823Growth.Load()
					rd := lr603ReadBytes(t)
					cpu := lr603CPU(t)
					start := time.Now()
					out, e := repackStore(root, repackOptions{TargetBytes: 64 << 20, MaxLivePercent: 99, Compress: false, Layout: layoutLocality})
					mustOK(t, e)
					ns := time.Since(start).Nanoseconds()
					cpu = lr603CPU(t) - cpu
					rd = lr603ReadBytes(t) - rd
					runtime.ReadMemStats(&z)
					if out.PacksDeleted < 1 || out.RecordsCopied != 576 {
						t.Fatal("root fixture did not carry exact valid set", out.PacksDeleted, out.RecordsCopied)
					}
					s, e = OpenStore(root)
					mustOK(t, e)
					h, sig := newTestServerAndSignerFor(t, s)
					for _, i := range []int{0, len(whole) / 2, len(whole) - 4096} {
						uri := "/b/visible"
						q := httptest.NewRequest(http.MethodGet, uri, nil)
						q.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", i, i+4095))
						signTestRequest(t, q, sig, uri, "", nil, time.Now(), nil)
						w := httptest.NewRecorder()
						h.ServeHTTP(w, q)
						if w.Code != 206 || !bytes.Equal(w.Body.Bytes(), whole[i:i+4096]) {
							t.Fatal("exact normal signed range differed")
						}
					}
					grow := ma1823Growth.Load() - old
					if arm%2 == 0 && grow != 0 || arm%2 == 1 && (grow < 1 || grow > 8) {
						t.Fatal("wrong verifier scratch coverage", arm, grow)
					}
					t.Logf("LR603 row authentic=%v pair=%d arm=%d ns=%d alloc=%d mallocs=%d copied=%d written=%d scratch_grow=%d kernel_read_bytes=%d cpu_us=%d", auth, pair, arm, ns, z.TotalAlloc-a.TotalAlloc, z.Mallocs-a.Mallocs, out.RecordsCopied, out.BytesWritten, grow, rd, cpu)
				})
			}
		}
	}
}

func lr603ReadBytes(t *testing.T) int64 {
	b, e := os.ReadFile("/proc/self/io")
	mustOK(t, e)
	for _, l := range strings.Split(string(b), "\n") {
		if rest, ok := strings.CutPrefix(l, "read_bytes:"); ok {
			n, e := strconv.ParseInt(strings.TrimSpace(rest), 10, 64)
			mustOK(t, e)
			return n
		}
	}
	t.Fatal("kernel read counter unavailable")
	return 0
}
func lr603CPU(t *testing.T) int64 {
	var r syscall.Rusage
	mustOK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &r))
	return r.Utime.Sec*1000000 + r.Utime.Usec + r.Stime.Sec*1000000 + r.Stime.Usec
}
