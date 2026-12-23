// volclient is a client of the online volume API written from docs/ZEROS3_PROTOCOL.md: it shares no code with the
// engine and signs its own requests. It only talks to servers that it starts itself, on loopback.
//
//	volclient oracle -bin zeros3 -dir EMPTYDIR -rounds N   random edits, SIGKILL, replay, byte comparison
//	volclient bench  -bin zeros3 -dir EMPTYDIR             the cost map, JSON lines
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
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

const access, secret, region = "volclient", "volclient-secret", "us-east-1"

func mac(k []byte, s string) []byte {
	h := hmac.New(sha256.New, k)
	h.Write([]byte(s))
	return h.Sum(nil)
}
func hexsum(b []byte) string { s := sha256.Sum256(b); return hex.EncodeToString(s[:]) }

type server struct {
	cmd  *exec.Cmd
	base string
	hc   *http.Client
	up   time.Duration // from exec to listening
}

func start(bin, dir string, args ...string) *server {
	t0 := time.Now()
	c := exec.Command(bin, append([]string{"serve", "-store", dir, "-addr", "127.0.0.1:0", "-access-key", access, "-secret-key", secret, "-region", region}, args...)...)
	p, err := c.StderrPipe()
	check(err)
	check(c.Start())
	s := &server{cmd: c, hc: &http.Client{Transport: &http.Transport{MaxIdleConnsPerHost: 256}}}
	for sc := bufio.NewScanner(p); sc.Scan(); {
		if _, rest, ok := strings.Cut(sc.Text(), "listening on "); ok {
			s.base = "http://" + strings.Fields(rest)[0]
			break
		}
	}
	s.up = time.Since(t0)
	if s.base == "" {
		log.Fatal("the server did not start")
	}
	go io.Copy(io.Discard, p)
	return s
}

func (s *server) kill() { s.cmd.Process.Signal(syscall.SIGKILL); s.cmd.Wait() }
func (s *server) stop() time.Duration {
	t0 := time.Now()
	s.cmd.Process.Signal(syscall.SIGTERM)
	check(s.cmd.Wait())
	return time.Since(t0)
}

func (s *server) do(method, path string, q url.Values, body []byte) (int, []byte, error) {
	query := q.Encode()
	u := s.base + path
	if query != "" {
		u += "?" + query
	}
	req, err := http.NewRequest(method, u, bytes.NewReader(body))
	if err != nil {
		return 0, nil, err
	}
	now := time.Now().UTC()
	date, day, sum := now.Format("20060102T150405Z"), now.Format("20060102"), hexsum(body)
	req.Header.Set("X-Amz-Date", date)
	req.Header.Set("X-Amz-Content-Sha256", sum)
	signed := "host;x-amz-content-sha256;x-amz-date"
	canon := method + "\n" + path + "\n" + query + "\nhost:" + req.URL.Host + "\nx-amz-content-sha256:" + sum + "\nx-amz-date:" + date + "\n\n" + signed + "\n" + sum
	scope := day + "/" + region + "/s3/aws4_request"
	k := mac(mac(mac(mac([]byte("AWS4"+secret), day), region), "s3"), "aws4_request")
	sig := hex.EncodeToString(mac(k, "AWS4-HMAC-SHA256\n"+date+"\n"+scope+"\n"+hexsum([]byte(canon))))
	req.Header.Set("Authorization", "AWS4-HMAC-SHA256 Credential="+access+"/"+scope+", SignedHeaders="+signed+", Signature="+sig)
	resp, err := s.hc.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	return resp.StatusCode, b, err
}

type reply struct {
	Volume, Handle, Session string
	LastSession             string `json:"last_session"`
	LastSequence            uint64 `json:"last_sequence"`
	Generation, Sequence    uint64
	Durable                 uint64 `json:"durable_sequence"`
	Size                    int64
	Stats                   map[string]int64
}

func (s *server) vol(method, op string, body any, kv ...any) (r reply, err error) {
	q := url.Values{}
	for i := 0; i < len(kv); i += 2 {
		q.Set(kv[i].(string), fmt.Sprint(kv[i+1]))
	}
	b, raw := body.([]byte)
	if !raw && body != nil {
		b, _ = json.Marshal(body)
	}
	st, out, err := s.do(method, "/_zeros3/v1/volume/"+op, q, b)
	if err == nil && st != 200 {
		err = fmt.Errorf("%s: %d %.200s", op, st, out)
	}
	if err == nil {
		err = json.Unmarshal(out, &r)
	}
	return r, err
}

