package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"runtime"
	"syscall"
	"testing"
	"time"
)

type ma4898Repeat struct {
	block     []byte
	remaining int64
	at        int
}

func (r *ma4898Repeat) Read(p []byte) (int, error) {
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

func ma4898CPU(t *testing.T) int64 {
	t.Helper()
	var u syscall.Rusage
	mustOK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &u))
	return u.Utime.Nano() + u.Stime.Nano()
}
func TestMA4898UnchangedNativePlanLiveness(t *testing.T) {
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
		put(f, initKey, &ma4898Repeat{block: block, remaining: logical}, logical)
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
	old := compactSkipWindowMA4898.Load()
	defer compactSkipWindowMA4898.Store(old)
	var proof nsReplicateResult
	for round := -1; round < 5; round++ {
		for k := range 3 {
			arm := (round + k + 3) % 3
			compactSkipWindowMA4898.Store(arm == 1)
			runtime.GC()
			var before, after runtime.MemStats
			runtime.ReadMemStats(&before)
			w := nativeReplWindow{objects: keys}
			start, cpu := time.Now(), ma4898CPU(t)
			mustOK(t, planNativeReplWindow(cfg, &w))
			wall := time.Since(start).Nanoseconds()
			cpu = ma4898CPU(t) - cpu
			runtime.GC()
			runtime.ReadMemStats(&after)
			if len(w.want) != 0 || len(w.commits) != 0 || len(w.failures) != 0 || len(w.skipped)+w.skipCountMA4898 != len(keys) {
				t.Fatal("wrong unchanged decision")
			}
			if arm == 1 && len(w.skipped) != 0 || arm != 1 && w.skipCountMA4898 != 0 {
				t.Fatal("wrong accumulation path")
			}
			var result nsReplicateResult
			delivered, e := runNativeReplWindow(cfg, syncDiscoveryResponse{}, syncDiscoveryResponse{}, 1, &w, nil, &result)
			mustOK(t, e)
			if arm == 0 {
				proof = result
			}
			if !reflect.DeepEqual(result, proof) && round >= 0 || result.Replicated != len(keys) || result.Stats.Unchanged != len(keys) ||
				result.Stats.LogicalBytes != int64(len(keys))*logical || result.Stats.TotalChunks < 15000 ||
				result.Stats.TotalChunks != result.Stats.ChunksReused || len(delivered) != 0 || result.Stats.UploadedBytes != 0 {
				t.Fatalf("unchanged reporting changed: %+v", result)
			}
			if round >= 0 {
				t.Logf("MA4898 n=%d r=%d arm=%d refs=%d live=%d alloc=%d cpu_ns=%d ns=%d", len(keys), round, arm, result.Stats.TotalChunks,
					int64(after.HeapAlloc)-int64(before.HeapAlloc), after.TotalAlloc-before.TotalAlloc, cpu, wall)
			}
			runtime.KeepAlive(&w)
		}
	}
	put(fixture{dst.store, "to"}, keys[0].Key, bytes.NewReader([]byte("mutated")), 7)
	var original, compact nativeReplWindow
	original.objects = keys
	compact.objects = keys
	compactSkipWindowMA4898.Store(false)
	mustOK(t, planNativeReplWindow(cfg, &original))
	compactSkipWindowMA4898.Store(true)
	mustOK(t, planNativeReplWindow(cfg, &compact))
	ab, e := json.Marshal(original.commits)
	mustOK(t, e)
	bb, e := json.Marshal(compact.commits)
	mustOK(t, e)
	if len(original.commits) != 1 || len(compact.commits) != 1 || !bytes.Equal(ab, bb) ||
		!reflect.DeepEqual(original.want, compact.want) || !reflect.DeepEqual(original.missing, compact.missing) ||
		len(original.failures) != 0 || len(compact.failures) != 0 || len(original.skipped) != compact.skipCountMA4898 {
		t.Fatal("mixed case decisions changed")
	}
}
