//go:build ignore

// Client of the DF183 lab: fills a server, then reads and writes it without a pause while something else moves its store.
//
//	probe fill  -addr A -n N -size S -conc C          objects b/o<i>, half text-like, half random
//	probe files -addr A -dir DIR -conc C              every regular file under DIR as an object of bucket f
//	probe watch -addr A -n N -size S -long BYTES -secs T [-write=false]
//
// watch prints one JSON line when T is over or its stdin closes: latencies, failures and the longest time without a success, of
// readers and of writers, and how many acknowledged writes do not read back at the end.
package main

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"math/rand/v2"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"sync/atomic"
	"time"
)

var (
	addr   = flag.String("addr", "127.0.0.1:9821", "")
	n      = flag.Int("n", 1000, "")
	size   = flag.Int("size", 4096, "")
	conc   = flag.Int("conc", 16, "")
	dir    = flag.String("dir", "", "")
	secs   = flag.Float64("secs", 60, "")
	long   = flag.Int("long", 0, "")
	write  = flag.Bool("write", true, "")
	client = &http.Client{Transport: &http.Transport{MaxIdleConnsPerHost: 64, DisableCompression: true}}
)

func mac(k []byte, s string) []byte {
	h := hmac.New(sha256.New, k)
	h.Write([]byte(s))
	return h.Sum(nil)
}

