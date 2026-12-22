package main

// F49 research client: appends authentic record streams to a loopback ZeroS3 server under
// several arms with equal acknowledgement (a batch is acknowledged only after the server or
// local fsync made it durable), then restores every stream in order and checks it exactly.
// Output: one JSON line per run on stdout. Research harness only.

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"encoding/xml"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type stream struct {
	Name string `json:"name"`
	File string `json:"file"`
	recs [][]byte
	sum  [32]byte
	size int64
}

var (
	endpoint = flag.String("endpoint", "http://127.0.0.1:9100", "server")
	bucket   = flag.String("bucket", "f49", "bucket")
	specPath = flag.String("spec", "", "JSON list of streams")
	arm      = flag.String("arm", "obj", "obj | append | rewrite | locallog")
	batch    = flag.Int("batch", 16, "records per producer batch")
	roll     = flag.Int64("roll", 8<<20, "segment roll bytes (append, rewrite, locallog)")
	mode     = flag.String("mode", "ingest", "ingest | restore | ranges")
	logdir   = flag.String("logdir", "", "locallog arm: directory of local log files")
	label    = flag.String("label", "", "run label")
	nranges  = flag.Int("nranges", 200, "ranges mode: random ranges per stream")
	rangeLen = flag.Int64("rangelen", 4096, "ranges mode: bytes per range")
	cli      = &http.Client{Transport: &http.Transport{MaxIdleConnsPerHost: 256, MaxConnsPerHost: 256, DisableCompression: true}, Timeout: 120 * time.Second}
	sg       = signer{"AKIAZEROS3EXAMPLE01", "zeros3exampleSecretKeyForM1TestingOnly01", "us-east-1"}
	nReq     atomic.Int64
	nBytesUp atomic.Int64
	nBytesDn atomic.Int64
	n412     atomic.Int64
)

func must(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "f49client:", err)
		os.Exit(1)
	}
}

func do(method, key, query string, body []byte, hdr map[string]string) (*http.Response, []byte, time.Duration) {
	u := *endpoint + objPath(*bucket, key)
	if key == "" {
		u = *endpoint + "/" + *bucket
	}
	if query != "" {
		u += "?" + query
	}
	for attempt := 0; ; attempt++ {
		req, err := http.NewRequest(method, u, bytes.NewReader(body))
		must(err)
		req.ContentLength = int64(len(body))
		for k, v := range hdr {
			req.Header.Set(k, v)
		}
		sg.sign(req, body)
		t0 := time.Now()
		resp, err := cli.Do(req)
		if err != nil {
			if attempt < 3 {
				time.Sleep(100 * time.Millisecond)
				continue
			}
			must(err)
		}
		b, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		d := time.Since(t0)
		must(err)
		nReq.Add(1)
		nBytesUp.Add(int64(len(body)))
		nBytesDn.Add(int64(len(b)))
		if resp.StatusCode == 503 && attempt < 20 {
			time.Sleep(50 * time.Millisecond)
			continue
		}
		return resp, b, d
	}
}

func loadSpec() []*stream {
	b, err := os.ReadFile(*specPath)
	must(err)
	var ss []*stream
	must(json.Unmarshal(b, &ss))
	for _, s := range ss {
		data, err := os.ReadFile(s.File)
		must(err)
		s.sum = sha256.Sum256(data)
		s.size = int64(len(data))
		for len(data) > 0 {
			i := bytes.IndexByte(data, '\n')
			if i < 0 {
				i = len(data) - 1
			}
			s.recs = append(s.recs, data[:i+1])
			data = data[i+1:]
		}
	}
	return ss
}

type lat struct {
	mu sync.Mutex
	d  []time.Duration
}

func (l *lat) add(d time.Duration) { l.mu.Lock(); l.d = append(l.d, d); l.mu.Unlock() }
func (l *lat) pct(p float64) float64 {
	if len(l.d) == 0 {
		return 0
	}
	s := append([]time.Duration(nil), l.d...)
	sort.Slice(s, func(i, j int) bool { return s[i] < s[j] })
	i := int(p*float64(len(s))+0.5) - 1
	i = max(0, min(i, len(s)-1))
	return float64(s[i].Microseconds()) / 1000
}

func segKey(s string, n int) string { return fmt.Sprintf("%s/%08d", s, n) }

