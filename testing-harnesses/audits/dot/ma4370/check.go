package main

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"runtime"
	"sync/atomic"
	"testing"
)

var ma4358On atomic.Bool

func must4370(t *testing.T, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}
func TestNative4370Reuse(t *testing.T) {
	keys := make([]syncChunkDescriptor, 8192)
	for j := range keys {
		keys[j] = syncChunkDescriptor{SHA256: fmt.Sprintf("%064x", j%93), Length: int64(4096)}
	}
	for _, empty := range []bool{false, true} {
		missing := map[string]bool{}
		if !empty {
			for _, key := range keys {
				missing[key.SHA256] = true
			}
		}
		var a, b syncStats
		x := map[string]bool{}
		y := map[string]int{}
		for j := 0; j < 18; j++ {
			ma4358CreditLegacy(x, missing, keys, &a)
			ma4358CreditIndexed(y, j+1, missing, keys, &b)
			if a != b {
				t.Fatal("accounting differed", j, empty)
			}
		}
		for arm := 0; arm < 2; arm++ {
			var before, after runtime.MemStats
			runtime.ReadMemStats(&before)
			for j := 0; j < 18; j++ {
				var q syncStats
				if arm == 0 {
					ma4358CreditLegacy(map[string]bool{}, missing, keys, &q)
				} else {
					ma4358CreditIndexed(map[string]int{}, 1, missing, keys, &q)
				}
			}
			runtime.ReadMemStats(&after)
			t.Logf("accounting empty=%t arm=%d allocated=%d", empty, arm, after.TotalAlloc-before.TotalAlloc)
		}
	}
	creds := Credentials{AccessKeyID: "MA4370", SecretAccessKey: "local-fixture-only"}
	open := func() (*Store, *httptest.Server, syncClientConfig) {
		s, e := OpenStore(t.TempDir())
		must4370(t, e)
		t.Cleanup(func() { s.Close() })
		must4370(t, s.CreateBucket("b"))
		h := httptest.NewServer(NewServer(s, creds, "us-east-1"))
		t.Cleanup(h.Close)
		return s, h, syncClientConfig{Endpoint: h.URL, Bucket: "b", Creds: creds, Region: "us-east-1", HTTPClient: h.Client()}
	}
	_, _, c := open()
	body := bytes.Repeat([]byte("warm-shared-phase"), 30123)
	for i := range 12 {
		r, b, e := c.signAndDo(t.Context(), http.MethodPut, fmt.Sprintf("/b/o-%02d", i), body, map[string]string{"Content-Type": "text/plain"})
		must4370(t, e)
		if r.StatusCode != 200 {
			t.Fatal(r.StatusCode, string(b))
		}
	}
	var want [2]syncStats
	defer ma4358On.Store(false)
	for arm := 0; arm < 2; arm++ {
		ma4358On.Store(arm == 1)
		_, _, d := open()
		for pass := 0; pass < 2; pass++ {
			x, e := replicateNamespace(namespaceReplicateConfig{Source: c, Dest: d, NativeBatch: true, Workers: 2})
			must4370(t, e)
			if !x.OK() || x.Replicated != 12 || x.Stats.TotalChunks == 0 || pass == 1 && x.Stats.UploadedBytes != 0 {
				t.Fatal("expected warm control", pass, x)
			}
			if arm == 0 {
				want[pass] = x.Stats
			} else if want[pass] != x.Stats {
				t.Fatal("signed stats changed", pass, want[pass], x.Stats)
			}
		}
		for i := range 12 {
			resp, data, e := d.signAndDo(t.Context(), http.MethodGet, fmt.Sprintf("/b/o-%02d", i), nil, nil)
			must4370(t, e)
			if resp.StatusCode != 200 || !bytes.Equal(body, data) {
				t.Fatal("signed bytes differ", i, resp.StatusCode)
			}
		}
	}
	t.Log("MA4370 signed cold and all-present accounting matched")
}
