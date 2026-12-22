// rdbench: DF127 reader-only A/B. Several server binaries read the same store; the reads of one round are
// interleaved over the binaries in a random order, and every body is compared with the original corpus file.
//
//	rdbench -store DIR -corpus DIR -arms base=BIN,new=BIN -modes cold,first,warm,conc4,r1m,r8m,presign -rounds N -out FILE
//
// rel/<family>/<e> is file e (from 0) of the family in the corpus (DF125 s3panel life layout); keys under rand/ are read
// too, checked by their ETag. cold: fresh server, empty page cache. first: fresh server, page cache warm.
// warm: third and later reads. concN: N clients read every object once, warm. rSIZE: ranges of that size, fresh
// server per round, page cache warm. fgN: 4 KiB ranges of the rand/ objects arrive 50 times a second for 8 s, timed from
// when they were due, while N clients read rel/ objects whole. One JSON row per read (or per concurrent batch).
package main

import (
	"bytes"
	"crypto/hmac"
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"encoding/xml"
	"flag"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

const (
	addr      = "127.0.0.1:19927"
	bucket    = "df125"
	accessKey = "DF125ACCESSKEY000000"
	secretKey = "df125secretkey000000000000000000000000000"
)

func mac(k []byte, s string) []byte {
	m := hmac.New(sha256.New, k)
	m.Write([]byte(s))
	return m.Sum(nil)
}
func hx(b []byte) string  { return hex.EncodeToString(b) }
func sum(b []byte) string { h := sha256.Sum256(b); return hx(h[:]) }
func must(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "rdbench:", err)
		if cmd != nil {
			cmd.Process.Kill()
		}
		os.Exit(1)
	}
}

var hc = &http.Client{Timeout: 5 * time.Minute, Transport: &http.Transport{MaxIdleConnsPerHost: 64, DisableCompression: true, ReadBufferSize: 256 << 10}}

// get returns the status, body length, time to the first body byte and total time; the body lands in buf.
func get(path string, q url.Values, rng string, buf []byte) (code, n int, ttfb, total time.Duration, etag string, err error) {
	now := time.Now().UTC()
	date, day := now.Format("20060102T150405Z"), now.Format("20060102")
	qs := strings.ReplaceAll(q.Encode(), "+", "%20")
	es := sum(nil)
	canon := "GET\n" + path + "\n" + qs + "\nhost:" + addr + "\nx-amz-content-sha256:" + es + "\nx-amz-date:" + date + "\n\nhost;x-amz-content-sha256;x-amz-date\n" + es
	scope := day + "/us-east-1/s3/aws4_request"
	k := mac(mac(mac(mac([]byte("AWS4"+secretKey), day), "us-east-1"), "s3"), "aws4_request")
	sig := hx(mac(k, "AWS4-HMAC-SHA256\n"+date+"\n"+scope+"\n"+sum([]byte(canon))))
	u := "http://" + addr + path
	if qs != "" {
		u += "?" + qs
	}
	r, _ := http.NewRequest("GET", u, nil)
	r.Header.Set("x-amz-date", date)
	r.Header.Set("x-amz-content-sha256", es)
	r.Header.Set("Authorization", "AWS4-HMAC-SHA256 Credential="+accessKey+"/"+scope+", SignedHeaders=host;x-amz-content-sha256;x-amz-date, Signature="+sig)
	if rng != "" {
		r.Header.Set("Range", rng)
	}
	t := time.Now()
	resp, err := hc.Do(r)
	if err != nil {
		return 0, 0, 0, 0, "", err
	}
	defer resp.Body.Close()
	first := true
	for {
		k, e := resp.Body.Read(buf[n:])
		if k > 0 && first {
			ttfb, first = time.Since(t), false
		}
		n += k
		if e == io.EOF {
			break
		}
		if e != nil {
			return resp.StatusCode, n, ttfb, 0, "", e
		}
		if n == len(buf) && k == 0 {
			return resp.StatusCode, n, ttfb, 0, "", fmt.Errorf("body longer than %d", len(buf))
		}
	}
	return resp.StatusCode, n, ttfb, time.Since(t), resp.Header.Get("Etag"), nil
}

var cmd *exec.Cmd

func start(bin, store string, extra []string) {
	cmd = exec.Command(bin, append([]string{"serve", "-addr", addr, "-store", store, "-access-key", accessKey, "-secret-key", secretKey}, extra...)...)
	cmd.Stderr, cmd.Stdout = os.Stderr, nil
	if os.Getenv("RDLOG") == "" {
		cmd.Stderr = nil
	}
	must(cmd.Start())
	b := make([]byte, 1<<20)
	for i := 0; ; i++ {
		if c, _, _, _, _, err := get("/", nil, "", b); err == nil && c == 200 {
			return
		}
		if i > 5000 {
			must(fmt.Errorf("server did not start"))
		}
		time.Sleep(3 * time.Millisecond)
	}
}

func stop() {
	cmd.Process.Signal(syscall.SIGTERM)
	cmd.Wait()
	hc.CloseIdleConnections()
	cmd = nil
}

