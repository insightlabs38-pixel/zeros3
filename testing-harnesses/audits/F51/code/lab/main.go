package main

// F51 research lab client (stdlib only; not part of the engine). Drives one loopback ZeroS3
// server for owned synthetic tenants (buckets). Every acknowledged PUT goes to an exact oracle
// (bucket/key -> SHA-256 and size); verify GETs every oracle entry back.
//
//	put    -bucket B -dir D [-prefix P] -conc N -oracle F   create B, PUT every regular file of D
//	delall -bucket B                                        delete every current key, then the bucket
//	verify -oracle F                                        GET each entry, compare SHA-256
//	mixed  -spec S -out F                                   tenants run concurrently, per-op latency rows
import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"encoding/xml"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

var (
	endpoint = flag.String("endpoint", "http://127.0.0.1:9151", "server")
	bucketF  = flag.String("bucket", "", "bucket")
	dirF     = flag.String("dir", "", "directory to PUT")
	prefixF  = flag.String("prefix", "", "key prefix")
	concF    = flag.Int("conc", 8, "concurrent operations")
	oracleF  = flag.String("oracle", "", "oracle JSONL (appended by put, read by verify)")
	specF    = flag.String("spec", "", "mixed: tenant spec JSON")
	outF     = flag.String("out", "", "mixed: latency rows JSONL")
	labelF   = flag.String("label", "", "label")
	skipF    = flag.String("skip-buckets", "", "verify: comma-separated buckets retired on purpose")
)

var sg = signer{ak: "AKIAZEROS3EXAMPLE01", sk: "zeros3exampleSecretKeyForM1TestingOnly01", region: "us-east-1"}
var client = &http.Client{Transport: &http.Transport{MaxIdleConnsPerHost: 256, DialContext: (&net.Dialer{Timeout: 5 * time.Second}).DialContext}, Timeout: 10 * time.Minute}

func do(method, path, query string, body []byte) (int, []byte, error) { return doU(method, path, query, body, false) }

func doU(method, path, query string, body []byte, unsigned bool) (int, []byte, error) {
	u := *endpoint + path
	if query != "" {
		u += "?" + query
	}
	req, err := http.NewRequest(method, u, bytes.NewReader(body))
	if err != nil {
		return 0, nil, err
	}
	req.ContentLength = int64(len(body))
	sg.signPayload(req, body, unsigned)
	resp, err := client.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	return resp.StatusCode, b, err
}

type orow struct {
	Bucket string `json:"bucket"`
	Key    string `json:"key"`
	SHA    string `json:"sha256"`
	Size   int    `json:"size"`
}

func put(bucket, key string, body []byte) error {
	for try := 0; ; try++ {
		code, b, err := do("PUT", objPath(bucket, key), "", body)
		if err == nil && code == 200 {
			return nil
		}
		if try < 20 && (err != nil || code == 503) {
			time.Sleep(time.Duration(50*(try+1)) * time.Millisecond)
			continue
		}
		return fmt.Errorf("PUT %s/%s: %d %v %s", bucket, key, code, err, b)
	}
}

func mkbucket(b string) {
	if code, body, err := do("PUT", "/"+b, "", nil); err != nil || code != 200 {
		fail("create bucket %s: %d %v %s", b, code, err, body)
	}
}

func fail(f string, a ...any) { fmt.Fprintf(os.Stderr, "f51lab: "+f+"\n", a...); os.Exit(1) }

