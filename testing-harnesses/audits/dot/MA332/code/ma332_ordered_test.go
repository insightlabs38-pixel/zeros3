package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

func TestMA332CompactOrderAndRetained(t *testing.T) {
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
	cfg := syncClientConfig{Endpoint: h.URL, Creds: creds, Region: "us-east-1", Bucket: "b", Key: "k", Metadata: map[string]string{"alpha": "some value", "bravo": "another value"}, ContentType: "application/test"}
	pool := make([]syncLocalChunk, 11)
	for i := range pool {
		data := []byte(strings.Repeat(fmt.Sprintf("%02d", i), i*i+1))
		d := sha256.Sum256(data)
		pool[i] = syncLocalChunk{SHA256: hex.EncodeToString(d[:]), Length: int64(len(data))}
		if e := putSyncChunk(context.Background(), cfg, pool[i].SHA256, data); e != nil {
			t.Fatal(e)
		}
	}
	var total int64
	var rows []syncLocalChunk
	var expected []syncChunkDescriptor
	for i := 0; i < 1031; i++ {
		r := pool[(i*i+2*i+3)%len(pool)]
		rows = append(rows, r)
		expected = append(expected, syncChunkDescriptor{SHA256: r.SHA256, Length: r.Length})
		total += r.Length
	}
	old, e := commitSyncObject(cfg, buildSyncPlan(rows, total), syncPrecondition{expectAbsent: true})
	if e != nil {
		t.Fatal(e)
	}
	// Check cold then warm verified compact lookup, ordered full response,
	// projected response, legacy closure, and retained-version contract.
	for range 3 {
		full, e := requestSyncDescriptor(cfg, false, false, "")
		if e != nil || !reflect.DeepEqual(full.Chunks, expected) || full.Size != total || full.ETag != old.ETag || full.ContentType != cfg.ContentType || !reflect.DeepEqual(full.Metadata, cfg.Metadata) {
			t.Fatal(e, full.Size, full.ETag, len(full.Chunks))
		}
		identity, e := requestSyncDescriptorProjected331(context.Background(), cfg, false, false, "", true)
		full.Chunks = []syncChunkDescriptor{}
		if e != nil || !reflect.DeepEqual(identity, full) {
			t.Fatal(e, "identity differs")
		}
		closure, e := requestSyncDescriptor(cfg, true, true, "")
		if e != nil || !reflect.DeepEqual(closure.Chunks, expected) {
			t.Fatal(e, "closure differs")
		}
	}
	if _, e := commitSyncObject(cfg, buildSyncPlan(nil, 0), syncPrecondition{expectedETag: old.ETag}); e != nil {
		t.Fatal(e)
	}
	history, _, e := st.ListVersions("b", cfg.Key)
	if e != nil || len(history) != 1 {
		t.Fatal("expected one archived version", len(history), e)
	}
	version := history[0].versionID
	retained, e := requestSyncDescriptor(cfg, false, false, version)
	if e != nil || !reflect.DeepEqual(retained.Chunks, expected) || retained.RetainedVersion != version {
		t.Fatal(e, "retained differs")
	}
}
