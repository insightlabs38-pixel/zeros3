package main

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestMA2661CompareExistingIncrementalOnWarmRerun(t *testing.T) {
	content, e := os.ReadFile(os.Getenv("MA2661_CURL"))
	mustOK(t, e)
	const objects = 12
	p := newDF86ReplPeers(t, objects)
	p.src.projections, p.dst.projections = &projectionCache{}, &projectionCache{}
	for i := range objects {
		key := fmt.Sprintf("%03d", i)
		md := map[string]string{"audit": key}
		_, e := p.src.store.PutObject("source", "objects/"+key, content, "application/octet-stream", md)
		mustOK(t, e)
		_, e = p.dst.store.PutObject("destination", "replica/"+key, content, "application/octet-stream", md)
		mustOK(t, e)
	}
	sourceHost := strings.TrimPrefix(p.cfg.Source.Endpoint, "http://")
	var requests, body, describes, projection atomic.Int64
	p.mu.Lock()
	p.intercept = func(w http.ResponseWriter, r *http.Request) bool {
		if r.URL.Path == zeros3SyncInfoPath {
			return false
		} // wrapper caps width above
		server := p.dst
		if r.Host == sourceHost {
			server = p.src
		}
		rec := httptest.NewRecorder()
		server.ServeHTTP(rec, r)
		requests.Add(1)
		body.Add(int64(rec.Body.Len()))
		switch r.URL.Path {
		case nativeBatchDescribe:
			describes.Add(1)
		case namespaceProjectionPath:
			projection.Add(1)
		}
		for k, v := range rec.Header() {
			w.Header()[k] = v
		}
		w.WriteHeader(rec.Code)
		_, _ = w.Write(rec.Body.Bytes())
		return true
	}
	p.mu.Unlock()
	for _, name := range []string{"ordinary", "identity", "incremental_first", "incremental_repeat"} {
		requests.Store(0)
		body.Store(0)
		describes.Store(0)
		projection.Store(0)
		cfg := p.cfg
		cfg.IfUnchanged = true
		cfg.PreferSourceIdentity = name == "identity"
		cfg.Incremental = strings.HasPrefix(name, "incremental")
		var before, after runtime.MemStats
		runtime.ReadMemStats(&before)
		start := time.Now()
		result, err := replicateNamespace(cfg)
		mustOK(t, err)
		wall := time.Since(start)
		runtime.ReadMemStats(&after)
		if !result.OK() || result.Reconciled != cfg.Incremental || result.Stats.UploadedBytes != 0 {
			t.Fatalf("%s: %+v", name, result)
		}
		if cfg.Incremental {
			if describes.Load() != 0 || projection.Load() != 2 || result.Discovered != 0 {
				t.Fatalf("%s did not short-circuit on equal roots: %+v", name, result)
			}
		} else if describes.Load() != 2 || projection.Load() != 0 || result.Stats.Unchanged != objects {
			t.Fatalf("%s did not audit all rows: %+v", name, result)
		}
		if p.count("destination "+nativeBatchCommit) != 0 {
			t.Fatal("a rerun published an unchanged object")
		}
		t.Logf("MA2661 comparator=%s requests_excl_discovery=%d response_body=%d describe=%d projection=%d discovered=%d unchanged=%d alloc=%d wall=%s",
			name, requests.Load(), body.Load(), describes.Load(), projection.Load(), result.Discovered, result.Stats.Unchanged, after.TotalAlloc-before.TotalAlloc, wall)
	}
	for i := range objects {
		key := fmt.Sprintf("replica/%03d", i)
		_, got, e := p.dst.store.GetObject("destination", key)
		mustOK(t, e)
		hist, _, e := p.dst.store.ListVersions("destination", key)
		mustOK(t, e)
		if !bytes.Equal(got, content) || len(hist) != 0 {
			t.Fatal("unchanged comparison touched destination")
		}
	}
}
