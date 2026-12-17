package main

import (
	"bytes"
	"fmt"
	"testing"
)

func TestMA4934ExactStatsAcrossReopen(t *testing.T) {
	dir := t.TempDir()
	s, e := OpenStore(dir)
	mustOK(t, e)
	for _, b := range []string{"a", "b", "empty"} {
		mustOK(t, s.CreateBucket(b))
	}
	const n, depth = 96, 6
	put := func(bucket, key string, data []byte) {
		defer s.beginOp()()
		in, e := s.ingestStream(bytes.NewReader(data), true, ingestOptions{size: int64(len(data)), overlapFlush: true})
		mustOK(t, e)
		_, e = s.commitIngested(bucket, key, in, "application/octet-stream", nil, putCondition{})
		mustOK(t, e)
	}
	var bytesHist int64
	for v := range depth {
		for i := range n {
			bucket := "a"
			if i%2 == 0 {
				bucket = "b"
			}
			data := bytes.Repeat([]byte{byte(v), byte(i % 13)}, 11+v)
			put(bucket, fmt.Sprintf("key/%03d", i), data)
			if v+1 < depth {
				bytesHist += int64(len(data))
			}
		}
	}
	_, e = s.CreateMultipartUpload("a", "active", "application/octet-stream", nil)
	mustOK(t, e)
	mustOK(t, s.nsConsolidate(true))
	mustOK(t, s.Close())
	s, e = OpenStore(dir)
	mustOK(t, e)
	defer s.Close()
	s.mu.Lock()
	folded := s.ns.gen != nil && s.ns.hist != nil && s.ns.hist.dir.Rows == n
	s.mu.Unlock()
	if !folded {
		t.Fatal("not a real reopened folded history")
	}
	whole, e := s.computeStats(statsScope{})
	mustOK(t, e)
	a, e := s.computeStats(statsScope{bucket: "a"})
	mustOK(t, e)
	b, e := s.computeStats(statsScope{bucket: "b", prefix: "key/"})
	mustOK(t, e)
	missing, e := s.computeStats(statsScope{bucket: "none"})
	mustOK(t, e)
	point, e := s.computeStats(statsScope{bucket: "b", key: "key/000"})
	mustOK(t, e)
	if whole.BucketCount != 3 || whole.CurrentObjectCount != n || whole.HistoricalVersionCount != n*(depth-1) || whole.HistoricalVersionLogicalBytes != bytesHist || whole.ActiveMultipartUploadCount != 1 ||
		whole.CurrentObjectCount != a.CurrentObjectCount+b.CurrentObjectCount || whole.HistoricalVersionCount != a.HistoricalVersionCount+b.HistoricalVersionCount ||
		whole.HistoricalVersionLogicalBytes != a.HistoricalVersionLogicalBytes+b.HistoricalVersionLogicalBytes ||
		point.CurrentObjectCount != 1 || point.HistoricalVersionCount != depth-1 || missing.BucketCount != 0 {
		t.Fatalf("replayed whole and scoped stats changed: %+v %+v %+v %+v", whole, a, b, point)
	}
}
