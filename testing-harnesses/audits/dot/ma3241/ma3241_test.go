package main

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"testing"
	"time"
)

func ma3241p95(s []time.Duration) int64 {
	q := slices.Clone(s)
	slices.Sort(q)
	return q[(len(q)*95+99)/100-1].Nanoseconds()
}
func TestMA3241SignedFirstPageWriters(t *testing.T) {
	defer ma3235Fast.Store(false)
	srv, signer := newTestServerAndSigner(t)
	s := srv.store
	ts := httptest.NewServer(srv)
	defer ts.Close()
	c := ts.Client()
	c.Timeout = 8 * time.Second
	mustOK(t, doCreateBucket(t, c, ts.URL, signer, "b"))
	mustOK(t, doCreateBucket(t, c, ts.URL, signer, "other"))
	_ = doCreateMultipartUpload(t, c, ts.URL, signer, "b", "native-seed")
	s.mu.Lock()
	for i := range 65536 {
		id := fmt.Sprintf("id-%08d", i)
		s.uploads[id] = &multipartUpload{bucket: "b", key: fmt.Sprintf("archives/猫<&/%06d", i/4), uploadID: id, createdAt: time.Unix(int64(1700000000+i), 0).UTC()}
	}
	s.mu.Unlock()
	request := func(method, path string) ([]byte, int, error) {
		req := mustSignedRequest(t, signer, method, ts.URL+path, nil)
		resp, e := c.Do(req)
		if e != nil {
			return nil, 0, e
		}
		b, e := io.ReadAll(resp.Body)
		resp.Body.Close()
		return b, resp.StatusCode, e
	}
	type sample struct{ client, scheduled time.Duration }
	type writerResult struct {
		values []sample
		err    error
	}
	summarize := func(v []sample) (int64, int64) {
		a, b := make([]time.Duration, len(v)), make([]time.Duration, len(v))
		for i, s := range v {
			a[i] = s.client
			b[i] = s.scheduled
		}
		return ma3241p95(a), ma3241p95(b)
	}
	reps := 4
	if testing.Short() {
		reps = 1
	}
	for _, gap := range []time.Duration{15 * time.Millisecond, 36 * time.Millisecond} {
		for _, limit := range []int{32, 1000} {
			path := fmt.Sprintf("/b?uploads&max-uploads=%d", limit)
			ma3235Fast.Store(false)
			want, status, e := request(http.MethodGet, path)
			mustOK(t, e)
			if status != 200 {
				t.Fatal("baseline", status)
			}
			var r listMultipartUploadsResult
			mustOK(t, xml.Unmarshal(want, &r))
			if len(r.Upload) != limit || !r.IsTruncated {
				t.Fatal("fixture never selected full requested page")
			}
			for j := 0; j < reps; j++ {
				for i := 0; i < 3; i++ {
					arm := (i + j) % 3
					t.Run(fmt.Sprintf("%d/%d/%d/%d", gap, limit, j, arm), func(t *testing.T) {
						ma3235Fast.Store(arm == 1)
						start := time.Now().Add(12 * time.Millisecond)
						const walks, mutations = 20, 36
						finished := make(chan writerResult, 1)
						go func() {
							values := make([]sample, mutations)
							for k := range mutations {
								target := start.Add(2*time.Millisecond + time.Duration(k)*15*time.Millisecond)
								if d := time.Until(target); d > 0 {
									time.Sleep(d)
								}
								before := time.Now()
								raw, code, e := request(http.MethodPost, "/other/transient?uploads")
								if e != nil || code != 200 {
									finished <- writerResult{err: fmt.Errorf("create status=%d error=%v", code, e)}
									return
								}
								var id struct {
									UploadID string `xml:"UploadId"`
								}
								if e = xml.Unmarshal(raw, &id); e != nil || id.UploadID == "" {
									finished <- writerResult{err: fmt.Errorf("create response did not contain upload ID: %v", e)}
									return
								}
								_, code, e = request(http.MethodDelete, "/other/transient?uploadId="+url.QueryEscape(id.UploadID))
								if e != nil || code != 204 {
									finished <- writerResult{err: fmt.Errorf("abort status=%d error=%v", code, e)}
									return
								}
								values[k] = sample{time.Since(before), time.Since(target)}
							}
							finished <- writerResult{values: values}
						}()
						defer func() {
							if finished != nil {
								<-finished
							}
						}()
						values := make([]sample, walks)
						for k := range walks {
							target := start.Add(time.Duration(k) * gap)
							if d := time.Until(target); d > 0 {
								time.Sleep(d)
							}
							before := time.Now()
							raw, code, e := request(http.MethodGet, path)
							values[k] = sample{time.Since(before), time.Since(target)}
							if e != nil || code != 200 || !bytes.Equal(raw, want) {
								t.Fatalf("list not exact code=%d error=%v", code, e)
							}
						}
						w := <-finished
						finished = nil
						mustOK(t, w.err)
						lp, ls := summarize(values)
						wp, ws := summarize(w.values)
						t.Logf("MA3241 gap_ms=%d limit=%d rep=%d arm=%d exact_lists=%d exact_create_abort=%d list_client_p95_ns=%d list_scheduled_p95_ns=%d writer_client_p95_ns=%d writer_scheduled_p95_ns=%d", gap.Milliseconds(), limit, j, arm, len(values), len(w.values), lp, ls, wp, ws)
					})
				}
			}
		}
	}
}
