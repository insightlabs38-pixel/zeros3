// s3tool: DF86's independent signed S3 client (its own SigV4 signer, adapted
// from DF55's loadgen; it shares no code with the engine). Loopback scratch
// endpoints only.
//
//	s3tool -endpoint URL -ak AK -sk SK mkbucket BUCKET
//	s3tool ... put DIR BUCKET PREFIX [-conc N]          ordinary PutObject control
//	s3tool ... check DIR BUCKET PREFIX                  exact key set + bytes vs local tree
//	s3tool ... cmp BUCKET PREFIX URL2 AK2 SK2 BUCKET2 PREFIX2   two endpoints: keys, bytes, type, metadata
//	s3tool mutate DIR PERCENT SEED                       deterministic in-place edits of PERCENT% of files
package main

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/xml"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"math/rand/v2"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

var (
	endpoint = flag.String("endpoint", "", "endpoint")
	ak       = flag.String("ak", "", "access key")
	sk       = flag.String("sk", "", "secret key")
	region   = flag.String("region", "us-east-1", "region")
	conc     = flag.Int("conc", 8, "concurrency")
	client   = &http.Client{Transport: &http.Transport{MaxIdleConnsPerHost: 64, DisableCompression: true}, Timeout: 30 * time.Minute}
)

type ep struct{ url, ak, sk string }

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

func (e ep) sign(req *http.Request, payload []byte) {
	now := time.Now().UTC()
	amzDate, day := now.Format("20060102T150405Z"), now.Format("20060102")
	ph := hexSHA(payload)
	req.Header.Set("X-Amz-Date", amzDate)
	req.Header.Set("X-Amz-Content-Sha256", ph)
	keys := []string{"host", "x-amz-content-sha256", "x-amz-date"}
	sort.Strings(keys)
	var ch strings.Builder
	for _, k := range keys {
		v := req.Header.Get(k)
		if k == "host" {
			v = req.URL.Host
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
			cq = append(cq, strings.ReplaceAll(url.QueryEscape(k), "+", "%20")+"="+strings.ReplaceAll(url.QueryEscape(v), "+", "%20"))
		}
	}
	creq := strings.Join([]string{req.Method, escape(req.URL.Path), strings.Join(cq, "&"), ch.String(), strings.Join(keys, ";"), ph}, "\n")
	scope := day + "/" + *region + "/s3/aws4_request"
	sts := "AWS4-HMAC-SHA256\n" + amzDate + "\n" + scope + "\n" + hexSHA([]byte(creq))
	k := hmacSHA([]byte("AWS4"+e.sk), day)
	k = hmacSHA(k, *region)
	k = hmacSHA(k, "s3")
	k = hmacSHA(k, "aws4_request")
	req.Header.Set("Authorization", "AWS4-HMAC-SHA256 Credential="+e.ak+"/"+scope+", SignedHeaders="+strings.Join(keys, ";")+", Signature="+hex.EncodeToString(hmacSHA(k, sts)))
}

