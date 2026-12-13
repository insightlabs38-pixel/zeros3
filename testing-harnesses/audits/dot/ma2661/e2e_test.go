package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
)

func TestMA2661NativeIdentityWidthFromChangedSubset(t *testing.T) {
	v := nativeSourceIdentityWidth(&nativeDescribeBatchSizeError{2}, []int{3, 7, 14, 19}, 20)
	if nativeDescribeRetryWidth(v, 20) != 14 {
		t.Fatal("changed subset bound did not map to the full window")
	}
	if v := nativeSourceIdentityWidth(&nativeDescribeBatchSizeError{4}, []int{3, 7, 14, 19}, 20); !errors.Is(v, errNativeBatchSize) || nativeDescribeRetryWidth(v, 20) != 10 {
		t.Fatal("invalid peer fitting prefix was not ignored")
	}
}

func TestMA2661SelectiveSourceWaveNativePublication(t *testing.T) {
	data, e := os.ReadFile(os.Getenv("MA2659_ARCHIVE"))
	mustOK(t, e)
	for _, scene := range []struct {
		name                     string
		changed                  int
		projected, legacy, drift bool
	}{
		{"warm_stock", 0, false, false, false}, {"warm_projected", 0, true, false, false},
		{"mixed_stock", 5, false, false, false}, {"mixed_projected", 5, true, false, false},
		{"changed_stock", 20, false, false, false}, {"changed_projected", 20, true, false, false},
		{"legacy", 5, true, true, false}, {"drift", 5, true, false, true},
	} {
		t.Run(scene.name, func(t *testing.T) {
			const n = 20
			p := newDF86ReplPeers(t, n)
			contents := make([][]byte, n)
			oldContent := make([][]byte, n)
			for i := range n {
				key := fmt.Sprintf("%03d", i)
				oldContent[i] = data
				if i == n-1 {
					oldContent[i] = nil
				}
				contents[i] = oldContent[i]
				if i < scene.changed && i == 1 {
					contents[i] = append(bytes.Clone(data), genRandomBytes(266100, 512<<10)...)
				}
				want := map[string]string{"per-key": key}
				prior := want
				if i < scene.changed {
					prior = map[string]string{"per-key": "old-" + key}
				}
				_, e := p.src.store.PutObject("source", "objects/"+key, contents[i], "application/octet-stream", want)
				mustOK(t, e)
				_, e = p.dst.store.PutObject("destination", "replica/"+key, oldContent[i], "application/octet-stream", prior)
				mustOK(t, e)
			}
			sourceHost := strings.TrimPrefix(p.cfg.Source.Endpoint, "http://")
			var metadata, requests atomic.Int64
			p.mu.Lock()
			p.intercept = func(w http.ResponseWriter, r *http.Request) bool {
				if r.Host != sourceHost || (r.URL.Path != nativeBatchDescribe && !(scene.legacy && r.URL.Path == zeros3SyncInfoPath)) {
					return false
				}
				rec := httptest.NewRecorder()
				p.src.ServeHTTP(rec, r)
				if r.URL.Path == zeros3SyncInfoPath {
					var d syncDiscoveryResponse
					if e := json.Unmarshal(rec.Body.Bytes(), &d); e != nil {
						t.Errorf("source discovery: %v", e)
					}
					d.NativeIdentityCounts = false
					writeSyncJSON(w, rec.Code, d)
					return true
				}
				metadata.Add(int64(rec.Body.Len()))
				if requests.Add(1) == 1 && scene.drift {
					_, e := p.src.store.PutObject("source", "objects/000", data, "application/octet-stream", map[string]string{"per-key": "updated-in-gap"})
					if e != nil {
						t.Error(e)
					}
				}
				for k, v := range rec.Header() {
					w.Header()[k] = v
				}
				w.WriteHeader(rec.Code)
				_, _ = w.Write(rec.Body.Bytes())
				return true
			}
			p.mu.Unlock()
			p.cfg.IfUnchanged = true
			p.cfg.PreferSourceIdentity = scene.projected
			out, e := replicateNamespace(p.cfg)
			mustOK(t, e)
			expectCalls := int64(1)
			if scene.projected && !scene.legacy && scene.changed != 0 {
				expectCalls = 2
			}
			fail := 0
			if scene.drift {
				fail = 1
			}
			if requests.Load() != expectCalls || out.Discovered != n || out.Replicated != n-fail || out.Failed != fail || out.Stats.Unchanged != n-scene.changed {
				t.Fatalf("wrong request or outcome: calls %d result %+v", requests.Load(), out)
			}
			if fail == 1 && (len(out.Failures) != 1 || !strings.Contains(out.Failures[0].Err.Error(), "changed between identity and full description")) {
				t.Fatalf("unexpected drift result: %+v", out.Failures)
			}
			ncomm := 0
			if scene.changed > 0 {
				ncomm = 1
			}
			if got := p.count("destination " + nativeBatchCommit); got != ncomm || p.count("destination "+zeros3SyncCommitPath) != 0 {
				t.Fatalf("native commit or unexpected point fallback %d", got)
			}
			var logical int64
			for i := range n {
				key := fmt.Sprintf("replica/%03d", i)
				_, got, e := p.dst.store.GetObject("destination", key)
				mustOK(t, e)
				want := contents[i]
				if scene.drift && i == 0 {
					want = oldContent[i]
				} else {
					logical += int64(len(want))
				}
				if !bytes.Equal(got, want) {
					t.Fatalf("bytes changed improperly for %s", key)
				}
				hist, _, e := p.dst.store.ListVersions("destination", key)
				mustOK(t, e)
				expected := 0
				if i < scene.changed && !(scene.drift && i == 0) {
					expected = 1
				}
				if len(hist) != expected {
					t.Fatalf("wrong history for %s: %d/%d", key, len(hist), expected)
				}
			}
			if out.Stats.LogicalBytes != logical {
				t.Fatalf("logical count %d/%d", out.Stats.LogicalBytes, logical)
			}
			t.Logf("MA2661 %s requests=%d source_wire=%d unchanged=%d uploaded=%d failed=%d chunks=%d reused=%d", scene.name, requests.Load(), metadata.Load(), out.Stats.Unchanged, out.Stats.UploadedBytes, fail, out.Stats.TotalChunks, out.Stats.ChunksReused)
			if !scene.drift {
				matching := strings.Split(scene.name, "_")[0]
				if scene.legacy {
					matching = "mixed"
				}
				if !scene.projected {
					ma2661Stats[matching] = out.Stats
				} else if !reflect.DeepEqual(out.Stats, ma2661Stats[matching]) {
					t.Fatalf("aggregate differs from stock: %+v / %+v", out.Stats, ma2661Stats[matching])
				}
			}
		})
	}
}

var ma2661Stats = map[string]syncStats{}
