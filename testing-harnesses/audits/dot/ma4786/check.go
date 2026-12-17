package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/xml"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

func TestMA4786ConcurrentDelete(t *testing.T) {
	root := t.TempDir()
	s, e := OpenStore(root)
	if e != nil {
		t.Fatal(e)
	}
	defer func() {
		if s != nil {
			s.Close()
		}
	}()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	const workers = 12
	const width = 37
	var keys [workers][]string
	for w := range workers {
		for i := range width {
			k := fmt.Sprintf("group/%02d/%03d", w, i)
			keys[w] = append(keys[w], k)
			if i%3 != 0 {
				if _, e = s.PutObject("b", k, []byte(k), "text/plain", nil); e != nil {
					t.Fatal(e)
				}
			}
		}
	}
	c := Credentials{AccessKeyID: "AKIAMA4786SIGNEDFIXTURE", SecretAccessKey: "MA4786LocalSignedFixture0123456789"}
	srv := NewServer(s, c, "us-east-1")
	begin := make(chan struct{})
	var group sync.WaitGroup
	for w := range workers {
		group.Add(1)
		go func() {
			defer group.Done()
			<-begin
			body := deleteRequestXML(false, keys[w]...)
			r := httptest.NewRequest(http.MethodPost, "/b?delete", bytes.NewReader(body))
			sum := sha256.Sum256(body)
			if e := signSigV4Request(r, c, "us-east-1", hex.EncodeToString(sum[:]), time.Now()); e != nil {
				t.Error(e)
				return
			}
			out := httptest.NewRecorder()
			srv.ServeHTTP(out, r)
			var result deleteResultXML
			if e := xml.Unmarshal(out.Body.Bytes(), &result); e != nil || out.Code != 200 || len(result.Deleted) != width || len(result.Errors) != 0 {
				t.Errorf("reply group=%d code=%d parsed=%+v err=%v", w, out.Code, result, e)
				return
			}
			for i, d := range result.Deleted {
				if d.Key != keys[w][i] {
					t.Errorf("reply changed order group=%d row=%d", w, i)
				}
			}
		}()
	}
	close(begin)
	group.Wait()
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s = nil
	s, e = OpenStore(root)
	if e != nil {
		t.Fatal(e)
	}
	p, e := s.ListObjectsV2("b", "", "", "", 1000)
	if e != nil || len(p.contents) != 0 {
		t.Fatalf("some acknowledged deletes missing after reopen: %d %v", len(p.contents), e)
	}
	v, e := s.Verify(true)
	if e != nil || !v.OK() {
		t.Fatalf("deep verify after concurrent deletes: %+v %v", v, e)
	}
}
