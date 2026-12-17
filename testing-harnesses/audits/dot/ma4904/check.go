package main

import (
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"
)

type ma4904Repeat struct {
	block     []byte
	remaining int64
	at        int
}

func (r *ma4904Repeat) Read(p []byte) (int, error) {
	if r.remaining == 0 {
		return 0, io.EOF
	}
	n := int(min(int64(len(p)), r.remaining))
	for done := 0; done < n; {
		copied := copy(p[done:n], r.block[r.at:])
		done += copied
		r.at = (r.at + copied) % len(r.block)
	}
	r.remaining -= int64(n)
	return n, nil
}

func ma4904CPU(t *testing.T) int64 {
	t.Helper()
	var u syscall.Rusage
	mustOK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &u))
	return u.Utime.Nano() + u.Stime.Nano()
}
func TestMA4904NativeDigestReuse(t *testing.T) {
	src, _, a, closeA := newSnapshotTestServer(t, "from")
	defer closeA()
	dst, _, b, closeB := newSnapshotTestServer(t, "to")
	defer closeB()
	h1 := httptest.NewUnstartedServer(src)
	h1.EnableHTTP2 = true
	h1.StartTLS()
	defer h1.Close()
	h2 := httptest.NewUnstartedServer(dst)
	h2.EnableHTTP2 = true
	h2.StartTLS()
	defer h2.Close()
	a.Endpoint, a.HTTPClient, a.Bucket = h1.URL, h1.Client(), "from"
	b.Endpoint, b.HTTPClient, b.Bucket = h2.URL, h2.Client(), "to"
	block := genRandomBytes(919041, 320<<10)
	const logical int64 = 192 << 20
	keys := make([]xmlContent, 15)
	for i := range keys {
		keys[i].Key = fmt.Sprintf("wanted/é/%d", i)
	}
	const initKey = "internal-seed"
	type fixture struct {
		s      *Store
		bucket string
	}
	put := func(f fixture, key string, r io.Reader, n int64) {
		defer f.s.beginOp()()
		ing, e := f.s.ingestStream(r, true, ingestOptions{size: n, overlapFlush: true})
		mustOK(t, e)
		_, e = f.s.commitIngested(f.bucket, key, ing, "application/octet-stream", map[string]string{"metadata": "known<&é\u2028"}, putCondition{})
		mustOK(t, e)
	}
	for _, f := range []fixture{{src.store, "from"}, {dst.store, "to"}} {
		put(f, initKey, &ma4904Repeat{block: block, remaining: logical}, logical)
		for _, k := range keys {
			func() {
				defer f.s.beginOp()()
				_, _, e := f.s.CopyObject(CopyObjectRequest{SrcBucket: f.bucket, SrcKey: initKey, DstBucket: f.bucket, DstKey: k.Key, Directive: metadataDirectiveCopy})
				mustOK(t, e)
			}()
		}
	}
	for _, client := range []syncClientConfig{a, b} {
		path := zeros3SyncObjectPath + "?" + (url.Values{"bucket": {client.Bucket}, "key": {keys[0].Key}}).Encode()
		r, _, e := client.signAndDo(t.Context(), http.MethodGet, path, nil, nil)
		mustOK(t, e)
		if r.ProtoMajor != 2 || r.StatusCode != 200 {
			t.Fatal("bad signed peer fixture")
		}
	}
	cfg := namespaceReplicateConfig{Source: a, Dest: b, IfUnchanged: true, Workers: 1, NativeBatch: true}
	defer nativeDigestTrialMA4904.Store(0)
	for round := -1; round < 4; round++ {
		for j := range 4 {
			arm := (round + j + 4) % 4
			mode := arm
			if arm == 3 {
				mode = 0
			}
			nativeDigestTrialMA4904.Store(int32(mode))
			runtime.GC()
			var before, after runtime.MemStats
			runtime.ReadMemStats(&before)
			w := nativeReplWindow{objects: keys}
			start, cpu := time.Now(), ma4904CPU(t)
			mustOK(t, planNativeReplWindow(cfg, &w))
			wall := time.Since(start).Nanoseconds()
			cpu = ma4904CPU(t) - cpu
			// Measure planning allocations before the extra collection used
			// to estimate the still-retained window's live bytes.
			runtime.ReadMemStats(&after)
			allocation := after.TotalAlloc - before.TotalAlloc
			runtime.GC()
			runtime.ReadMemStats(&after)
			if len(w.want) != 0 || len(w.commits) != 0 || len(w.failures) != 0 || len(w.skipped) != len(keys) {
				t.Fatal("changed signed planning")
			}
			var result nsReplicateResult
			delivered, e := runNativeReplWindow(cfg, syncDiscoveryResponse{}, syncDiscoveryResponse{}, 1, &w, nil, &result)
			mustOK(t, e)
			if result.Replicated != len(keys) || result.Stats.Unchanged != len(keys) || result.Stats.LogicalBytes != int64(len(keys))*logical ||
				result.Stats.TotalChunks < 15000 || result.Stats.TotalChunks != result.Stats.ChunksReused || len(delivered) != 0 || result.Stats.UploadedBytes != 0 {
				t.Fatalf("changed reporting %+v", result)
			}
			if round >= 0 {
				t.Logf("MA4904 n=%d r=%d arm=%d refs=%d live=%d alloc=%d cpu_ns=%d ns=%d", len(keys), round, arm, result.Stats.TotalChunks,
					int64(after.HeapAlloc)-int64(before.HeapAlloc), allocation, cpu, wall)
			}
			runtime.KeepAlive(&w)
		}
	}
}

func TestMA4904ExactDigestErrors(t *testing.T) {
	for i := range 1024 {
		sum := sha256.Sum256([]byte(fmt.Sprint(i)))
		hex := fmt.Sprintf("%x", sum[:])
		upper := strings.ToUpper(hex)
		mixed := hex[:9] + strings.ToUpper(hex[9:39]) + hex[39:]
		for _, v := range []struct {
			s string
			n int64
		}{
			{hex, 1}, {upper, maxSyncChunkBytes}, {mixed, 60000},
			{hex, 0}, {hex, maxSyncChunkBytes + 1},
			{hex[2:], 1}, {hex[:10] + "g" + hex[11:], 1}, {hex[:10] + "g" + hex[11:60], -5},
		} {
			d, s, e := normalizedSyncDigest(v.s, v.n)
			for mode := int32(1); mode <= 2; mode++ {
				a, b, c := tryNativeDigestMA4904(v.s, v.n, mode)
				if d != a || s != b || fmt.Sprint(e) != fmt.Sprint(c) {
					t.Fatal("changed digest normalization/classification")
				}
			}
		}
	}
}
