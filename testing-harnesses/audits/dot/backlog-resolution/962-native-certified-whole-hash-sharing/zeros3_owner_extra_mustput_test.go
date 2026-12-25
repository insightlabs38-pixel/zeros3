package main
import "testing"
// Exact owner declaration source blob 18d0de6c58ca90c70290ce448a88396c1c9fd157.
func mustPutObject(t *testing.T, store *Store, bucket, key string, body []byte, contentType string, metadata map[string]string) *objectEntry {
	t.Helper()
	entry, err := store.PutObject(bucket, key, body, contentType, metadata)
	if err != nil {
		t.Fatal(err)
	}
	return entry
}

