package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
)

var ma2665ProbeRoot atomic.Pointer[string]
var ma2665ProbeCount atomic.Int64

func ma2665ObserveReadRemoteConfig(root string) {
	if watch := ma2665ProbeRoot.Load(); watch != nil && filepath.Clean(root) == *watch {
		ma2665ProbeCount.Add(1)
	}
}

func TestMA2665CrossRootLocalReadsDontCreateRemoteClient(t *testing.T) {
	offloaded, _, remoteBytes, _, rs := df55Offloaded(t, 5, 1_300_000)
	for k, want := range remoteBytes {
		_, got, err := offloaded.GetObject("b", k)
		mustOK(t, err)
		if !bytes.Equal(got, want) {
			t.Fatal("remote control read differed")
		}
	}
	if rs.stats.Gets.Load() == 0 || remoteBodyCount.Load() == 0 {
		t.Fatal("control did not activate remote read path")
	}
	localBytes, err := os.ReadFile(os.Getenv("MA2665_CURL"))
	mustOK(t, err)
	localRoot := t.TempDir()
	local, err := OpenStore(localRoot)
	mustOK(t, err)
	defer local.Close()
	mustOK(t, local.CreateBucket("b"))
	_, err = local.PutObject("b", "archive", localBytes, "application/octet-stream", nil)
	mustOK(t, err)
	cred := Credentials{AccessKeyID: "AKIAMA2665LOCALONLY01", SecretAccessKey: "MA2665LocalProbeLoopbackSecret0123456789"}
	signer := testSigner{accessKey: cred.AccessKeyID, secretKey: cred.SecretAccessKey, region: "us-east-1"}
	server := httptest.NewServer(NewServer(local, cred, "us-east-1"))
	defer server.Close()
	ma2665ProbeCount.Store(0)
	ma2665ProbeRoot.Store(&localRoot)
	defer ma2665ProbeRoot.Store(nil)
	started := time.Now()
	for i := range 96 {
		n := 4096
		if i%4 == 0 {
			n = 96 << 10
		}
		lo := (i * 155773) % (len(localBytes) - n)
		req := mustSignedRequest(t, signer, http.MethodGet, server.URL+"/b/archive", nil)
		req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", lo, lo+n-1))
		resp, err := server.Client().Do(req)
		mustOK(t, err)
		got, err := io.ReadAll(resp.Body)
		mustOK(t, resp.Body.Close())
		mustOK(t, err)
		if resp.StatusCode != 206 || !bytes.Equal(got, localBytes[lo:lo+n]) {
			t.Fatalf("bad signed range %d", i)
		}
	}
	ranges := ma2665ProbeCount.Load()
	elapsed := time.Since(started)
	verify, err := local.Verify(true)
	mustOK(t, err)
	if !verify.OK() {
		t.Fatalf("local deep verification failed: %+v", verify)
	}
	full := ma2665ProbeCount.Load()
	if _, ok := remoteStores.Load(localRoot); ok {
		t.Fatal("local root acquired a remote client unexpectedly")
	}
	if os.Getenv("MA2665_ARM") == "stock" {
		if ranges == 0 || full <= ranges {
			t.Fatalf("control did not touch remote config during read/verify: %d/%d", ranges, full)
		}
	} else if full != 0 {
		t.Fatalf("local root still opens remote config: %d", full)
	}
	t.Logf("MA2665 arm=%s exact_signed=96 config_reads_ranges=%d config_reads_verify=%d elapsed=%s", os.Getenv("MA2665_ARM"), ranges, full-ranges, elapsed)
}
