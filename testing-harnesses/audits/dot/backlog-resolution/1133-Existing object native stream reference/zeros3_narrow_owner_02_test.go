package main

// Exact owner test helper declarations extracted from zeros3_df145_test.go.
import (
	"net/http/httptest"
	"testing"
)

func df145Serve(t *testing.T, s *Store) syncClientConfig {
	srv, signer := newTestServerAndSignerFor(t, s)
	ts := httptest.NewServer(srv)
	t.Cleanup(ts.Close)
	return syncClientConfig{Endpoint: ts.URL, Bucket: "b", Key: "k", Creds: Credentials{AccessKeyID: signer.accessKey, SecretAccessKey: signer.secretKey}, Region: signer.region}
}
