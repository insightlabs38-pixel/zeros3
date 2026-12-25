package main

// Exact owner test helper declarations extracted from zeros3_authority_test.go.
import (
	"io"
	"testing"
)

var _ = io.EOF

func OpenStoreT(t *testing.T, dir string) *Store {
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}
