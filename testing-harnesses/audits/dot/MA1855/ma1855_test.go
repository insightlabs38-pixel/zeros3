//go:build linux

package main

import (
	"bytes"
	"context"
	"crypto/md5"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"slices"
	"sync/atomic"
	"testing"
	"time"
)

func TestMA1855BorrowedWindowsAcrossOutputs(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	mustOK(t, e)
	defer s.Close()
	const n = 192
	b, e := s.newPackBuilder(tierHot, nil, n)
	mustOK(t, e)
	rows := make([]compactCandidate, 0, n)
	ord := make(map[[32]byte]int, n)
	for i := range n {
		p := make([]byte, 64<<10)
		binary.LittleEndian.PutUint64(p[:8], uint64(i))
		// Distinct valid payloads with repeated byte patterns around window ends.
		for j := 8; j < len(p); j++ {
			p[j] = byte(j*17 + i*41)
		}
		sum := sha256.Sum256(p)
		b.Add(sum, p)
		rows = append(rows, compactCandidate{sum: sum, size: int64(len(p))})
		ord[sum] = i
	}
	path, entries, e := b.Finish()
	mustOK(t, e)
	_, e = s.publishPack(tierHot, path, entries)
	mustOK(t, e)
	cache := &packFDCache{max: 16, m: make(map[string]*packFD)}
	cache.lru.next, cache.lru.prev = &cache.lru, &cache.lru
	defer cache.close()
	r := func(sum [32]byte) ([]byte, error) {
		h := packHandles{fds: cache}
		defer h.close()
		return s.casReadH(sum, nil, &h)
	}
	var inflight, second atomic.Int64
	delayed := false
	borrow := &rawStageWindows{read: func(sum [32]byte, buf []byte) ([]byte, error) {
		inflight.Add(1)
		defer inflight.Add(-1)
		if delayed && ord[sum] >= stageWindowRecords {
			second.Add(1)
			time.Sleep(time.Millisecond)
		}
		h := packHandles{fds: cache, verifyScratch: &buf}
		defer h.close()
		return s.casReadH(sum, nil, &h)
	}}
	fail := func(_ compactCandidate, e error) error { return e }
	var ah, bh [32]byte
	a, ae, e := s.stagePackWithin(tierHot, rows, r, fail, nil, -1, nil, &ah)
	mustOK(t, e)
	defer os.Remove(a)
	z, ze, e := s.stagePackWithin(tierHot, rows, r, fail, nil, -1, nil, &bh, borrow)
	mustOK(t, e)
	defer os.Remove(z)
	if ah != bh || !slices.Equal(ae, ze) || inflight.Load() != 0 {
		t.Fatal("stage bytes, order, or lifetime differ")
	}
	_, e = verifyPackExact(z, ze, bh)
	mustOK(t, e)
	first, e := os.ReadDir(tierTmpDir(s.root, tierHot))
	mustOK(t, e)
	delayed = true
	p, es, e := s.stagePackWithin(tierHot, rows, r, fail, nil, 640<<10, nil, nil, borrow)
	if p != "" || len(es) != 0 || !errors.Is(e, errMaintStageBudget) || inflight.Load() != 0 || second.Load() == 0 {
		t.Fatal("budget abort did not join the started pending window", p, len(es), e, inflight.Load(), second.Load())
	}
	p, es, e = s.stagePackWithin(tierHot, rows, r, fail, nil, -1, func() error { return context.Canceled }, nil, borrow)
	if p != "" || len(es) != 0 || !errors.Is(e, context.Canceled) || inflight.Load() != 0 {
		t.Fatal("normal cancellation did not unwind", p, len(es), e, inflight.Load())
	}
	last, e := os.ReadDir(tierTmpDir(s.root, tierHot))
	mustOK(t, e)
	if len(first) != len(last) {
		t.Fatal("aborted staging left an extra temporary file")
	}
	t.Logf("MA1855 row records=%d pending_second=%d exact=true", n, second.Load())
	t.Run("actual-exclusive-owner", ma1832NativeExclusiveOwner)
}

func ma1832NativeExclusiveOwner(t *testing.T) {
	df56Writer(t, false)
	source, e := os.ReadFile(os.Getenv("LR596_CORPUS"))
	mustOK(t, e)
	for _, width := range []string{"fixed", "mixed", "wide"} {
		t.Run(width, func(t *testing.T) {
			n := 768
			if width == "wide" {
				n = 384
			}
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
				size := 64 << 10
				if width == "mixed" {
					size = ([]int{8, 32, 64, 128, 256})[i%5] << 10
				}
				if width == "wide" {
					size = 256 << 10
				}
				data := make([]byte, size)
				if width != "fixed" {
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
			start := time.Now()
			out, e := repackStore(root, repackOptions{TargetBytes: 12 << 20, MaxLivePercent: 99, Compress: false, Layout: layoutLocality})
			mustOK(t, e)
			ns := time.Since(start).Nanoseconds()
			runtime.ReadMemStats(&z)
			if out.PacksDeleted < 1 || out.RecordsCopied != 3*n/4 || out.PacksWritten < 3 {
				t.Fatal("root fixture did not carry exact valid set", out.PacksDeleted, out.RecordsCopied, out.PacksWritten)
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
			t.Logf("MA1855 native layout=%s ns=%d alloc=%d mallocs=%d copied=%d written=%d", width, ns, z.TotalAlloc-a.TotalAlloc, z.Mallocs-a.Mallocs, out.RecordsCopied, out.BytesWritten)
		})
	}
}

func TestMA1838RawCapacityBound(t *testing.T) {
	for _, lane := range []struct {
		n        int
		bytes    int64
		borrowed bool
	}{
		{64, 8 << 10, false}, {16, 64 << 10, true}, {64, 126 << 10, true}, {1, (8 << 20) + 1, false}, {1, 0, false}} {
		rows := make([]compactCandidate, lane.n)
		for i := range rows {
			rows[i].size = lane.bytes
		}
		var offsets [stageWindowRecords + 1]int
		n := rawStageWindowCapacity(rows, &offsets)
		if (n != 0) != lane.borrowed || n != rawStageWindowCapacity(rows, nil) {
			t.Fatal(lane, n)
		}
		if n > stageWindowBytes+stageWindowRecords*packRecordHeaderSize {
			t.Fatal("oversize raw slot", n)
		}
		if n != 0 && offsets[lane.n] != n {
			t.Fatal("wrong window end")
		}
	}
}
