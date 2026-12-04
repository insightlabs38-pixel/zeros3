package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func ma21DescribeFixture(tb testing.TB, n int) (*Server, []byte, payloadCheck, []nativeBatchObject) {
	tb.Helper()
	s, e := OpenStore(tb.TempDir())
	if e != nil {
		tb.Fatal(e)
	}
	tb.Cleanup(func() { s.Close() })
	const bucket = "ma21-test"
	if e = s.CreateBucket(bucket); e != nil {
		tb.Fatal(e)
	}
	good := "test keys/+plus&equals=雪"
	ing, e := s.ingestStream(bytes.NewBufferString("fixture-data"), true, ingestOptions{})
	if e != nil {
		tb.Fatal(e)
	}
	if _, e = s.commitIngested(bucket, good, ing, "text/plain", map[string]string{"case": "case"}, putCondition{}); e != nil {
		tb.Fatal(e)
	}
	choices := []nativeBatchObject{{Bucket: bucket, Key: good}, {Bucket: bucket, Key: "absent+ & =/雪"}, {Bucket: bucket, Key: good, RetainedVersion: "unknown+x"}}
	items := make([]nativeBatchObject, n)
	for i := range items {
		items[i] = choices[i%len(choices)]
	}
	body, e := json.Marshal(nativeBatchEnvelope[nativeBatchObject]{Version: nativeBatchVersion, Items: items})
	if e != nil {
		tb.Fatal(e)
	}
	return &Server{store: s}, body, payloadCheck{signed: true, sha256: fmt.Sprintf("%x", sha256.Sum256(body))}, items
}
func TestMA21BatchMixedValues(t *testing.T) {
	srv, body, check, items := ma21DescribeFixture(t, 51)
	req := httptest.NewRequest(http.MethodPost, nativeBatchDescribe, bytes.NewReader(body))
	got := httptest.NewRecorder()
	srv.handleNativeBatch(got, req, nativeBatchDescribe, check)
	if got.Code != 200 {
		t.Fatal(got.Code, got.Body.String())
	}
	var out nativeBatchEnvelope[nativeBatchItem]
	if e := json.Unmarshal(got.Body.Bytes(), &out); e != nil || len(out.Items) != len(items) {
		t.Fatal(e, len(out.Items))
	}
	for i, p := range out.Items {
		want := 200
		if i%3 != 0 {
			want = 404
		}
		if p.Status != want {
			t.Fatal(i, p.Status, string(p.Body))
		}
		if i%3 == 0 {
			var d syncObjectDescriptor
			if e := json.Unmarshal(p.Body, &d); e != nil || d.Key != items[i].Key || d.Size != 12 || len(d.Chunks) != 1 || d.Metadata["case"] != "case" {
				t.Fatal(i, d, e)
			}
		}
	}
	// Replay stock's virtual HTTP request for each item against the exact
	// same store/manifest IDs. This preserves already canonical JSON bytes,
	// not just the decoded fields compared above.
	wantWire := nativeBatchEnvelope[nativeBatchItem]{Version: nativeBatchVersion, Items: make([]nativeBatchItem, len(items))}
	for i, item := range items {
		query := url.Values{"bucket": {item.Bucket}, "key": {item.Key}, "retained-version": {item.RetainedVersion}}
		var captured nativeBatchWriter
		srv.handleSyncDescribeObject(&captured, &http.Request{URL: &url.URL{RawQuery: query.Encode()}})
		wantWire.Items[i] = captured.item
	}
	wire, e := json.Marshal(wantWire)
	if e != nil || !bytes.Equal(got.Body.Bytes(), wire) {
		t.Fatalf("stock virtual requests produced different batch wire: %v", e)
	}
	t.Log("51 ordered responses and exact batch JSON bytes match stock virtual HTTP queries")
}
func BenchmarkMA21BatchDescribe(b *testing.B) {
	for _, n := range []int{1, 32, 256} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			srv, body, check, _ := ma21DescribeFixture(b, n)
			b.ReportAllocs()
			for b.Loop() {
				req := httptest.NewRequest(http.MethodPost, nativeBatchDescribe, bytes.NewReader(body))
				got := httptest.NewRecorder()
				srv.handleNativeBatch(got, req, nativeBatchDescribe, check)
				if got.Code != 200 {
					b.Fatal(got.Code, got.Body.String())
				}
			}
		})
	}
}
