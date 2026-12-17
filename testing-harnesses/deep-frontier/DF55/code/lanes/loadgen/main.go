// loadgen: F23's signed S3 client for the store under test. Its own SigV4
// signer (independent of the engine's), exact readback of every byte against
// local reference files, per-operation JSONL receipts.
package main

import (
	"bufio"
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"math/rand/v2"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

var (
	endpoint = flag.String("endpoint", "http://127.0.0.1:19200", "store under test")
	ak       = flag.String("ak", "", "access key (scratch endpoint)")
	sk       = flag.String("sk", "", "secret key (scratch endpoint)")
	region   = flag.String("region", "us-east-1", "region")
	client   = &http.Client{Transport: &http.Transport{MaxIdleConnsPerHost: 256, DisableCompression: true}, Timeout: 30 * time.Minute}
)

func hmacSHA(key []byte, s string) []byte {
	h := hmac.New(sha256.New, key)
	h.Write([]byte(s))
	return h.Sum(nil)
}

func hexSHA(b []byte) string { s := sha256.Sum256(b); return hex.EncodeToString(s[:]) }

func escape(s string) string {
	var b strings.Builder
	for _, c := range []byte(s) {
		if c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '-' || c == '_' || c == '.' || c == '~' || c == '/' {
			b.WriteByte(c)
		} else {
			fmt.Fprintf(&b, "%%%02X", c)
		}
	}
	return b.String()
}

func sign(req *http.Request, payload []byte) {
	now := time.Now().UTC()
	amzDate, day := now.Format("20060102T150405Z"), now.Format("20060102")
	ph := hexSHA(payload)
	req.Header.Set("X-Amz-Date", amzDate)
	req.Header.Set("X-Amz-Content-Sha256", ph)
	host := req.URL.Host
	keys := []string{"host", "x-amz-content-sha256", "x-amz-date"}
	if req.Header.Get("Range") != "" {
		keys = append(keys, "range")
	}
	sort.Strings(keys)
	var ch strings.Builder
	for _, k := range keys {
		v := req.Header.Get(k)
		if k == "host" {
			v = host
		}
		ch.WriteString(k + ":" + strings.TrimSpace(v) + "\n")
	}
	q := req.URL.Query()
	qk := make([]string, 0, len(q))
	for k := range q {
		qk = append(qk, k)
	}
	sort.Strings(qk)
	var cq []string
	for _, k := range qk {
		for _, v := range q[k] {
			cq = append(cq, url.QueryEscape(k)+"="+strings.ReplaceAll(url.QueryEscape(v), "+", "%20"))
		}
	}
	creq := strings.Join([]string{req.Method, escape(req.URL.Path), strings.Join(cq, "&"), ch.String(), strings.Join(keys, ";"), ph}, "\n")
	scope := day + "/" + *region + "/s3/aws4_request"
	sts := "AWS4-HMAC-SHA256\n" + amzDate + "\n" + scope + "\n" + hexSHA([]byte(creq))
	k := hmacSHA([]byte("AWS4"+*sk), day)
	k = hmacSHA(k, *region)
	k = hmacSHA(k, "s3")
	k = hmacSHA(k, "aws4_request")
	sig := hex.EncodeToString(hmacSHA(k, sts))
	req.Header.Set("Authorization", "AWS4-HMAC-SHA256 Credential="+*ak+"/"+scope+", SignedHeaders="+strings.Join(keys, ";")+", Signature="+sig)
}

func do(method, path string, body []byte, rng string) (*http.Response, error) {
	req, err := http.NewRequest(method, strings.TrimRight(*endpoint, "/")+path, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.ContentLength = int64(len(body))
	if rng != "" {
		req.Header.Set("Range", rng)
	}
	sign(req, body)
	return client.Do(req)
}

type obj struct {
	Key     string `json:"key"`
	SHA     string `json:"sha"`
	Size    int64  `json:"size"`
	File    string `json:"file"`
	Version string `json:"version"` // optional: read this versionId (history), not the current version
	ref     []byte
}

func loadManifest(path string) []*obj {
	f, err := os.Open(path)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	var out []*obj
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		var o obj
		if err := json.Unmarshal(sc.Bytes(), &o); err != nil {
			log.Fatal(err)
		}
		out = append(out, &o)
	}
	return out
}

func (o *obj) data() []byte {
	if o.ref == nil {
		b, err := os.ReadFile(o.File)
		if err != nil {
			log.Fatal(err)
		}
		if hexSHA(b) != o.SHA {
			log.Fatalf("reference %s does not match its manifest", o.File)
		}
		o.ref = b
	}
	return o.ref
}

type opRec struct {
	Lane    string  `json:"lane"`
	Class   string  `json:"class"`
	Key     string  `json:"key"`
	Off     int64   `json:"off"`
	Len     int64   `json:"len"`
	Status  int     `json:"st"`
	Bytes   int64   `json:"bytes"`
	TTFBms  float64 `json:"ttfb_ms"`
	Ms      float64 `json:"ms"`
	StartMs float64 `json:"t0"`
	Exact   bool    `json:"exact"`
	Err     string  `json:"err,omitempty"`
}

var t0 = time.Now()

// get reads [off, off+n) (n<0: whole) and compares the bytes exactly.
func get(lane, class string, o *obj, off, n int64) opRec {
	r := opRec{Lane: lane, Class: class, Key: o.Key, Off: off, Len: n, StartMs: float64(time.Since(t0).Microseconds()) / 1000}
	st := time.Now()
	rng := ""
	if n >= 0 {
		rng = fmt.Sprintf("bytes=%d-%d", off, off+n-1)
	}
	path := "/" + escape(o.Key)
	if o.Version != "" {
		path += "?versionId=" + url.QueryEscape(o.Version)
	}
	resp, err := do("GET", path, nil, rng)
	if err != nil {
		r.Err = err.Error()
		r.Ms = float64(time.Since(st).Microseconds()) / 1000
		return r
	}
	r.TTFBms = float64(time.Since(st).Microseconds()) / 1000
	body, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	r.Ms = float64(time.Since(st).Microseconds()) / 1000
	r.Status, r.Bytes = resp.StatusCode, int64(len(body))
	if err != nil {
		r.Err = err.Error()
		return r
	}
	ref := o.data()
	want := ref
	if n >= 0 {
		want = ref[off : off+n]
		if resp.StatusCode != 206 {
			r.Err = fmt.Sprintf("status %d for a range", resp.StatusCode)
			return r
		}
	} else if resp.StatusCode != 200 {
		r.Err = fmt.Sprintf("status %d", resp.StatusCode)
		return r
	}
	r.Exact = bytes.Equal(body, want) && hexSHA(body) == hexSHA(want)
	if !r.Exact {
		r.Err = "MISMATCH"
	}
	return r
}

type out struct {
	mu sync.Mutex
	w  *bufio.Writer
	f  *os.File
}

func newOut(path string) *out {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		log.Fatal(err)
	}
	return &out{w: bufio.NewWriter(f), f: f}
}
func (o *out) add(v any) {
	b, _ := json.Marshal(v)
	o.mu.Lock()
	o.w.Write(b)
	o.w.WriteByte('\n')
	o.mu.Unlock()
}
func (o *out) close() { o.w.Flush(); o.f.Close() }