func (s *server) read(key, val string, off, n int64) ([]byte, error) {
	st, b, err := s.do("GET", "/_zeros3/v1/volume/read", url.Values{key: {val}, "offset": {fmt.Sprint(off)}, "length": {fmt.Sprint(n)}}, nil)
	if err == nil && (st != 200 || int64(len(b)) != n) {
		err = fmt.Errorf("read: %d %.200s", st, b)
	}
	return b, err
}

func (s *server) all(key, val string, size int64) []byte {
	var out []byte
	for off := int64(0); off < size; off += 4 << 20 {
		b, err := s.read(key, val, off, min(4<<20, size-off))
		check(err)
		out = append(out, b...)
	}
	return out
}

func check(err error) {
	if err != nil {
		log.Output(2, err.Error())
		os.Exit(1)
	}
}

func must(r reply, err error) reply { check(err); return r }

// ---- oracle -----------------------------------------------------------------------

type edit struct {
	op     string
	off, n int64
	data   []byte
}

func (e edit) model(m []byte) []byte {
	switch e.op {
	case "write":
		copy(m[e.off:], e.data)
	case "resize":
		if e.n <= int64(len(m)) {
			return m[:e.n:e.n]
		}
		return append(m, make([]byte, e.n-int64(len(m)))...)
	default:
		clear(m[e.off : e.off+e.n])
	}
	return m
}

func (e edit) send(s *server, h string) (reply, error) {
	switch e.op {
	case "write":
		return s.vol("PUT", "write", e.data, "handle", h, "offset", e.off)
	case "resize":
		return s.vol("POST", "resize", nil, "handle", h, "size", e.n)
	}
	return s.vol("POST", e.op, nil, "handle", h, "offset", e.off, "length", e.n)
}

