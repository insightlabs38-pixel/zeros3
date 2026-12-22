// wbench: DF130 write bench. Starts one server per arm and round (arms interleaved), stores prepared bodies under new
// keys through signed PUTs (or multipart uploads), and prints one JSON row per cell. Bodies and their SHA-256 are made
// before the clock starts; a sample of the objects is read back and compared at the end of every cell.
//
//	wbench -work DIR -arms base=BIN,new=BIN -rounds 3 -cells 1M:4,16M:2 [-kind rand|text|dup|FILE-DIR] [-mb 200] [-side] [-mode txn]
//	cell = SIZE:CLIENTS[:PARTSIZE]; -side adds a 4 KiB PUT client (20/s) and reports its latency; -cold skips the warm-up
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
	"math/rand/v2"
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
	bucket = "b"
	ak     = "DF130ACCESSKEY000000"
	sk     = "df130secretkey000000000000000000000000000"
)

var (
	addr string
	hc   = &http.Client{Timeout: 5 * time.Minute, Transport: &http.Transport{MaxIdleConnsPerHost: 64, DisableCompression: true, WriteBufferSize: 256 << 10}}
	cmd  *exec.Cmd
)

func must(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "wbench:", err)
		if cmd != nil {
			cmd.Process.Kill()
		}
		os.Exit(1)
	}
}
func sum(b []byte) string { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }
func mac(k []byte, s string) []byte {
	m := hmac.New(sha256.New, k)
	m.Write([]byte(s))
	return m.Sum(nil)
}

func do(method, path string, q url.Values, body []byte, bs string) (int, http.Header, []byte, error) {
	if bs == "" {
		bs = sum(body)
	}
	now := time.Now().UTC()
	date, day := now.Format("20060102T150405Z"), now.Format("20060102")
	qs := strings.ReplaceAll(q.Encode(), "+", "%20")
	canon := method + "\n" + path + "\n" + qs + "\nhost:" + addr + "\nx-amz-content-sha256:" + bs + "\nx-amz-date:" + date + "\n\nhost;x-amz-content-sha256;x-amz-date\n" + bs
	scope := day + "/us-east-1/s3/aws4_request"
	k := mac(mac(mac(mac([]byte("AWS4"+sk), day), "us-east-1"), "s3"), "aws4_request")
	sig := hex.EncodeToString(mac(k, "AWS4-HMAC-SHA256\n"+date+"\n"+scope+"\n"+sum([]byte(canon))))
	u := "http://" + addr + path
	if qs != "" {
		u += "?" + qs
	}
	r, err := http.NewRequest(method, u, bytes.NewReader(body))
	if err != nil {
		return 0, nil, nil, err
	}
	r.Header.Set("x-amz-date", date)
	r.Header.Set("x-amz-content-sha256", bs)
	r.Header.Set("Authorization", "AWS4-HMAC-SHA256 Credential="+ak+"/"+scope+", SignedHeaders=host;x-amz-content-sha256;x-amz-date, Signature="+sig)
	resp, err := hc.Do(r)
	if err != nil {
		return 0, nil, nil, err
	}
	defer resp.Body.Close()
	out, err := io.ReadAll(resp.Body)
	return resp.StatusCode, resp.Header, out, err
}

func want(code int) func(int, http.Header, []byte, error) (http.Header, []byte) {
	return func(c int, h http.Header, b []byte, err error) (http.Header, []byte) {
		if err == nil && c != code {
			err = fmt.Errorf("status %d: %.200s", c, b)
		}
		must(err)
		return h, b
	}
}

type usage struct {
	cpu          float64
	rss, hwm, wr int64
	wsys         int64
}

func use() (u usage) {
	p := fmt.Sprintf("/proc/%d/", cmd.Process.Pid)
	st, _ := os.ReadFile(p + "stat")
	f := strings.Fields(string(st[bytes.LastIndexByte(st, ')')+1:]))
	a, _ := strconv.ParseFloat(f[11], 64)
	b, _ := strconv.ParseFloat(f[12], 64)
	u.cpu = (a + b) / 100
	field := func(file, name string) int64 {
		d, _ := os.ReadFile(p + file)
		for _, l := range strings.Split(string(d), "\n") {
			if strings.HasPrefix(l, name+":") {
				v, _ := strconv.ParseInt(strings.Fields(l)[1], 10, 64)
				return v
			}
		}
		return 0
	}
	u.rss, u.hwm = field("status", "VmRSS")<<10, field("status", "VmHWM")<<10
	u.wr, u.wsys = field("io", "write_bytes"), field("io", "syscw")
	return
}

