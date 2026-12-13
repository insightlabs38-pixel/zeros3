package main

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"
)

func ma2659SamePublication(d, f syncObjectDescriptor) bool {
	if d.VersionID == "" || d.VersionID != f.VersionID || d.PublicationSequence != f.PublicationSequence {
		return false
	}
	if d.NativeChunkCount == nil || *d.NativeChunkCount != len(f.Chunks) {
		return false
	}
	same, _ := descriptorIdentity(d).match(descriptorIdentity(f))
	return same
}

func TestMA2659IdentityFirstPricesWarmRerunsAndRejectsSourceDrift(t *testing.T) {
	data, e := os.ReadFile(os.Getenv("MA2659_ARCHIVE"))
	mustOK(t, e)
	const n = 20
	for _, scene := range []struct {
		name    string
		changed int
		drift   bool
	}{
		{"all_unchanged", 0, false}, {"mixed", 5, false}, {"all_changed", 20, false}, {"changed_source", 1, true},
	} {
		t.Run(scene.name, func(t *testing.T) {
			p := newDF86ReplPeers(t, n)
			src, dst := make([]nativeBatchObject, 0, n), make([]nativeBatchObject, 0, n)
			for i := range n {
				key := fmt.Sprintf("%03d", i)
				sk, dk := "objects/"+key, "replica/"+key
				_, e := p.src.store.PutObject("source", sk, data, "application/octet-stream", map[string]string{"per-key": key})
				mustOK(t, e)
				value := key
				if i < scene.changed {
					value = "old-" + key
				}
				_, e = p.dst.store.PutObject("destination", dk, data, "application/octet-stream", map[string]string{"per-key": value})
				mustOK(t, e)
				src = append(src, nativeBatchObject{Bucket: "source", Key: sk})
				dst = append(dst, nativeBatchObject{Bucket: "destination", Key: dk, IdentityOnly: true})
			}
			host := strings.TrimPrefix(p.cfg.Source.Endpoint, "http://")
			var phase, bytesOut, sourceCalls atomic.Int64
			p.mu.Lock()
			p.intercept = func(w http.ResponseWriter, r *http.Request) bool {
				if r.URL.Path != nativeBatchDescribe || r.Host != host {
					return false
				}
				rec := httptest.NewRecorder()
				p.src.ServeHTTP(rec, r)
				bytesOut.Add(int64(rec.Body.Len()))
				sourceCalls.Add(1)
				if scene.drift && phase.CompareAndSwap(1, 2) {
					// The identity response has captured the earlier metadata.
					_, e := p.src.store.PutObject("source", "objects/000", data, "application/octet-stream", map[string]string{"per-key": "new-metadata"})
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
			// Record the existing full-source read.
			base, e := nativeBatchItems(p.cfg.Source, nativeBatchDescribe, src)
			mustOK(t, e)
			plainWire := bytesOut.Swap(0)
			plainCalls := sourceCalls.Swap(0)
			to, e := nativeBatchItems(p.cfg.Dest, nativeBatchDescribe, dst)
			mustOK(t, e)
			view := append([]nativeBatchObject(nil), src...)
			for i := range view {
				view[i].IdentityOnly = true
			}
			phase.Store(1)
			projected, e := nativeBatchItems(p.cfg.Source, nativeBatchDescribe, view)
			mustOK(t, e)
			var ids []syncObjectDescriptor
			var want []nativeBatchObject
			skips, chunks, bytesMatched := 0, 0, int64(0)
			for i := range projected {
				d, e := nativeObjectDescription(projected[i], view[i])
				mustOK(t, e)
				target, e := nativeObjectDescription(to[i], dst[i])
				mustOK(t, e)
				stock, e := nativeObjectDescription(base[i], src[i])
				mustOK(t, e)
				if !d.NativeIdentityOnly || d.NativeChunkCount == nil || *d.NativeChunkCount != len(stock.Chunks) || !ma2659SamePublication(d, stock) {
					t.Fatalf("identity count or publication drift before second fetch at %v", i)
				}
				if same, _ := descriptorIdentity(d).match(descriptorIdentity(target)); same {
					skips++
					chunks += *d.NativeChunkCount
					bytesMatched += d.Size
				} else {
					ids = append(ids, d)
					want = append(want, src[i])
				}
			}
			accepted, drifted := 0, 0
			if len(want) > 0 {
				found, e := nativeBatchItems(p.cfg.Source, nativeBatchDescribe, want)
				mustOK(t, e)
				for i := range found {
					d, e := nativeObjectDescription(found[i], want[i])
					mustOK(t, e)
					if ma2659SamePublication(ids[i], d) {
						accepted++
					} else {
						drifted++
					}
				}
			}
			waveWire, waveCalls := bytesOut.Load(), sourceCalls.Load()
			expectedCalls := int64(1)
			if scene.changed > 0 {
				expectedCalls++
			}
			if waveCalls != expectedCalls {
				t.Fatal("unexpected source describe waves", waveCalls, expectedCalls)
			}
			if skips != n-scene.changed || bytesMatched != int64(skips*len(data)) || plainCalls != 1 || chunks == 0 && skips > 0 {
				t.Fatalf("bad exact counters: skips=%d bytes=%d chunks=%d", skips, bytesMatched, chunks)
			}
			if scene.drift && (accepted != 0 || drifted != 1) || !scene.drift && (accepted != scene.changed || drifted != 0) {
				t.Fatal("source identity guard failed")
			}
			if p.count("destination "+nativeBatchCommit) != 0 {
				t.Fatal("read-only feasibility check dispatched a write")
			}
			t.Logf("MA2659 scene=%s plain_requests=%d preflight_requests=%d full_wire=%d selective_wire=%d skips=%d reuse_chunks=%d changed=%d drift=%d",
				scene.name, plainCalls, waveCalls, plainWire, waveWire, skips, chunks, accepted, drifted)
			if scene.name == "all_unchanged" {
				p.cfg.IfUnchanged = true
				baseline, e := replicateNamespace(p.cfg)
				mustOK(t, e)
				if !baseline.OK() || baseline.Stats.ChunksReused != chunks || baseline.Stats.LogicalBytes != bytesMatched || baseline.Stats.Unchanged != skips {
					t.Fatal("projected aggregate did not match the real rerun", baseline)
				}
				for _, k := range dst {
					_, value, e := p.dst.store.GetObject("destination", k.Key)
					mustOK(t, e)
					hist, _, e := p.dst.store.ListVersions("destination", k.Key)
					mustOK(t, e)
					if !bytes.Equal(value, data) || len(hist) != 0 {
						t.Fatal("rerun changed destination or added a version")
					}
				}
			}
		})
	}
}

func TestMA2659NativeProjectionReportsKnownEmptyCount(t *testing.T) {
	p := newDF86Peer(t, "b")
	_, e := p.srv.store.PutObject("b", "empty", nil, "application/octet-stream", nil)
	mustOK(t, e)
	plain := nativeBatchObject{Bucket: "b", Key: "empty"}
	view := plain
	view.IdentityOnly = true
	items, e := nativeBatchItems(p.cfg(), nativeBatchDescribe, []nativeBatchObject{plain, view})
	mustOK(t, e)
	full, e := nativeObjectDescription(items[0], plain)
	mustOK(t, e)
	slim, e := nativeObjectDescription(items[1], view)
	mustOK(t, e)
	if full.NativeChunkCount != nil || slim.NativeChunkCount == nil || *slim.NativeChunkCount != 0 || !ma2659SamePublication(slim, full) {
		t.Fatal("known zero and missing count conflated")
	}
	wrong := 1
	slim.NativeChunkCount = &wrong
	if ma2659SamePublication(slim, full) {
		t.Fatal("incorrect declared count passed identity validation")
	}
}
