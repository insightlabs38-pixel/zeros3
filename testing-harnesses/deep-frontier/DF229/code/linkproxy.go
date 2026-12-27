//go:build ignore

// linkproxy LISTEN CONTROL MBIT: a forward HTTP proxy for the client's link (HTTP_PROXY=http://LISTEN). At most MBIT each
// way, shared by all connections (0: no limit). CONTROL answers GET /count (bytes up, bytes down, requests) and GET /reset.
package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"sync"
	"sync/atomic"
	"time"
)

type bucket struct {
	mu   sync.Mutex
	rate float64 // bytes a second, 0: none
	at   time.Time
	debt float64
}

func (b *bucket) take(n int) {
	if b.rate == 0 {
		return
	}
	b.mu.Lock()
	now := time.Now()
	if b.at.IsZero() {
		b.at = now
	}
	b.debt = max(0, b.debt-now.Sub(b.at).Seconds()*b.rate) + float64(n)
	b.at = now
	wait := time.Duration(b.debt / b.rate * float64(time.Second))
	b.mu.Unlock()
	time.Sleep(wait)
}

type slow struct {
	r io.Reader
	b *bucket
	n *atomic.Int64
}

func (s slow) Read(p []byte) (int, error) {
	if len(p) > 32<<10 {
		p = p[:32<<10]
	}
	n, err := s.r.Read(p)
	s.b.take(n)
	s.n.Add(int64(n))
	return n, err
}

func main() {
	mbit, _ := strconv.ParseFloat(os.Args[3], 64)
	up, down := &bucket{rate: mbit * 1e6 / 8}, &bucket{rate: mbit * 1e6 / 8}
	var sent, recv, reqs atomic.Int64
	tr := &http.Transport{Proxy: nil, MaxIdleConnsPerHost: 64}
	go http.ListenAndServe(os.Args[2], http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/reset" {
			sent.Store(0)
			recv.Store(0)
			reqs.Store(0)
		}
		fmt.Fprintf(w, "%d %d %d\n", sent.Load(), recv.Load(), reqs.Load())
	}))
	http.ListenAndServe(os.Args[1], http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reqs.Add(1)
		out := r.Clone(r.Context())
		out.RequestURI = ""
		if r.Body != nil && r.ContentLength != 0 {
			out.Body = io.NopCloser(slow{r.Body, up, &sent})
		}
		resp, err := tr.RoundTrip(out)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		defer resp.Body.Close()
		for k, v := range resp.Header {
			w.Header()[k] = v
		}
		w.WriteHeader(resp.StatusCode)
		io.Copy(w, slow{resp.Body, down, &recv})
	}))
}