func (e ep) do(method, path, rawQuery string, body []byte) (*http.Response, []byte, error) {
	u := strings.TrimRight(e.url, "/") + escape(path)
	if rawQuery != "" {
		u += "?" + rawQuery
	}
	req, err := http.NewRequest(method, u, bytes.NewReader(body))
	if err != nil {
		return nil, nil, err
	}
	req.ContentLength = int64(len(body))
	e.sign(req, body)
	resp, err := client.Do(req)
	if err != nil {
		return nil, nil, err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	return resp, b, err
}

type listResult struct {
	Contents []struct {
		Key  string `xml:"Key"`
		Size int64  `xml:"Size"`
	} `xml:"Contents"`
	IsTruncated bool   `xml:"IsTruncated"`
	NextToken   string `xml:"NextContinuationToken"`
}

func (e ep) list(bucket, prefix string) (map[string]int64, error) {
	out := map[string]int64{}
	token := ""
	for {
		q := url.Values{"list-type": {"2"}, "prefix": {prefix}, "max-keys": {"1000"}}
		if token != "" {
			q.Set("continuation-token", token)
		}
		resp, b, err := e.do("GET", "/"+bucket, strings.ReplaceAll(q.Encode(), "+", "%20"), nil)
		if err != nil {
			return nil, err
		}
		if resp.StatusCode != 200 {
			return nil, fmt.Errorf("list %d: %s", resp.StatusCode, b)
		}
		var lr listResult
		if err := xml.Unmarshal(b, &lr); err != nil {
			return nil, err
		}
		for _, c := range lr.Contents {
			out[c.Key] = c.Size
		}
		if !lr.IsTruncated {
			return out, nil
		}
		token = lr.NextToken
	}
}

type object struct {
	sum  string
	size int
	typ  string
	meta string
}

func (e ep) get(bucket, key string) (object, error) {
	resp, b, err := e.do("GET", "/"+bucket+"/"+key, "", nil)
	if err != nil {
		return object{}, err
	}
	if resp.StatusCode != 200 {
		return object{}, fmt.Errorf("GET %s: %d", key, resp.StatusCode)
	}
	var meta []string
	for k, v := range resp.Header {
		if strings.HasPrefix(strings.ToLower(k), "x-amz-meta-") {
			meta = append(meta, strings.ToLower(k)+"="+strings.Join(v, ","))
		}
	}
	sort.Strings(meta)
	return object{hexSHA(b), len(b), resp.Header.Get("Content-Type"), strings.Join(meta, ";")}, nil
}

func files(dir string) (map[string]string, error) {
	out := map[string]string{}
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || !d.Type().IsRegular() {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		out[filepath.ToSlash(rel)] = p
		return nil
	})
	return out, err
}

func join(prefix, rel string) string {
	if prefix == "" {
		return rel
	}
	return prefix + "/" + rel
}

func parallel(n int, f func(i int) error) error {
	var mu sync.Mutex
	var first error
	var wg sync.WaitGroup
	sem := make(chan struct{}, *conc)
	for i := 0; i < n; i++ {
		wg.Add(1)
		sem <- struct{}{}
		go func(i int) {
			defer wg.Done()
			defer func() { <-sem }()
			if err := f(i); err != nil {
				mu.Lock()
				if first == nil {
					first = err
				}
				mu.Unlock()
			}
		}(i)
	}
	wg.Wait()
	return first
}

func die(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "s3tool:", err)
		os.Exit(1)
	}
}

