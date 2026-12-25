//go:build ignore

// Load client of the DF186 lab, SigV4 as in DF183's.
//
//	load fill  -addr A -bucket B -n N -size S -conc C     N small objects, content by number
//	load files -addr A -bucket B FILE KEY [FILE KEY ...]  one PUT after another; prints status counts and stored bytes
//	load lanes -addr A -secs T SPEC                       SPEC: [{"name","bucket","op":"put|get|mix","size","conc","keys"}]
//
// lanes prints one JSON object: by lane operations and MB a second, latency quantiles (of successes, tries included), and
// every status that was seen. A 503 is tried again after 20 ms.
package main

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"net/url"
	"os"
	"slices"
	"sync"
	"sync/atomic"
	"time"
)

var (
	addr   = flag.String("addr", "127.0.0.1:9861", "")
	bucket = flag.String("bucket", "b", "")
	n      = flag.Int("n", 1000, "")
	size   = flag.Int("size", 4096, "")
	conc   = flag.Int("conc", 16, "")
	secs   = flag.Float64("secs", 8, "")
	client = &http.Client{Transport: &http.Transport{MaxIdleConnsPerHost: 128, DisableCompression: true}}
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

func call(method, path string, body []byte) int {
	resp, err := do(method, path, body)
	if err != nil {
		return 0
	}
	defer resp.Body.Close()
	io.Copy(io.Discard, resp.Body)
	return resp.StatusCode
}

// fill makes b half text-like, half random, unlike any other seed's.
func content(b []byte, seed uint64) []byte {
	var k [32]byte
	binary.LittleEndian.PutUint64(k[:], seed)
	r := rand.NewChaCha8(k)
	for i := 0; i < len(b); i += 64 {
		s := b[i:min(i+64, len(b))]
		r.Read(s[:len(s)/2])
		for j := len(s) / 2; j < len(s); j++ {
			s[j] = "the quick brown fox jumps over a lazy dog "[j%42]
		}
	}
	return b
}

type lane struct {
	Name, Bucket, Op string
	Size, Conc, Keys int
}

type result struct {
	Ops      float64        `json:"ops"`
	MB       float64        `json:"mb"`
	P50, P99 float64        // ms
	Max      float64        `json:"max"`
	Status   map[string]int `json:"status"`
}

func run(l lane, stop time.Time, start time.Time) result {
	var mu sync.Mutex
	var lat []time.Duration
	st := map[string]int{}
	var wg sync.WaitGroup
	var seq atomic.Uint64
	base := uint64(start.UnixNano())
	for w := range l.Conc {
		wg.Go(func() {
			rng := rand.New(rand.NewPCG(uint64(w), 1))
			buf := make([]byte, l.Size)
			for time.Now().Before(stop) {
				key := fmt.Sprintf("/%s/o%d", l.Bucket, rng.IntN(max(1, l.Keys)))
				method, body := "GET", []byte(nil)
				if l.Op == "put" || l.Op == "mix" && rng.IntN(2) == 0 {
					method, body = "PUT", content(buf, base+seq.Add(1))
				}
				t0, code := time.Now(), 0
				for {
					code = call(method, key, body)
					mu.Lock()
					st[fmt.Sprint(method, " ", code)]++
					mu.Unlock()
					if code != 503 || time.Now().After(stop) {
						break
					}
					time.Sleep(20 * time.Millisecond)
				}
				if code == 200 {
					mu.Lock()
					lat = append(lat, time.Since(t0))
					mu.Unlock()
				}
			}
		})
	}
	wg.Wait()
	el := time.Since(start).Seconds()
	slices.Sort(lat)
	q := func(p float64) float64 {
		if len(lat) == 0 {
			return -1
		}
		return float64(lat[int(p*float64(len(lat)-1))].Microseconds()) / 1000
	}
	return result{float64(len(lat)) / el, float64(len(lat)) * float64(l.Size) / 1e6 / el, q(.5), q(.99), q(1), st}
}

func main() {
	mode := os.Args[1]
	flag.CommandLine.Parse(os.Args[2:])
	switch mode {
	case "fill":
		call("PUT", "/"+*bucket, nil)
		var next atomic.Int64
		var bad atomic.Int64
		var wg sync.WaitGroup
		for range *conc {
			wg.Go(func() {
				buf := make([]byte, *size)
				for i := next.Add(1) - 1; i < int64(*n); i = next.Add(1) - 1 {
					if call("PUT", fmt.Sprintf("/%s/o%d", *bucket, i), content(buf, uint64(i))) != 200 {
						bad.Add(1)
					}
				}
			})
		}
		wg.Wait()
		fmt.Println("failed", bad.Load())
	case "files":
		call("PUT", "/"+*bucket, nil)
		st, stored := map[int]int{}, 0
		for a := flag.Args(); len(a) > 1; a = a[2:] {
			b, err := os.ReadFile(a[0])
			if err != nil {
				panic(err)
			}
			code := 503
			for try := 0; code == 503 && try < 500; try++ {
				if code = call("PUT", "/"+*bucket+"/"+a[1], b); code == 503 {
					st[503]++
					time.Sleep(20 * time.Millisecond)
				}
			}
			if st[code]++; code == 200 {
				stored += len(b)
			}
		}
		json.NewEncoder(os.Stdout).Encode(map[string]any{"status": st, "accepted_bytes": stored})
	case "lanes":
		var ls []lane
		if err := json.Unmarshal([]byte(flag.Arg(0)), &ls); err != nil {
			panic(err)
		}
		for _, l := range ls {
			call("PUT", "/"+l.Bucket, nil)
			for i := range l.Keys {
				if l.Op != "put" {
					call("PUT", fmt.Sprintf("/%s/o%d", l.Bucket, i), content(make([]byte, l.Size), uint64(i)))
				}
			}
		}
		out := map[string]result{}
		var mu sync.Mutex
		var wg sync.WaitGroup
		start := time.Now()
		for _, l := range ls {
			wg.Go(func() {
				r := run(l, start.Add(time.Duration(*secs*1e9)), start)
				mu.Lock()
				out[l.Name] = r
				mu.Unlock()
			})
		}
		wg.Wait()
		json.NewEncoder(os.Stdout).Encode(out)
	}
}
