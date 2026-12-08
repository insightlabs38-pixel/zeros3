package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"
)

func lr310SignedSample(t *testing.T, c *http.Client, endpoint string, signer testSigner, q lr306Query, partial bool) int64 {
	t.Helper()
	p := (&url.URL{Path: "/source/" + q.name}).EscapedPath()
	headers := map[string]string{}
	if partial {
		headers["Range"] = fmt.Sprintf("bytes=%d-%d", q.r.start, q.r.end)
	}
	at := time.Now()
	res := doSignedRequest(t, c, endpoint, signer, http.MethodGet, p, nil, headers)
	body, e := io.ReadAll(res.Body)
	mustOK(t, e)
	mustOK(t, res.Body.Close())
	elapsed := time.Since(at).Nanoseconds()
	if partial {
		rangePrefix := fmt.Sprintf("bytes %d-%d/", q.r.start, q.r.end)
		if res.StatusCode != http.StatusPartialContent || !strings.HasPrefix(res.Header.Get("Content-Range"), rangePrefix) || !bytes.Equal(body, q.want) {
			t.Fatalf("signed range mismatch key=%q status=%d range=%q bytes=%d", q.name, res.StatusCode, res.Header.Get("Content-Range"), len(body))
		}
	} else if res.StatusCode != http.StatusOK || sha256.Sum256(body) != q.whole {
		t.Fatalf("signed complete object mismatch key=%q status=%d bytes=%d", q.name, res.StatusCode, len(body))
	}
	return elapsed
}

func lr310SignedPair(t *testing.T, s *Store, qs []lr306Query) (fullP95, rangeP95, checkedCPU int64) {
	t.Helper()
	srv, signer := newTestServerAndSignerFor(t, s)
	remote := httptest.NewServer(srv)
	defer remote.Close()
	client := remote.Client()
	client.Timeout = 5 * time.Second
	for _, q := range qs {
		lr310SignedSample(t, client, remote.URL, signer, q, false)
		lr310SignedSample(t, client, remote.URL, signer, q, true)
	}
	full, part := make([]int64, 0, 2*len(qs)), make([]int64, 0, 2*len(qs))
	start := ma483CPU(t)
	for range 2 {
		for _, q := range qs {
			full = append(full, lr310SignedSample(t, client, remote.URL, signer, q, false))
			part = append(part, lr310SignedSample(t, client, remote.URL, signer, q, true))
		}
	}
	checkedCPU = (ma483CPU(t) - start).Nanoseconds()
	slices.Sort(full)
	slices.Sort(part)
	return full[95*(len(full)-1)/100], part[95*(len(part)-1)/100], checkedCPU
}