func alloc(root string) (n, files int64) {
	filepath.Walk(root, func(p string, fi os.FileInfo, err error) error {
		if err == nil {
			n += fi.Sys().(*syscall.Stat_t).Blocks * 512
			if !fi.IsDir() {
				files++
			}
		}
		return nil
	})
	return
}

func pct(d []float64, q float64) float64 {
	if len(d) == 0 {
		return 0
	}
	sort.Float64s(d)
	return d[min(len(d)-1, int(q*float64(len(d))))] * 1000
}

func size(s string) int {
	m := 1
	switch s[len(s)-1] {
	case 'K':
		m, s = 1<<10, s[:len(s)-1]
	case 'M':
		m, s = 1<<20, s[:len(s)-1]
	}
	n, err := strconv.Atoi(s)
	must(err)
	return n * m
}

var pool []byte // file kinds: concatenated corpus

// bodies returns n distinct bodies. rand: incompressible; text: words; dup: 7/8 shared with body 0; a directory: cuts of its files.
func bodies(kind string, n, sz int) [][]byte {
	r := rand.New(rand.NewPCG(uint64(sz), 7))
	fill := func(b []byte) {
		for i := 0; i+8 <= len(b); i += 8 {
			v := r.Uint64()
			for j := range 8 {
				b[i+j] = byte(v >> (8 * j))
			}
		}
	}
	out := make([][]byte, n)
	for i := range out {
		b := make([]byte, sz)
		switch kind {
		case "rand":
			fill(b)
		case "text":
			w := 0
			for w < sz {
				w += copy(b[w:], fmt.Sprintf("line %d value=%x name=%s\n", r.IntN(1e6), r.Uint32(), []string{"alpha", "beta", "gamma", "delta"}[r.IntN(4)]))
			}
		case "dup":
			if i == 0 {
				fill(b)
			} else {
				copy(b, out[0])
				at := r.IntN(sz * 7 / 8)
				fill(b[at : at+sz/8])
			}
		default:
			if pool == nil {
				filepath.Walk(kind, func(p string, fi os.FileInfo, err error) error {
					if err == nil && fi.Mode().IsRegular() {
						d, e := os.ReadFile(p)
						must(e)
						pool = append(pool, d...)
					}
					return nil
				})
			}
			at := (i * sz) % max(1, len(pool)-sz)
			copy(b, pool[at:])
		}
		out[i] = b
	}
	return out
}