// oracle keeps the volume's bytes itself. It numbers its edits as the server does, keeps those that no flush has
// acknowledged, and after a kill sends again exactly those that the server says it lacks.
func oracle(bin, dir string, rounds int, seed uint64) {
	rng := rand.New(rand.NewPCG(seed, 1))
	size := int64(24<<20 + 777)
	srv := start(bin, dir, "-maintenance", "all", "-maintenance-interval", "150ms")
	vol := must(srv.vol("POST", "create", map[string]any{"size": size})).Volume
	cur := make([]byte, size)
	type pub struct {
		gen uint64
		sum string
		n   int64
	}
	var pubs []pub
	var pending []edit // edits durable+1, ...
	durable, seq, edits, replayed, kills, lostReplies := uint64(0), uint64(0), 0, 0, 0, 0
	h := must(srv.vol("POST", "open", map[string]any{"volume": vol, "mode": "write"}))
	settle := func(d uint64) {
		if d < durable || d > seq {
			log.Fatalf("durable %d outside %d..%d", d, durable, seq)
		}
		pending, durable = pending[d-durable:], d
	}
	reopen := func() {
		srv.kill()
		kills++
		srv = start(bin, dir, "-maintenance", "all", "-maintenance-interval", "150ms")
		n := must(srv.vol("POST", "open", map[string]any{"volume": vol, "mode": "write"}))
		// The last durable edits are this client's when its session made them, or when they are what its own open
		// had found, so that none of its edits got there.
		if n.LastSession != h.Session && (n.LastSession != h.LastSession || n.LastSequence != h.LastSequence || n.Generation != h.Generation) {
			log.Fatalf("kill %d: the last edits are %d of session %s, not of %s", kills, n.LastSequence, n.LastSession, h.Session)
		}
		settle(n.LastSequence)
		for _, e := range pending { // what the server lacks, in order
			must(e.send(srv, n.Handle))
			replayed++
		}
		h = n
		if got := srv.all("handle", h.Handle, int64(len(cur))); !bytes.Equal(got, cur) {
			log.Fatalf("kill %d: the volume differs after the replay", kills)
		}
	}
	for r := range rounds {
		var killAt time.Time
		if rng.IntN(3) > 0 {
			killAt = time.Now().Add(time.Duration(rng.IntN(400)) * time.Millisecond)
			p := srv.cmd.Process
			time.AfterFunc(time.Until(killAt), func() { p.Signal(syscall.SIGKILL) })
		}
		for i := 0; i < 400 || !killAt.IsZero(); i++ {
			sz := int64(len(cur))
			e := edit{op: "write", off: rng.Int64N(sz)}
			e.n = min(sz-e.off, []int64{512, 4096, 1 + rng.Int64N(20000), 1 << 20}[min(rng.IntN(40), 3)])
			switch k := rng.IntN(100); {
			case k < 4:
				e = edit{op: "resize", n: 16<<20 + rng.Int64N(16<<20)}
				if e.n == sz {
					continue
				}
			case k < 10:
				e.op, e.n = "zero", min(sz-e.off, 1+rng.Int64N(1<<20))
			case k < 16:
				e.op, e.n = "discard", min(sz-e.off, 1+rng.Int64N(1<<20))
			default:
				e.data = make([]byte, e.n)
				for j := range e.data {
					e.data[j] = byte(rng.Uint32())
				}
			}
			cur = e.model(cur)
			pending, seq, edits = append(pending, e), seq+1, edits+1
			res, err := e.send(srv, h.Handle)
			if err != nil {
				if killAt.IsZero() {
					log.Fatal(err)
				}
				lostReplies++
				break
			}
			if res.Sequence != seq {
				log.Fatalf("edit %d got sequence %d", seq, res.Sequence)
			}
			switch rng.IntN(30) {
			case 0, 1, 2:
				res, err = srv.vol("POST", "flush", nil, "handle", h.Handle)
				if err == nil {
					settle(res.Durable)
				}
			case 3:
				res, err = srv.vol("POST", "publish", nil, "handle", h.Handle)
				if err == nil {
					settle(res.Sequence)
					pubs = append(pubs, pub{res.Generation, hexsum(cur), int64(len(cur))})
				}
			case 4:
				off := rng.Int64N(int64(len(cur)))
				n := min(int64(len(cur))-off, 1+rng.Int64N(300000))
				var b []byte
				if b, err = srv.read("handle", h.Handle, off, n); err == nil && !bytes.Equal(b, cur[off:off+n]) {
					log.Fatal("a read differs")
				}
			}
			if err != nil {
				if killAt.IsZero() {
					log.Fatal(err)
				}
				break
			}
		}
		if !killAt.IsZero() {
			time.Sleep(time.Until(killAt) + 10*time.Millisecond)
			reopen()
		}
		if len(pubs) > 0 && r%5 == 4 {
			p := pubs[rng.IntN(len(pubs))]
			b, err := srv.read("volume", vol, 0, 1)
			_ = b
			check(err)
			rh := must(srv.vol("POST", "open", map[string]any{"volume": vol, "mode": "read", "generation": p.gen}))
			if hexsum(srv.all("handle", rh.Handle, p.n)) != p.sum {
				log.Fatalf("publication %d changed", p.gen)
			}
			must(srv.vol("POST", "close", nil, "handle", rh.Handle))
		}
	}
	fin := must(srv.vol("POST", "close", nil, "handle", h.Handle))
	pubs = append(pubs, pub{fin.Generation, hexsum(cur), int64(len(cur))})
	srv.stop()
	for _, p := range pubs { // the offline reader of the same build
		out, err := exec.Command(bin, "volume", "digest", "-store", dir, "-gen", fmt.Sprint(p.gen), vol).Output()
		check(err)
		if !strings.Contains(string(out), p.sum) {
			log.Fatalf("publication %d: the offline digest differs", p.gen)
		}
	}
	out, err := exec.Command(bin, "verify", "-deep", "-store", dir).CombinedOutput()
	if err != nil {
		log.Fatalf("verify: %v\n%s", err, out)
	}
	fmt.Printf("oracle ok: seed %d, %d edits, %d kills, %d replies lost, %d edits sent again, %d publications exact\n", seed, edits, kills, lostReplies, replayed, len(pubs))
}

// ---- bench ------------------------------------------------------------------------

func pctl(d []time.Duration, p float64) float64 {
	slices.Sort(d)
	return float64(d[min(len(d)-1, int(float64(len(d))*p))].Microseconds())
}

type usage struct{ cpu, write float64 }

func (s *server) usage() (u usage) {
	pid := fmt.Sprint(s.cmd.Process.Pid)
	b, _ := os.ReadFile("/proc/" + pid + "/stat")
	f := strings.Fields(string(b[bytes.LastIndexByte(b, ')')+2:]))
	a, _ := strconv.ParseFloat(f[11], 64)
	c, _ := strconv.ParseFloat(f[12], 64)
	u.cpu = (a + c) / 100
	b, _ = os.ReadFile("/sys/block/vda/stat") // /proc/PID/io counts whole large folios for a small overwrite
	u.write, _ = strconv.ParseFloat(strings.Fields(string(b))[6], 64)
	u.write *= 512
	return u
}

