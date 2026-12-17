package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

type ma4910Repeat struct {
	block     []byte
	remaining int64
	at        int
}

func (r *ma4910Repeat) Read(p []byte) (int, error) {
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

func TestMA4910SignedCommitSizing(t *testing.T) {
	for _, c := range []struct {
		condition, n, wide int
		enabled            bool
	}{{1, 2, 0, false}, {2, 16, 0, false}, {3, 16, 1, true}} {
		t.Run(fmt.Sprint(c.condition), func(t *testing.T) { ma4910Signed(t, c.condition, c.n, c.wide, c.enabled) })
	}
}
func ma4910Signed(t *testing.T, condition, count, wide int, enabled bool) {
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
	block := genRandomBytes(819013, 513<<10)
	const logical int64 = 104 << 20
	keys := make([]xmlContent, count)
	for i := range keys {
		keys[i].Key = fmt.Sprintf("wanted/é/%d", i)
	}
	seed := func(i int) string {
		if i < wide {
			return "internal-wide"
		}
		return "internal-small"
	}
	const smallSize = 74031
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
		put(f, "internal-small", bytes.NewReader(block[:smallSize]), smallSize)
		if wide != 0 {
			put(f, "internal-wide", &ma4910Repeat{block: block, remaining: logical}, logical)
		}
		for i, k := range keys {
			func() {
				defer f.s.beginOp()()
				_, _, e := f.s.CopyObject(CopyObjectRequest{SrcBucket: f.bucket, SrcKey: seed(i), DstBucket: f.bucket, DstKey: k.Key, Directive: metadataDirectiveCopy})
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
	for i, k := range keys {
		func() {
			defer dst.store.beginOp()()
			_, _, e := dst.store.CopyObject(CopyObjectRequest{SrcBucket: "to", SrcKey: seed(i), DstBucket: "to", DstKey: k.Key, Directive: metadataDirectiveReplace,
				ContentType: "application/octet-stream", Metadata: map[string]string{"changed": "<&é\t\n"}})
			mustOK(t, e)
		}()
	}
	w := nativeReplWindow{objects: keys}
	mustOK(t, planNativeReplWindow(cfg, &w))
	if len(w.commits) != len(keys) || len(w.skipped) != 0 || len(w.want) != 0 || len(w.failures) != 0 {
		t.Fatal("planning changed")
	}
	for _, c := range w.commits {
		if !c.IfUnchanged || c.ExpectAbsent || c.ExpectedETag == "" {
			t.Fatal("lost commit precondition")
		}
	}
	full, e := json.Marshal(nativeBatchEnvelope[syncCommitRequest]{Version: nativeBatchVersion, Items: w.commits})
	mustOK(t, e)
	n, ok := exactNativeCommitEnvelope(w.commits)
	if !ok || n != len(full) || useNativeCommitSizing(w.commits) != enabled {
		t.Fatal("guard or byte accounting differs")
	}
	last := w.commits
	reply, err := nativeBatchItems(b, nativeBatchCommit, last)
	mustOK(t, err)
	if len(reply) != count {
		t.Fatal("wrong native commit count")
	}
	for i, item := range reply {
		if item.Status != http.StatusOK {
			t.Fatalf("commit %d status %d", i, item.Status)
		}
		key := keys[i].Key
		for _, c := range []syncClientConfig{a, b} {
			path := (&url.URL{Path: "/" + c.Bucket + "/" + key}).EscapedPath()
			resp, data, e := c.signAndDo(t.Context(), http.MethodGet, path, nil, map[string]string{"Range": "bytes=11-2058"})
			mustOK(t, e)
			if resp.StatusCode != http.StatusPartialContent || !bytes.Equal(data, block[11:2059]) {
				t.Fatalf("bad signed range %d (%d bytes)", resp.StatusCode, len(data))
			}
		}
	}

}

func TestMA4910EnvelopeAccountingEdges(t *testing.T) {
	chunk := syncChunkDescriptor{SHA256: strings.Repeat("b", 64), Length: 65537}
	head := syncCommitRequest{Protocol: 1, Key: "é<&/\\\n", Metadata: map[string]string{"weird": "é\u2028&\n"}, IfUnchanged: true,
		ExpectedETag: "\"quoted\"", ObjectSHA256: strings.Repeat("a", 64), WitnessSession: "odd\tkey"}
	check := func(items []syncCommitRequest) int {
		want, e := json.Marshal(nativeBatchEnvelope[syncCommitRequest]{Version: nativeBatchVersion, Items: items})
		mustOK(t, e)
		got, yes := exactNativeCommitEnvelope(items)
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
	if _, ok := exactNativeCommitEnvelope(one); ok {
		t.Fatal("invalid geometry should fall back")
	}
}
