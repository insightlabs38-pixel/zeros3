package main

// Exact owner test helper declarations extracted from zeros3_test.go.
import (
	"bytes"
	"io"
	"testing"
)

func (s *Store) PutObject(bucket, key string, body []byte, contentType string, metadata map[string]string) (*objectEntry, error) {
	return s.PutObjectChecked(bucket, key, body, contentType, metadata, putCondition{})
}

func (s *Store) PutObjectChecked(bucket, key string, body []byte, contentType string, metadata map[string]string, cond putCondition) (*objectEntry, error) {
	defer s.beginOp()()
	if err := s.HeadBucket(bucket); err != nil {
		return nil, err
	}
	ing, err := s.ingestStream(bytes.NewReader(body), true, ingestOptions{size: int64(len(body)), overlapFlush: true})
	if err != nil {
		return nil, err
	}
	return s.commitIngested(bucket, key, ing, contentType, metadata, cond)
}

func (s *Store) readManifestRange(man manifestV1, rng byteRange) ([]byte, error) {
	var out []byte
	rd := s.openObjectReader(man, rng)
	defer rd.close()
	for {
		data, err := rd.next()
		if err == io.EOF {
			return out, nil
		}
		if err != nil {
			return nil, err
		}
		out = append(out, data...)
	}
}

func (s *Store) GetObject(bucket, key string) (*objectEntry, []byte, error) {
	defer s.beginRead()()
	entry, man, err := s.HeadObject(bucket, key)
	if err != nil {
		return nil, nil, err
	}
	data, err := s.readManifestRange(man, byteRange{start: 0, end: entry.size - 1})
	if err != nil {
		return nil, nil, err
	}
	return entry, data, nil
}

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

func newTestStore(t *testing.T) *Store {
	t.Helper()
	dir := t.TempDir()
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}
