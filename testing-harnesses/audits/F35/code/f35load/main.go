// f35load: open-loop S3 load generator for F35 (stdlib only), derived from F31's f31load.
// F35 adds put_tiny/put_big classes and -dupfrac (bodies drawn from a small seeded set, so
// their chunks deduplicate).
// Arrivals are Poisson at -rate per second (optionally modulated by -burst);
// every request's latency is measured from its intended arrival time, so a
// stalled server cannot hide queueing (no coordinated omission). Requests that
// find -conc already outstanding are recorded as dropped, never delayed.
package main

import (
	"bufio"
	"bytes"
	"crypto/hmac"
	"crypto/md5"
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
	dupFrac  = flag.Float64("dupfrac", 0, "run: fraction of PUT bodies drawn from a set of 32 seeded bodies per class (deduplicating)")
	bigMB    = flag.Int("big-mib", 64, "mean put_big object MiB")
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
	putLog   = flag.String("putlog", "", "run: append one line per PUT (key, sha256, start_ms, end_ms, ok, etag_ok); verify: the log to check")
	vConc    = flag.Int("vconc", 8, "verify: concurrent GETs")
	inflight = flag.Bool("inflight", false, "verify after a server kill: an unacknowledged PUT may also be the stored version; a key with only unacknowledged PUTs may be absent (post-freeze, kill test)")
	rndBody  = flag.Bool("rndbody", false, "run: PUT bodies are uniform random bytes (F35 footprint check, post-freeze)")
)

var hc = &http.Client{Transport: &http.Transport{MaxIdleConnsPerHost: 1024, MaxIdleConns: 1024, DisableCompression: true,
	DialContext: (&net.Dialer{Timeout: 5 * time.Second}).DialContext, IdleConnTimeout: 90 * time.Second}, Timeout: 10 * time.Minute}

func hmacSHA(key []byte, s string) []byte {
	m := hmac.New(sha256.New, key)
	m.Write([]byte(s))
	return m.Sum(nil)
}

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
	c, n, _, err := doH(method, key, query, body, rng, nil)
	return c, n, err
}

