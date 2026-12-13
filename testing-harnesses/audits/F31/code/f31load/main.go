// f31load: open-loop S3 load generator for F31 (stdlib only).
// Arrivals are Poisson at -rate per second (optionally modulated by -burst);
// every request's latency is measured from its intended arrival time, so a
// stalled server cannot hide queueing (no coordinated omission). Requests that
// find -conc already outstanding are recorded as dropped, never delayed.
package main

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"math"
	"math/rand/v2"
	"net"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const (
	ak     = "AKIAZEROS3EXAMPLE01"
	sk     = "zeros3exampleSecretKeyForM1TestingOnly01"
	region = "us-east-1"
)

var (
	endpoint = flag.String("endpoint", "http://127.0.0.1:19400", "server")
	bucket   = flag.String("bucket", "f31", "bucket")
	mode     = flag.String("mode", "run", "fill or run")
	dur      = flag.Duration("dur", 60*time.Second, "run length")
	rate     = flag.Float64("rate", 100, "mean arrivals per second")
	mixFlag  = flag.String("mix", "get_range:40,get_small:25,head:10,list:5,put_small:14,put_med:5,ingest:1", "class:weight list")
	seed     = flag.Uint64("seed", 1, "seed")
	conc     = flag.Int("conc", 256, "most requests outstanding")
	burst    = flag.String("burst", "", "period,onfrac,mult: rate*mult during the on fraction of each period, scaled so the mean stays -rate")
	out      = flag.String("out", "", "per-request CSV")
	nSmall   = flag.Int("small", 4000, "fill: small objects")
	nLarge   = flag.Int("large", 48, "fill: large objects")
	nFam     = flag.Int("fam", 24, "fill: version families")
	nVer     = flag.Int("ver", 6, "fill: versions per family")
	deadMiB  = flag.Int("dead", 384, "fill: MiB written then overwritten or deleted")
	prefix   = flag.String("prefix", "", "run: key prefix for written objects (held-out runs use their own)")
	ingestMB = flag.Int("ingest-mib", 48, "mean ingest object MiB")
)

var hc = &http.Client{Transport: &http.Transport{MaxIdleConnsPerHost: 1024, MaxIdleConns: 1024, DisableCompression: true,
	DialContext: (&net.Dialer{Timeout: 5 * time.Second}).DialContext, IdleConnTimeout: 90 * time.Second}, Timeout: 10 * time.Minute}

func hmacSHA(key []byte, s string) []byte { m := hmac.New(sha256.New, key); m.Write([]byte(s)); return m.Sum(nil) }

func uriEnc(s string, slash bool) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '-' || c == '_' || c == '.' || c == '~' || (c == '/' && !slash) {
			b.WriteByte(c)
		} else {
			fmt.Fprintf(&b, "%%%02X", c)
		}
	}
	return b.String()
}

