package main

// Exact owner test helper declarations extracted from zeros3_test.go.
import (
	"math/rand"
	"testing"
)

func genRandomBytes(seed int64, n int) []byte {
	r := rand.New(rand.NewSource(seed))
	b := make([]byte, n)
	_, _ = r.Read(b)
	return b
}

func mustOK(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func withTestHook(t *testing.T, fn func(point string)) {
	t.Helper()
	old := testHook
	testHook = fn
	t.Cleanup(func() { testHook = old })
}

func mustPutObject(t *testing.T, store *Store, bucket, key string, body []byte, contentType string, metadata map[string]string) *objectEntry {
	t.Helper()
	entry, err := store.PutObject(bucket, key, body, contentType, metadata)
	if err != nil {
		t.Fatal(err)
	}
	return entry
}