// cpu is the server's processor time so far, ms.
func cpu() float64 {
	ts, _ := filepath.Glob(fmt.Sprintf("/proc/%d/task/*/schedstat", cmd.Process.Pid))
	var n float64
	for _, t := range ts {
		b, _ := os.ReadFile(t)
		if f := strings.Fields(string(b)); len(f) > 0 {
			v, _ := strconv.ParseFloat(f[0], 64)
			n += v / 1e6
		}
	}
	return n
}

func hwm() (v int64) {
	b, _ := os.ReadFile(fmt.Sprintf("/proc/%d/status", cmd.Process.Pid))
	for _, l := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(l, "VmHWM:") {
			v, _ = strconv.ParseInt(strings.Fields(l)[1], 10, 64)
		}
	}
	return v << 10
}

type object struct {
	key  string
	size int
	want []byte // nil: compare with the ETag
}

func main() {
	store := flag.String("store", "", "")
	corpus := flag.String("corpus", "", "")
	armsF := flag.String("arms", "", "")
	modes := flag.String("modes", "cold,first,warm", "")
	rounds := flag.Int("rounds", 3, "")
	out := flag.String("out", "", "")
	pre := flag.String("prefix", "rel/", "comma separated")
	extra := flag.String("serve-flags", "", "")
	nr := flag.Int("ranges", 60, "ranges per round")
	seed := flag.Int64("seed", 1, "")
	flag.Parse()
	var arms [][2]string
	for _, a := range strings.Split(*armsF, ",") {
		n, b, _ := strings.Cut(a, "=")
		arms = append(arms, [2]string{n, b})
	}
	ex := strings.Fields(*extra)
	of, err := os.OpenFile(*out, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	must(err)
	emit := func(m map[string]any) {
		b, _ := json.Marshal(m)
		of.Write(append(b, '\n'))
	}
	files := map[string][]string{}
	for _, kind := range []string{"hist", "opaque"} {
		ps, _ := filepath.Glob(filepath.Join(*corpus, kind, "*", "*"))
		sort.Strings(ps)
		for _, p := range ps {
			f := filepath.Base(filepath.Dir(p))
			files[f] = append(files[f], p)
		}
	}
	buf := make([]byte, 256<<20)
	start(arms[0][1], *store, ex)
	var objs []object
	for _, p := range strings.Split(*pre, ",") {
		q := url.Values{"list-type": {"2"}, "prefix": {p}}
		c, n, _, _, _, err := get("/"+bucket, q, "", buf)
		must(err)
		if c != 200 {
			must(fmt.Errorf("LIST %d", c))
		}
		var r struct {
			Contents []struct {
				Key  string
				Size int
			}
		}
		must(xml.Unmarshal(buf[:n], &r))
		for _, o := range r.Contents {
			x := object{key: o.Key, size: o.Size}
			if f := strings.Split(o.Key, "/"); f[0] == "rel" {
				i, _ := strconv.Atoi(f[2])
				x.want, err = os.ReadFile(files[f[1]][i])
				must(err)
			}
			objs = append(objs, x)
		}
	}
	stop()
	rng := rand.New(rand.NewSource(*seed))
	check := func(o object, code, n int, body []byte, etag string, lo, hi int) {
		ok := false
		if o.want != nil {
			ok = bytes.Equal(body, o.want[lo:hi])
		} else if lo == 0 && hi == o.size {
			h := md5.Sum(body)
			ok = strings.Trim(etag, `"`) == hx(h[:])
		} else {
			ok = n == hi-lo
		}
		if !ok || code != 200 && code != 206 {
			must(fmt.Errorf("%s [%d,%d): status %d, %d bytes, not exact", o.key, lo, hi, code, n))
		}
	}
	one := func(arm, mode string, round int, o object, lo, hi int, b []byte) {
		r := ""
		if hi-lo < o.size {
			r = fmt.Sprintf("bytes=%d-%d", lo, hi-1)
		}
		c0 := cpu()
		code, n, tt, tot, etag, err := get("/"+bucket+"/"+o.key, nil, r, b)
		must(err)
		c1 := cpu()
		check(o, code, n, b[:n], etag, lo, hi)
		emit(map[string]any{"arm": arm, "mode": mode, "round": round, "key": o.key, "off": lo, "n": n, "ttfb_ms": tt.Seconds() * 1e3, "ms": tot.Seconds() * 1e3, "cpu_ms": c1 - c0, "hwm": hwm()})
	}
	drop := func() {
		exec.Command("sync").Run()
		os.WriteFile("/proc/sys/vm/drop_caches", []byte("3"), 0o644)
	}
	for round := range *rounds {
		for _, mode := range strings.Split(*modes, ",") {
			ro := rng.Perm(len(objs))
			ao := rng.Perm(len(arms))
			switch {
			case mode == "cold" || mode == "first":
				for _, i := range ro {
					for _, a := range rng.Perm(len(arms)) {
						if mode == "cold" {
							drop()
						}
						start(arms[a][1], *store, ex)
						one(arms[a][0], mode, round, objs[i], 0, objs[i].size, buf)
						stop()
					}
				}
			case mode == "warm":
				for _, a := range ao {
					start(arms[a][1], *store, ex)
					for _, i := range ro {
						for k := range 5 {
							m := "warm"
							if k < 2 {
								m = "warmup"
							}
							one(arms[a][0], m, round, objs[i], 0, objs[i].size, buf)
						}
					}
					stop()
				}
			case strings.HasPrefix(mode, "conc"):
				c, _ := strconv.Atoi(mode[4:])
				for _, a := range ao {
					start(arms[a][1], *store, ex)
					for pass := range 2 { // the first pass warms the page cache and the process
						var next atomic.Int64
						var wg sync.WaitGroup
						var mu sync.Mutex
						var lat []float64
						var bytesN int64
						c0, t0 := cpu(), time.Now()
						for range c {
							wg.Go(func() {
								b := make([]byte, 128<<20)
								for {
									j := int(next.Add(1)) - 1
									if j >= len(ro) {
										return
									}
									o := objs[ro[j]]
									code, n, _, tot, etag, err := get("/"+bucket+"/"+o.key, nil, "", b)
									must(err)
									check(o, code, n, b[:n], etag, 0, o.size)
									mu.Lock()
									lat = append(lat, tot.Seconds()*1e3)
									bytesN += int64(n)
									mu.Unlock()
								}
							})
						}
						wg.Wait()
						wall, c1 := time.Since(t0).Seconds(), cpu()
						sort.Float64s(lat)
						emit(map[string]any{"arm": arms[a][0], "mode": mode, "round": round, "pass": pass, "reads": len(lat), "bytes": bytesN, "wall_ms": wall * 1e3, "cpu_ms": c1 - c0,
							"p50": lat[len(lat)/2], "p90": lat[len(lat)*9/10], "max": lat[len(lat)-1], "sum_ms": func() (s float64) {
								for _, x := range lat {
									s += x
								}
								return
							}(), "hwm": hwm()})
					}
					stop()
				}
			case strings.HasPrefix(mode, "fg"):
				c, _ := strconv.Atoi(mode[2:])
				var small, big []object
				for _, i := range ro {
					if objs[i].want == nil {
						small = append(small, objs[i])
					} else {
						big = append(big, objs[i])
					}
				}
				for _, a := range ao {
					start(arms[a][1], *store, ex)
					for _, o := range big {
						get("/"+bucket+"/"+o.key, nil, "", buf)
					}
					var next, whole atomic.Int64
					var stopped atomic.Bool
					var wg, probes sync.WaitGroup
					for range c {
						wg.Go(func() {
							b := make([]byte, 128<<20)
							for !stopped.Load() {
								o := big[int(next.Add(1)-1)%len(big)]
								code, n, _, _, etag, err := get("/"+bucket+"/"+o.key, nil, "", b)
								must(err)
								check(o, code, n, b[:n], etag, 0, o.size)
								whole.Add(int64(n))
							}
						})
					}
					c0, t0 := cpu(), time.Now()
					lat := make([]float64, 400)
					for i := range lat {
						due := t0.Add(time.Duration(i) * 20 * time.Millisecond)
						time.Sleep(time.Until(due))
						o := small[i%len(small)]
						lo := (i * 7919 << 12) % (o.size - 4096)
						probes.Go(func() {
							b := make([]byte, 8<<10)
							code, n, _, _, _, err := get("/"+bucket+"/"+o.key, nil, fmt.Sprintf("bytes=%d-%d", lo, lo+4095), b)
							must(err)
							check(o, code, n, b[:n], "", lo, lo+4096)
							lat[i] = time.Since(due).Seconds() * 1e3
						})
					}
					probes.Wait()
					wall, c1, done := time.Since(t0).Seconds(), cpu(), whole.Load()
					stopped.Store(true)
					wg.Wait()
					sort.Float64s(lat)
					emit(map[string]any{"arm": arms[a][0], "mode": mode, "round": round, "bytes": done, "wall_ms": wall * 1e3, "cpu_ms": c1 - c0,
						"p50": lat[200], "p90": lat[360], "p99": lat[396], "max": lat[399], "hwm": hwm()})
					stop()
				}
			case mode[0] == 'r':
				size, _ := strconv.Atoi(strings.TrimRight(mode[1:], "km"))
				if strings.HasSuffix(mode, "k") {
					size <<= 10
				} else {
					size <<= 20
				}
				type rq struct{ i, lo int }
				var q []rq
				for tries := 0; len(q) < *nr && tries < 100**nr; tries++ {
					if i := rng.Intn(len(objs)); objs[i].size > size {
						q = append(q, rq{i, rng.Intn(objs[i].size - size)})
					}
				}
				for _, a := range ao {
					start(arms[a][1], *store, ex)
					for _, x := range q {
						one(arms[a][0], mode, round, objs[x.i], x.lo, x.lo+size, buf)
					}
					for _, x := range q {
						one(arms[a][0], mode+"-again", round, objs[x.i], x.lo, x.lo+size, buf)
					}
					stop()
				}
			}
		}
	}
}
