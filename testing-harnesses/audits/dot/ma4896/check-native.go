package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"
)

type ma4896NativeRepeat struct {
	block     []byte
	remaining int64
	at        int
}

func (r *ma4896NativeRepeat) Read(p []byte) (int, error) {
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

func TestMA4896NativeDescribeFraming(t *testing.T) {
	srv, _, cfg, cleanup := newSnapshotTestServer(t, "b")
	defer cleanup()
	h2 := httptest.NewUnstartedServer(srv)
	h2.EnableHTTP2 = true
	h2.StartTLS()
	defer h2.Close()
	second := cfg
	second.Endpoint, second.HTTPClient = h2.URL, h2.Client()
	s := srv.store
	reqFor := func(asks []nativeBatchObject) []byte {
		b, e := json.Marshal(nativeBatchEnvelope[nativeBatchObject]{Version: nativeBatchVersion, Items: asks})
		mustOK(t, e)
		return b
	}
	key := "bodies/é<&/%/wide"
	small := "small"
	for _, v := range []struct {
		key string
		n   int64
	}{{small, 16 << 20}, {key, 192 << 20}} {
		func() {
			defer s.beginOp()()
			p, e := s.ingestStream(&ma4896NativeRepeat{block: genRandomBytes(v.n, 128<<10), remaining: v.n}, true, ingestOptions{size: v.n, overlapFlush: true})
			mustOK(t, e)
			_, e = s.commitIngested("b", v.key, p, "application/octet-stream", map[string]string{"meta": "<>&é\u2028\n\t"}, putCondition{})
			mustOK(t, e)
		}()
	}
	makeExpected := func(asks []nativeBatchObject) []byte {
		items := make([]nativeBatchItem, len(asks))
		for i, k := range asks {
			q := url.Values{"bucket": {k.Bucket}, "key": {k.Key}, "retained-version": {k.RetainedVersion}}
			res, raw, e := cfg.signAndDo(t.Context(), http.MethodGet, zeros3SyncObjectPath+"?"+q.Encode(), nil, nil)
			mustOK(t, e)
			items[i] = nativeBatchItem{Status: res.StatusCode, Body: raw}
		}
		out, e := json.Marshal(nativeBatchEnvelope[nativeBatchItem]{Version: nativeBatchVersion, Items: items})
		mustOK(t, e)
		return out
	}
	miss := nativeBatchObject{Bucket: "b", Key: "absent"}
	old := nativeBatchObject{Bucket: "b", Key: key}
	live := []nativeBatchObject{{Bucket: "b", Key: small}, old, miss}
	verify := func(asks []nativeBatchObject, wide bool) {
		want := makeExpected(asks)
		if (len(want) > 128<<10) != wide {
			t.Fatal("bad threshold fixture")
		}
		req := reqFor(asks)
		for i, c := range []syncClientConfig{cfg, second} {
			resp, raw, e := c.signAndDo(t.Context(), http.MethodPost, nativeBatchDescribe, req, nil)
			mustOK(t, e)
			if resp.StatusCode != 200 || resp.ProtoMajor != i+1 || !bytes.Equal(raw, want) {
				t.Fatal("exact native bytes or response headers changed")
			}
			if wide && resp.ContentLength != int64(len(want)) || !wide && resp.ContentLength != -1 {
				t.Fatalf("wrong buffered/wide framing: wide=%t proto=%d actual=%d expected body=%d", wide, resp.ProtoMajor, resp.ContentLength, len(want))
			}
			if wide {
				early, e := c.signAndDoStream(t.Context(), http.MethodPost, nativeBatchDescribe, req, nil)
				mustOK(t, e)
				var prefix [333]byte
				_, e = io.ReadFull(early.Body, prefix[:])
				_ = early.Body.Close()
				mustOK(t, e)
				if !bytes.Equal(prefix[:], want[:len(prefix)]) {
					t.Fatal("wrong early-close prefix")
				}
				res, raw, e := c.signAndDo(t.Context(), http.MethodPost, nativeBatchDescribe, req, nil)
				mustOK(t, e)
				if res.StatusCode != 200 || !bytes.Equal(raw, want) {
					t.Fatal("early close affected follow-up")
				}
			}
		}
	}
	verify(live, true)
	path := url.Values{"bucket": {"b"}, "key": {key}}
	request := &http.Request{Method: http.MethodGet, URL: &url.URL{RawQuery: path.Encode()}}
	var original, capture nativeBatchWriter
	srv.handleSyncDescribeObject(&original, request, false)
	srv.handleSyncDescribeObject(&capture, request, true)
	if original.item.Status != 200 || capture.item.Status != 200 || original.Header().Get("Content-Length") != "" ||
		capture.Header().Get("Content-Length") != fmt.Sprint(len(capture.item.Body)) ||
		cap(capture.item.Body) != len(capture.item.Body) || !bytes.Equal(original.item.Body, capture.item.Body) {
		t.Fatal("canonical compact native capture not exact-sized or not active")
	}
	verify([]nativeBatchObject{{Bucket: "b", Key: small}, miss}, false)
	func() {
		defer s.beginOp()()
		p, e := s.ingestStream(bytes.NewReader([]byte("replacement")), true, ingestOptions{size: 11})
		mustOK(t, e)
		_, e = s.commitIngested("b", key, p, "text/plain", nil, putCondition{})
		mustOK(t, e)
	}()
	rows, _, e := s.ListVersions("b", key)
	mustOK(t, e)
	if len(rows) != 1 {
		t.Fatal("missing historical version")
	}
	old.RetainedVersion = rows[0].versionID
	verify([]nativeBatchObject{old, miss, {Bucket: "b", Key: small}}, true)
	// Exercise the original complete-before-writer budget with exact bytes.
	one := makeExpected([]nativeBatchObject{old})
	var d nativeBatchEnvelope[nativeBatchItem]
	mustOK(t, json.Unmarshal(one, &d))
	width := (maxNativeBatchBytes - 1024) / (len(d.Items[0].Body) + 64)
	asks := make([]nativeBatchObject, width+1)
	for i := range asks {
		asks[i] = old
	}
	allowed, e := cfg.signAndDoStream(t.Context(), http.MethodPost, nativeBatchDescribe, reqFor(asks[:width]), nil)
	mustOK(t, e)
	exactLength := len(`{"version":3,"items":[]}`) + width*(len(d.Items[0].Body)+len(`{"status":200,"body":}`)) + width - 1
	var start [333]byte
	_, e = io.ReadFull(allowed.Body, start[:])
	_ = allowed.Body.Close()
	mustOK(t, e)
	if allowed.StatusCode != 200 || allowed.ContentLength != int64(exactLength) || !bytes.HasPrefix(start[:], []byte(`{"version":3,"items":[{"status":200,"body":`)) {
		t.Fatal("changed accepted native batch boundary")
	}
	r, b, e := cfg.signAndDo(t.Context(), http.MethodPost, nativeBatchDescribe, reqFor(asks), nil)
	mustOK(t, e)
	if r.StatusCode != 413 || !bytes.Contains(b, []byte(`"code":"BatchTooLarge"`)) {
		t.Fatal("changed native batch refusal")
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
func TestMA4896WriterBounds(t *testing.T) {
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

func TestMA4896SmallBodyGrouping(t *testing.T) {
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

func TestMA4896SignedSmallFanout(t *testing.T) {
	srv, _, cfg, cleanup := newSnapshotTestServer(t, "b")
	defer cleanup()
	h2 := httptest.NewUnstartedServer(srv)
	h2.EnableHTTP2 = true
	h2.StartTLS()
	defer h2.Close()
	signed := cfg
	signed.Endpoint, signed.HTTPClient = h2.URL, h2.Client()
	s := srv.store
	keys := make([]string, 48)
	wantItems := make([]nativeBatchItem, len(keys))
	for i := range keys {
		key := fmt.Sprintf("names/é<&/%d", i)
		keys[i] = key
		data := genRandomBytes(int64(6803+i), 113+i*3)
		func() {
			defer s.beginOp()()
			in, e := s.ingestStream(bytes.NewReader(data), true, ingestOptions{size: int64(len(data))})
			mustOK(t, e)
			_, e = s.commitIngested("b", key, in, "application/octet-stream", map[string]string{"wide": strings.Repeat("é<&\n", 39)}, putCondition{})
			mustOK(t, e)
		}()
		q := url.Values{"bucket": {"b"}, "key": {key}}
		r, bd, e := signed.signAndDo(t.Context(), http.MethodGet, zeros3SyncObjectPath+"?"+q.Encode(), nil, nil)
		mustOK(t, e)
		if r.StatusCode != 200 || len(bd) > 4<<10 {
			t.Fatal("wrong small source fixture")
		}
		wantItems[i] = nativeBatchItem{Status: r.StatusCode, Body: bd}
	}
	n := 481
	req := nativeBatchEnvelope[nativeBatchObject]{Version: nativeBatchVersion, Items: make([]nativeBatchObject, n)}
	expected := nativeBatchEnvelope[nativeBatchItem]{Version: nativeBatchVersion, Items: make([]nativeBatchItem, n)}
	for i := range n {
		selected := (i * 17) % len(keys)
		req.Items[i] = nativeBatchObject{Bucket: "b", Key: keys[selected]}
		expected.Items[i] = wantItems[selected]
	}
	payload, e := json.Marshal(req)
	mustOK(t, e)
	want, e := json.Marshal(expected)
	mustOK(t, e)
	if len(want) < 128<<10 {
		t.Fatal("wide fanout not exercised")
	}
	for i, c := range []syncClientConfig{cfg, signed} {
		resp, b, e := c.signAndDo(t.Context(), http.MethodPost, nativeBatchDescribe, payload, nil)
		mustOK(t, e)
		if resp.StatusCode != 200 || resp.ProtoMajor != i+1 || resp.ContentLength != int64(len(want)) || !bytes.Equal(b, want) {
			t.Fatal("signed tiny fanout envelope changed")
		}
	}
}

// A large valid geometry can exceed the *individual* native item ceiling,
// distinct from the aggregate limit. A compact emitter must still let the
// capture report the original nested 413, not reserve above the item cap
// or turn this case into a partially published outer envelope.
func TestMA4896SingleItemCeiling(t *testing.T) {
	const refs = maxNativeBatchBytes / 80
	sm := servedManifest{ends: make([]int64, refs), sums: make([]byte, refs*32)}
	for i := range sm.ends {
		sm.ends[i] = int64(i+1) * cdcMinChunkSize
	}
	if sm.ends[len(sm.ends)-1] > 5<<30 {
		t.Fatal("invalid fixture geometry")
	}
	h := syncObjectDescriptor{Protocol: zeros3SyncProtocolVersion, Key: "many-minimum-chunks", Size: sm.ends[len(sm.ends)-1]}
	var stock, compact nativeBatchWriter
	stock.WriteHeader(http.StatusOK)
	if n, e := stock.Write(make([]byte, maxNativeBatchBytes+1)); n != 0 || e == nil {
		t.Fatal("stock item limit not exercised")
	}
	if !writeCompactSyncDescribe(&compact, h, &sm) {
		t.Fatal("expected compact producer to start inner capture")
	}
	n, e := strconv.Atoi(compact.Header().Get("Content-Length"))
	mustOK(t, e)
	if n <= maxNativeBatchBytes || compact.item.Status != 413 ||
		compact.item.Status != stock.item.Status || !bytes.Equal(stock.item.Body, compact.item.Body) || cap(compact.item.Body) > maxNativeBatchBytes {
		t.Fatal("compact path changed the original nested oversize result")
	}
}
