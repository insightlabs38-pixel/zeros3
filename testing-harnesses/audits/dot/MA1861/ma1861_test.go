//go:build linux

package main

import (
	"bytes"
	"crypto/md5"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestMA1861IntegratedCarry(t *testing.T) {
	kind := os.Getenv("MA1861_CASE")
	var n int
	var compress bool
	switch kind {
	case "short", "mixed":
		n = 768
	case "wide":
		n = 384
	case "plain":
		n = 512
		compress = true
	default:
		t.Fatal("unknown fixture", kind)
	}
	df56Writer(t, false)
	source, e := os.ReadFile(os.Getenv("LR596_CORPUS"))
	mustOK(t, e)
	if len(source) < 1<<20 {
		t.Fatal("missing source fixture")
	}
	root := t.TempDir()
	s, e := OpenStore(root)
	mustOK(t, e)
	mustOK(t, s.CreateBucket("b"))
	var comp *packCompressor
	if compress {
		comp = newPackCompressor()
	}
	b, e := s.newPackBuilder(tierHot, comp, n)
	mustOK(t, e)
	var ing ingestResult
	var whole []byte
	keep := map[[32]byte]struct{}{}
	for i := range n {
		size := 64 << 10
		switch kind {
		case "short":
			size = 8 << 10
		case "mixed":
			size = ([]int{8, 32, 64, 128, 256})[i%5] << 10
		case "wide":
			size = 256 << 10
		}
		body := make([]byte, size)
		off := i * 39877 % (len(source) - size)
		copy(body, source[off:off+size])
		binary.LittleEndian.PutUint64(body[:8], uint64(i))
		sum := sha256.Sum256(body)
		b.Add(sum, body)
		if i%4 != 0 {
			keep[sum] = struct{}{}
			ing.chunks = append(ing.chunks, chunkRef{SHA256: hex.EncodeToString(sum[:]), Length: int64(size)})
			whole = append(whole, body...)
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
	runtime.GC()
	var a, z runtime.MemStats
	var c0, c1 syscall.Rusage
	runtime.ReadMemStats(&a)
	mustOK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &c0))
	start := time.Now()
	out, e := repackStore(root, repackOptions{TargetBytes: 12 << 20, MaxLivePercent: 99, Compress: compress, Layout: layoutLocality})
	ns := time.Since(start).Nanoseconds()
	mustOK(t, e)
	mustOK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &c1))
	runtime.ReadMemStats(&z)
	if out.RecordsCopied != len(keep) || out.PacksDeleted == 0 || out.PacksWritten == 0 || compress && out.PlainTransported == 0 {
		t.Fatal("native scope not exercised", out.RecordsCopied, out.PacksDeleted, out.PacksWritten, out.PlainTransported)
	}
	s, e = OpenStore(root)
	mustOK(t, e)
	defer s.Close()
	var packed []string
	for _, p := range s.packSnap().packs {
		if p.open {
			continue
		}
		_, rows, e := loadPackFile(p.path)
		mustOK(t, e)
		if slices.ContainsFunc(rows, func(r packEntry) bool { _, ok := keep[r.sha]; return ok }) {
			packed = append(packed, p.id)
		}
	}
	if len(packed) != out.PacksWritten {
		t.Fatal("physical record-bearing packs differ", len(packed), out.PacksWritten)
	}
	slices.Sort(packed)
	digest := sha256.Sum256([]byte(strings.Join(packed, "\n")))
	h, sig := newTestServerAndSignerFor(t, s)
	for _, off := range []int{0, len(whole) / 2, len(whole) - 4096} {
		uri := "/b/visible"
		q := httptest.NewRequest(http.MethodGet, uri, nil)
		q.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", off, off+4095))
		signTestRequest(t, q, sig, uri, "", nil, time.Now(), nil)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, q)
		if w.Code != 206 || !bytes.Equal(w.Body.Bytes(), whole[off:off+4096]) {
			t.Fatal("signed range differed", off, w.Code)
		}
	}
	cpu := c1.Utime.Nano() + c1.Stime.Nano() - c0.Utime.Nano() - c0.Stime.Nano()
	t.Logf("MA1861 row case=%s ns=%d cpu_ns=%d alloc=%d mallocs=%d written=%d packs=%d records=%d plain=%d digest=%x", kind, ns, cpu, z.TotalAlloc-a.TotalAlloc, z.Mallocs-a.Mallocs, out.BytesWritten, out.PacksWritten, out.RecordsCopied, out.PlainTransported, digest)
}
