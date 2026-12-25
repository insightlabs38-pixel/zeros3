package main

// Exact owner test helper declarations extracted from zeros3_df145_test.go.
import (
	"bytes"
	"testing"
)

func df145Append(t testing.TB, s *Store, key string, want *[]byte, body []byte) {
	t.Helper()
	e, err := s.appendObject(appendRequest{bucket: "b", key: key, off: int64(len(*want)), size: int64(len(body))}, bytes.NewReader(body))
	if err != nil {
		t.Fatalf("append %d bytes at %d: %v", len(body), len(*want), err)
	}
	*want = append(*want, body...)
	if e.size != int64(len(*want)) {
		t.Fatalf("size %d, want %d", e.size, len(*want))
	}
}