// doH is do that also returns the ETag header and, when sink is non-nil, copies the body into it.
func doH(method, key string, query url.Values, body []byte, rng string, sink io.Writer) (int, int64, string, error) {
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
		return 0, 0, "", err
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
		return 0, 0, "", err
	}
	var n int64
	if os.Getenv("F31_DEBUG") != "" && resp.StatusCode >= 300 {
		b, _ := io.ReadAll(resp.Body)
		log.Printf("%s %s: %d %s", method, u, resp.StatusCode, b)
	} else if sink != nil {
		n, err = io.Copy(sink, resp.Body)
	} else {
		n, err = io.Copy(io.Discard, resp.Body)
	}
	resp.Body.Close()
	return resp.StatusCode, n, resp.Header.Get("ETag"), err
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
	if *rndBody {
		for i := 0; i < n; i += 8 {
			v := r.Uint64()
			for j := 0; j < 8 && i+j < n; j++ {
				b[i+j] = byte(v >> (8 * j))
			}
		}
		return b
	}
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
	if *mode == "verify" {
		verify()
		return
	}
	if *putLog != "" {
		f, err := os.OpenFile(*putLog, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
		if err != nil {
			log.Fatal(err)
		}
		bw := bufio.NewWriterSize(f, 1<<20)
		plog = bw
		defer func() { plogMu.Lock(); bw.Flush(); f.Close(); plogMu.Unlock() }()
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
		case "put_tiny":
			method, key, bn = "PUT", fmt.Sprintf("%stiny/%05d", *prefix, r.IntN(4000)), 1<<10+r.IntN(3<<10)
		case "put_big":
			kw++
			method, key, bn = "PUT", fmt.Sprintf("%sbig/%04d", *prefix, kw%32), (*bigMB<<20)*3/4+r.IntN((*bigMB<<20)/2)
		case "ingest":
			kw++
			method, key, bn = "PUT", fmt.Sprintf("%singest/%04d", *prefix, kw%64), (*ingestMB<<20)*3/4+r.IntN((*ingestMB<<20)/2)
		default:
			log.Fatalf("class %s", cls)
		}
		bseed := r.Uint64()
		if bn > 0 && *dupFrac > 0 && r.Float64() < *dupFrac {
			// a repeated body: one of 32 per class, sized by its own seed
			k := uint64(r.IntN(32))
			bseed = 0x9e3779b97f4a7c15 ^ k ^ uint64(len(cls))<<40
			bn = dupSize(cls, k, bn)
		}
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
			code, n, etag, err := doH(method, key, q, b, rg, nil)
			end := time.Since(t0)
			if b != nil {
				n = int64(len(b))
				if plog != nil {
					// The body is regenerated from its seed by -mode verify, so
					// the run itself spends no client CPU on hashing.
					ok := err == nil && code < 300
					et := strings.Trim(etag, "\"")
					if et == "" {
						et = "-"
					}
					plogMu.Lock()
					fmt.Fprintf(plog, "%s %d %d %.3f %.3f %t %s\n", key, bseed, bn, ms(st), ms(end), ok, et)
					plogMu.Unlock()
				}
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

// dupSize fixes a repeated body's size per (class, k), so its chunks repeat exactly.
func dupSize(cls string, k uint64, bn int) int {
	r := rand.New(rand.NewPCG(k, uint64(len(cls))))
	switch cls {
	case "put_tiny":
		return 1<<10 + r.IntN(3<<10)
	case "put_small":
		return 16<<10 + r.IntN(48<<10)
	case "put_med":
		return 1<<20 + r.IntN(3<<20)
	}
	return bn
}

func ms(d time.Duration) float64 { return float64(d) / 1e6 }

func summarize(recs []rec, wall time.Duration) {
	by := map[string][]float64{}
	drops, errs := map[string]int{}, map[string]int{}
	var all []float64
	var bytesOK int64
	var lags []float64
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
		lags = append(lags, ms(x.st-x.intend))
		by[x.cls] = append(by[x.cls], l)
		all = append(all, l)
		bytesOK += x.n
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
	sort.Float64s(lags)
	res["client_lag"] = map[string]any{"p50": q(lags, .5), "p99": q(lags, .99), "max": q(lags, 1)}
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

var (
	plog   *bufio.Writer
	plogMu sync.Mutex
)

// verify is the exact correctness oracle for the keys written by runs: for
// each key it GETs the current body and requires its SHA-256 to be the body
// of an acknowledged PUT that no later acknowledged PUT supersedes (a PUT p
// is superseded when another acknowledged PUT of the key started after p was
// acknowledged). It also counts PUTs whose ETag was not the body's MD5.
func verify() {
	type put struct {
		sum        string
		start, end float64
		ok, etagOK bool
	}
	f, err := os.Open(*putLog)
	if err != nil {
		log.Fatal(err)
	}
	byKey := map[string][]put{}
	unacked := map[string][]put{}
	sc := bufio.NewScanner(f)
	badEtag, acked, failed := 0, 0, 0
	for sc.Scan() {
		fs := strings.Fields(sc.Text())
		if len(fs) != 7 {
			log.Fatalf("bad log line %q", sc.Text())
		}
		bs, _ := strconv.ParseUint(fs[1], 10, 64)
		bn, _ := strconv.Atoi(fs[2])
		st, _ := strconv.ParseFloat(fs[3], 64)
		en, _ := strconv.ParseFloat(fs[4], 64)
		b := body(rand.New(rand.NewPCG(bs, 3)), bn)
		sum := sha256.Sum256(b)
		m5 := md5.Sum(b)
		p := put{hex.EncodeToString(sum[:]), st, en, fs[5] == "true", fs[6] == hex.EncodeToString(m5[:])}
		if !p.ok {
			failed++
			if *inflight {
				unacked[fs[0]] = append(unacked[fs[0]], p)
			}
			continue
		}
		acked++
		if !p.etagOK {
			badEtag++
		}
		byKey[fs[0]] = append(byKey[fs[0]], p)
	}
	f.Close()
	keys := make([]string, 0, len(byKey))
	for k := range byKey {
		keys = append(keys, k)
	}
	for k := range unacked {
		if _, ok := byKey[k]; !ok {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	var bad, gerr atomic.Int64
	var mu sync.Mutex
	var badKeys []string
	ch := make(chan string)
	var wg sync.WaitGroup
	for range *vConc {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for k := range ch {
				ps := byKey[k]
				maxStart := 0.0
				for _, p := range ps {
					maxStart = max(maxStart, p.start)
				}
				ok := map[string]bool{}
				for _, p := range ps {
					if p.end >= maxStart {
						ok[p.sum] = true
					}
				}
				for _, p := range unacked[k] {
					ok[p.sum] = true
				}
				h := sha256.New()
				code, _, _, err := doH("GET", k, nil, nil, "", h)
				if err == nil && code == 404 && len(ps) == 0 {
					continue
				}
				if err != nil || code != 200 {
					gerr.Add(1)
					mu.Lock()
					badKeys = append(badKeys, fmt.Sprintf("%s code=%d err=%v", k, code, err))
					mu.Unlock()
					continue
				}
				if !ok[hex.EncodeToString(h.Sum(nil))] {
					bad.Add(1)
					mu.Lock()
					badKeys = append(badKeys, k+" content")
					mu.Unlock()
				}
			}
		}()
	}
	for _, k := range keys {
		ch <- k
	}
	close(ch)
	wg.Wait()
	sort.Strings(badKeys)
	if len(badKeys) > 20 {
		badKeys = badKeys[:20]
	}
	json.NewEncoder(os.Stdout).Encode(map[string]any{"keys": len(keys), "acked_puts": acked, "failed_puts": failed, "bad_etag": badEtag, "content_mismatch": bad.Load(), "get_errors": gerr.Load(), "examples": badKeys, "pass": bad.Load() == 0 && gerr.Load() == 0 && badEtag == 0})
}