func main() {
	work, arms := flag.String("work", "", ""), flag.String("arms", "", "")
	rounds, cells := flag.Int("rounds", 3, ""), flag.String("cells", "1M:4", "")
	kind, mb := flag.String("kind", "rand", ""), flag.Int("mb", 200, "MB stored per cell")
	side, sflags := flag.Bool("side", false, ""), flag.String("serve-flags", "", "")
	port, prof := flag.Int("port", 19931, ""), flag.String("profile", "", "perf output prefix")
	env, pad := flag.String("env", "", "K=V;K=V"), flag.Bool("sha", true, "sign the payload (false: UNSIGNED-PAYLOAD)")
	flag.Parse()
	addr = fmt.Sprintf("127.0.0.1:%d", *port)
	list := strings.Split(*arms, ",")
	for _, cell := range strings.Split(*cells, ",") {
		f := strings.Split(cell, ":")
		sz := size(f[0])
		c, err := strconv.Atoi(f[1])
		must(err)
		part := 0
		if len(f) > 2 {
			part = size(f[2])
		}
		n := max(2*c, *mb<<20/sz)
		bs := bodies(*kind, min(n, max(1, (512<<20)/sz)), sz)
		sums := make([]string, len(bs))
		for i := range bs {
			sums[i] = sum(bs[i])
		}
		for round := range *rounds {
			for ai := range list {
				arm := list[(ai+round)%len(list)]
				name, bin, _ := strings.Cut(arm, "=")
				store := filepath.Join(*work, "wb-"+name)
				os.RemoveAll(store)
				exec.Command("sync").Run()
				cmd = exec.Command(bin, append([]string{"serve", "-addr", addr, "-store", store, "-access-key", ak, "-secret-key", sk}, strings.Fields(*sflags)...)...)
				cmd.Env = os.Environ()
				if *env != "" {
					cmd.Env = append(cmd.Env, strings.Split(*env, ";")...)
				}
				lg, _ := os.Create(filepath.Join(*work, "wb-"+name+".log"))
				cmd.Stderr, cmd.Stdout = lg, lg
				must(cmd.Start())
				for i := 0; ; i++ {
					if s, _, _, err := do("GET", "/", nil, nil, ""); err == nil && s == 200 {
						break
					}
					if i > 1000 {
						must(fmt.Errorf("%s does not serve", bin))
					}
					time.Sleep(10 * time.Millisecond)
				}
				want(200)(do("PUT", "/"+bucket, nil, nil, ""))
				for i := range 32 { // connections, pools, format fences
					want(200)(do("PUT", fmt.Sprintf("/%s/w%d", bucket, i), nil, []byte(fmt.Sprint("warm", i)), ""))
				}
				a0, f0 := alloc(store)
				stop, sd := make(chan struct{}), []float64(nil)
				var swg sync.WaitGroup
				if *side {
					swg.Go(func() {
						for i := 0; ; i++ {
							select {
							case <-stop:
								return
							case <-time.After(50 * time.Millisecond):
							}
							b := make([]byte, 4096)
							copy(b, fmt.Sprint("side", i))
							t := time.Now()
							want(200)(do("PUT", fmt.Sprintf("/%s/side/%d", bucket, i), nil, b, ""))
							sd = append(sd, time.Since(t).Seconds())
						}
					})
				}
				var next atomic.Int64
				lat := make([]float64, n)
				if *prof != "" {
					pc := exec.Command("perf", "record", "-q", "-g", "-o", *prof+"-"+name+"-"+strings.ReplaceAll(cell, ":", "_"), "-p", fmt.Sprint(cmd.Process.Pid))
					must(pc.Start())
					time.Sleep(300 * time.Millisecond)
					defer pc.Wait()
				}
				u, t0 := use(), time.Now()
				var wg sync.WaitGroup
				for range c {
					wg.Go(func() {
						for {
							i := int(next.Add(1)) - 1
							if i >= n {
								return
							}
							b, s := bs[i%len(bs)], sums[i%len(bs)]
							if !*pad {
								s = "UNSIGNED-PAYLOAD"
							}
							key := fmt.Sprintf("/%s/o%06d", bucket, i)
							t := time.Now()
							if part == 0 {
								want(200)(do("PUT", key, nil, b, s))
							} else {
								_, x := want(200)(do("POST", key, url.Values{"uploads": {""}}, nil, ""))
								id := string(x)
								id = id[strings.Index(id, "<UploadId>")+10:]
								id = id[:strings.Index(id, "<")]
								var doc strings.Builder
								doc.WriteString("<CompleteMultipartUpload>")
								for p := 0; p*part < len(b); p++ {
									pb := b[p*part : min(len(b), (p+1)*part)]
									h, _ := want(200)(do("PUT", key, url.Values{"partNumber": {fmt.Sprint(p + 1)}, "uploadId": {id}}, pb, "UNSIGNED-PAYLOAD"))
									fmt.Fprintf(&doc, "<Part><PartNumber>%d</PartNumber><ETag>%s</ETag></Part>", p+1, h.Get("Etag"))
								}
								doc.WriteString("</CompleteMultipartUpload>")
								want(200)(do("POST", key, url.Values{"uploadId": {id}}, []byte(doc.String()), ""))
							}
							lat[i] = time.Since(t).Seconds()
						}
					})
				}
				wg.Wait()
				el, v := time.Since(t0).Seconds(), use()
				close(stop)
				swg.Wait()
				for i := 0; i < n; i += max(1, n/16) {
					_, _, got, err := do("GET", fmt.Sprintf("/%s/o%06d", bucket, i), nil, nil, "")
					must(err)
					if !bytes.Equal(got, bs[i%len(bs)]) {
						must(fmt.Errorf("%s: object %d differs", name, i))
					}
				}
				a1, f1 := alloc(store)
				mbs := float64(n) * float64(sz) / 1e6
				row := map[string]any{"arm": name, "cell": cell, "kind": filepath.Base(*kind), "round": round, "n": n, "mb_s": r1(mbs / el), "p50": r1(pct(lat, .5)), "p99": r1(pct(lat, .99)),
					"cpu_ms_mb": r3((v.cpu - u.cpu) * 1000 / mbs), "wr_amp": r3(float64(v.wr-u.wr) / 1e6 / mbs), "hwm_mb": v.hwm / 1e6, "alloc": r3(float64(a1-a0) / 1e6 / mbs), "files": f1 - f0}
				if *side {
					row["side_p50"], row["side_p99"], row["side_n"] = r1(pct(sd, .5)), r1(pct(sd, .99)), len(sd)
				}
				j, _ := json.Marshal(row)
				fmt.Println(string(j))
				cmd.Process.Signal(syscall.SIGTERM)
				cmd.Wait()
				os.RemoveAll(store)
			}
		}
	}
}

func r1(x float64) float64 { return float64(int(x*10+.5)) / 10 }
func r3(x float64) float64 { return float64(int(x*1000+.5)) / 1000 }