func (s *server) rss() (now, peak int) {
	b, _ := os.ReadFile(fmt.Sprintf("/proc/%d/status", s.cmd.Process.Pid))
	for l := range strings.Lines(string(b)) {
		fmt.Sscanf(l, "VmRSS: %d", &now)
		fmt.Sscanf(l, "VmHWM: %d", &peak)
	}
	return now >> 10, peak >> 10
}

func allocated(dir string) (n int64) {
	filepath.Walk(dir, func(_ string, fi os.FileInfo, err error) error {
		if err == nil {
			n += fi.Sys().(*syscall.Stat_t).Blocks * 512
		}
		return nil
	})
	return n
}

// load runs fn from conc callers for d and prints latency, rate and the server's CPU and writes per call.
func load(srv *server, name string, conc int, d time.Duration, bytesPer int64, fn func(rng *rand.Rand, w int) error) {
	var mu sync.Mutex
	var all []time.Duration
	var wg sync.WaitGroup
	u0, t0 := srv.usage(), time.Now()
	for w := range conc {
		wg.Add(1)
		go func() {
			defer wg.Done()
			rng := rand.New(rand.NewPCG(uint64(w), uint64(len(name))))
			var ds []time.Duration
			for time.Since(t0) < d {
				t := time.Now()
				check(fn(rng, w))
				ds = append(ds, time.Since(t))
			}
			mu.Lock()
			all = append(all, ds...)
			mu.Unlock()
		}()
	}
	wg.Wait()
	el, u1 := time.Since(t0).Seconds(), srv.usage()
	n := float64(len(all))
	emit(map[string]any{"case": name, "callers": conc, "ops_s": round(n / el), "mb_s": round(n * float64(bytesPer) / el / 1e6), "p50_us": pctl(all, .5), "p95_us": pctl(all, .95),
		"p99_us": pctl(all, .99), "cpu_us_op": round((u1.cpu - u0.cpu) / n * 1e6), "device_bytes_op": round((u1.write - u0.write) / n)})
}

func round(x float64) float64 { return float64(int64(x*10+.5)) / 10 }
func emit(m map[string]any)   { b, _ := json.Marshal(m); fmt.Println(string(b)) }

