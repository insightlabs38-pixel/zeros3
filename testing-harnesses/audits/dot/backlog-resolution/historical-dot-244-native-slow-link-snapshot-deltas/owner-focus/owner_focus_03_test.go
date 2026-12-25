package main

import (
"net/http/httptest"
"testing"
)

func df145Verify(t testing.TB, s *Store) {
	t.Helper()
	if res, err := s.Verify(true); err != nil || !res.OK() {
		t.Fatalf("verify: %v %+v", err, res.Issues)
	}
}

func df145Serve(t *testing.T, s *Store) syncClientConfig {
	srv, signer := newTestServerAndSignerFor(t, s)
	ts := httptest.NewServer(srv)
	t.Cleanup(ts.Close)
	return syncClientConfig{Endpoint: ts.URL, Bucket: "b", Key: "k", Creds: Credentials{AccessKeyID: signer.accessKey, SecretAccessKey: signer.secretKey}, Region: signer.region}
}

