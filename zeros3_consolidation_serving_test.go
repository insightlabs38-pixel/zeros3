package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"
)

type peerTransportMA4778 func(*http.Request) (*http.Response, error)

func (f peerTransportMA4778) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestConsolidationReplayPayloadSignature(t *testing.T) {
	old := peerRetryDelay
	peerRetryDelay = 1 * time.Nanosecond
	defer func() { peerRetryDelay = old }()
	for _, n := range []int{0, 8 << 20} {
		body := make([]byte, n)
		for i := range body {
			body[i] = byte(i ^ (i >> 8))
		}
		sum := sha256.Sum256(body)
		want := hex.EncodeToString(sum[:])
		for _, stream := range []bool{false, true} {
			for _, retry := range []bool{false, true} {
				tries := 0
				current := 0
				cfg := syncClientConfig{Endpoint: "http://local.invalid", Region: "us-east-1", Creds: Credentials{AccessKeyID: "AKIAMA4778LOCALFIXTURE", SecretAccessKey: "MA4778SignedFixture0123456789012345"}}
				server := &Server{creds: cfg.Creds, region: cfg.Region}
				cfg.HTTPClient = &http.Client{Transport: peerTransportMA4778(func(r *http.Request) (*http.Response, error) {
					tries++
					current++
					if _, e := server.authenticateHeader(r, r.URL.EscapedPath(), r.URL.RawQuery); e != nil {
						return nil, e
					}
					if r.Header.Get("X-Amz-Content-Sha256") != want || !strings.HasPrefix(r.Header.Get("Authorization"), "AWS4-HMAC-SHA256") || r.ContentLength != int64(n) {
						return nil, fmt.Errorf("unexpected exact digest/signature framing: %s %d", r.Header.Get("X-Amz-Content-Sha256"), r.ContentLength)
					}
					if r.Body != nil {
						// Check first and last bytes of the reader, and preserve the
						// transport's obligation to close it before the caller reuses body.
						var b [1]byte
						if n > 0 {
							if _, e := io.ReadFull(r.Body, b[:]); e != nil || b[0] != body[0] {
								return nil, fmt.Errorf("bad request head %v", e)
							}
							if _, e := io.CopyN(io.Discard, r.Body, int64(n-2)); e != nil {
								return nil, e
							}
							if _, e := io.ReadFull(r.Body, b[:]); e != nil || b[0] != body[n-1] {
								return nil, fmt.Errorf("bad request tail %v", e)
							}
						}
						if e := r.Body.Close(); e != nil {
							return nil, e
						}
					}
					status := http.StatusOK
					if retry && current == 1 {
						status = http.StatusServiceUnavailable
					}
					return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader("OK")), ContentLength: 2, Header: make(http.Header)}, nil
				})}
				for range 6 {
					current = 0
					if stream {
						resp, wait, e := cfg.signAndDoBody(context.Background(), http.MethodPost, zeros3BulkUploadPath, body, nil)
						if e != nil || resp == nil || resp.StatusCode != 200 {
							t.Fatal("stream response", resp, e)
						}
						got, e := io.ReadAll(resp.Body)
						resp.Body.Close()
						wait()
						if e != nil || !bytes.Equal(got, []byte("OK")) {
							t.Fatal("stream response body", e)
						}
					} else {
						resp, got, e := cfg.signAndDoLimit(context.Background(), http.MethodPost, zeros3BulkUploadPath, body, nil, 512)
						if e != nil || resp == nil || resp.StatusCode != 200 || !bytes.Equal(got, []byte("OK")) {
							t.Fatal("buffered response", resp, e)
						}
					}
				}
				wantTries := 6
				if retry {
					wantTries = 12
				}
				if tries != wantTries {
					t.Fatalf("attempts %d want %d", tries, wantTries)
				}
				t.Logf("MA4778 bytes=%d stream=%t retry=%t exact_attempts=%d", n, stream, retry, tries)
			}
		}
	}
}