func ingest(ss []*stream) map[string]any {
	var ack lat
	var wg sync.WaitGroup
	t0 := time.Now()
	var fail atomic.Int64
	for _, s := range ss {
		wg.Add(1)
		go func(s *stream) {
			defer wg.Done()
			seq, seg := 0, 0
			var cur []byte // rewrite: segment bytes so far
			var off int64  // append: offset in segment; locallog: bytes in local segment
			etag := ""
			var lf *os.File
			if *arm == "locallog" {
				var err error
				lf, err = os.OpenFile(filepath.Join(*logdir, s.Name+".log"), os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644)
				must(err)
			}
			for i := 0; i < len(s.recs); i += *batch {
				var body []byte
				for _, r := range s.recs[i:min(i+*batch, len(s.recs))] {
					body = append(body, r...)
				}
				t := time.Now()
				switch *arm {
				case "obj":
					resp, b, _ := do("PUT", segKey(s.Name, seq), "", body, map[string]string{"If-None-Match": "*"})
					if resp.StatusCode != 200 {
						fail.Add(1)
						fmt.Fprintln(os.Stderr, resp.StatusCode, string(b))
					}
					seq++
				case "rewrite":
					cur = append(cur, body...)
					h := map[string]string{"If-None-Match": "*"}
					if etag != "" {
						h = map[string]string{"If-Match": etag}
					}
					resp, b, _ := do("PUT", segKey(s.Name, seg), "", cur, h)
					if resp.StatusCode != 200 {
						fail.Add(1)
						fmt.Fprintln(os.Stderr, resp.StatusCode, string(b))
					}
					etag = resp.Header.Get("ETag")
					if int64(len(cur)) >= *roll {
						seg, cur, etag = seg+1, nil, ""
					}
				case "append":
					h := map[string]string{"x-amz-write-offset-bytes": strconv.FormatInt(off, 10)}
					if off == 0 {
						h = map[string]string{"If-None-Match": "*", "x-amz-write-offset-bytes": "0"}
					}
					resp, b, _ := do("PUT", segKey(s.Name, seg), "", body, h)
					if resp.StatusCode != 200 {
						fail.Add(1)
						fmt.Fprintln(os.Stderr, resp.StatusCode, string(b))
					}
					off += int64(len(body))
					if off >= *roll {
						seg, off = seg+1, 0
					}
				case "locallog":
					_, err := lf.Write(body)
					must(err)
					must(lf.Sync())
					cur = append(cur, body...)
					if int64(len(cur)) >= *roll {
						resp, b, _ := do("PUT", segKey(s.Name, seg), "", cur, map[string]string{"If-None-Match": "*"})
						if resp.StatusCode != 200 {
							fail.Add(1)
							fmt.Fprintln(os.Stderr, resp.StatusCode, string(b))
						}
						seg, cur = seg+1, nil
					}
				}
				ack.add(time.Since(t))
			}
			if *arm == "locallog" && len(cur) > 0 {
				// close: seal the tail segment (still acknowledged earlier by the local fsync)
				resp, b, _ := do("PUT", segKey(s.Name, seg), "", cur, map[string]string{"If-None-Match": "*"})
				if resp.StatusCode != 200 {
					fail.Add(1)
					fmt.Fprintln(os.Stderr, resp.StatusCode, string(b))
				}
				lf.Close()
			}
		}(s)
	}
	wg.Wait()
	wall := time.Since(t0)
	var recs, bytes int64
	for _, s := range ss {
		recs += int64(len(s.recs))
		bytes += s.size
	}
	return map[string]any{"acks": len(ack.d), "ack_p50_ms": ack.pct(.5), "ack_p95_ms": ack.pct(.95), "ack_p99_ms": ack.pct(.99),
		"wall_ms": wall.Milliseconds(), "records": recs, "logical_bytes": bytes, "failures": fail.Load()}
}

type listResult struct {
	Contents []struct {
		Key  string `xml:"Key"`
		Size int64  `xml:"Size"`
	} `xml:"Contents"`
	IsTruncated bool   `xml:"IsTruncated"`
	NextToken   string `xml:"NextContinuationToken"`
}

