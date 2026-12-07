package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http/httptest"
	"os"
	"testing"
	"time"
)

func TestMA357BundlePrefetch(t *testing.T) {
	serverStore, err := OpenStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer serverStore.Close()
	const bucket = "ma357-files"
	if err = serverStore.CreateBucket(bucket); err != nil {
		t.Fatal(err)
	}
	creds := Credentials{AccessKeyID: "AKIAZEROLOCALMA35701", SecretAccessKey: "ZeroS3MA357FixtureOnlySecret000000000000"}
	srv := httptest.NewServer(NewServer(serverStore, creds, "us-east-1"))
	defer srv.Close()
	t.Setenv("ZEROS3_REMOTE_ACCESS_KEY_ID", creds.AccessKeyID)
	t.Setenv("ZEROS3_REMOTE_SECRET_ACCESS_KEY", creds.SecretAccessKey)
	limit, adaptive := remoteDiskCacheBytes, remoteAdaptive
	remoteDiskCacheBytes, remoteAdaptive = 0, false
	defer func() { remoteDiskCacheBytes, remoteAdaptive = limit, adaptive }()
	root := t.TempDir()
	if err = RemoteInit(root, remoteConfig{Endpoint: srv.URL, Bucket: bucket, Region: "us-east-1"}); err != nil {
		t.Fatal(err)
	}
	r, err := remoteStoreFor(root)
	if err != nil {
		t.Fatal(err)
	}
	body := make([]byte, 8*remotePageBytes)
	for i := range body {
		body[i] = byte((i >> 6) ^ i)
	}
	want := os.Getenv("MA357_EXPECT")
	for _, tc := range []struct {
		label             string
		second            int64
		conflict          bool
		wantOne, pagesOne int64
	}{
		{"neighbors", 2, false, 1, 2},
		{"sparse", 6, false, 1, 6},
		{"conflicting identity", 2, true, 2, 2},
	} {
		body[0]++
		sha := sha256.Sum256(body)
		digest := hex.EncodeToString(sha[:])
		key := "bundles/" + digest + remoteBundleSuffix
		if _, err = r.put(context.Background(), key, "", body); err != nil {
			t.Fatal(err)
		}
		before := r.snapshot()
		var p remotePlan
		p.add(&remoteBody{root: root, side: remoteSidecar{Key: key, Offset: 0, ObjectSize: int64(len(body)), ObjectSHA256: digest}}, remotePageBytes, 2*remotePageBytes)
		d2 := digest
		if tc.conflict {
			d2 = hex.EncodeToString(make([]byte, 32))
		}
		p.add(&remoteBody{root: root, side: remoteSidecar{Key: key, Offset: tc.second * remotePageBytes, ObjectSize: int64(len(body)), ObjectSHA256: d2}}, 0, remotePageBytes)
		p.flush()
		until := time.Now().Add(5 * time.Second)
		for r.ahead.Load() != 0 && time.Now().Before(until) {
			time.Sleep(time.Millisecond)
		}
		if r.ahead.Load() != 0 {
			t.Fatal("prefetch did not settle")
		}
		got := make([]byte, remotePageBytes)
		for _, off := range []int64{remotePageBytes, tc.second * remotePageBytes} {
			if err = r.readAt(key, int64(len(body)), got, off, true); err != nil || !bytes.Equal(got, body[off:off+remotePageBytes]) {
				t.Fatal(err, "range inexact")
			}
		}
		ds := remoteStatsDelta(r.snapshot(), before)
		t.Logf("%s GETs %d, bytes %d, prefetched pages %d", tc.label, ds.Gets, ds.GetBytes, ds.PrefetchPages)
		gets, pages := int64(2), int64(2)
		if want == "adjacent" && tc.label == "neighbors" {
			gets = 1
		}
		if want == "one" {
			gets, pages = tc.wantOne, tc.pagesOne
		}
		if ds.PrefetchPages != pages || ds.GetBytes != pages*remotePageBytes || ds.Gets != gets {
			t.Fatal("unexpected range geometry", ds)
		}
	}
}
