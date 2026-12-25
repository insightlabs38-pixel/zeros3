//go:build ignore

// countproxy -listen A -to B [-delay 10ms]: an HTTP relay on loopback that counts requests and body bytes by path.
// GET /__stats returns the counts since the last one. -delay is added to every request, as half a round trip each way would.
package main

import (
	"encoding/json"
	"flag"
	"io"
	"net/http"
	"sync"
	"time"
)

type count struct{ Requests, Up, Down int64 }

func main() {
	listen, to := flag.String("listen", "", ""), flag.String("to", "", "")
	delay := flag.Duration("delay", 0, "")
	flag.Parse()
	var mu sync.Mutex
	stats := map[string]*count{}
	tr := &http.Transport{MaxIdleConnsPerHost: 64, DisableCompression: true}
	http.ListenAndServe(*listen, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/__stats" {
			mu.Lock()
			defer mu.Unlock()
			json.NewEncoder(w).Encode(stats)
			stats = map[string]*count{}
			return
		}
		time.Sleep(*delay)
		mu.Lock()
		c := stats[r.URL.Path]
		if c == nil {
			c = &count{}
			stats[r.URL.Path] = c
		}
		c.Requests++
		mu.Unlock()
		up := &reader{r: r.Body, mu: &mu, n: &c.Up} // counted as it flows, so that a request cut short counts as far as it went
		q := r.Clone(r.Context())
		q.RequestURI, q.URL.Scheme, q.URL.Host, q.Body = "", "http", *to, io.NopCloser(up)
		if r.ContentLength == 0 {
			q.Body = nil
		}
		resp, err := tr.RoundTrip(q)
		if err != nil {
			w.WriteHeader(502)
			return
		}
		defer resp.Body.Close()
		for k, v := range resp.Header {
			w.Header()[k] = v
		}
		w.WriteHeader(resp.StatusCode)
		io.Copy(w, &reader{r: resp.Body, mu: &mu, n: &c.Down})
	}))
}

type reader struct {
	r  io.Reader
	mu *sync.Mutex
	n  *int64
}

func (r *reader) Read(p []byte) (int, error) {
	n, err := r.r.Read(p)
	r.mu.Lock()
	*r.n += int64(n)
	r.mu.Unlock()
	return n, err
}