func TestConsolidationConcurrentDelete(t *testing.T) {
	root := t.TempDir()
	s, e := OpenStore(root)
	if e != nil {
		t.Fatal(e)
	}
	defer func() {
		if s != nil {
			s.Close()
		}
	}()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	const workers = 12
	const width = 37
	var keys [workers][]string
	for w := range workers {
		for i := range width {
			k := fmt.Sprintf("group/%02d/%03d", w, i)
			keys[w] = append(keys[w], k)
			if i%3 != 0 {
				if _, e = s.PutObject("b", k, []byte(k), "text/plain", nil); e != nil {
					t.Fatal(e)
				}
			}
		}
	}
	c := Credentials{AccessKeyID: "AKIAMA4786SIGNEDFIXTURE", SecretAccessKey: "MA4786LocalSignedFixture0123456789"}
	srv := NewServer(s, c, "us-east-1")
	begin := make(chan struct{})
	var group sync.WaitGroup
	for w := range workers {
		group.Add(1)
		go func() {
			defer group.Done()
			<-begin
			body := deleteRequestXML(false, keys[w]...)
			r := httptest.NewRequest(http.MethodPost, "/b?delete", bytes.NewReader(body))
			sum := sha256.Sum256(body)
			if e := signSigV4Request(r, c, "us-east-1", hex.EncodeToString(sum[:]), time.Now()); e != nil {
				t.Error(e)
				return
			}
			out := httptest.NewRecorder()
			srv.ServeHTTP(out, r)
			var result deleteResultXML
			if e := xml.Unmarshal(out.Body.Bytes(), &result); e != nil || out.Code != 200 || len(result.Deleted) != width || len(result.Errors) != 0 {
				t.Errorf("reply group=%d code=%d parsed=%+v err=%v", w, out.Code, result, e)
				return
			}
			for i, d := range result.Deleted {
				if d.Key != keys[w][i] {
					t.Errorf("reply changed order group=%d row=%d", w, i)
				}
			}
		}()
	}
	close(begin)
	group.Wait()
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s = nil
	s, e = OpenStore(root)
	if e != nil {
		t.Fatal(e)
	}
	p, e := s.ListObjectsV2("b", "", "", "", 1000)
	if e != nil || len(p.contents) != 0 {
		t.Fatalf("some acknowledged deletes missing after reopen: %d %v", len(p.contents), e)
	}
	v, e := s.Verify(true)
	if e != nil || !v.OK() {
		t.Fatalf("deep verify after concurrent deletes: %+v %v", v, e)
	}
}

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