func main() {
	flag.Parse()
	a := flag.Args()
	e := ep{*endpoint, *ak, *sk}
	switch a[0] {
	case "mkbucket":
		resp, b, err := e.do("PUT", "/"+a[1], "", nil)
		die(err)
		if resp.StatusCode != 200 && resp.StatusCode != 409 {
			die(fmt.Errorf("mkbucket %d %s", resp.StatusCode, b))
		}
	case "put":
		local, err := files(a[1])
		die(err)
		keys := make([]string, 0, len(local))
		for k := range local {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		if len(a) > 4 { // only the listed relative paths
			b, err := os.ReadFile(a[4])
			die(err)
			keys = strings.Fields(string(b))
		}
		die(parallel(len(keys), func(i int) error {
			data, err := os.ReadFile(local[keys[i]])
			if err != nil {
				return err
			}
			resp, b, err := e.do("PUT", "/"+a[2]+"/"+join(a[3], keys[i]), "", data)
			if err == nil && resp.StatusCode != 200 {
				err = fmt.Errorf("PUT %s %d %s", keys[i], resp.StatusCode, b)
			}
			return err
		}))
		fmt.Printf("{\"put\":%d}\n", len(keys))
	case "check":
		local, err := files(a[1])
		die(err)
		prefix := a[3]
		if prefix != "" {
			prefix += "/"
		}
		remote, err := e.list(a[2], prefix)
		die(err)
		bad := 0
		for k := range local {
			if _, ok := remote[join(a[3], k)]; !ok {
				bad++
				fmt.Fprintln(os.Stderr, "missing", k)
			}
		}
		for k := range remote {
			if _, ok := local[strings.TrimPrefix(k, prefix)]; !ok {
				bad++
				fmt.Fprintln(os.Stderr, "extra", k)
			}
		}
		keys := make([]string, 0, len(local))
		for k := range local {
			keys = append(keys, k)
		}
		var mu sync.Mutex
		die(parallel(len(keys), func(i int) error {
			data, err := os.ReadFile(local[keys[i]])
			if err != nil {
				return err
			}
			o, err := e.get(a[2], join(a[3], keys[i]))
			if err != nil || o.sum != hexSHA(data) || o.size != len(data) {
				mu.Lock()
				bad++
				mu.Unlock()
				fmt.Fprintln(os.Stderr, "mismatch", keys[i], err)
			}
			return nil
		}))
		fmt.Printf("{\"local\":%d,\"remote\":%d,\"bad\":%d}\n", len(local), len(remote), bad)
		if bad != 0 {
			os.Exit(1)
		}
	case "cmp":
		e2 := ep{a[3], a[4], a[5]}
		p1, p2 := a[2], a[7]
		r1, err := e.list(a[1], p1)
		die(err)
		r2, err := e2.list(a[6], p2)
		die(err)
		bad := 0
		keys := make([]string, 0, len(r1))
		for k := range r1 {
			rel := strings.TrimPrefix(k, p1)
			if _, ok := r2[p2+rel]; !ok {
				bad++
				fmt.Fprintln(os.Stderr, "missing", k)
			}
			keys = append(keys, rel)
		}
		if len(r2) != len(r1) {
			bad++
			fmt.Fprintln(os.Stderr, "count", len(r1), len(r2))
		}
		var mu sync.Mutex
		die(parallel(len(keys), func(i int) error {
			o1, err1 := e.get(a[1], p1+keys[i])
			o2, err2 := e2.get(a[6], p2+keys[i])
			if err1 != nil || err2 != nil || o1 != o2 {
				mu.Lock()
				bad++
				mu.Unlock()
				fmt.Fprintln(os.Stderr, "mismatch", keys[i], err1, err2, o1, o2)
			}
			return nil
		}))
		fmt.Printf("{\"source\":%d,\"dest\":%d,\"bad\":%d}\n", len(r1), len(r2), bad)
		if bad != 0 {
			os.Exit(1)
		}
	case "mutate":
		local, err := files(a[1])
		die(err)
		var pct float64
		var seed uint64
		fmt.Sscan(a[2], &pct)
		fmt.Sscan(a[3], &seed)
		keys := make([]string, 0, len(local))
		for k := range local {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		rng := rand.New(rand.NewPCG(seed, 86))
		n := int(float64(len(keys))*pct/100 + 0.5)
		if n < 1 {
			n = 1
		}
		changed := 0
		var list []string
		for _, i := range rng.Perm(len(keys))[:n] {
			list = append(list, keys[i])
			p := local[keys[i]]
			data, err := os.ReadFile(p)
			die(err)
			// one localized edit: overwrite up to 64 bytes at a random offset, or append to an empty file
			edit := []byte(fmt.Sprintf("/* df86 edit %d */", rng.Uint64()))
			if len(data) == 0 {
				data = edit
			} else {
				off := rng.IntN(len(data))
				data = append(data[:off:off], append(edit, data[off:]...)...)
			}
			die(os.WriteFile(p, data, 0o644))
			changed++
		}
		if len(a) > 4 {
			die(os.WriteFile(a[4], []byte(strings.Join(list, "\n")+"\n"), 0o644))
		}
		fmt.Printf("{\"changed\":%d}\n", changed)
	default:
		die(fmt.Errorf("unknown command %q", a[0]))
	}
}
