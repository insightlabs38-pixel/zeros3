// Command faultproxy is F8's fault-injecting HTTP proxy in front of a
// disposable S3-compatible endpoint. It forwards each request unchanged (Host
// header included, so SigV4 signatures still verify upstream) and can, per
// flag: throttle transfer, corrupt GET bodies of matching keys, acknowledge
// PUTs without forwarding them ("lost upload"), or answer with 503s.
// Standard library only; loopback use only.
package main

import (
	"bytes"
	"flag"
	"io"
	"log"
	"math/rand/v2"
	"net/http"
	"strings"
	"sync/atomic"
	"time"
)

var (
	listen   = flag.String("listen", "127.0.0.1:19101", "listen address")
	upstream = flag.String("upstream", "http://127.0.0.1:19100", "upstream endpoint")
	rate     = flag.Int64("rate", 0, "bytes per second for request and response bodies (0: unlimited)")
	corrupt  = flag.String("corrupt-get", "", "flip one byte in GET bodies whose path contains this")
	dropPut  = flag.String("drop-put", "", "answer 200 to PUTs whose path contains this without forwarding")
	p503     = flag.Float64("p503", 0, "probability of answering 503 SlowDown")
	meter    = flag.Bool("meter", false, "log one line per request: method path status request-bytes response-bytes")
	served   atomic.Int64
)

type slow struct {
	r io.Reader
}

func (s slow) Read(p []byte) (int, error) {
	if *rate > 0 && len(p) > int(*rate/20)+1 {
		p = p[:*rate/20+1]
	}
	n, err := s.r.Read(p)
	if *rate > 0 && n > 0 {
		time.Sleep(time.Duration(int64(n) * int64(time.Second) / *rate))
	}
	return n, err
}

func main() {
	flag.Parse()
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		served.Add(1)
		if *p503 > 0 && rand.Float64() < *p503 {
			io.Copy(io.Discard, r.Body)
			w.WriteHeader(http.StatusServiceUnavailable)
			io.WriteString(w, "<Error><Code>SlowDown</Code></Error>")
			return
		}
		if r.Method == http.MethodPut && *dropPut != "" && strings.Contains(r.URL.Path, *dropPut) {
			io.Copy(io.Discard, r.Body)
			w.Header().Set("ETag", `"00000000000000000000000000000000"`)
			w.WriteHeader(http.StatusOK)
			return
		}
		out, err := http.NewRequest(r.Method, *upstream+r.URL.RequestURI(), slow{r.Body})
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		out.Header = r.Header.Clone()
		out.Host = r.Host
		out.ContentLength = r.ContentLength
		resp, err := http.DefaultTransport.RoundTrip(out)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		defer resp.Body.Close()
		for k, v := range resp.Header {
			w.Header()[k] = v
		}
		var body io.Reader = resp.Body
		if r.Method == http.MethodGet && *corrupt != "" && strings.Contains(r.URL.Path, *corrupt) && resp.StatusCode/100 == 2 {
			data, _ := io.ReadAll(resp.Body)
			if len(data) > 0 {
				data = bytes.Clone(data)
				data[len(data)/2] ^= 0x5a
			}
			body = bytes.NewReader(data)
		}
		w.WriteHeader(resp.StatusCode)
		n, _ := io.Copy(w, slow{body})
		if *meter {
			log.Printf("METER %s %s %d %d %d %q", r.Method, r.URL.Path, resp.StatusCode, r.ContentLength, n, r.Header.Get("Range"))
		}
	})
	log.Printf("faultproxy %s -> %s", *listen, *upstream)
	log.Fatal(http.ListenAndServe(*listen, nil))
}
