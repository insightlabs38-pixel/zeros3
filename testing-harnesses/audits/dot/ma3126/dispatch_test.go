package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestMA3126ExactNativeAndV1(t *testing.T) {
	peer := newDF86Peer(t, "bkt")
	s, cfg := peer.srv.store, peer.cfg()
	key := "日本語/%#? name"
	for i := 0; i <= 24; i++ {
		_, e := s.PutObject("bkt", key, b4Body(3126+i, 512+i), "application/octet-stream", map[string]string{"type": "raw <&>"})
		mustOK(t, e)
	}
	mustOK(t, s.nsConsolidate(true))
	hist, _, e := s.ListVersions("bkt", key)
	mustOK(t, e)
	if len(hist) != 24 {
		t.Fatal("history fixture not retained")
	}
	pairs := 0
	for _, width := range []int{16, 256} {
		var items []nativeBatchObject
		for i := 0; i < width; i++ {
			k := fmt.Sprintf("group-%d/日本 #%d", width, i)
			_, e := s.PutObject("bkt", k, b4Body(i+444, 210+i), "text/plain", nil)
			mustOK(t, e)
			items = append(items, nativeBatchObject{Bucket: "bkt", Key: k})
		}
		items = append(items,
			nativeBatchObject{Bucket: "bkt", Key: key, RetainedVersion: hist[0].versionID},
			nativeBatchObject{Bucket: "bkt", Key: key, RetainedVersion: hist[17].versionID},
			nativeBatchObject{Bucket: "bkt", Key: key, RetainedVersion: "missing-version"},
			nativeBatchObject{Bucket: "bkt", Key: "absent"},
			nativeBatchObject{Bucket: "bkt", Key: ""},
			nativeBatchObject{Bucket: "absent-bucket", Key: key})
		expected := nativeBatchEnvelope[nativeBatchItem]{Version: nativeBatchVersion, Items: make([]nativeBatchItem, len(items))}
		for i, x := range items {
			q := url.Values{"bucket": {x.Bucket}, "key": {x.Key}, "retained-version": {x.RetainedVersion}}
			var w nativeBatchWriter
			peer.srv.ma3126OwnerDescribe(&w, &http.Request{URL: &url.URL{RawQuery: q.Encode()}})
			expected.Items[i] = w.item
		}
		rec := httptest.NewRecorder()
		writeSyncJSON(rec, http.StatusOK, expected)
		wire, e := json.Marshal(nativeBatchEnvelope[nativeBatchObject]{Version: nativeBatchVersion, Items: items})
		mustOK(t, e)
		resp, got, e := cfg.signAndDoLimit(context.Background(), http.MethodPost, nativeBatchDescribe, wire, map[string]string{"Content-Type": "application/json"}, maxNativeBatchBytes)
		mustOK(t, e)
		if resp.StatusCode != rec.Code || !bytes.Equal(rec.Body.Bytes(), got) {
			t.Fatal("signed typed envelope changed", resp.StatusCode)
		}
		for _, x := range items[len(items)-6:] {
			q := url.Values{"bucket": {x.Bucket}, "key": {x.Key}, "retained-version": {x.RetainedVersion}, "closure": {"1"}, "closure-bases": {"1"}}
			path := zeros3SyncObjectPath + "?" + q.Encode()
			resp, got, e := cfg.signAndDo(context.Background(), http.MethodGet, path, nil, nil)
			mustOK(t, e)
			rec := httptest.NewRecorder()
			peer.srv.ma3126OwnerDescribe(rec, httptest.NewRequest(http.MethodGet, path, nil))
			if resp.StatusCode != rec.Code || !bytes.Equal(rec.Body.Bytes(), got) {
				t.Fatal("signed v1 descriptor changed")
			}
			pairs++
		}
	}
	t.Logf("MA3126 exact signed native envelopes=2 v1 descriptors=%d", pairs)
}