func main() {
	if len(os.Args) < 2 {
		log.Fatal("usage: loadgen put|read|mixed ...")
	}
	cmd := os.Args[1]
	os.Args = append(os.Args[:1], os.Args[2:]...)
	manifest := flag.String("manifest", "", "JSONL manifest {key,sha,size,file}")
	bucket := flag.String("bucket", "b", "bucket")
	outPath := flag.String("out", "ops.jsonl", "receipts")
	lane := flag.String("lane", "", "lane label")
	mode := flag.String("mode", "whole", "whole|range|sparse|clustered")
	rlen := flag.Int64("len", 4096, "range length")
	count := flag.Int("count", 0, "operations (0: one per object)")
	conc := flag.Int("conc", 1, "concurrent clients")
	seed := flag.Uint64("seed", 1, "seed")
	bgConc := flag.Int("bg", 0, "mixed: background whole-object readers")
	dur := flag.Duration("dur", 0, "mixed: duration")
	gap := flag.Duration("gap", 0, "pause between operations per client")
	flag.Parse()
	objs := loadManifest(*manifest)
	for _, o := range objs {
		o.Key = *bucket + "/" + o.Key
	}
	switch cmd {
	case "mkbucket":
		resp, err := do("PUT", "/"+*bucket, nil, "")
		if err != nil {
			log.Fatal(err)
		}
		io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
		fmt.Println("bucket", resp.StatusCode)
	case "put":
		ow := newOut(*outPath)
		defer ow.close()
		var next atomic.Int64
		var wg sync.WaitGroup
		var fails atomic.Int64
		for range *conc {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for {
					i := next.Add(1) - 1
					if i >= int64(len(objs)) {
						return
					}
					o := objs[i]
					st := time.Now()
					resp, err := do("PUT", "/"+escape(o.Key), o.data(), "")
					r := opRec{Lane: *lane, Class: "put", Key: o.Key, Len: o.Size, StartMs: float64(st.Sub(t0).Microseconds()) / 1000}
					if err != nil {
						r.Err = err.Error()
						fails.Add(1)
					} else {
						io.Copy(io.Discard, resp.Body)
						resp.Body.Close()
						r.Status = resp.StatusCode
						if resp.StatusCode != 200 {
							fails.Add(1)
						}
					}
					r.Ms = float64(time.Since(st).Microseconds()) / 1000
					o.ref = nil
					ow.add(r)
				}
			}()
		}
		wg.Wait()
		fmt.Printf("put %d objects, %d failures\n", len(objs), fails.Load())
		if fails.Load() > 0 {
			os.Exit(1)
		}
	case "read", "mixed":
		ow := newOut(*outPath)
		defer ow.close()
		rng := rand.New(rand.NewPCG(*seed, 23))
		type job struct {
			o      *obj
			off, n int64
		}
		var jobs []job
		n := *count
		if n == 0 {
			n = len(objs)
		}
		for i := range n {
			o := objs[i%len(objs)]
			if *count > 0 && *mode != "clustered" {
				o = objs[rng.IntN(len(objs))]
			}
			switch *mode {
			case "whole":
				jobs = append(jobs, job{o, 0, -1})
			case "range", "sparse":
				l := min(*rlen, o.Size)
				jobs = append(jobs, job{o, rng.Int64N(o.Size - l + 1), l})
			case "clustered": // runs of 8 nearby ranges in one object
				l := min(*rlen, o.Size)
				base := rng.Int64N(o.Size - l + 1)
				for k := range 8 {
					off := min(base+int64(k)*l*3, o.Size-l)
					jobs = append(jobs, job{o, off, l})
				}
			}
		}
		var stop atomic.Bool
		var bgwg sync.WaitGroup
		var bgOps, bgBad atomic.Int64
		for b := range *bgConc {
			bgwg.Add(1)
			go func() {
				defer bgwg.Done()
				r := rand.New(rand.NewPCG(*seed+uint64(b)+100, 7))
				for !stop.Load() {
					o := objs[r.IntN(len(objs))]
					rec := get(*lane, "bg-whole", o, 0, -1)
					bgOps.Add(1)
					if !rec.Exact {
						bgBad.Add(1)
					}
					ow.add(rec)
				}
			}()
		}
		var next atomic.Int64
		var wg sync.WaitGroup
		var bad atomic.Int64
		deadline := time.Now().Add(*dur)
		for range *conc {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for {
					i := next.Add(1) - 1
					if i >= int64(len(jobs)) || *dur > 0 && time.Now().After(deadline) {
						return
					}
					j := jobs[i]
					rec := get(*lane, *mode, j.o, j.off, j.n)
					if !rec.Exact {
						bad.Add(1)
					}
					ow.add(rec)
					if *gap > 0 {
						time.Sleep(*gap)
					}
				}
			}()
		}
		wg.Wait()
		stop.Store(true)
		bgwg.Wait()
		fmt.Printf("lane=%s mode=%s ops=%d bad=%d bg_ops=%d bg_bad=%d\n", *lane, *mode, min(int(next.Load()), len(jobs)), bad.Load(), bgOps.Load(), bgBad.Load())
		if bad.Load() > 0 || bgBad.Load() > 0 {
			ow.close() // os.Exit skips the deferred flush; keep the failing receipts
			os.Exit(3)
		}
	default:
		log.Fatal("unknown command ", cmd, filepath.Base(""))
	}
}