func bench(bin, dir string, secs float64) {
	d := time.Duration(secs * float64(time.Second))
	const size = 256 << 20
	srv := start(bin, dir)
	noise := make([]byte, 16<<20)
	rng := rand.New(rand.NewPCG(5, 5))
	for i := range noise {
		noise[i] = byte(rng.Uint32())
	}
	pick := func(rng *rand.Rand, n int) []byte { o := rng.IntN(len(noise) - n); return noise[o : o+n] }
	vol := must(srv.vol("POST", "create", map[string]any{"size": size})).Volume
	h := must(srv.vol("POST", "open", map[string]any{"volume": vol, "mode": "write"})).Handle
	write := func(off int64, b []byte, flush int) error {
		_, err := srv.vol("PUT", "write", b, "handle", h, "offset", off, "flush", flush)
		return err
	}
	st, _, err := srv.do("PUT", "/objs", nil, nil)
	if err != nil || st != 200 {
		log.Fatal(st, err)
	}
	var at atomic.Int64
	t0 := time.Now()
	load(srv, "seq write 1 MiB", 1, d, 1<<20, func(r *rand.Rand, _ int) error { return write(at.Add(1<<20)%size, pick(r, 1<<20), 0) })
	load(srv, "seq write 1 MiB", 4, d, 1<<20, func(r *rand.Rand, _ int) error { return write(at.Add(1<<20)%size, pick(r, 1<<20), 0) })
	for off := int64(0); off < size; off += 4 << 20 { // fill, so that reads find data
		check(write(off, pick(rng, 4<<20), 0))
	}
	p := must(srv.vol("POST", "publish", nil, "handle", h))
	emit(map[string]any{"case": "fill 256 MiB and publish", "wall_ms": time.Since(t0).Milliseconds(), "generation": p.Generation})
	blk := func(r *rand.Rand) int64 { return r.Int64N(size>>12) << 12 }
	for _, c := range []int{1, 16} {
		load(srv, "rand write 4 KiB", c, d, 4096, func(r *rand.Rand, _ int) error { return write(blk(r), pick(r, 4096), 0) })
		load(srv, "rand write 4 KiB, each flushed", c, d, 4096, func(r *rand.Rand, _ int) error { return write(blk(r), pick(r, 4096), 1) })
		load(srv, "rand write 512 B", c, d, 512, func(r *rand.Rand, _ int) error { return write(r.Int64N(size>>9)<<9, pick(r, 512), 0) })
	}
	for _, k := range []int{1, 16, 256, 2048} { // dirty blocks per barrier
		var ds []time.Duration
		u0 := srv.usage()
		for t := time.Now(); time.Since(t) < d; {
			for i := 0; i < k; i += 64 { // scattered runs of up to 256 KiB
				check(write(blk(rng)%(size-(1<<20)), pick(rng, 4096*min(64, k-i)), 0))
			}
			t := time.Now()
			must(srv.vol("POST", "flush", nil, "handle", h))
			ds = append(ds, time.Since(t))
		}
		u1 := srv.usage()
		emit(map[string]any{"case": "barrier", "dirty_kib": 4 * k, "p50_us": pctl(ds, .5), "p95_us": pctl(ds, .95), "device_bytes_per_dirty_byte": round((u1.write - u0.write) / float64(len(ds)*k*4096))})
	}
	gen := must(srv.vol("POST", "publish", nil, "handle", h)).Generation
	rh := must(srv.vol("POST", "open", map[string]any{"volume": vol, "mode": "read", "generation": gen})).Handle
	rd := func(key, val string, n int64) func(r *rand.Rand, _ int) error {
		return func(r *rand.Rand, _ int) error { _, err := srv.read(key, val, blk(r)%(size-n), n); return err }
	}
	for _, c := range []int{1, 16} {
		load(srv, "rand read 4 KiB, writer's handle", c, d, 4096, rd("handle", h, 4096))
		load(srv, "rand read 4 KiB, reader's handle", c, d, 4096, rd("handle", rh, 4096))
	}
	load(srv, "rand read 4 KiB, no handle", 1, d, 4096, rd("volume", vol, 4096))
	var ra atomic.Int64
	for _, c := range []int{1, 4} {
		load(srv, "seq read 1 MiB", c, d, 1<<20, func(*rand.Rand, int) error { _, err := srv.read("handle", rh, ra.Add(1<<20)%size, 1<<20); return err })
	}

	// The object service alone, then beside a volume client that writes 4 KiB blocks and flushes every 16.
	obj := func(r *rand.Rand, w int) error {
		k := fmt.Sprintf("/objs/k%d-%d", w, r.IntN(500))
		m, b := "PUT", pick(r, 32<<10)
		if r.IntN(2) == 0 {
			m, b = "GET", nil
		}
		st, _, err := srv.do(m, k, nil, b)
		if err == nil && st != 200 && st != 404 {
			err = fmt.Errorf("%s %s: %d", m, k, st)
		}
		return err
	}
	for range 2 {
		load(srv, "objects 32 KiB PUT/GET alone", 8, d, 32<<10, obj)
		stop, done := make(chan bool), make(chan bool)
		var ds []time.Duration
		go func() {
			r := rand.New(rand.NewPCG(9, 9))
			for i := 1; ; i++ {
				select {
				case <-stop:
					close(done)
					return
				default:
				}
				t := time.Now()
				f := 0
				if i%16 == 0 {
					f = 1
				}
				check(write(blk(r), pick(r, 4096), f))
				ds = append(ds, time.Since(t))
			}
		}()
		load(srv, "objects 32 KiB PUT/GET beside a volume writer", 8, d, 32<<10, obj)
		stop <- true
		<-done
		emit(map[string]any{"case": "that volume writer", "ops_s": round(float64(len(ds)) / secs), "p50_us": pctl(ds, .5), "p99_us": pctl(ds, .99)})
	}
	now, peak := srv.rss()
	emit(map[string]any{"case": "server memory", "rss_mib": now, "peak_mib": peak})
	stat, _ := srv.vol("GET", "status", nil, "handle", h)
	emit(map[string]any{"case": "session totals", "stats": stat.Stats})

	// Restart with a long log.
	hot := blk(rng) % (size - (8 << 20))
	for range 12 { // 48 MiB of log over 1000 blocks
		for i := int64(0); i < 1000; i += 250 {
			check(write(hot+i<<12, pick(rng, 1000<<10), 1))
		}
	}
	check(write(0, []byte("last flushed"), 1))
	logs, _ := filepath.Glob(filepath.Join(dir, "volumes", vol, "*.zvl"))
	logBytes := int64(0)
	for _, l := range logs {
		fi, _ := os.Stat(l)
		logBytes += fi.Size()
	}
	srv.kill()
	srv = start(bin, dir)
	t0 = time.Now()
	o := must(srv.vol("POST", "open", map[string]any{"volume": vol, "mode": "write"}))
	emit(map[string]any{"case": "restart after SIGKILL", "listen_ms": srv.up.Milliseconds(), "log_mib": logBytes >> 20, "open_ms": time.Since(t0).Milliseconds()})
	h = o.Handle
	if b, err := srv.read("handle", h, 0, 12); err != nil || string(b) != "last flushed" {
		log.Fatal("the flushed bytes are gone")
	}
	// An exact export through the reader, checked against the engine's own digest.
	fin := must(srv.vol("POST", "publish", nil, "handle", h))
	t0 = time.Now()
	sum := sha256.New()
	for off := int64(0); off < size; off += 4 << 20 {
		b, err := srv.read("volume", vol, off, 4<<20)
		check(err)
		sum.Write(b)
	}
	emit(map[string]any{"case": "export 256 MiB through 4 MiB reads", "wall_ms": time.Since(t0).Milliseconds()})
	must(srv.vol("POST", "retain", map[string]any{"volume": vol, "keep": 1}))
	emit(map[string]any{"case": "clean stop", "wall_ms": srv.stop().Milliseconds()})
	out, err := exec.Command(bin, "volume", "digest", "-store", dir, "-gen", fmt.Sprint(fin.Generation), vol).Output()
	check(err)
	emit(map[string]any{"case": "export equals the offline digest", "ok": strings.Contains(string(out), hex.EncodeToString(sum.Sum(nil)))})
	b0 := allocated(dir)
	t0 = time.Now()
	for _, a := range [][]string{{"gc", "-apply"}, {"repack", "-apply"}} {
		if out, err := exec.Command(bin, append(a, "-store", dir)...).CombinedOutput(); err != nil {
			log.Fatalf("%v: %v %s", a, err, out)
		}
	}
	emit(map[string]any{"case": "reclaim", "before_mib": b0 >> 20, "after_mib": allocated(dir) >> 20, "wall_ms": time.Since(t0).Milliseconds()})
}

