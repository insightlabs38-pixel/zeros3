// Test-only helpers, copied from exact DF121/122 owner fixtures.
package main

import (
	"bytes"
	"io"
	"math/rand/v2"
	"net/http/httptest"
	"testing"
)

type df22Remote struct {
	url    string
	store  *Store
	bucket string
}

func newDF22Remote(t *testing.T) *df22Remote {
	t.Helper()
	// DF22's tests measure remote reads; DF23's disk cache would serve them.
	oldDisk := remoteDiskCacheBytes
	remoteDiskCacheBytes = 0
	t.Cleanup(func() { remoteDiskCacheBytes = oldDisk })
	dir := t.TempDir()
	store, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	if err := store.CreateBucket("remote-packs"); err != nil {
		t.Fatal(err)
	}
	creds := Credentials{AccessKeyID: "AKIADF22REMOTEACCESS1", SecretAccessKey: "DF22RemoteSecretKeyForZeroS3Tests012345"}
	ts := httptest.NewServer(NewServer(store, creds, "us-east-1"))
	t.Cleanup(ts.Close)
	t.Setenv("ZEROS3_REMOTE_ACCESS_KEY_ID", creds.AccessKeyID)
	t.Setenv("ZEROS3_REMOTE_SECRET_ACCESS_KEY", creds.SecretAccessKey)
	return &df22Remote{url: ts.URL, store: store, bucket: "remote-packs"}
}

func df22ReadAll(t *testing.T, s *Store, bodies map[string][]byte) {
	t.Helper()
	for key, want := range bodies {
		entry, sm, err := s.headServed("b", key)
		if err != nil {
			t.Fatal(err)
		}
		rd := s.openServedReader(sm, byteRange{0, entry.size - 1})
		var got []byte
		for {
			d, err := rd.next()
			if err == io.EOF {
				break
			}
			if err != nil {
				rd.close()
				t.Fatalf("%s: %v", key, err)
			}
			got = append(got, d...)
		}
		rd.close()
		if !bytes.Equal(got, want) {
			t.Fatalf("%s: read back %d bytes that differ from the %d written", key, len(got), len(want))
		}
	}
}

func df22Init(t *testing.T, dir string, r *df22Remote, prefix string) {
	t.Helper()
	if err := RemoteInit(dir, remoteConfig{Endpoint: r.url, Bucket: r.bucket, Prefix: prefix, Region: "us-east-1"}); err != nil {
		t.Fatal(err)
	}
	df38Manage(t, dir) // collection needs a managed repository (DF38)
}

func df38Manage(t *testing.T, dir string) {
	t.Helper()
	if _, err := RemoteManage(dir, RemoteManageOptions{Init: true, ConfirmNoCopies: true, Apply: true}); err != nil {
		t.Fatal(err)
	}
}

func df121Rand(seed uint64, n int) []byte {
	rng := rand.New(rand.NewPCG(seed, 121))
	b := make([]byte, n)
	for i := range b {
		b[i] = byte(rng.IntN(256))
	}
	return b
}