func cmdPut() {
	mkbucket(*bucketF)
	ents, err := os.ReadDir(*dirF)
	if err != nil {
		fail("%v", err)
	}
	var names []string
	for _, e := range ents {
		if e.Type().IsRegular() && e.Name() != "revs.txt" {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	var mu sync.Mutex
	var rows []orow
	var nbytes atomic.Int64
	ch := make(chan string)
	var wg sync.WaitGroup
	var ferr atomic.Value
	t0 := time.Now()
	for w := 0; w < *concF; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for n := range ch {
				b, err := os.ReadFile(filepath.Join(*dirF, n))
				if err == nil {
					err = put(*bucketF, *prefixF+n, b)
				}
				if err != nil {
					ferr.Store(err)
					continue
				}
				s := sha256.Sum256(b)
				nbytes.Add(int64(len(b)))
				mu.Lock()
				rows = append(rows, orow{*bucketF, *prefixF + n, hex.EncodeToString(s[:]), len(b)})
				mu.Unlock()
			}
		}()
	}
	for _, n := range names {
		ch <- n
	}
	close(ch)
	wg.Wait()
	if e := ferr.Load(); e != nil {
		fail("%v", e)
	}
	if *oracleF != "" {
		f, err := os.OpenFile(*oracleF, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
		if err != nil {
			fail("%v", err)
		}
		enc := json.NewEncoder(f)
		for _, r := range rows {
			enc.Encode(r)
		}
		f.Close()
	}
	fmt.Printf("{\"put\":%d,\"bytes\":%d,\"sec\":%.3f}\n", len(rows), nbytes.Load(), time.Since(t0).Seconds())
}

type listResult struct {
	Contents []struct {
		Key string `xml:"Key"`
	} `xml:"Contents"`
	IsTruncated           bool   `xml:"IsTruncated"`
	NextContinuationToken string `xml:"NextContinuationToken"`
}

func listKeys(bucket string) []string {
	var keys []string
	tok := ""
	for {
		q := "list-type=2&max-keys=1000"
		if tok != "" {
			q += "&continuation-token=" + uriEncode(tok, true)
		}
		code, b, err := do("GET", "/"+bucket, q, nil)
		if err != nil || code != 200 {
			fail("list %s: %d %v %s", bucket, code, err, b)
		}
		var lr listResult
		if err := xml.Unmarshal(b, &lr); err != nil {
			fail("list xml: %v", err)
		}
		for _, c := range lr.Contents {
			keys = append(keys, c.Key)
		}
		if !lr.IsTruncated {
			return keys
		}
		tok = lr.NextContinuationToken
	}
}

func cmdDelAll() {
	keys := listKeys(*bucketF)
	ch := make(chan string)
	var wg sync.WaitGroup
	for w := 0; w < *concF; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for k := range ch {
				if code, b, err := do("DELETE", objPath(*bucketF, k), "", nil); err != nil || code != 204 {
					fail("delete %s: %d %v %s", k, code, err, b)
				}
			}
		}()
	}
	for _, k := range keys {
		ch <- k
	}
	close(ch)
	wg.Wait()
	if code, b, err := do("DELETE", "/"+*bucketF, "", nil); err != nil || code != 204 {
		fail("delete bucket: %d %v %s", code, err, b)
	}
	fmt.Printf("{\"deleted\":%d}\n", len(keys))
}

func cmdVerify() {
	f, err := os.ReadFile(*oracleF)
	if err != nil {
		fail("%v", err)
	}
	last := map[string]orow{}
	var order []string
	for _, line := range strings.Split(strings.TrimSpace(string(f)), "\n") {
		if line == "" {
			continue
		}
		var r orow
		if err := json.Unmarshal([]byte(line), &r); err != nil {
			fail("%v", err)
		}
		if *skipF != "" && strings.Contains(","+*skipF+",", ","+r.Bucket+",") {
			continue
		}
		k := r.Bucket + "/" + r.Key
		if _, ok := last[k]; !ok {
			order = append(order, k)
		}
		last[k] = r
	}
	var bad, ok atomic.Int64
	ch := make(chan orow)
	var wg sync.WaitGroup
	for w := 0; w < *concF; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for r := range ch {
				code, b, err := do("GET", objPath(r.Bucket, r.Key), "", nil)
				s := sha256.Sum256(b)
				if err != nil || code != 200 || hex.EncodeToString(s[:]) != r.SHA || len(b) != r.Size {
					bad.Add(1)
					fmt.Fprintf(os.Stderr, "MISMATCH %s/%s code %d\n", r.Bucket, r.Key, code)
					continue
				}
				ok.Add(1)
			}
		}()
	}
	for _, k := range order {
		ch <- last[k]
	}
	close(ch)
	wg.Wait()
	fmt.Printf("{\"verified\":%d,\"bad\":%d}\n", ok.Load(), bad.Load())
	if bad.Load() > 0 {
		os.Exit(1)
	}
}

