package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestMA4700SignedWideCompletion(t *testing.T) {
	srv, _, cfg0, closeFn := newForkTestServer(t, "src", "dst")
	defer closeFn()
	if _, e := srv.store.PutObject("src", "present", []byte("exact payload"), "text/plain", nil); e != nil {
		t.Fatal(e)
	}
	ts := httptest.NewServer(srv)
	defer ts.Close()
	cfg := cfg0("dst")
	signer := testSigner{accessKey: cfg.Creds.AccessKeyID, secretKey: cfg.Creds.SecretAccessKey, region: cfg.Region}
	for _, width := range []int{1, 31, 32, 128} {
		req := nsBatchRequest{Version: nativeBatchVersion, Op: "fork", SourceBucket: "src", DestBucket: "dst", Token: fmt.Sprintf("ma4700-%d", width), Seq: 1, Epoch: srv.nsBatches.currentEpoch()}
		expected := 0
		for i := range width {
			k := "present"
			if i%7 == 6 {
				k = "missing"
			} else {
				expected++
			}
			req.Items = append(req.Items, nsBatchEntry{Source: k, Dest: fmt.Sprintf("w%d/%03d", width, i)})
		}
		send := func() (int, []byte) {
			p, e := json.Marshal(req)
			if e != nil {
				t.Fatal(e)
			}
			return doSyncRequest(t, ts.Client(), ts.URL, signer, http.MethodPost, nativeBatchNamespace, p)
		}
		status, first := send()
		if status != http.StatusOK {
			t.Fatalf("width %d initial failure %d %q", width, status, first)
		}
		var result nsBatchReply
		if e := json.Unmarshal(first, &result); e != nil || len(result.Items) != width {
			t.Fatalf("bad reply %d %v", width, e)
		}
		n := 0
		for i, o := range result.Items {
			switch i % 7 {
			case 6:
				if o.Stage != "source" || o.Status != 404 {
					t.Fatalf("missing reply %d %+v", i, o)
				}
			default:
				if o.Stage != "done" || o.VersionID == "" || o.Size != 13 {
					t.Fatalf("present reply %d %+v", i, o)
				}
				n++
			}
		}
		if n != expected {
			t.Fatal("missing committed objects")
		}
		want, e := json.Marshal(result)
		if e != nil || !bytes.Equal(want, first) {
			t.Fatal("wire canonical encoding differs", e)
		}
		for i := 1; i <= 3; i++ {
			req.Attempt = i
			status, got := send()
			if status != http.StatusOK || !bytes.Equal(got, first) {
				t.Fatalf("width %d retry %d output differs", width, i)
			}
		}
		srv.nsBatches.mu.Lock()
		_, encoded := srv.nsBatches.runs[req.Token].reply.([]byte)
		srv.nsBatches.mu.Unlock()
		if encoded != (width >= 32) {
			t.Fatal("unexpected completion representation", width)
		}
		gotVersion, cur, e := srv.store.ListVersions("dst", req.Items[0].Dest)
		if e != nil || len(gotVersion) != 0 || cur == nil || cur.manifestUUID != result.Items[0].VersionID {
			t.Fatalf("replayed committed state changed: %d %v", len(gotVersion), e)
		}
	}
}
