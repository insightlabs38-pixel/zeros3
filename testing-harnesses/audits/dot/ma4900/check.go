package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

type ma4900Repeat struct {
	block     []byte
	remaining int64
	at        int
}

func (r *ma4900Repeat) Read(p []byte) (int, error) {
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

func TestMA4900SkippedWindowAccounting(t *testing.T) {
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
	keys := make([]xmlContent, 6)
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
		put(f, initKey, &ma4900Repeat{block: block, remaining: logical}, logical)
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
	var sourceManifest manifestV1
	_, sourceManifest, e := src.store.HeadObject("from", keys[0].Key)
	mustOK(t, e)
	chunks := len(sourceManifest.Chunks) * len(keys)
	if chunks < 12000 {
		t.Fatal("not an actual wide unchanged-plan fixture")
	}
	assertStats := func(r nsReplicateResult, same int) {
		t.Helper()
		if r.Replicated != len(keys) || r.Failed != 0 || r.Stats.Unchanged != same || r.Stats.LogicalBytes != int64(len(keys))*logical ||
			r.Stats.TotalChunks != chunks || r.Stats.ChunksReused != chunks || r.Stats.UniqueChunksUploaded != 0 || r.Stats.UploadedBytes != 0 ||
			r.Stats.BytesAvoided != r.Stats.LogicalBytes {
			t.Fatalf("changed batch accounting: %+v", r)
		}
	}
	var identical nsReplicateResult
	w := nativeReplWindow{objects: keys}
	mustOK(t, planNativeReplWindow(cfg, &w))
	if w.skippedCount != len(keys) || w.skippedChunks != chunks || w.skippedBytes != int64(len(keys))*logical ||
		len(w.commits) != 0 || len(w.want) != 0 || len(w.failures) != 0 {
		t.Fatal("unchanged decisions changed")
	}
	transfers, e := runNativeReplWindow(cfg, syncDiscoveryResponse{}, syncDiscoveryResponse{}, 1, &w, nil, &identical)
	mustOK(t, e)
	if len(transfers) != 0 {
		t.Fatal("unexpected transfer on equivalent keys")
	}
	assertStats(identical, len(keys))
	changed := keys[0].Key
	put(fixture{dst.store, "to"}, changed, bytes.NewReader([]byte("mutated")), 7)
	prev, _, e := dst.store.HeadObject("to", changed)
	mustOK(t, e)
	mixed := nativeReplWindow{objects: keys}
	mustOK(t, planNativeReplWindow(cfg, &mixed))
	if len(mixed.commits) != 1 || len(mixed.want) != 0 || len(mixed.failures) != 0 || mixed.skippedCount != len(keys)-1 ||
		mixed.commits[0].Key != changed || mixed.commits[0].ExpectedETag != prev.etag {
		t.Fatal("mixed window precondition or accounting changed")
	}
	var result nsReplicateResult
	transfers, e = runNativeReplWindow(cfg, syncDiscoveryResponse{}, syncDiscoveryResponse{}, 1, &mixed, nil, &result)
	mustOK(t, e)
	if len(transfers) != 0 {
		t.Fatal("unnecessary chunk transfer")
	}
	assertStats(result, len(keys)-1)
	path := (&url.URL{Path: "/to/" + changed}).EscapedPath()
	res, raw, e := b.signAndDo(t.Context(), http.MethodGet, path, nil, map[string]string{"Range": "bytes=0-4095"})
	mustOK(t, e)
	if res.StatusCode != 206 || !bytes.Equal(raw, block[:4096]) {
		t.Fatal("signed replay from changed destination differed")
	}
}
