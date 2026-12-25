package main

// Exact owner test helper declarations extracted from zeros3_rep_test.go.
import (
	"io"
	"testing"
)

func repReadAll(t testing.TB, s *Store, man manifestV1, rng byteRange) []byte {
	t.Helper()
	return repCollectReader(t, s.openObjectReader(man, rng))
}

func repCollectReader(t testing.TB, rd objectReader) []byte {
	t.Helper()
	defer rd.close()
	var out []byte
	for {
		b, err := rd.next()
		if err == io.EOF {
			return out
		}
		if err != nil {
			t.Fatalf("read: %v", err)
		}
		out = append(out, b...)
	}
}

func repManifestOf(t testing.TB, s *Store, bucket, key string) (*objectEntry, manifestV1) {
	t.Helper()
	e, man, err := s.HeadObject(bucket, key)
	if err != nil {
		t.Fatal(err)
	}
	return e, man
}