func TestConsolidationSkippedWindowAccounting(t *testing.T) {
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

func TestConsolidationEnvelopeAccountingEdges(t *testing.T) {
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

type ma4896Writer struct {
	headers               http.Header
	status, calls, failAt int
	short                 bool
	bytes.Buffer
}

func (w *ma4896Writer) Header() http.Header {
	if w.headers == nil {
		w.headers = make(http.Header)
	}
	return w.headers
}
func (w *ma4896Writer) WriteHeader(n int) {
	if w.status != 0 {
		panic("redundant write header")
	}
	w.status = n
}
func (w *ma4896Writer) Write(p []byte) (int, error) {
	if len(p) > compactSyncDescribeBuffer {
		panic("writer exceeded its buffer")
	}
	w.calls++
	if w.calls == w.failAt {
		if w.short {
			return w.Buffer.Write(p[:len(p)/2])
		}
		return 0, io.ErrClosedPipe
	}
	return w.Buffer.Write(p)
}

func TestConsolidationBoundedWriterAndRefusal(t *testing.T) {
	const count = minCompactSyncDescribeChunks + 111
	var sm servedManifest
	sm.sums = genRandomBytes(3764, count*32)
	reply := syncObjectDescriptor{Metadata: map[string]string{"é<&": "\t-\n<>&"}, Key: "escaped\n<>&"}
	sm.ends = make([]int64, count)
	for i := range sm.ends {
		sm.ends[i] = sm.start(i) + int64(i%8)*(1<<31) + (int64(i) % 111)
	}
	want := reply
	want.Chunks = make([]syncChunkDescriptor, count)
	for i, r := range sm.manifest().Chunks {
		want.Chunks[i] = syncChunkDescriptor{SHA256: r.SHA256, Length: r.Length}
	}
	stock, err := json.Marshal(want)
	mustOK(t, err)
	var w ma4896Writer
	if !writeCompactSyncDescribe(&w, reply, &sm) || w.calls < 3 || w.status != 200 ||
		w.Header().Get("Content-Length") != fmt.Sprint(len(stock)) || !bytes.Equal(w.Bytes(), stock) {
		t.Fatal("bounded direct response differed")
	}
	for _, short := range []bool{false, true} {
		for _, cut := range []int{1, 2, w.calls} {
			f := ma4896Writer{failAt: cut, short: short}
			if !writeCompactSyncDescribe(&f, reply, &sm) || f.calls != cut || !bytes.HasPrefix(stock, f.Bytes()) {
				t.Fatal("continued or retried a partially written response")
			}
		}
	}
	for _, refusal := range []struct {
		h syncObjectDescriptor
		m *servedManifest
	}{
		{reply, &servedManifest{}},
		{syncObjectDescriptor{Key: strings.Repeat("<", 6000)}, &sm},
		// Only length is consulted in the sizing pass. Assert an over-limit
		// description never touches the writer or enters the emission pass.
		{reply, &servedManifest{ends: make([]int64, maxPeerResponseBytes/80)}},
	} {
		var f ma4896Writer
		if writeCompactSyncDescribe(&f, refusal.h, refusal.m) || f.calls != 0 || f.status != 0 || len(f.headers) != 0 {
			t.Fatal("refusal wrote headers or body")
		}
	}
}

type ma4896NativeShortWriter struct {
	headers           http.Header
	code, calls, stop int
	bytes.Buffer
}

func (w *ma4896NativeShortWriter) Header() http.Header {
	if w.headers == nil {
		w.headers = make(http.Header)
	}
	return w.headers
}
func (w *ma4896NativeShortWriter) WriteHeader(c int) {
	if w.code != 0 {
		panic("repeated header")
	}
	w.code = c
}
func (w *ma4896NativeShortWriter) Write(p []byte) (int, error) {
	w.calls++
	if len(p) > 32<<10 {
		panic("unbounded native envelope write")
	}
	if w.calls == w.stop {
		return w.Buffer.Write(p[:len(p)/2])
	}
	return w.Buffer.Write(p)
}
func TestConsolidationWriterBounds(t *testing.T) {
	out, _ := json.Marshal(strings.Repeat("é<&", 30000))
	items := []nativeBatchItem{{Status: 200, Body: out}, {Status: 404, Body: json.RawMessage(`{"code":"missing","message":"not found"}`)}, {Status: 500}}
	want, e := json.Marshal(nativeBatchEnvelope[nativeBatchItem]{Version: nativeBatchVersion, Items: items})
	mustOK(t, e)
	var w ma4896NativeShortWriter
	if !writeNativeDescribeEnvelope(&w, items) || !bytes.Equal(w.Bytes(), want) || w.Header().Get("Content-Length") != fmt.Sprint(len(want)) || w.calls < 4 {
		t.Fatal("typed bytes changed")
	}
	for _, stop := range []int{1, 4, w.calls} {
		short := ma4896NativeShortWriter{stop: stop}
		if !writeNativeDescribeEnvelope(&short, items) || short.calls != stop || !bytes.HasPrefix(want, short.Bytes()) {
			t.Fatal("partial writer received invalid fallback")
		}
	}
}

func TestConsolidationSmallBodyGrouping(t *testing.T) {
	typed, e := json.Marshal(syncObjectDescriptor{Bucket: "work", Key: "<one>", Metadata: map[string]string{"test": strings.Repeat("é<&", 60)}, Chunks: []syncChunkDescriptor{{SHA256: strings.Repeat("a", 64), Length: 74312}}})
	mustOK(t, e)
	const n = 431
	items := make([]nativeBatchItem, n)
	for i := range items {
		items[i] = nativeBatchItem{Status: 200, Body: typed}
	}
	for _, mixed := range []bool{false, true} {
		if mixed {
			huge, e := json.Marshal(strings.Repeat("x", 4811))
			mustOK(t, e)
			items[200].Body = huge
		}
		want, e := json.Marshal(nativeBatchEnvelope[nativeBatchItem]{Version: nativeBatchVersion, Items: items})
		mustOK(t, e)
		if len(want) < 128<<10 {
			t.Fatal("small-item total did not reach the stream gate")
		}
		var w ma4896NativeShortWriter
		if !writeNativeDescribeEnvelope(&w, items) || !bytes.Equal(w.Bytes(), want) || w.Header().Get("Content-Length") != fmt.Sprint(len(want)) {
			t.Fatal("changed exact native envelope")
		}
		expect := (len(want) + (32 << 10) - 1) / (32 << 10)
		if mixed {
			expect = 3*len(items) + 2
		}
		if w.calls != expect {
			t.Fatalf("wrong isolation: mixed=%t calls=%d want=%d", mixed, w.calls, expect)
		}
		for _, stop := range []int{1, 3, expect} {
			short := ma4896NativeShortWriter{stop: stop}
			if !writeNativeDescribeEnvelope(&short, items) || short.calls != stop || !bytes.HasPrefix(want, short.Bytes()) {
				t.Fatal("replayed or continued after partial changed close")
			}
		}
	}
}
