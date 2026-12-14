package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"runtime"
	"testing"
	"time"
)

func TestMA3117TypedDispatch(t *testing.T) {
	defer ma3117Dispatch.Store(0)
	peer := newDF86Peer(t, "bkt")
	s := peer.srv.store
	cfg := peer.cfg()
	exact := 0
	for _, size := range []int{16, 256} {
		var rows []nativeBatchObject
		for i := 0; i < size; i++ {
			key := fmt.Sprintf("d-%d/日本%%%04d #? key", size, i)
			_, e := s.PutObject("bkt", key, b4Body(i+600, 480+i%31), "application/octet-stream", map[string]string{"audit": "<&日本"})
			mustOK(t, e)
			rows = append(rows, nativeBatchObject{Bucket: "bkt", Key: key})
		}
		key := rows[0].Key
		for i := 0; i < 9; i++ {
			_, e := s.PutObject("bkt", key, b4Body(i+1200, 484+i), "application/octet-stream", nil)
			mustOK(t, e)
		}
		mustOK(t, s.nsConsolidate(true))
		l, _, e := s.ListVersions("bkt", key)
		mustOK(t, e)
		if len(l) != 9 {
			t.Fatal("expected retained versions")
		}
		rows = append(rows, nativeBatchObject{Bucket: "bkt", Key: key, RetainedVersion: l[3].versionID},
			nativeBatchObject{Bucket: "bkt", Key: key, RetainedVersion: "not-found"},
			nativeBatchObject{Bucket: "bkt", Key: "absent"},
			nativeBatchObject{Bucket: "bkt", Key: ""},
			nativeBatchObject{Bucket: "absent-bucket", Key: key})
		body, e := json.Marshal(nativeBatchEnvelope[nativeBatchObject]{Version: nativeBatchVersion, Items: rows})
		mustOK(t, e)
		ma3117Dispatch.Store(0)
		resp, want, e := cfg.signAndDoLimit(context.Background(), http.MethodPost, nativeBatchDescribe, body, map[string]string{"Content-Type": "application/json"}, maxNativeBatchBytes)
		mustOK(t, e)
		if resp.StatusCode != 200 {
			t.Fatal("native describe capture failed", resp.StatusCode)
		}
		for rep, order := range [5][3]uint32{{0, 1, 2}, {2, 1, 0}, {1, 0, 2}, {0, 2, 1}, {1, 2, 0}} {
			for _, arm := range order {
				ma3117Dispatch.Store(arm)
				var before, after runtime.MemStats
				runtime.ReadMemStats(&before)
				start := time.Now()
				for x := 0; x < 4; x++ {
					resp, got, e := cfg.signAndDoLimit(context.Background(), http.MethodPost, nativeBatchDescribe, body, map[string]string{"Content-Type": "application/json"}, maxNativeBatchBytes)
					if e != nil || resp.StatusCode != 200 || string(got) != string(want) {
						t.Fatalf("signed result unequal arm=%d width=%d error=%v", arm, size, e)
					}
					exact++
				}
				dur := time.Since(start)
				runtime.ReadMemStats(&after)
				t.Logf("MA3117_PAIR width=%d rep=%d arm=%d ns=%d bytes=%d allocs=%d", size, rep, arm, dur.Nanoseconds()/4, (after.TotalAlloc-before.TotalAlloc)/4, (after.Mallocs-before.Mallocs)/4)
			}
		}
		for _, item := range rows[len(rows)-5:] {
			path := zeros3SyncObjectPath + "?" + url.Values{"bucket": {item.Bucket}, "key": {item.Key}, "retained-version": {item.RetainedVersion}, "closure": {"1"}, "closure-bases": {"1"}}.Encode()
			resp, got, e := cfg.signAndDo(context.Background(), http.MethodGet, path, nil, nil)
			mustOK(t, e)
			w := httptest.NewRecorder()
			peer.srv.ma3117OldDescribe(w, httptest.NewRequest(http.MethodGet, path, nil))
			if resp.StatusCode != w.Code || string(got) != w.Body.String() {
				t.Fatal("ordinary signed GET and closure flags changed")
			}
		}
	}
	t.Logf("MA3117 exact signed batches=%d", exact)
}
