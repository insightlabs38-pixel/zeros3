package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"runtime"
	"testing"
	"time"
)

func TestMA333NativeProjection(t *testing.T) {
	creds := Credentials{AccessKeyID: "AKIATESTACCESSKEY0001", SecretAccessKey: "TestSecretKeyForZeroS3UnitTests0123456789"}
	delivered := make(chan int64, 16)
	open := func(track bool) *httptest.Server {
		st, e := OpenStore(t.TempDir())
		if e != nil {
			t.Fatal(e)
		}
		if e = st.CreateBucket("b"); e != nil {
			t.Fatal(e)
		}
		impl := NewServer(st, creds, "us-east-1")
		h := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if track && r.URL.Path == nativeBatchDescribe {
				cw := &ma331CountWriter{ResponseWriter: w}
				impl.ServeHTTP(cw, r)
				delivered <- cw.bytes
			} else {
				impl.ServeHTTP(w, r)
			}
		}))
		t.Cleanup(func() { h.Close(); st.Close() })
		return h
	}
	sh, dh := open(false), open(true)
	src := syncClientConfig{Endpoint: sh.URL, Creds: creds, Region: "us-east-1", Bucket: "b", Metadata: map[string]string{"m": "exact"}, ContentType: "application/test"}
	dst := syncClientConfig{Endpoint: dh.URL, Creds: creds, Region: "us-east-1", Bucket: "b", Metadata: src.Metadata, ContentType: src.ContentType}
	buf := []byte("MA333 reproducible native signed CAS row")
	sum := sha256.Sum256(buf)
	digest := hex.EncodeToString(sum[:])
	for _, c := range []syncClientConfig{src, dst} {
		if e := putSyncChunk(context.Background(), c, digest, buf); e != nil {
			t.Fatal(e)
		}
	}
	n := 4096
	if testing.Short() {
		n = 128
	}
	rows := make([]syncLocalChunk, n)
	for i := range rows {
		rows[i] = syncLocalChunk{SHA256: digest, Length: int64(len(buf))}
	}
	plan := buildSyncPlan(rows, int64(n*len(buf)))
	var full, project []nativeBatchObject
	var listed []xmlContent
	for i := 0; i < 5; i++ {
		src.Key = fmt.Sprintf("key-%d", i)
		dst.Key = src.Key
		if _, e := commitSyncObject(src, plan, syncPrecondition{expectAbsent: true}); e != nil {
			t.Fatal(e)
		}
		if i < 4 {
			if _, e := commitSyncObject(dst, plan, syncPrecondition{expectAbsent: true}); e != nil {
				t.Fatal(e)
			}
		}
		full = append(full, nativeBatchObject{Bucket: "b", Key: src.Key})
		project = append(project, nativeBatchObject{Bucket: "b", Key: src.Key, IdentityOnly: true})
		listed = append(listed, xmlContent{Key: src.Key})
	}
	baseline, e := nativeBatchItems(dst, nativeBatchDescribe, full)
	if e != nil {
		t.Fatal(e)
	}
	beforeWire := <-delivered
	for lap := 0; lap < 5; lap++ {
		for i := 0; i < 3; i++ {
			arm := (lap + i) % 3
			rows := full
			if arm == 1 {
				rows = project
			}
			runtime.GC()
			var a, b runtime.MemStats
			runtime.ReadMemStats(&a)
			now := time.Now()
			items, e := nativeBatchItems(dst, nativeBatchDescribe, rows)
			wall := time.Since(now)
			wire := <-delivered
			runtime.ReadMemStats(&b)
			if e != nil || len(items) != 5 {
				t.Fatal(e)
			}
			for k, item := range items {
				if k == 4 {
					if item.Status != 404 || item.IdentityOnly {
						t.Fatal(k, item.Status)
					}
					continue
				}
				stock, e := nativeObjectDescription(baseline[k], project[k]) // real full response takes old validation
				if e != nil {
					t.Fatal(e)
				}
				d, e := nativeObjectDescription(item, rows[k])
				if e != nil {
					t.Fatal(e)
				}
				if arm == 1 {
					stock.Chunks = []syncChunkDescriptor{}
					if !item.IdentityOnly {
						t.Fatal(k, "projection was not acknowledged")
					}
					if _, e = nativeObjectDescription(item, full[k]); e == nil {
						t.Fatal("source accepted projection")
					}
				} else if item.IdentityOnly || wire != beforeWire {
					t.Fatal(k, item.IdentityOnly, wire, beforeWire)
				}
				if !reflect.DeepEqual(d, stock) {
					t.Fatal(k, arm, "changed destination identity")
				}
			}
			fmt.Printf("MA333 %d %d %d %d %d %d\n", n, lap, arm, wall.Nanoseconds(), b.TotalAlloc-a.TotalAlloc, wire)
		}
	}
	sd, e := discoverZeroS3Sync(src)
	if e != nil {
		t.Fatal(e)
	}
	dd, e := discoverZeroS3Sync(dst)
	if e != nil {
		t.Fatal(e)
	}
	cfg := namespaceReplicateConfig{Source: src, Dest: dst, NativeBatch: true, IfUnchanged: true}
	var result nsReplicateResult
	if e = replicateNativeWindow(cfg, sd, dd, 2, listed, &result); e != nil || !result.OK() || result.Replicated != 5 || result.Stats.Unchanged != 4 || result.Stats.UploadedBytes != 0 || result.Stats.TotalChunks != 5*n {
		t.Fatalf("%v result=%+v", e, result)
	}
	if d, e := requestSyncDescriptor(dst, false, false, ""); e != nil || len(d.Chunks) != n || d.Size != int64(n*len(buf)) {
		t.Fatal("missing destination readback", e)
	}
}