// mixed: SYNTHETIC tenants. Each has a bucket, an object size, a concurrency and either a count
// of operations or a duration; bodies are seeded random bytes (no dedup between them).
type tenantSpec struct {
	Name     string  `json:"name"`
	Bucket   string  `json:"bucket"`
	Size     int     `json:"size"`
	Conc     int     `json:"conc"`
	Ops      int     `json:"ops"`
	Seconds  float64 `json:"seconds"`
	Seed     int64   `json:"seed"`
	StartSec float64 `json:"start_sec"`
}

type latRow struct {
	Label  string  `json:"label"`
	Tenant string  `json:"tenant"`
	T0     float64 `json:"t0"`
	Ms     float64 `json:"ms"`
	Code   int     `json:"code"`
	Size   int     `json:"size"`
}

func cmdMixed() {
	sb, err := os.ReadFile(*specF)
	if err != nil {
		fail("%v", err)
	}
	var ts []tenantSpec
	if err := json.Unmarshal(sb, &ts); err != nil {
		fail("%v", err)
	}
	for _, t := range ts {
		mkbucket(t.Bucket)
	}
	out, err := os.Create(*outF)
	if err != nil {
		fail("%v", err)
	}
	defer out.Close()
	var omu sync.Mutex
	enc := json.NewEncoder(out)
	start := time.Now()
	var wg sync.WaitGroup
	for _, t := range ts {
		t := t
		var next atomic.Int64
		for w := 0; w < t.Conc; w++ {
			wg.Add(1)
			go func(w int) {
				defer wg.Done()
				time.Sleep(time.Duration(t.StartSec * float64(time.Second)))
				// Body: a cheap xorshift stream (distinct per op, incompressible, no dedup), signed UNSIGNED-PAYLOAD,
				// so the client's own CPU stays small beside the server's.
				x := uint64(t.Seed*1000+int64(w))*0x9e3779b97f4a7c15 | 1
				body := make([]byte, (t.Size+7)/8*8)
				for {
					i := next.Add(1) - 1
					if t.Ops > 0 && i >= int64(t.Ops) {
						return
					}
					if t.Seconds > 0 && time.Since(start).Seconds() > t.StartSec+t.Seconds {
						return
					}
					for j := 0; j < len(body); j += 8 {
						x ^= x << 13
						x ^= x >> 7
						x ^= x << 17
						binary.LittleEndian.PutUint64(body[j:], x)
					}
					key := fmt.Sprintf("%s/%08d", t.Name, i)
					t0 := time.Now()
					code, b, err := doU("PUT", objPath(t.Bucket, key), "", body[:t.Size], true)
					ms := float64(time.Since(t0).Microseconds()) / 1000
					if err != nil {
						code = -1
					}
					_ = b
					omu.Lock()
					enc.Encode(latRow{*labelF, t.Name, t0.Sub(start).Seconds(), ms, code, t.Size})
					omu.Unlock()
				}
			}(w)
		}
	}
	wg.Wait()
	fmt.Printf("{\"mixed_sec\":%.3f}\n", time.Since(start).Seconds())
}

func main() {
	if len(os.Args) < 2 {
		fail("usage: f51lab put|delall|verify|mixed [flags]")
	}
	cmd := os.Args[1]
	flag.CommandLine.Parse(os.Args[2:])
	switch cmd {
	case "put":
		cmdPut()
	case "delall":
		cmdDelAll()
	case "verify":
		cmdVerify()
	case "mixed":
		cmdMixed()
	default:
		fail("unknown command %s", cmd)
	}
}
