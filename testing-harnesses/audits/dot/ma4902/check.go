package main

import (
	"bytes"
	"encoding/json"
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

type ma4902Repeat struct {
	block     []byte
	remaining int64
	at        int
}

func (r *ma4902Repeat) Read(p []byte) (int, error) {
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

func ma4902CPU(t *testing.T) int64 {
	t.Helper()
	var u syscall.Rusage
	mustOK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &u))
	return u.Utime.Nano() + u.Stime.Nano()
}
func TestMA4902SignedCommitSizing(t *testing.T) {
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
		put(f, initKey, &ma4902Repeat{block: block, remaining: logical}, logical)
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
	for _, k := range keys {
		func() {
			defer dst.store.beginOp()()
			_, _, e := dst.store.CopyObject(CopyObjectRequest{SrcBucket: "to", SrcKey: initKey, DstBucket: "to", DstKey: k.Key, Directive: metadataDirectiveReplace,
				ContentType: "application/octet-stream", Metadata: map[string]string{"changed": "<&é\t\n"}})
			mustOK(t, e)
		}()
	}
	defer boundedNativeCommitSizingMA4902.Store(false)
	var baseline []byte
	for round := -1; round < 5; round++ {
		for k := range 3 {
			arm := (round + k + 3) % 3
			boundedNativeCommitSizingMA4902.Store(arm == 1)
			runtime.GC()
			var a, b runtime.MemStats
			runtime.ReadMemStats(&a)
			hits := nativeSizingHitsMA4902.Load()
			w := nativeReplWindow{objects: keys}
			start, cpu := time.Now(), ma4902CPU(t)
			mustOK(t, planNativeReplWindow(cfg, &w))
			wall := time.Since(start).Nanoseconds()
			cpu = ma4902CPU(t) - cpu
			runtime.ReadMemStats(&b)
			needed := int64(0)
			if arm == 1 {
				needed = 1
			}
			if nativeSizingHitsMA4902.Load()-hits != needed || len(w.commits) != len(keys) || len(w.skipped) != 0 || len(w.want) != 0 || len(w.failures) != 0 {
				t.Fatal("changed planning or wrong sized branch")
			}
			for _, c := range w.commits {
				if !c.IfUnchanged || c.ExpectAbsent || c.ExpectedETag == "" {
					t.Fatal("lost commit precondition")
				}
			}
			full, e := json.Marshal(nativeBatchEnvelope[syncCommitRequest]{Version: nativeBatchVersion, Items: w.commits})
			mustOK(t, e)
			n, ok := exactNativeCommitEnvelopeMA4902(w.commits)
			if !ok || len(full) != n || n < 2<<20 {
				t.Fatal("wrong native commit sizing or fixture not wide")
			}
			if baseline != nil && !bytes.Equal(full, baseline) {
				t.Fatal("changed planned commit envelope")
			}
			baseline = full
			if round >= 0 {
				t.Logf("MA4902 n=%d r=%d arm=%d bytes=%d alloc=%d cpu_ns=%d ns=%d", len(keys), round, arm, n, b.TotalAlloc-a.TotalAlloc, cpu, wall)
			}
		}
	}
}

func TestMA4902EnvelopeAccountingEdges(t *testing.T) {
	chunk := syncChunkDescriptor{SHA256: strings.Repeat("b", 64), Length: 65537}
	head := syncCommitRequest{Protocol: 1, Key: "é<&/\\\n", Metadata: map[string]string{"weird": "é\u2028&\n"}, IfUnchanged: true,
		ExpectedETag: "\"quoted\"", ObjectSHA256: strings.Repeat("a", 64), WitnessSession: "odd\tkey"}
	check := func(items []syncCommitRequest) int {
		want, e := json.Marshal(nativeBatchEnvelope[syncCommitRequest]{Version: nativeBatchVersion, Items: items})
		mustOK(t, e)
		got, yes := exactNativeCommitEnvelopeMA4902(items)
		if !yes || got != len(want) {
			t.Fatalf("sizing mismatch got=%d expected=%d", got, len(want))
		}
		return got
	}
	check(nil)
	check([]syncCommitRequest{})
	check([]syncCommitRequest{head})
	head.Chunks = []syncChunkDescriptor{}
	check([]syncCommitRequest{head})
	head.Chunks = []syncChunkDescriptor{chunk, {SHA256: chunk.SHA256, Length: 9}}
	check([]syncCommitRequest{head, head})
	one := []syncCommitRequest{head}
	head.Chunks = []syncChunkDescriptor{chunk}
	size1 := check([]syncCommitRequest{head})
	head.Chunks = nil
	nullBytes := check([]syncCommitRequest{head})
	entryBytes := size1 - nullBytes + 3
	n := (maxNativeBatchBytes - nullBytes + 3) / entryBytes
	refs := make([]syncChunkDescriptor, n+1)
	for i := range refs {
		refs[i] = chunk
	}
	one[0].Chunks = refs[:n]
	if check(one) > maxNativeBatchBytes {
		t.Fatal("near limit should fit")
	}
	one[0].Chunks = refs
	if check(one) <= maxNativeBatchBytes {
		t.Fatal("oversized envelope was not oversized")
	}
	one[0].Chunks = []syncChunkDescriptor{{SHA256: "short", Length: 1}}
	if _, ok := exactNativeCommitEnvelopeMA4902(one); ok {
		t.Fatal("invalid geometry should fall back")
	}
}
