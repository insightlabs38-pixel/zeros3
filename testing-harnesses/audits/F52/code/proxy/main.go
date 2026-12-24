// countproxy: a loopback reverse proxy that records every S3 request (method, path, range,
// status, response bytes, duration) as JSON lines, and can add a fixed delay per request
// to model a remote round trip. Lab oracle only; not part of the engine.
package main

import (
	"encoding/json"
	"flag"
	"io"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"sync"
	"time"
)

type rec struct {
	T      float64 `json:"t"`
	Method string  `json:"m"`
	Path   string  `json:"p"`
	Query  string  `json:"q,omitempty"`
	Range  string  `json:"r,omitempty"`
	Status int     `json:"s"`
	Bytes  int64   `json:"b"`
	DurUS  int64   `json:"us"`
}

type countWriter struct {
	http.ResponseWriter
	n      int64
	status int
}

func (c *countWriter) WriteHeader(s int) { c.status = s; c.ResponseWriter.WriteHeader(s) }
func (c *countWriter) Write(p []byte) (int, error) {
	if c.status == 0 {
		c.status = 200
	}
	n, err := c.ResponseWriter.Write(p)
	c.n += int64(n)
	return n, err
}
func (c *countWriter) Flush() {
	if f, ok := c.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

func main() {
	listen := flag.String("listen", "127.0.0.1:9100", "listen address")
	target := flag.String("target", "http://127.0.0.1:9000", "upstream")
	logPath := flag.String("log", "", "JSONL log (reopened on SIGHUP is not supported; use /_proxy/rotate)")
	delay := flag.Duration("delay", 0, "added latency before each upstream request")
	flag.Parse()
	u, err := url.Parse(*target)
	if err != nil {
		log.Fatal(err)
	}
	rp := httputil.NewSingleHostReverseProxy(u)
	orig := rp.Director
	rp.Director = func(r *http.Request) { host := r.Host; orig(r); r.Host = host }
	rp.FlushInterval = -1
	var mu sync.Mutex
	var out io.WriteCloser
	open := func(p string) {
		mu.Lock()
		defer mu.Unlock()
		if out != nil {
			out.Close()
			out = nil
		}
		if p == "" {
			return
		}
		f, err := os.OpenFile(p, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
		if err != nil {
			log.Fatal(err)
		}
		out = f
	}
	open(*logPath)
	d := *delay
	t0 := time.Now()
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/_proxy/rotate" { // ?log=PATH&delay=DUR
			open(r.URL.Query().Get("log"))
			if v := r.URL.Query().Get("delay"); v != "" {
				d, _ = time.ParseDuration(v)
			}
			w.WriteHeader(204)
			return
		}
		st := time.Now()
		if d > 0 {
			time.Sleep(d)
		}
		cw := &countWriter{ResponseWriter: w}
		rp.ServeHTTP(cw, r)
		e := rec{T: st.Sub(t0).Seconds(), Method: r.Method, Path: r.URL.Path, Query: r.URL.RawQuery, Range: r.Header.Get("Range"),
			Status: cw.status, Bytes: cw.n, DurUS: time.Since(st).Microseconds()}
		b, _ := json.Marshal(e)
		mu.Lock()
		if out != nil {
			out.Write(append(b, '\n'))
		}
		mu.Unlock()
	})
	log.Fatal(http.ListenAndServe(*listen, nil))
}
