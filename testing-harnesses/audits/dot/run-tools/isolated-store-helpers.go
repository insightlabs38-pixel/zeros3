// Exact in-memory test wrappers from zeros3_test.go at fe1f3f017942d4dcfe8c014a63dd1c8ed72c7b94.
package main

import (
	"bytes"
	"io"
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
