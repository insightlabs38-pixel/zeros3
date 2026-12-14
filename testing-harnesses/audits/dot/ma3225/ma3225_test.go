package main

import (
	"bytes"
	"context"
	"crypto/md5"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"
)

func ma3225Fixture(t *testing.T, n int) (*Store, time.Time, *multipartExpiryRule) {
	t.Helper()
	t.Setenv("ZEROS3_JOURNAL_FORMAT", "j2")
	t.Setenv("ZEROS3_PUBLICATION", "split")
	s, e := OpenStore(t.TempDir())
	mustOK(t, e)
	t.Cleanup(func() { s.Close() })
	mustOK(t, s.CreateBucket("b"))
	now := time.Date(2026, 6, 15, 0, 0, 0, 0, time.UTC)
	for i := 0; i < n; i++ {
		_, e = s.createMultipartUpload("b", fmt.Sprintf("pending/%04d", i), "application/octet-stream", nil, now.Add(-72*time.Hour))
		mustOK(t, e)
	}
	return s, now, &multipartExpiryRule{Bucket: "b", Prefix: "pending/", Days: 1}
}
func ma3225Quantile(a []time.Duration) int64 {
	a = slices.Clone(a)
	slices.Sort(a)
	return a[(len(a)*95+99)/100-1].Nanoseconds()
}
func TestMA3225SignedContention(t *testing.T) {
	defer ma3221Group.Store(false)
	reps := 4
	if testing.Short() {
		reps = 1
	}
	for _, wait := range []time.Duration{0, 1200 * time.Microsecond} {
		for j := 0; j < reps; j++ {
			for k := 0; k < 4; k++ {
				arm := (j + k) % 4
				width := []int{1, 4, 16, 1}[arm]
				t.Run(fmt.Sprintf("%d/%d/%d", wait, j, arm), func(t *testing.T) {
					s, now, rule := ma3225Fixture(t, 128)
					srv, signer := newTestServerAndSignerFor(t, s)
					ts := httptest.NewServer(srv)
					defer ts.Close()
					c := ts.Client()
					c.Timeout = 8 * time.Second
					r := doSignedRequest(t, c, ts.URL, signer, http.MethodPut, "/b/warm", []byte("warm"), nil)
					_, e := io.Copy(io.Discard, r.Body)
					r.Body.Close()
					mustOK(t, e)
					if r.StatusCode != 200 {
						t.Fatal(r.StatusCode)
					}
					ma3221Group.Store(width > 1)
					ma3225Width.Store(int32(width))
					prior := testJournalFault
					defer func() { testJournalFault = prior }()
					if wait > 0 {
						testJournalFault = func(point string, n int) (int, error) {
							if point == faultJournalSync {
								time.Sleep(wait)
							}
							return n, nil
						}
					}
					start := time.Now().Add(8 * time.Millisecond)
					type expiry struct {
						count int
						err   error
						time  time.Duration
					}
					done := make(chan expiry, 1)
					go func() {
						if d := time.Until(start.Add(time.Millisecond)); d > 0 {
							time.Sleep(d)
						}
						n, e := s.expireMultipart(t.Context(), rule, now)
						done <- expiry{n, e, time.Since(start)}
					}()
					defer func() {
						if done != nil {
							<-done
						}
					}()
					const count = 60
					active, tail := make([]time.Duration, count), make([]time.Duration, count)
					for i := 0; i < count; i++ {
						target := start.Add(time.Duration(i) * 2 * time.Millisecond)
						if d := time.Until(target); d > 0 {
							time.Sleep(d)
						}
						a := time.Now()
						path, body := fmt.Sprintf("/b/signed/%04d", i), []byte(fmt.Sprintf("foreground/%04d", i))
						resp := doSignedRequest(t, c, ts.URL, signer, http.MethodPut, path, body, nil)
						_, e := io.Copy(io.Discard, resp.Body)
						resp.Body.Close()
						active[i] = time.Since(a)
						tail[i] = time.Since(target)
						mustOK(t, e)
						if resp.StatusCode != 200 || strings.Trim(resp.Header.Get("ETag"), "\"") != fmt.Sprintf("%x", md5.Sum(body)) {
							t.Fatal("write did not publish exact body", i, resp.StatusCode)
						}
					}
					x := <-done
					done = nil
					mustOK(t, x.err)
					testJournalFault = prior
					if x.count != 128 || len(s.eligibleMultipartExpiry(rule, now, 1)) != 0 {
						t.Fatal("partial expiry", x.count)
					}
					for i := 0; i < count; i++ {
						path, body := fmt.Sprintf("/b/signed/%04d", i), []byte(fmt.Sprintf("foreground/%04d", i))
						resp := doSignedRequest(t, c, ts.URL, signer, http.MethodGet, path, nil, nil)
						got, e := io.ReadAll(resp.Body)
						resp.Body.Close()
						mustOK(t, e)
						if resp.StatusCode != 200 || !bytes.Equal(body, got) {
							t.Fatal("write readback", i, resp.StatusCode)
						}
					}
					t.Logf("MA3225 delay_ns=%d rep=%d arm=%d width=%d signed=%d expired=%d expiry_elapsed_ns=%d put_client_p95_ns=%d put_scheduled_p95_ns=%d", wait.Nanoseconds(), j, arm, width, count, x.count, x.time.Nanoseconds(), ma3225Quantile(active), ma3225Quantile(tail))
				})
			}
		}
	}
}
func TestMA3225CancelAtSync(t *testing.T) {
	defer ma3221Group.Store(false)
	for _, width := range []int{1, 4, 16} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			s, now, rule := ma3225Fixture(t, 32)
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			ma3221Group.Store(width > 1)
			ma3225Width.Store(int32(width))
			old := testJournalFault
			defer func() { testJournalFault = old }()
			testJournalFault = func(point string, n int) (int, error) {
				if point == faultJournalSync {
					cancel()
				}
				return n, nil
			}
			added, e := s.expireMultipart(ctx, rule, now)
			if !errors.Is(e, context.Canceled) || added != width {
				t.Fatal("unexpected first group cancellation", added, e, width)
			}
			if n := len(s.eligibleMultipartExpiry(rule, now, 128)); n != 32-width {
				t.Fatal("post-cancel membership", n)
			}
			t.Logf("MA3225 exact cancel after initial append width=%d", width)
		})
	}
}
