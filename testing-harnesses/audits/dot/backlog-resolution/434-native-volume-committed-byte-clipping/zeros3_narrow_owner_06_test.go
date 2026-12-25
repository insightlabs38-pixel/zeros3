package main

// Exact owner test helper declarations extracted from zeros3_df120_test.go.
import (
	"os/exec"
	"net/http"
	"net/http/httptest"
	"testing"
)

var df120Creds = Credentials{AccessKeyID: "AKIADF120MANIFESTPR1", SecretAccessKey: "DF120ManifestPeerSecretKeyForRepairTst1"}

func df120Peer(t *testing.T, dir string, wrap func(http.Handler) http.Handler) syncClientConfig {
	t.Helper()
	peerDir := t.TempDir()
	if out, err := exec.Command("cp", "-a", dir+"/.", peerDir).CombinedOutput(); err != nil {
		t.Fatalf("cp: %v %s", err, out)
	}
	peer, err := OpenStore(peerDir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { peer.Close() })
	var h http.Handler = NewServer(peer, df120Creds, "us-east-1")
	if wrap != nil {
		h = wrap(h)
	}
	ts := httptest.NewServer(h)
	t.Cleanup(ts.Close)
	return mustPeerConfig(ts, df120Creds, "us-east-1")
}
