package main

import (
	"bytes"
	"fmt"
	"testing"
	"time"
)

func TestMA4946ExactStatsAcrossReopen(t *testing.T) {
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

func TestMA4946RootReaderGolden(t *testing.T) {
	d := newNSDict([]string{"text/plain"})
	want := []*historyVersionEntry{
		{manifestUUID: "0190a1b2-c3d4-7e5f-8a9b-0c1d2e3f4a5b", versionID: "v1", archivedAt: time.Unix(5, 1).UTC(), contentType: "text/plain", seq: 7, size: 534},
		{manifestUUID: "inline", versionID: "id", etag: "3-9", archivedAt: time.Unix(-2, 0).In(time.FixedZone("off", 3600)), seq: 9, size: 211},
	}
	want[0].manifestSHA256[0] = 88
	want[1].manifestSHA256[31] = 93
	p, e := d.appendHistory(nil, want)
	mustOK(t, e)
	slots := 0
	_, e = historyRoots(p, nil, d.strs, func(key []byte, sha [32]byte) {
		if slots >= len(want) || string(key) != want[slots].manifestUUID || sha != want[slots].manifestSHA256 {
			t.Fatal("root callback differed")
		}
		slots++
	})
	mustOK(t, e)
	_, n, bytes, err := ma4946ScalarTotals(p, nil, d.strs, nil)
	mustOK(t, err)
	if slots != 2 || n != 2 || bytes != 745 {
		t.Fatal("root callback or totals differed")
	}
	for j := range p {
		_, _, _, e := ma4946ScalarTotals(p[:j], nil, d.strs, nil)
		if e == nil {
			t.Fatal("shared parser treated a truncated prefix as a full row")
		}
	}
}

func ma4946ScalarTotals(p, scratch []byte, strs []string) ([]byte, int64, int64, error) {
	var n, b int64
	out, err := historyRootsWithSize(p, scratch, strs, func(_ []byte, _ [32]byte, size int64) { n++; b += size })
	return out, n, b, err
}
