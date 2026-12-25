package main

// Exact owner test helper declarations extracted from zeros3_test.go.
import (
	"testing"
)

func mustOK(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

type testSigner struct {
	accessKey, secretKey, region string
}

func newTestServerAndSignerFor(t *testing.T, store *Store) (*Server, testSigner) {
	t.Helper()
	creds := Credentials{AccessKeyID: "AKIATESTACCESSKEY0001", SecretAccessKey: "TestSecretKeyForZeroS3UnitTests0123456789"}
	return NewServer(store, creds, "us-east-1"), testSigner{accessKey: creds.AccessKeyID, secretKey: creds.SecretAccessKey, region: "us-east-1"}
}