func main() {
	log.SetFlags(log.Lshortfile)
	f := flag.NewFlagSet("", flag.ExitOnError)
	bin, dir := f.String("bin", "", ""), f.String("dir", "", "")
	rounds, seed, secs := f.Int("rounds", 20, ""), f.Uint64("seed", 1, ""), f.Float64("secs", 3, "")
	f.Parse(os.Args[2:])
	check(os.MkdirAll(*dir, 0o755))
	switch os.Args[1] {
	case "seq": // sequential writes and memory alone, to compare two builds in turns
		srv := start(*bin, *dir)
		vol := must(srv.vol("POST", "create", map[string]any{"size": 1 << 30})).Volume
		h := must(srv.vol("POST", "open", map[string]any{"volume": vol, "mode": "write"})).Handle
		b, r0 := make([]byte, 1<<20), rand.New(rand.NewPCG(*seed, 1))
		for i := range b {
			b[i] = byte(r0.Uint32())
		}
		var at atomic.Int64
		put := func(r *rand.Rand, w int, off int64, n int) error {
			x := bytes.Clone(b[:n])
			for i := 0; i < n; i += 4096 {
				copy(x[i:], fmt.Sprintf("%x", r.Uint64()))
			}
			_, err := srv.vol("PUT", "write", x, "handle", h, "offset", off)
			return err
		}
		d := time.Duration(*secs * float64(time.Second))
		load(srv, "seq write 1 MiB", 4, d, 1<<20, func(r *rand.Rand, w int) error { return put(r, w, at.Add(1<<20)%(1<<30), 1<<20) })
		load(srv, "rand write 4 KiB", 16, d, 4096, func(r *rand.Rand, w int) error { return put(r, w, r.Int64N(1<<18)<<12, 4096) })
		now, peak := srv.rss()
		emit(map[string]any{"case": "server memory", "rss_mib": now, "peak_mib": peak})
		srv.stop()
	case "oracle":
		oracle(*bin, *dir, *rounds, *seed)
	case "bench":
		bench(*bin, *dir, *secs)
	}
}