func list(prefix string) ([]string, []int64) {
	var keys []string
	var sizes []int64
	tok := ""
	for {
		q := "list-type=2&prefix=" + uriEncode(prefix, true)
		if tok != "" {
			q += "&continuation-token=" + uriEncode(tok, true)
		}
		resp, b, _ := do("GET", "", q, nil, nil)
		if resp.StatusCode != 200 {
			must(fmt.Errorf("list %d %s", resp.StatusCode, b))
		}
		var lr listResult
		must(xml.Unmarshal(b, &lr))
		for _, c := range lr.Contents {
			keys = append(keys, c.Key)
			sizes = append(sizes, c.Size)
		}
		if !lr.IsTruncated {
			return keys, sizes
		}
		tok = lr.NextToken
	}
}

func restore(ss []*stream) map[string]any {
	t0 := time.Now()
	var get lat
	exact := 0
	for _, s := range ss {
		keys, _ := list(s.Name + "/")
		h := sha256.New()
		var n int64
		for _, k := range keys {
			resp, b, d := do("GET", k, "", nil, nil)
			if resp.StatusCode != 200 {
				must(fmt.Errorf("get %s %d", k, resp.StatusCode))
			}
			get.add(d)
			h.Write(b)
			n += int64(len(b))
		}
		var sum [32]byte
		copy(sum[:], h.Sum(nil))
		if sum == s.sum && n == s.size {
			exact++
		} else {
			fmt.Fprintf(os.Stderr, "MISMATCH %s: %d vs %d bytes\n", s.Name, n, s.size)
		}
	}
	return map[string]any{"restore_wall_ms": time.Since(t0).Milliseconds(), "streams": len(ss), "exact_streams": exact,
		"get_p50_ms": get.pct(.5), "get_p99_ms": get.pct(.99), "gets": len(get.d)}
}

// ranges: random exact range reads over each stream's logical byte space; the client maps a
// stream offset to (key, offset) by listing sizes, and checks every byte against the original.
func ranges(ss []*stream) map[string]any {
	var rl lat
	bad := 0
	seed := uint64(49)
	next := func() uint64 { seed ^= seed << 13; seed ^= seed >> 7; seed ^= seed << 17; return seed }
	t0 := time.Now()
	for _, s := range ss {
		keys, sizes := list(s.Name + "/")
		starts := make([]int64, len(keys))
		var acc int64
		for i := range keys {
			starts[i] = acc
			acc += sizes[i]
		}
		data, err := os.ReadFile(s.File)
		must(err)
		for r := 0; r < *nranges; r++ {
			off := int64(next() % uint64(max(1, s.size-*rangeLen)))
			end := min(s.size, off+*rangeLen)
			var got []byte
			for off2 := off; off2 < end; {
				i := sort.Search(len(starts), func(i int) bool { return starts[i] > off2 }) - 1
				lo := off2 - starts[i]
				hi := min(sizes[i], end-starts[i])
				resp, b, d := do("GET", keys[i], "", nil, map[string]string{"Range": fmt.Sprintf("bytes=%d-%d", lo, hi-1)})
				if resp.StatusCode != 206 && resp.StatusCode != 200 {
					must(fmt.Errorf("range %d", resp.StatusCode))
				}
				rl.add(d)
				got = append(got, b...)
				off2 = starts[i] + hi
			}
			if !bytes.Equal(got, data[off:end]) {
				bad++
			}
		}
	}
	return map[string]any{"ranges": len(rl.d), "range_p50_ms": rl.pct(.5), "range_p95_ms": rl.pct(.95), "range_p99_ms": rl.pct(.99), "range_bad": bad, "ranges_wall_ms": time.Since(t0).Milliseconds()}
}

var queryPath = flag.String("queries", "", "select mode: JSON list of {stream, kind, ranges:[[start,end),...]}")

type selQuery struct {
	Stream string     `json:"stream"`
	Kind   string     `json:"kind"`
	Ranges [][2]int64 `json:"ranges"`
}

