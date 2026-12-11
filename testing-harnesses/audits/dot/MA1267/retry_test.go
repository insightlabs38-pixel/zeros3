package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

type ma1267SourceKey struct{}
type ma1267Source struct {
	r                 io.ReaderAt
	size              int64
	attempts, drained atomic.Int64
}

func ma1267Attempt(ctx context.Context, r *remoteStore, method, target string, source *ma1267Source, payload string, handle func(*http.Response) error) error {
	end, e := url.Parse(target)
	if e != nil {
		return e
	}
	if end.Hostname() != "127.0.0.1" && end.Hostname() != "::1" {
		return fmt.Errorf("test fixture only")
	}
	ctx, cancel := context.WithTimeout(ctx, remoteAttemptTimeout)
	defer cancel()
	source.attempts.Add(1)
	body := NewStream(source.r, 0, source.size)
	stop := context.AfterFunc(ctx, func() { body.Close() })
	defer stop()
	defer func() { body.Close(); <-body.Drained(); source.drained.Add(1) }()
	req, e := http.NewRequestWithContext(ctx, method, target, body)
	if e != nil {
		return e
	}
	req.ContentLength = source.size
	if e = signSigV4Request(req, r.creds, r.cfg.Region, payload, time.Now()); e != nil {
		return e
	}
	resp, e := r.http.Do(req)
	if e != nil {
		return remoteRetryable{e}
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 {
		io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		return remoteRetryable{fmt.Errorf("status %d", resp.StatusCode)}
	}
	return handle(resp)
}

type ma1267Transient struct {
	base       http.RoundTripper
	sum        [32]byte
	last       atomic.Int64
	firstMatch atomic.Bool
}

func (t *ma1267Transient) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.Method == http.MethodPut && t.last.Add(1) == 1 {
		h := sha256.New()
		n, e := io.Copy(h, req.Body)
		req.Body.Close()
		if e != nil || n != req.ContentLength || [32]byte(h.Sum(nil)) != t.sum {
			return nil, fmt.Errorf("first attempt body proof did not match")
		}
		t.firstMatch.Store(true)
		return &http.Response{StatusCode: http.StatusServiceUnavailable, Status: "503 Service Unavailable", Body: io.NopCloser(strings.NewReader("local fixture temporary status")), Header: make(http.Header), Request: req}, nil
	}
	return t.base.RoundTrip(req)
}
func TestMA1267KnownBodyRetry(t *testing.T) {
	data := genRandomBytes(126700, 5<<20)
	sum := sha256.Sum256(data)
	for _, reader := range []bool{false, true} {
		t.Run(fmt.Sprint(reader), func(t *testing.T) {
			origin := newDF22Remote(t)
			root := t.TempDir()
			df22Init(t, root, origin, "ma1267")
			rs, e := remoteStoreFor(root)
			mustOK(t, e)
			defer closeRemoteStore(root)
			orig := rs.http
			base := orig.Transport
			if base == nil {
				base = http.DefaultTransport
			}
			tr := &ma1267Transient{base: base, sum: sum}
			client := *orig
			client.Transport = tr
			client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
			rs.http = &client
			defer func() { rs.http = orig }()
			okCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			defer cancel()
			p := &ma1267Source{r: bytes.NewReader(data), size: int64(len(data))}
			payload := data
			ctx := okCtx
			if reader {
				ctx = context.WithValue(ctx, ma1267SourceKey{}, p)
				payload = nil
			}
			before := rs.snapshot()
			mustOK(t, rs.doProved(ctx, "ma1267 owned retry", http.MethodPut, rs.objectURL("object", ""), payload, hex.EncodeToString(sum[:]), nil,
				func(resp *http.Response) error {
					if resp.StatusCode != http.StatusOK {
						return remoteStatusError(resp)
					}
					return nil
				}))
			after := rs.snapshot()
			if after.Retries-before.Retries != 1 || after.Failures != before.Failures || tr.last.Load() != 2 || !tr.firstMatch.Load() {
				t.Fatal("retry accounting differs", before, after, tr.last.Load())
			}
			if reader && (p.attempts.Load() != 2 || p.drained.Load() != 2) {
				t.Fatal("created body attempts did not drain")
			}
			n, e := rs.head(okCtx, "object")
			mustOK(t, e)
			h := sha256.New()
			mustOK(t, rs.stream(okCtx, "object", n, func() io.Writer { return h }))
			if n != int64(len(data)) || [32]byte(h.Sum(nil)) != sum {
				t.Fatal("signed retry readback differs")
			}
			t.Logf("reader=%t normal_retries=1 observed_put_attempts=2 body_drained=%d bytes=%d sha=%x", reader, p.drained.Load(), n, sum)
		})
	}
}
