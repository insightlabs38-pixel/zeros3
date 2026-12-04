package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

// This descriptor fixture is legal v1 sync with explicit rows. It isolates
// root cardinality of one dense queried object, not natural CDC granularity.
func ma22DenseFixture(tb testing.TB, n int) (*Server, *http.Request) {
	tb.Helper()
	s, e := OpenStore(tb.TempDir())
	if e != nil {
		tb.Fatal(e)
	}
	tb.Cleanup(func() { s.Close() })
	bucket := "density-fixture"
	if e = s.CreateBucket(bucket); e != nil {
		tb.Fatal(e)
	}
	chunks := make([]syncChunkDescriptor, 0, n)
	shares := make([]syncChunkDescriptor, 0, n/7)
	for i := range n {
		p := []byte(fmt.Sprintf("explicit native chunk row %06d", i))
		sum, e := s.casWrite(p)
		if e != nil || sum != sha256.Sum256(p) {
			tb.Fatal(e)
		}
		row := syncChunkDescriptor{SHA256: hex.EncodeToString(sum[:]), Length: int64(len(p))}
		chunks = append(chunks, row)
		if i%7 == 0 {
			shares = append(shares, row)
		}
	}
	srv := NewServer(s, Credentials{}, "us-east-1")
	put := func(key string, rows []syncChunkDescriptor) {
		w := httptest.NewRecorder()
		srv.commitSyncRequest(w, syncCommitRequest{Protocol: zeros3SyncProtocolVersion, CDC: zeros3SyncCDCFormat, Hash: zeros3SyncHashAlgorithm, Bucket: bucket, Key: key, Chunks: rows})
		if w.Code != 200 {
			tb.Fatal(w.Code, w.Body.String())
		}
	}
	put("dense", chunks)
	put("spills", shares)
	return srv, httptest.NewRequest(http.MethodGet, "/_zeros3/v1/reachability?bucket="+bucket+"&key=dense", nil)
}
func TestMA22DenseParity(t *testing.T) {
	s, r := ma22DenseFixture(t, 1024)
	a, b := httptest.NewRecorder(), httptest.NewRecorder()
	s.ma22StockReach(a, r)
	s.handleReachabilityQuery(b, r)
	if a.Code != 200 || b.Code != 200 || !bytes.Equal(a.Body.Bytes(), b.Body.Bytes()) {
		t.Fatal("dense reachability differs")
	}
}
func BenchmarkMA22Dense(b *testing.B) {
	for _, n := range []int{128, 1024} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			s, r := ma22DenseFixture(b, n)
			b.ReportAllocs()
			for b.Loop() {
				w := httptest.NewRecorder()
				s.handleReachabilityQuery(w, r)
				if w.Code != 200 {
					b.Fatal(w.Code)
				}
				ma22Sink = w.Body.Bytes()
			}
		})
	}
}