func do(method, path string, body []byte) (*http.Response, error) {
	esc := ""
	for _, c := range []byte(path) {
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || bytes.IndexByte([]byte("/-_.~"), c) >= 0 {
			esc += string(c)
		} else {
			esc += fmt.Sprintf("%%%02X", c)
		}
	}
	u := (&url.URL{Scheme: "http", Host: *addr, Path: path, RawPath: esc})
	req, err := http.NewRequest(method, u.String(), bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC().Format("20060102T150405Z")
	sum := sha256.Sum256(body)
	ps := hex.EncodeToString(sum[:])
	canon := method + "\n" + u.EscapedPath() + "\n\nhost:" + *addr + "\nx-amz-content-sha256:" + ps + "\nx-amz-date:" + now + "\n\nhost;x-amz-content-sha256;x-amz-date\n" + ps
	c := sha256.Sum256([]byte(canon))
	scope := now[:8] + "/us-east-1/s3/aws4_request"
	k := mac(mac(mac(mac([]byte("AWS4testsecret"), now[:8]), "us-east-1"), "s3"), "aws4_request")
	sig := hex.EncodeToString(mac(k, "AWS4-HMAC-SHA256\n"+now+"\n"+scope+"\n"+hex.EncodeToString(c[:])))
	req.Header.Set("X-Amz-Date", now)
	req.Header.Set("X-Amz-Content-Sha256", ps)
	req.Header.Set("Authorization", "AWS4-HMAC-SHA256 Credential=test/"+scope+", SignedHeaders=host;x-amz-content-sha256;x-amz-date, Signature="+sig)
	return client.Do(req)
}

func call(method, path string, body []byte) ([]byte, error) {
	r, err := do(method, path, body)
	if err != nil {
		return nil, err
	}
	defer r.Body.Close()
	b, err := io.ReadAll(r.Body)
	if err == nil && r.StatusCode != 200 {
		err = fmt.Errorf("status %d", r.StatusCode)
	}
	return b, err
}

// content is what object i holds: half the objects are lines of a log, half are random.
func content(i, size int) []byte {
	rng := rand.New(rand.NewPCG(183, uint64(i)))
	b := make([]byte, 0, size+128)
	for len(b) < size {
		if i%2 == 0 {
			b = fmt.Appendf(b, "2026-12-24T%02d:%02d:%02d level=info request=%d path=/api/v1/items/%d status=200 ms=%d\n", rng.IntN(24), rng.IntN(60), rng.IntN(60), rng.IntN(1e6), rng.IntN(5000), rng.IntN(300))
		} else {
			b = binary.LittleEndian.AppendUint64(b, rng.Uint64())
		}
	}
	return b[:size]
}

func each(n, conc int, fn func(i int) error) {
	var next atomic.Int64
	var wg sync.WaitGroup
	for range conc {
		wg.Go(func() {
			for {
				i := int(next.Add(1)) - 1
				if i >= n {
					return
				}
				if err := fn(i); err != nil {
					fmt.Fprintln(os.Stderr, "probe:", i, err)
					os.Exit(1)
				}
			}
		})
	}
	wg.Wait()
}

type track struct {
	mu         sync.Mutex
	ms         []float64
	fails      map[string]int
	start, end time.Time
	last       time.Time
	gap        time.Duration
}

func (t *track) run(fn func() error) bool {
	a := time.Now()
	err := fn()
	b := time.Now()
	t.mu.Lock()
	defer t.mu.Unlock()
	if err != nil {
		k := err.Error()
		if e := errors.Unwrap(err); e != nil {
			k = e.Error()
		}
		t.fails[k[max(0, len(k)-60):]]++
		return false
	}
	if !t.last.IsZero() && b.Sub(t.last) > t.gap {
		t.gap = b.Sub(t.last)
	}
	t.last = b
	t.ms = append(t.ms, float64(b.Sub(a).Microseconds())/1000)
	return true
}

func (t *track) report() map[string]any {
	slices.Sort(t.ms)
	q := func(p float64) float64 {
		if len(t.ms) == 0 {
			return -1
		}
		return t.ms[min(len(t.ms)-1, int(p*float64(len(t.ms))))]
	}
	return map[string]any{"ok": len(t.ms), "failed": t.fails, "p50_ms": q(.5), "p99_ms": q(.99), "p999_ms": q(.999), "max_ms": q(1), "longest_without_success_ms": float64(t.gap.Microseconds()) / 1000}
}

func main() {
	cmd := os.Args[1]
	flag.CommandLine.Parse(os.Args[2:])
	switch cmd {
	case "fill":
		call("PUT", "/b", nil)
		each(*n, *conc, func(i int) error { _, err := call("PUT", fmt.Sprintf("/b/o%07d", i), content(i, *size)); return err })
	case "files":
		call("PUT", "/f", nil)
		var names []string
		filepath.WalkDir(*dir, func(p string, d fs.DirEntry, err error) error {
			if err == nil && d.Type().IsRegular() {
				names = append(names, p)
			}
			return err
		})
		each(len(names), *conc, func(i int) error {
			b, err := os.ReadFile(names[i])
			if err == nil {
				rel, _ := filepath.Rel(*dir, names[i])
				_, err = call("PUT", "/f/"+rel, b)
			}
			return err
		})
	case "watch":
		watch()
	}
}

func watch() {
	stop := make(chan struct{})
	go func() {
		eof := make(chan struct{})
		go func() { io.Copy(io.Discard, os.Stdin); close(eof) }()
		select {
		case <-eof:
		case <-time.After(time.Duration(*secs * float64(time.Second))):
		}
		close(stop)
	}()
	rd, wr := &track{fails: map[string]int{}}, &track{fails: map[string]int{}}
	var wg sync.WaitGroup
	loop := func(pause time.Duration, fn func(k int)) {
		wg.Go(func() {
			for k := 0; ; k++ {
				select {
				case <-stop:
					return
				default:
				}
				fn(k)
				time.Sleep(pause)
			}
		})
	}
	for r := range 4 {
		rng := rand.New(rand.NewPCG(7, uint64(r)))
		loop(2*time.Millisecond, func(int) {
			i := rng.IntN(*n)
			rd.run(func() error {
				b, err := call("GET", fmt.Sprintf("/b/o%07d", i), nil)
				if err == nil && !bytes.Equal(b, content(i, *size)) {
					err = errors.New("WRONG BYTES")
				}
				return err
			})
		})
	}
	var amu sync.Mutex
	acked := map[string][]byte{}
	if *write {
		for w := range 2 {
			loop(2*time.Millisecond, func(k int) {
				key, b := fmt.Sprintf("/b/w%d-%d-%d", os.Getpid(), w, k), content(k*4+w, 1+(k*977)%20000)
				if wr.run(func() error { _, err := call("PUT", key, b); return err }) {
					amu.Lock()
					acked[key] = b
					amu.Unlock()
				}
			})
		}
	}
	longRes := "none"
	if *long > 0 { // a slow download that lasts the whole time
		body := make([]byte, *long)
		rng := rand.New(rand.NewPCG(5, 5))
		for i := 0; i+8 <= len(body); i += 8 {
			binary.LittleEndian.PutUint64(body[i:], rng.Uint64())
		}
		if _, err := call("PUT", "/b/long", body); err != nil {
			panic(err)
		}
		wg.Go(func() {
			r, err := do("GET", "/b/long", nil)
			if err != nil {
				longRes = err.Error()
				return
			}
			defer r.Body.Close()
			buf, off := make([]byte, 64<<10), 0
			for {
				select {
				case <-stop:
				case <-time.After(3 * time.Millisecond): // about 20 MB/s
				}
				k, err := io.ReadFull(r.Body, buf)
				if !bytes.Equal(buf[:k], body[off:off+k]) {
					longRes = "WRONG BYTES"
					return
				}
				if off += k; err != nil {
					longRes = fmt.Sprintf("%d of %d bytes: %v", off, len(body), err)
					if off == len(body) {
						longRes = "complete"
					}
					return
				}
			}
		})
	}
	wg.Wait()
	lost := 0
	for k, b := range acked {
		if got, err := call("GET", k, nil); err != nil || !bytes.Equal(got, b) {
			lost++
		}
	}
	json.NewEncoder(os.Stdout).Encode(map[string]any{"reads": rd.report(), "writes": wr.report(), "long_download": longRes, "acked": len(acked), "lost": lost})
}
