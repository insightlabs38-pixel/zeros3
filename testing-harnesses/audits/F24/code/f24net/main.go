// f24net: F23's netproxy (testing-harnesses/audits/F23/code/netproxy), copied for F24 with two
// injected fault actions added: drop-after (lost acknowledgement) and corrupt:OFFSET.
//
// netproxy: F23's bounded network shaper and request recorder between a
// ZeroS3 store and its disposable S3-compatible endpoint (a second zeros3
// serve). Loopback only. It never logs Authorization or other headers.
//
// Model: a request first sends its body through the shared uplink token
// bucket, then waits one RTT (+ jitter) before it is forwarded (request
// propagation plus the response's first byte; connections are kept alive, no
// handshake or slow start is modeled), then its response body passes the
// shared downlink token bucket. Both buckets are shared by all connections
// (aggregate link), not per connection. Faults are deterministic rules.
package main

import (
	"bufio"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"math/rand/v2"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type bucket struct {
	mu   sync.Mutex
	next time.Time
}

// wait reserves n bytes at bps and sleeps until they have passed.
func (b *bucket) wait(ctx context.Context, n int, bps int64) {
	if bps <= 0 || n <= 0 {
		return
	}
	b.mu.Lock()
	now := time.Now()
	if b.next.Before(now) {
		b.next = now
	}
	b.next = b.next.Add(time.Duration(float64(n) / float64(bps) * float64(time.Second)))
	until := b.next
	b.mu.Unlock()
	t := time.NewTimer(time.Until(until))
	defer t.Stop()
	select {
	case <-t.C:
	case <-ctx.Done():
	}
}

type rule struct {
	Method string `json:"method"` // "" any
	Match  string `json:"match"`  // substring of path?query, "" any
	Nth    int64  `json:"nth"`    // fire on the Nth matching request (1-based); 0 with Every
	Every  int64  `json:"every"`  // fire on every k-th matching request
	Count  int64  `json:"count"`  // most firings (0 unlimited)
	Action string `json:"action"` // status:NNN | truncate:BYTES | ignore-range | bad-range | delay:MS | drop | drop-after | corrupt:OFFSET
	seen   atomic.Int64
	fired  atomic.Int64
}

type config struct {
	RTTms    float64 `json:"rtt_ms"`
	JitterMs float64 `json:"jitter_ms"` // uniform [0, jitter) added per request
	UpMbit   float64 `json:"up_mbit"`   // 0 unshaped
	DownMbit float64 `json:"down_mbit"` // 0 unshaped
	Rules    []*rule `json:"rules"`
	Label    string  `json:"label"`
}

type proxy struct {
	upstream string
	client   *http.Client
	cfg      atomic.Pointer[config]
	up, down bucket
	rng      *rand.Rand
	rngMu    sync.Mutex
	inflight atomic.Int64
	maxIn    atomic.Int64
	reqs     atomic.Int64
	conns    atomic.Int64
	logMu    sync.Mutex
	logw     *bufio.Writer
	logf     *os.File
	t0       time.Time
}

type rec struct {
	ID       int64   `json:"id"`
	Label    string  `json:"label"`
	Conn     int64   `json:"conn"`
	Method   string  `json:"m"`
	Path     string  `json:"path"`
	Query    string  `json:"q,omitempty"`
	Range    string  `json:"range,omitempty"`
	Status   int     `json:"st"`
	ReqBytes int64   `json:"req_b"`
	RespB    int64   `json:"resp_b"`
	InFlight int64   `json:"infl"`
	StartMs  float64 `json:"t0"`
	UpMs     float64 `json:"up_ms"`   // request body through the uplink
	RTTms    float64 `json:"rtt_ms"`  // applied delay incl. jitter
	SrvMs    float64 `json:"srv_ms"`  // upstream (endpoint) time to headers
	DownMs   float64 `json:"down_ms"` // response body through the downlink
	TotalMs  float64 `json:"tot_ms"`
	Fault    string  `json:"fault,omitempty"`
	Err      string  `json:"err,omitempty"`
}

func (p *proxy) log(r *rec) {
	b, _ := json.Marshal(r)
	p.logMu.Lock()
	p.logw.Write(b)
	p.logw.WriteByte('\n')
	p.logMu.Unlock()
}

func ms(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }

type connKey struct{}

func (p *proxy) pick(method, pq string) (*rule, string) {
	c := p.cfg.Load()
	for _, r := range c.Rules {
		if r.Method != "" && r.Method != method || r.Match != "" && !strings.Contains(pq, r.Match) {
			continue
		}
		n := r.seen.Add(1)
		hit := r.Nth > 0 && n == r.Nth || r.Every > 0 && n%r.Every == 0
		if !hit || r.Count > 0 && r.fired.Load() >= r.Count {
			continue
		}
		r.fired.Add(1)
		return r, r.Action
	}
	return nil, ""
}

func (p *proxy) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	cfg := p.cfg.Load()
	in := p.inflight.Add(1)
	defer p.inflight.Add(-1)
	for {
		m := p.maxIn.Load()
		if in <= m || p.maxIn.CompareAndSwap(m, in) {
			break
		}
	}
	rc := &rec{ID: p.reqs.Add(1), Label: cfg.Label, Method: r.Method, Path: r.URL.Path, Query: r.URL.RawQuery, Range: r.Header.Get("Range"),
		InFlight: in, StartMs: ms(start.Sub(p.t0))}
	if v, ok := r.Context().Value(connKey{}).(int64); ok {
		rc.Conn = v
	}
	defer func() { rc.TotalMs = ms(time.Since(start)); p.log(rc) }()
	body, err := io.ReadAll(r.Body)
	if err != nil {
		rc.Err = "reading request: " + err.Error()
		return
	}
	rc.ReqBytes = int64(len(body))
	t := time.Now()
	p.up.wait(r.Context(), len(body), int64(cfg.UpMbit*1e6/8))
	rc.UpMs = ms(time.Since(t))
	d := time.Duration(cfg.RTTms * float64(time.Millisecond))
	if cfg.JitterMs > 0 {
		p.rngMu.Lock()
		d += time.Duration(p.rng.Float64() * cfg.JitterMs * float64(time.Millisecond))
		p.rngMu.Unlock()
	}
	_, action := p.pick(r.Method, r.URL.Path+"?"+r.URL.RawQuery)
	rc.Fault = action
	if strings.HasPrefix(action, "delay:") {
		v, _ := strconv.Atoi(strings.TrimPrefix(action, "delay:"))
		d += time.Duration(v) * time.Millisecond
	}
	rc.RTTms = ms(d)
	tm := time.NewTimer(d)
	select {
	case <-tm.C:
	case <-r.Context().Done():
		tm.Stop()
		rc.Err = "client gone during rtt"
		return
	}
	if strings.HasPrefix(action, "status:") {
		code, _ := strconv.Atoi(strings.TrimPrefix(action, "status:"))
		rc.Status = code
		http.Error(w, "injected", code)
		return
	}
	if action == "drop" {
		rc.Err = "dropped"
		if hj, ok := w.(http.Hijacker); ok {
			if c, _, err := hj.Hijack(); err == nil {
				c.Close()
			}
		}
		return
	}
	out, _ := http.NewRequestWithContext(r.Context(), r.Method, p.upstream+r.URL.RequestURI(), strings.NewReader(string(body)))
	out.ContentLength = int64(len(body))
	out.Header = r.Header.Clone()
	out.Host = r.Host
	if action == "ignore-range" {
		out.Header.Del("Range") // the endpoint answers 200 with the whole object
	}
	ts := time.Now()
	resp, err := p.client.Do(out)
	rc.SrvMs = ms(time.Since(ts))
	if err != nil {
		rc.Err = err.Error()
		rc.Status = 502
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()
	if action == "drop-after" {
		// F24 lost acknowledgement (injected): the endpoint applied the request; the client sees the
		// connection close before any response byte
		io.Copy(io.Discard, resp.Body)
		rc.Status = resp.StatusCode
		rc.Err = "dropped after upstream " + strconv.Itoa(resp.StatusCode)
		if hj, ok := w.(http.Hijacker); ok {
			if c, _, err := hj.Hijack(); err == nil {
				c.Close()
			}
		}
		return
	}
	corruptAt := int64(-1)
	if strings.HasPrefix(action, "corrupt:") {
		corruptAt, _ = strconv.ParseInt(strings.TrimPrefix(action, "corrupt:"), 10, 64)
	}
	for k, v := range resp.Header {
		w.Header()[k] = v
	}
	limit := int64(-1)
	if action == "bad-range" {
		if cr := resp.Header.Get("Content-Range"); cr != "" {
			w.Header().Set("Content-Range", strings.Replace(cr, "bytes ", "bytes 1", 1))
		}
	}
	if strings.HasPrefix(action, "truncate:") {
		limit, _ = strconv.ParseInt(strings.TrimPrefix(action, "truncate:"), 10, 64)
	}
	rc.Status = resp.StatusCode
	w.WriteHeader(resp.StatusCode)
	buf := make([]byte, 32<<10)
	td := time.Now()
	bps := int64(cfg.DownMbit * 1e6 / 8)
	for {
		k, rerr := resp.Body.Read(buf)
		if k > 0 {
			if limit >= 0 && rc.RespB+int64(k) > limit {
				k = int(limit - rc.RespB)
				if k > 0 {
					p.down.wait(r.Context(), k, bps)
					w.Write(buf[:k])
					rc.RespB += int64(k)
				}
				if f, ok := w.(http.Flusher); ok {
					f.Flush()
				}
				if hj, ok := w.(http.Hijacker); ok {
					if c, _, err := hj.Hijack(); err == nil {
						c.Close()
					}
				}
				rc.Err = "truncated"
				break
			}
			if corruptAt >= rc.RespB && corruptAt < rc.RespB+int64(k) {
				buf[corruptAt-rc.RespB] ^= 0x40 // F24 injected: one flipped bit in the response body
				rc.Err = "corrupted"
			}
			p.down.wait(r.Context(), k, bps)
			if _, werr := w.Write(buf[:k]); werr != nil {
				rc.Err = "client write: " + werr.Error()
				rc.RespB += int64(k)
				break
			}
			rc.RespB += int64(k)
		}
		if rerr != nil {
			if rerr != io.EOF {
				rc.Err = rerr.Error()
			}
			break
		}
	}
	rc.DownMs = ms(time.Since(td))
}

func main() {
	listen := flag.String("listen", "127.0.0.1:19301", "data listen address")
	control := flag.String("control", "127.0.0.1:19302", "control listen address")
	upstream := flag.String("upstream", "http://127.0.0.1:19300", "endpoint URL")
	logPath := flag.String("log", "proxy.jsonl", "request log (JSONL)")
	seed := flag.Uint64("seed", 23, "jitter seed")
	flag.Parse()
	f, err := os.OpenFile(*logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		log.Fatal(err)
	}
	p := &proxy{upstream: strings.TrimRight(*upstream, "/"), logf: f, logw: bufio.NewWriterSize(f, 1<<16), t0: time.Now(),
		rng:    rand.New(rand.NewPCG(*seed, 23)),
		client: &http.Client{Transport: &http.Transport{MaxIdleConnsPerHost: 256, DisableCompression: true}}}
	p.cfg.Store(&config{})
	var connSeq atomic.Int64
	srv := &http.Server{Addr: *listen, Handler: p,
		ConnContext: func(ctx context.Context, c net.Conn) context.Context {
			return context.WithValue(ctx, connKey{}, connSeq.Add(1))
		},
		ConnState: func(c net.Conn, s http.ConnState) {
			if s == http.StateNew {
				p.conns.Add(1)
			}
		}}
	mux := http.NewServeMux()
	mux.HandleFunc("/set", func(w http.ResponseWriter, r *http.Request) {
		var c config
		if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		p.cfg.Store(&c)
		fmt.Fprintln(w, "ok")
	})
	mux.HandleFunc("/stats", func(w http.ResponseWriter, r *http.Request) {
		p.logMu.Lock()
		p.logw.Flush()
		p.logMu.Unlock()
		c := p.cfg.Load()
		fired := map[string]int64{}
		for _, ru := range c.Rules {
			fired[ru.Action+"|"+ru.Match] += ru.fired.Load()
		}
		json.NewEncoder(w).Encode(map[string]any{"requests": p.reqs.Load(), "conns": p.conns.Load(), "inflight": p.inflight.Load(),
			"max_inflight": p.maxIn.Load(), "label": c.Label, "fired": fired})
	})
	mux.HandleFunc("/resetmax", func(w http.ResponseWriter, r *http.Request) { p.maxIn.Store(0); fmt.Fprintln(w, "ok") })
	go func() { log.Fatal(http.ListenAndServe(*control, mux)) }()
	go func() {
		for range time.Tick(time.Second) {
			p.logMu.Lock()
			p.logw.Flush()
			p.logMu.Unlock()
		}
	}()
	log.Fatal(srv.ListenAndServe())
}
