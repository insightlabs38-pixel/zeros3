// httptrace: DF134 reuse traces against a running zeros3 server, several binaries over one store, arms interleaved.
//
//	httptrace -store DIR -bucket B -corpus DIR,DIR -arms base=BIN,new=BIN -traces hot4k,once4k,mixed,scan64k,seq4k -clients 1,8 -rounds N
//
// Every arm gets a fresh server per trace (page cache warm) and the same seeded requests; every body is compared with the
// original corpus file. Prints per arm: wall, server CPU, latency percentiles, small-request percentiles (mixed), peak RSS.
package main

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"flag"
	"fmt"
	"io"
	"math"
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

func pct(d []float64, q float64) float64 {
	if len(d) == 0 {
		return 0
	}
	sort.Float64s(d)
	return d[min(len(d)-1, int(q*float64(len(d))))]
}

type req struct{ o, off, n int }

func zipf(r *rand.Rand, n int, a float64) func() int {
	cum, t := make([]float64, n), 0.0
	for i := range cum {
		t += 1 / math.Pow(float64(i+1), a)
		cum[i] = t
	}
	return func() int { return min(n-1, sort.SearchFloat64s(cum, r.Float64()*t)) }
}

func trace(name string, objs []object) (q []req) {
	r := rand.New(rand.NewSource(int64(len(name)) * 104729))
	at := func(o, off, n int) req {
		n = min(n, objs[o].size)
		return req{o, min(off, objs[o].size-n), n}
	}
	page := func() req { o := r.Intn(len(objs)); return at(o, r.Intn(objs[o].size)&^4095, 4096) }
	pages := func(n int) (p []req) {
		for range n {
			p = append(p, page())
		}
		return
	}
	switch name {
	case "hot4k":
		p, z := pages(2000), zipf(r, 2000, 1)
		for range 12000 {
			q = append(q, p[z()])
		}
	case "shift4k":
		for range 6 {
			p, z := pages(1500), zipf(r, 1500, 1)
			for range 2000 {
				q = append(q, p[z()])
			}
		}
	case "once4k":
		q = pages(5000)
	case "seq4k":
		for range 6 {
			o := r.Intn(len(objs))
			off := r.Intn(objs[o].size) &^ 4095
			for k := range 128 {
				q = append(q, at(o, off+k*4096, 4096))
			}
		}
	case "scan64k":
		for range 40 {
			o := r.Intn(len(objs))
			off := r.Intn(objs[o].size) &^ 65535
			for k := 0; k < 48 && off+k*65536 < objs[o].size; k++ {
				q = append(q, req{o, off + k*65536, min(65536, objs[o].size-off-k*65536)})
			}
		}
	case "mixed":
		p, z, zo := pages(1500), zipf(r, 1500, 1), zipf(r, len(objs), 1)
		for range 8000 {
			switch x := r.Float64(); {
			case x < .80:
				q = append(q, p[z()])
			case x < .94:
				q = append(q, page())
			case x < .99:
				o := zo()
				q = append(q, at(o, r.Intn(objs[o].size), 256<<10))
			default:
				o := zo()
				q = append(q, req{o, 0, objs[o].size})
			}
		}
	default:
		must(fmt.Errorf("no trace %s", name))
	}
	return
}

func main() {
	store := flag.String("store", "", "")
	bucket := flag.String("bucket", "df125", "")
	corpus := flag.String("corpus", "", "")
	armsF := flag.String("arms", "", "")
	traces := flag.String("traces", "hot4k,once4k,mixed", "")
	clients := flag.String("clients", "1", "")
	rounds := flag.Int("rounds", 1, "")
	flag.Parse()
	var objs []object
	for _, c := range strings.Split(*corpus, ",") {
		dirs, _ := filepath.Glob(filepath.Join(c, "*", "*"))
		sort.Strings(dirs)
		for _, d := range dirs {
			if strings.HasSuffix(filepath.Dir(d), "/tree") {
				continue
			}
			fs, _ := filepath.Glob(filepath.Join(d, "*"))
			sort.Strings(fs)
			for e, f := range fs {
				b, err := os.ReadFile(f)
				must(err)
				k := fmt.Sprintf("rel/%s/%02d", filepath.Base(d), e)
				if *bucket == "b" { // TestDF134Build's store
					k = "rel/" + filepath.Base(d) + "/" + filepath.Base(f)
				}
				objs = append(objs, object{k, len(b), b})
			}
		}
	}
	type arm struct{ name, bin string }
	var arms []arm
	for _, a := range strings.Split(*armsF, ",") {
		n, b, _ := strings.Cut(a, "=")
		arms = append(arms, arm{n, b})
	}
	start(arms[0].bin, *store, nil) // keep the objects this store holds
	kept := objs[:0]
	buf := make([]byte, 256<<20)
	for _, o := range objs {
		if c, n, _, _, _, err := get("/"+*bucket+"/"+o.key, nil, "", buf); err == nil && c == 200 {
			if !bytes.Equal(buf[:n], o.want) {
				must(fmt.Errorf("%s is not the corpus file", o.key))
			}
			kept = append(kept, o)
		}
	}
	objs = kept
	stop()
	fmt.Printf("# %d objects\n", len(objs))
	for _, tn := range strings.Split(*traces, ",") {
		q := trace(tn, objs)
		for _, cs := range strings.Split(*clients, ",") {
			nc, _ := strconv.Atoi(cs)
			for round := range *rounds {
				for k := range arms {
					a := arms[(k+round)%len(arms)]
					start(a.bin, *store, nil)
					lat, small := make([]float64, len(q)), make([]float64, len(q))
					var next atomic.Int64
					var wg sync.WaitGroup
					c0, t0 := cpu(), time.Now()
					for range nc {
						wg.Go(func() {
							buf := make([]byte, 64<<10)
							for i := int(next.Add(1)) - 1; i < len(q); i = int(next.Add(1)) - 1 {
								r := q[i]
								if len(buf) < r.n+1 {
									buf = make([]byte, r.n+1)
								}
								c, n, _, d, _, err := get("/"+*bucket+"/"+objs[r.o].key, nil, fmt.Sprintf("bytes=%d-%d", r.off, r.off+r.n-1), buf)
								must(err)
								if c != 206 || !bytes.Equal(buf[:n], objs[r.o].want[r.off:r.off+r.n]) {
									must(fmt.Errorf("%s [%d,+%d): %d, not exact", objs[r.o].key, r.off, r.n, c))
								}
								lat[i] = float64(d) / 1e6
								if r.n > 4096 {
									small[i] = -1
								} else {
									small[i] = lat[i]
								}
							}
						})
					}
					wg.Wait()
					wall, c := time.Since(t0), cpu()-c0
					rss := hwm()
					stop()
					var sm []float64
					for _, v := range small {
						if v >= 0 {
							sm = append(sm, v)
						}
					}
					fmt.Printf("%s\tc=%d\t%s\tms=%.0f\tcpu=%.0f\tp50=%.3f\tp90=%.3f\tp99=%.3f\tsmall50=%.3f\tsmall99=%.3f\thwmMB=%.0f\n", tn, nc, a.name,
						float64(wall)/1e6, c, pct(lat, .5), pct(lat, .9), pct(lat, .99), pct(sm, .5), pct(sm, .99), float64(rss)/1e6)
				}
			}
		}
	}
}
