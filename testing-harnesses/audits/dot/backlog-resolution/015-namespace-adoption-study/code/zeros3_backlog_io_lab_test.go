//go:build backloglab

package main

import (
	"bytes"
	"io"
)

// Same native ingest/commit and ordinary read entry paths as the root
// tests, with different lab-only names so standalone builds need not
// compile the entire root suite.
func backlogLabPut(s *Store, bucket, key string, body []byte, contentType string) (*objectEntry, error) {
	defer s.beginOp()()
	if e := s.HeadBucket(bucket); e != nil {
		return nil, e
	}
	ing, e := s.ingestStream(bytes.NewReader(body), true, ingestOptions{size: int64(len(body)), overlapFlush: true})
	if e != nil {
		return nil, e
	}
	return s.commitIngested(bucket, key, ing, contentType, nil, putCondition{})
}

func backlogLabGet(s *Store, bucket, key string) (*objectEntry, []byte, error) {
	defer s.beginRead()()
	entry, man, e := s.HeadObject(bucket, key)
	if e != nil {
		return nil, nil, e
	}
	rd := s.openObjectReader(man, byteRange{start: 0, end: entry.size - 1})
	defer rd.close()
	var out []byte
	for {
		data, e := rd.next()
		if e == io.EOF {
			return entry, out, nil
		}
		if e != nil {
			return nil, nil, e
		}
		out = append(out, data...)
	}
}