func sign(req *http.Request, payloadHash string) {
	now := time.Now().UTC()
	amz := now.Format("20060102T150405Z")
	day := now.Format("20060102")
	req.Header.Set("x-amz-date", amz)
	req.Header.Set("x-amz-content-sha256", payloadHash)
	q := req.URL.Query()
	keys := make([]string, 0, len(q))
	for k := range q {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var cq []string
	for _, k := range keys {
		for _, v := range q[k] {
			cq = append(cq, uriEnc(k, true)+"="+uriEnc(v, true))
		}
	}
	host := req.URL.Host
	ch := "host:" + host + "\nx-amz-content-sha256:" + payloadHash + "\nx-amz-date:" + amz + "\n"
	sh := "host;x-amz-content-sha256;x-amz-date"
	if r := req.Header.Get("Range"); r != "" {
		ch = "host:" + host + "\nrange:" + r + "\nx-amz-content-sha256:" + payloadHash + "\nx-amz-date:" + amz + "\n"
		sh = "host;range;x-amz-content-sha256;x-amz-date"
	}
	creq := req.Method + "\n" + uriEnc(req.URL.Path, false) + "\n" + strings.Join(cq, "&") + "\n" + ch + "\n" + sh + "\n" + payloadHash
	scope := day + "/" + region + "/s3/aws4_request"
	h := sha256.Sum256([]byte(creq))
	sts := "AWS4-HMAC-SHA256\n" + amz + "\n" + scope + "\n" + hex.EncodeToString(h[:])
	kd := hmacSHA([]byte("AWS4"+sk), day)
	kd = hmacSHA(kd, region)
	kd = hmacSHA(kd, "s3")
	kd = hmacSHA(kd, "aws4_request")
	sig := hex.EncodeToString(hmacSHA(kd, sts))
	req.Header.Set("Authorization", "AWS4-HMAC-SHA256 Credential="+ak+"/"+scope+", SignedHeaders="+sh+", Signature="+sig)
}

const emptySHA = "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"

func do(method, key string, query url.Values, body []byte, rng string) (int, int64, error) {
	u := *endpoint + "/" + *bucket
	if key != "" {
		u += "/" + key
	}
	if len(query) > 0 {
		u += "?" + query.Encode()
	}
	var rd io.Reader
	if body != nil {
		rd = bytes.NewReader(body)
	}
	req, err := http.NewRequest(method, u, rd)
	if err != nil {
		return 0, 0, err
	}
	if rng != "" {
		req.Header.Set("Range", rng)
	}
	ph := emptySHA
	if body != nil {
		ph = "UNSIGNED-PAYLOAD"
		req.ContentLength = int64(len(body))
	}
	sign(req, ph)
	resp, err := hc.Do(req)
	if err != nil {
		return 0, 0, err
	}
	var n int64
	if os.Getenv("F31_DEBUG") != "" && resp.StatusCode >= 300 {
		b, _ := io.ReadAll(resp.Body)
		log.Printf("%s %s: %d %s", method, u, resp.StatusCode, b)
	} else {
		n, err = io.Copy(io.Discard, resp.Body)
	}
	resp.Body.Close()
	return resp.StatusCode, n, err
}

// ---- content: half incompressible, half text-like; every body is unique ----

var pool []byte

func initPool() {
	r := rand.New(rand.NewPCG(7, 7))
	pool = make([]byte, 64<<20)
	words := make([][]byte, 2048)
	for i := range words {
		w := make([]byte, 3+r.IntN(9))
		for j := range w {
			w[j] = byte('a' + r.IntN(26))
		}
		words[i] = w
	}
	for off := 0; off < len(pool); off += 64 << 10 {
		end := min(off+64<<10, len(pool))
		if (off>>16)%2 == 0 {
			for i := off; i < end; i += 8 {
				v := r.Uint64()
				for j := 0; j < 8 && i+j < end; j++ {
					pool[i+j] = byte(v >> (8 * j))
				}
			}
		} else {
			i := off
			for i < end {
				w := words[int(math.Abs(r.NormFloat64()*300))%len(words)]
				i += copy(pool[i:end], w)
				if i < end {
					pool[i] = ' '
					i++
				}
			}
		}
	}
}

func body(r *rand.Rand, n int) []byte {
	b := make([]byte, n)
	for off := 0; off < n; off += 4096 {
		src := r.IntN(len(pool) - 4096)
		copy(b[off:min(off+4096, n)], pool[src:])
		s := r.Uint64() | 1
		for i := off; i < min(off+4096, n); i += 512 { // a fresh stamp every 512 B: no chunk repeats
			for j := 0; j < 8 && i+j < n; j++ {
				b[i+j] ^= byte(s >> (8 * j))
			}
			s = s*6364136223846793005 + 1442695040888963407
		}
	}
	return b
}

// ---- fill ----

func fill() {
	if c, _, err := do("PUT", "", nil, nil, ""); err != nil || (c != 200 && c != 409) {
		log.Printf("create bucket: %d %v", c, err)
	}
	type job struct {
		key string
		n   int
		f   func(*rand.Rand) []byte
	}
	jobs := make(chan job, 64)
	var wg sync.WaitGroup
	var bytesW atomic.Int64
	for w := 0; w < 8; w++ {
		wg.Add(1)
		go func(w int) {
			defer wg.Done()
			r := rand.New(rand.NewPCG(*seed, uint64(w)+100))
			for j := range jobs {
				var b []byte
				if j.f != nil {
					b = j.f(r)
				} else {
					b = body(r, j.n)
				}
				if j.n < 0 {
					if c, _, err := do("DELETE", j.key, nil, nil, ""); err != nil || c >= 300 {
						log.Printf("delete %s: %d %v", j.key, c, err)
					}
					continue
				}
				if c, _, err := do("PUT", j.key, nil, b, ""); err != nil || c != 200 {
					log.Printf("put %s: %d %v", j.key, c, err)
				}
				bytesW.Add(int64(len(b)))
			}
		}(w)
	}
	r := rand.New(rand.NewPCG(*seed, 1))
	t0 := time.Now()
	for i := 0; i < *nSmall; i++ {
		jobs <- job{key: fmt.Sprintf("small/%05d", i), n: 4<<10 + r.IntN(60<<10)}
	}
	for i := 0; i < *nLarge; i++ {
		jobs <- job{key: fmt.Sprintf("large/%03d", i), n: 8<<20 + r.IntN(24<<20)}
	}
	// version families: each version rewrites a few 64 KiB regions of the last one
	for f := 0; f < *nFam; f++ {
		base := body(r, 2<<20+r.IntN(6<<20))
		for v := 0; v < *nVer; v++ {
			cur := append([]byte(nil), base...)
			for e := 0; e < 4; e++ {
				off := r.IntN(len(cur) - 65536)
				copy(cur[off:], body(r, 65536))
			}
			base = cur
			jobs <- job{key: fmt.Sprintf("fam/%03d", f), n: len(cur), f: func(*rand.Rand) []byte { return cur }}
		}
	}
	// dead data: written, then half overwritten and half deleted
	var dead []string
	for got := 0; got < *deadMiB<<20; {
		n := 256<<10 + r.IntN(4<<20)
		k := fmt.Sprintf("dead/%05d", len(dead))
		dead = append(dead, k)
		jobs <- job{key: k, n: n}
		got += n
	}
	close(jobs)
	wg.Wait()
	jobs = make(chan job, 64)
	for w := 0; w < 8; w++ {
		wg.Add(1)
		go func(w int) {
			defer wg.Done()
			r := rand.New(rand.NewPCG(*seed, uint64(w)+200))
			for j := range jobs {
				if j.n < 0 {
					do("DELETE", j.key, nil, nil, "")
				} else {
					do("PUT", j.key, nil, body(r, j.n), "")
				}
			}
		}(w)
	}
	for i, k := range dead {
		if i%2 == 0 {
			jobs <- job{key: k, n: -1}
		} else {
			jobs <- job{key: k, n: 16 << 10}
		}
	}
	close(jobs)
	wg.Wait()
	log.Printf("fill: %d MiB in %s", bytesW.Load()>>20, time.Since(t0).Round(time.Millisecond))
}

// ---- run ----

type rec struct {
	cls             string
	intend, st, end time.Duration
	code            int
	n               int64
	err             bool
	drop            bool
}

func main() {
	flag.Parse()
	initPool()
	if *mode == "fill" {
		fill()
		return
	}
	type cw struct {
		n string
		w float64
	}
	var mix []cw
	tot := 0.0
	for _, p := range strings.Split(*mixFlag, ",") {
		kv := strings.SplitN(p, ":", 2)
		w, _ := strconv.ParseFloat(kv[1], 64)
		mix = append(mix, cw{kv[0], w})
		tot += w
	}
	bPeriod, bOn, bMult := 0.0, 1.0, 1.0
	if *burst != "" {
		f := strings.Split(*burst, ",")
		bPeriod, _ = strconv.ParseFloat(f[0], 64)
		bOn, _ = strconv.ParseFloat(f[1], 64)
		bMult, _ = strconv.ParseFloat(f[2], 64)
	}
	// mean stays *rate: on-rate = rate*mult, off-rate chosen to match
	offMult := 1.0
	if bPeriod > 0 {
		offMult = math.Max(0, (1-bOn*bMult)/(1-bOn))
	}
	r := rand.New(rand.NewPCG(*seed, 2))
	var recs []rec
	var mu sync.Mutex
	var outstanding atomic.Int64
	var wg sync.WaitGroup
	t0 := time.Now()
	t := 0.0
	kw := 0
	for {
		lam := *rate
		if bPeriod > 0 {
			if math.Mod(t, bPeriod) < bOn*bPeriod {
				lam *= bMult
			} else {
				lam *= offMult
			}
		}
		if lam <= 0 {
			t += 0.01
			continue
		}
		t += r.ExpFloat64() / lam
		if t >= dur.Seconds() {
			break
		}
		x := r.Float64() * tot
		cls := mix[len(mix)-1].n
		for _, c := range mix {
			if x < c.w {
				cls = c.n
				break
			}
			x -= c.w
		}
		intend := time.Duration(t * float64(time.Second))
		if d := time.Until(t0.Add(intend)); d > 0 {
			time.Sleep(d)
		}
		if outstanding.Load() >= int64(*conc) {
			mu.Lock()
			recs = append(recs, rec{cls: cls, intend: intend, drop: true})
			mu.Unlock()
			continue
		}
		// draw request parameters on the arrival goroutine (deterministic per seed)
		var method, key, rg string
		var q url.Values
		var bn int
		switch cls {
		case "get_range":
			method, key = "GET", fmt.Sprintf("large/%03d", r.IntN(*nLarge))
			off := r.IntN(8 << 20)
			ln := 256<<10 + r.IntN(768<<10)
			rg = fmt.Sprintf("bytes=%d-%d", off, off+ln-1)
		case "get_small":
			// skewed: a hot set of 10% receives 80% of reads
			i := r.IntN(*nSmall)
			if r.Float64() < 0.8 {
				i = r.IntN(max(1, *nSmall/10))
			}
			method, key = "GET", fmt.Sprintf("small/%05d", i)
		case "get_fam":
			method, key = "GET", fmt.Sprintf("fam/%03d", r.IntN(*nFam))
		case "head":
			method, key = "HEAD", fmt.Sprintf("small/%05d", r.IntN(*nSmall))
		case "list":
			method = "GET"
			q = url.Values{"list-type": {"2"}, "prefix": {"small/"}, "max-keys": {"100"}, "start-after": {fmt.Sprintf("small/%05d", r.IntN(*nSmall))}}
		case "put_small":
			method, key, bn = "PUT", fmt.Sprintf("%sput/%05d", *prefix, r.IntN(2000)), 16<<10+r.IntN(48<<10)
		case "put_med":
			method, key, bn = "PUT", fmt.Sprintf("%smed/%04d", *prefix, r.IntN(200)), 1<<20+r.IntN(3<<20)
		case "ingest":
			kw++
			method, key, bn = "PUT", fmt.Sprintf("%singest/%04d", *prefix, kw%64), (*ingestMB<<20)*3/4+r.IntN((*ingestMB<<20)/2)
		default:
			log.Fatalf("class %s", cls)
		}
		bseed := r.Uint64()
		outstanding.Add(1)
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer outstanding.Add(-1)
			var b []byte
			if bn > 0 {
				b = body(rand.New(rand.NewPCG(bseed, 3)), bn)
			}
			st := time.Since(t0)
			code, n, err := do(method, key, q, b, rg)
			end := time.Since(t0)
			if b != nil {
				n = int64(len(b))
			}
			mu.Lock()
			recs = append(recs, rec{cls: cls, intend: intend, st: st, end: end, code: code, n: n, err: err != nil || code >= 300})
			mu.Unlock()
		}()
	}
	wg.Wait()
	wall := time.Since(t0)
	summarize(recs, wall)
	if *out != "" {
		f, _ := os.Create(*out)
		fmt.Fprintln(f, "cls,intend_ms,start_ms,end_ms,code,bytes,err,drop")
		for _, x := range recs {
			fmt.Fprintf(f, "%s,%.3f,%.3f,%.3f,%d,%d,%t,%t\n", x.cls, ms(x.intend), ms(x.st), ms(x.end), x.code, x.n, x.err, x.drop)
		}
		f.Close()
	}
}

