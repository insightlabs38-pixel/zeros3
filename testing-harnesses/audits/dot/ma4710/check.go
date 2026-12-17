package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestMA4710SignedWideCompletion(t *testing.T) {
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
		req := nsBatchRequest{Version: nativeBatchVersion, Op: "fork", SourceBucket: "src", DestBucket: "dst", Token: fmt.Sprintf("ma4710-%d", width), Seq: 1, Epoch: srv.nsBatches.currentEpoch()}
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
		if encoded {
			t.Fatal("unexpected completion representation", width)
		}
		gotVersion, cur, e := srv.store.ListVersions("dst", req.Items[0].Dest)
		if e != nil || len(gotVersion) != 0 || cur == nil || cur.manifestUUID != result.Items[0].VersionID {
			t.Fatalf("replayed committed state changed: %d %v", len(gotVersion), e)
		}
	}
}

func TestMA4710ShapeGuard(t *testing.T) {
	for _, shape := range []string{"mostly-skip", "shared-error", "shared-version"} {
		var cache nsBatchTable
		req := nsBatchRequest{Token: "capacity-fixture", Seq: 1, Epoch: cache.currentEpoch()}
		reply := nsBatchReply{Version: nativeBatchVersion, Epoch: req.Epoch, Items: make([]nsBatchOutcome, 128)}
		shared := json.RawMessage(`{"code":"NoSuchSnapshot","message":"fixture snapshot is unavailable"}`)
		v := strings.Repeat("v", 36)
		for i := range reply.Items {
			switch shape {
			case "mostly-skip":
				reply.Items[i] = nsBatchOutcome{Stage: "skip"}
			case "shared-error":
				reply.Items[i] = nsBatchOutcome{Stage: "snapshot", Status: 404, Body: shared}
			case "shared-version":
				reply.Items[i] = nsBatchOutcome{Stage: "done", VersionID: v, Size: 4096, Chunks: 1, Unchanged: true}
			}
		}
		want, e := json.Marshal(reply)
		if e != nil {
			t.Fatal(e)
		}
		initial, status, _, e := cache.run(context.Background(), req, func() nsBatchReply { return reply })
		if status != 200 || e != nil {
			t.Fatal(status, e)
		}
		if wire, ok := initial.([]byte); !ok || !bytes.Equal(wire, want) {
			t.Fatal("initial encoding differs", shape)
		}
		req.Attempt = 1
		replay, status, _, e := cache.run(context.Background(), req, func() nsBatchReply { t.Fatal("completion executed twice"); return reply })
		if status != 200 || e != nil {
			t.Fatal(status, e)
		}
		wire, encoded := replay.([]byte)
		if encoded != (shape == "mostly-skip") {
			t.Fatal("unsafe retention choice", shape)
		}
		if !encoded {
			wire, e = json.Marshal(replay)
		}
		if e != nil || !bytes.Equal(wire, want) {
			t.Fatal("replay encoding differs", shape, e)
		}
	}
}