// Existing destinations can have much bigger manifests than their sources.
// Confirm the existing batch-body limit remains enforced on full replies.
func TestMA333ProjectedBatchKeepsResponseBudget(t *testing.T) {
	if testing.Short() {
		t.Skip("full native descriptor response crosses the 16 MiB budget")
	}
	st, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer st.Close()
	if e = st.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	creds := Credentials{AccessKeyID: "AKIATESTACCESSKEY0001", SecretAccessKey: "TestSecretKeyForZeroS3UnitTests0123456789"}
	h := httptest.NewServer(NewServer(st, creds, "us-east-1"))
	defer h.Close()
	cfg := syncClientConfig{Endpoint: h.URL, Creds: creds, Region: "us-east-1", Bucket: "b"}
	payload := []byte("repeat digest for native response budget")
	d := sha256.Sum256(payload)
	name := hex.EncodeToString(d[:])
	if e := putSyncChunk(context.Background(), cfg, name, payload); e != nil {
		t.Fatal(e)
	}
	rows := make([]syncLocalChunk, 32768)
	for i := range rows {
		rows[i] = syncLocalChunk{SHA256: name, Length: int64(len(payload))}
	}
	plan := buildSyncPlan(rows, int64(len(rows)*len(payload)))
	var full, project []nativeBatchObject
	for i := 0; i < 6; i++ {
		cfg.Key = fmt.Sprintf("budget-%d", i)
		if _, e = commitSyncObject(cfg, plan, syncPrecondition{expectAbsent: true}); e != nil {
			t.Fatal(e)
		}
		full = append(full, nativeBatchObject{Bucket: "b", Key: cfg.Key})
		project = append(project, nativeBatchObject{Bucket: "b", Key: cfg.Key, IdentityOnly: true})
	}
	if _, e = nativeBatchItems(cfg, nativeBatchDescribe, full); !errors.Is(e, errNativeBatchSize) {
		t.Fatal("full describe should hit unchanged response budget", e)
	}
	reply, e := nativeBatchItems(cfg, nativeBatchDescribe, project)
	if e != nil || len(reply) != len(project) {
		t.Fatal(e, len(reply))
	}
	for i, item := range reply {
		d, e := nativeObjectDescription(item, project[i])
		if e != nil || !item.IdentityOnly || d.Size != int64(len(rows)*len(payload)) || len(d.Chunks) != 0 {
			t.Fatal(i, e, item.Status)
		}
	}
}
