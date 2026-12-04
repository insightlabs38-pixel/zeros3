package main

import "bytes"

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
