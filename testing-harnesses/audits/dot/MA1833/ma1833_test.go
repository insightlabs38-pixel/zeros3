//go:build linux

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
	"testing"
	"time"
)

func TestMA1833RawStageResidentMemory(t *testing.T) {
	const n = 768
	df56Writer(t, false)
	source, e := os.ReadFile(os.Getenv("LR596_CORPUS"))
	mustOK(t, e)
	target := int64(12 << 20)
	if os.Getenv("MA1833_LAYOUT") == "single" {
		target = 64 << 20
	}
	ma1828Mode = true
	defer func() { ma1828Mode = false; ma1833AcrossOutputs = false }()
	for _, auth := range []bool{false, true} {
		for pair := range 1 {
			for step := range 2 {
				arm := (pair + step) % 2
				ma1833AcrossOutputs = arm == 1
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
					_, e = s.publishPack(tierHot, path, entries)
					mustOK(t, e)
					ing.size = int64(len(whole))
					ing.objSHA256 = sha256.Sum256(whole)
					ing.etagMD5 = md5.Sum(whole)
					_, e = s.commitIngested("b", "visible", ing, "application/octet-stream", nil, putCondition{})
					mustOK(t, e)
					mustOK(t, s.Close())
					s = nil
					runtime.GC()
					var a, z runtime.MemStats
					runtime.ReadMemStats(&a)
					old := ma1828Bytes.Load()
					monitor, e := os.Open("/proc/self/statm")
					mustOK(t, e)
					base := ma1833RSS(monitor)
					stop := make(chan struct{})
					done := make(chan int64, 1)
					go func() {
						peak := base
						tick := time.NewTicker(2 * time.Millisecond)
						defer tick.Stop()
						for {
							select {
							case <-stop:
								done <- max(peak, ma1833RSS(monitor))
								return
							case <-tick.C:
								peak = max(peak, ma1833RSS(monitor))
							}
						}
					}()
					start := time.Now()
					out, e := repackStore(root, repackOptions{TargetBytes: target, MaxLivePercent: 99, Compress: false, Layout: layoutLocality})
					mustOK(t, e)
					ns := time.Since(start).Nanoseconds()
					close(stop)
					peak := <-done
					mustOK(t, monitor.Close())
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
					grow := ma1828Bytes.Load() - old
					if grow < 1 || arm == 1 && grow > int64(2*stageWindowRecords*((64<<10)+packRecordHeaderSize)) {
						t.Fatal("multi-output workspace overhead exceeded two fixed 64 KiB windows", arm, grow)
					}
					if target == 64<<20 && out.PacksWritten != 1 || target != 64<<20 && out.PacksWritten < 3 {
						t.Fatal("unexpected output count", target, out.PacksWritten)
					}
					t.Logf("MA1833 row authentic=%v pair=%d arm=%d ns=%d alloc=%d mallocs=%d copied=%d outputs=%d written=%d window_bytes=%d rss_before=%d rss_peak=%d", auth, pair, arm, ns, z.TotalAlloc-a.TotalAlloc, z.Mallocs-a.Mallocs, out.RecordsCopied, out.PacksWritten, out.BytesWritten, grow, base, peak)
				})
			}
		}
	}
}

func ma1833RSS(f *os.File) int64 {
	var b [128]byte
	n, _ := f.ReadAt(b[:], 0)
	field := 0
	var pages int64
	for i := 0; i < n; i++ {
		c := b[i]
		if c == ' ' {
			field++
			if field > 1 {
				break
			}
			continue
		}
		if field == 1 && c >= '0' && c <= '9' {
			pages = pages*10 + int64(c-'0')
		}
	}
	return pages * int64(os.Getpagesize())
}