// selectQueries runs directory-planned selective reads: each query is a list of stream byte
// ranges (whole directory blocks); every fetched byte is checked against the original stream.
func selectQueries(ss []*stream) map[string]any {
	b, err := os.ReadFile(*queryPath)
	must(err)
	var qs []selQuery
	must(json.Unmarshal(b, &qs))
	type layout struct {
		keys   []string
		starts []int64
		sizes  []int64
		data   []byte
	}
	lay := map[string]*layout{}
	for _, s := range ss {
		keys, sizes := list(s.Name + "/")
		st := make([]int64, len(keys))
		var acc int64
		for i := range keys {
			st[i] = acc
			acc += sizes[i]
		}
		data, err := os.ReadFile(s.File)
		must(err)
		lay[s.Name] = &layout{keys, st, sizes, data}
	}
	per := map[string]*lat{}
	bad := 0
	var bytesGot int64
	r0 := nReq.Load()
	t0 := time.Now()
	for _, q := range qs {
		L := lay[q.Stream]
		if L == nil {
			continue
		}
		tq := time.Now()
		for _, rg := range q.Ranges {
			off, end := rg[0], rg[1]
			var got []byte
			for off2 := off; off2 < end; {
				i := sort.Search(len(L.starts), func(i int) bool { return L.starts[i] > off2 }) - 1
				lo := off2 - L.starts[i]
				hi := min(L.sizes[i], end-L.starts[i])
				resp, b, _ := do("GET", L.keys[i], "", nil, map[string]string{"Range": fmt.Sprintf("bytes=%d-%d", lo, hi-1)})
				if resp.StatusCode != 206 && resp.StatusCode != 200 {
					must(fmt.Errorf("select range %d", resp.StatusCode))
				}
				got = append(got, b...)
				off2 = L.starts[i] + hi
			}
			bytesGot += int64(len(got))
			if !bytes.Equal(got, L.data[off:end]) {
				bad++
			}
		}
		if per[q.Kind] == nil {
			per[q.Kind] = &lat{}
		}
		per[q.Kind].add(time.Since(tq))
	}
	out := map[string]any{"select_wall_ms": time.Since(t0).Milliseconds(), "select_bad": bad, "select_bytes": bytesGot, "select_requests": nReq.Load() - r0}
	for k, l := range per {
		out["q_"+k+"_p50_ms"], out["q_"+k+"_p95_ms"], out["q_"+k+"_p99_ms"], out["q_"+k+"_n"] = l.pct(.5), l.pct(.95), l.pct(.99), len(l.d)
	}
	return out
}

// maint requests one online maintenance pass and waits until the pass count rises.
func maint() map[string]any {
	raw := func(method string) map[string]any {
		req, err := http.NewRequest(method, *endpoint+"/_zeros3/v1/maintenance", nil)
		must(err)
		sg.sign(req, nil)
		resp, err := cli.Do(req)
		must(err)
		b, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		var m map[string]any
		json.Unmarshal(b, &m)
		if m == nil {
			m = map[string]any{"status": resp.StatusCode, "body": string(b)}
		}
		return m
	}
	before := raw("GET")
	p0, _ := before["passes"].(float64)
	t0 := time.Now()
	raw("POST")
	for {
		time.Sleep(200 * time.Millisecond)
		st := raw("GET")
		p, _ := st["passes"].(float64)
		run, _ := st["running"].(bool)
		if p > p0 && !run {
			return map[string]any{"maint_wall_ms": time.Since(t0).Milliseconds(), "maint_last": st["last"]}
		}
		if time.Since(t0) > 30*time.Minute {
			return map[string]any{"maint_timeout": true}
		}
	}
}

func main() {
	flag.Parse()
	var ss []*stream
	if *mode != "maint" {
		ss = loadSpec()
	}
	out := map[string]any{"label": *label, "arm": *arm, "batch": *batch, "roll": *roll, "mode": *mode}
	var r map[string]any
	switch *mode {
	case "ingest":
		resp, _, _ := do("PUT", "", "", nil, nil) // create bucket (idempotent)
		_ = resp
		nReq.Store(0)
		nBytesUp.Store(0)
		nBytesDn.Store(0)
		r = ingest(ss)
	case "restore":
		r = restore(ss)
	case "ranges":
		r = ranges(ss)
	case "maint":
		r = maint()
	case "select":
		r = selectQueries(ss)
	}
	for k, v := range r {
		out[k] = v
	}
	out["requests"], out["bytes_up"], out["bytes_down"] = nReq.Load(), nBytesUp.Load(), nBytesDn.Load()
	b, _ := json.Marshal(out)
	w := bufio.NewWriter(os.Stdout)
	w.Write(b)
	w.WriteString("\n")
	w.Flush()
	_ = hex.EncodeToString
	_ = strings.TrimSpace
}