func ms(d time.Duration) float64 { return float64(d) / 1e6 }

func summarize(recs []rec, wall time.Duration) {
	by := map[string][]float64{}
	drops, errs := map[string]int{}, map[string]int{}
	var all []float64
	var bytesOK int64
	for _, x := range recs {
		if x.drop {
			drops[x.cls]++
			continue
		}
		if x.err {
			errs[x.cls]++
			continue
		}
		l := ms(x.end - x.intend)
		by[x.cls] = append(by[x.cls], l)
		all = append(all, l)
		bytesOK += x.n
	}
	type row struct {
		N                 int     `json:"n"`
		Drop, Err         int     `json:"drop,omitempty"`
		P50, P95, P99, Mx float64 `json:"-"`
		Q                 [4]float64
	}
	res := map[string]any{"wall_s": wall.Seconds(), "ok": len(all), "bytes": bytesOK}
	for c, v := range by {
		sort.Float64s(v)
		res[c] = map[string]any{"n": len(v), "drop": drops[c], "err": errs[c], "p50": q(v, .5), "p95": q(v, .95), "p99": q(v, .99), "max": v[len(v)-1]}
	}
	for c, n := range drops {
		if _, ok := by[c]; !ok {
			res[c] = map[string]any{"n": 0, "drop": n, "err": errs[c]}
		}
	}
	sort.Float64s(all)
	res["all"] = map[string]any{"p50": q(all, .5), "p95": q(all, .95), "p99": q(all, .99)}
	b, _ := json.Marshal(res)
	fmt.Println(string(b))
}

func q(v []float64, p float64) float64 {
	if len(v) == 0 {
		return 0
	}
	return v[min(len(v)-1, int(p*float64(len(v))))]
}
