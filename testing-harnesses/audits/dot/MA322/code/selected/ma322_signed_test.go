package main

import (
	"bytes"
	"math/rand"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestMA322LocalFirstOffsetOnBothTransports(t *testing.T) {
	in := make([]byte, 2<<20)
	_, _ = rand.New(rand.NewSource(322)).Read(in)
	path := filepath.Join(t.TempDir(), "body")
	if e := os.WriteFile(path, in, 0600); e != nil {
		t.Fatal(e)
	}
	rows, n, e := scanLocalFileForSync(path)
	if e != nil || len(rows) < 3 {
		t.Fatal(e, len(rows))
	}
	p := buildSyncPlan(rows, n)
	store, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer store.Close()
	if e = store.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	creds := Credentials{AccessKeyID: "AKIATESTACCESSKEY0001", SecretAccessKey: "TestSecretKeyForZeroS3UnitTests0123456789"}
	net := httptest.NewServer(NewServer(store, creds, "us-east-1"))
	defer net.Close()
	cfg := syncClientConfig{Endpoint: net.URL, LocalPath: path, Bucket: "b", Key: "o", Creds: creds, Region: "us-east-1", Workers: 1}
	for i := 0; i < 2; i++ {
		c := rows[len(rows)-1-i]
		if c.Offset <= 0 || p.offsetBySHA[c.SHA256] != c.Offset {
			t.Fatal("omitted first disk offset", i, c)
		}
		want := map[string]bool{c.SHA256: true}
		var u int64
		var err error
		if i == 0 {
			u, err = uploadMissingSyncChunks(cfg, p, want)
		} else {
			u, err = uploadMissingSyncChunksBulk(cfg, bulkPolicyFor(bulkCaps{maxRecords: maxBulkRecords, maxBytes: maxBulkBytes}), p, want)
		}
		sum, _ := decodeHexSHA256(c.SHA256)
		body, readErr := store.casRead(sum)
		if err != nil || readErr != nil || u != c.Length || !bytes.Equal(body, in[c.Offset:c.Offset+c.Length]) {
			t.Fatal(i, u, err, readErr)
		}
	}
}
