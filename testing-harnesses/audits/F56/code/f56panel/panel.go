// panel.go: copied from F54 code/s3panel (DF125 same-host S3 panel), unchanged but main renamed s3main; f56 adds push.go.
// s3panel: DF125 same-host S3 panel (F54 copy: the import lane also reads every object back after the quiet period,
// from a fresh server process: whole objects twice, then 4 KiB and 1 MiB ranges, each checked by SHA-256 or bytes). One contract for every server: the store must hold exactly the current
// objects; every read is checked by SHA-256 against the client's own record. Standard library only.
//
//	s3panel -lane life|serve -sys zeros3|rustfs|versitygw -bin PATH -arm LABEL -work DIR -out FILE [-corpus DIR,DIR]
//	        [-online] [-serve-flags "..."] [-epochs 12] [-keep 3] [-fg]
//
// life: epochs 0..7 store release e of every family under its own key (rel/<family>/<e>), replace the changed files
// of every tree (tree/<family>/<path>), and churn small/ (256 x 4 KiB) and rand/ (16 x 1 MiB). Later epochs churn
// only and delete all but the newest -keep releases. serve: closed-loop operation mix on a fixed store.
package main

import (
	"archive/zip"
	"bytes"
	"crypto/hmac"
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

var (
	addr      = envOr("F56_ADDR", "127.0.0.1:19856")
	bucket    = "df125"
	accessKey = envOr("F56_AK", "DF125ACCESSKEY000000")
	secretKey = envOr("F56_SK", "df125secretkey000000000000000000000000000")
)

var extraHeaders map[string]string

func envOr(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}

func hx(b []byte) string  { return hex.EncodeToString(b) }
func sum(b []byte) string { h := sha256.Sum256(b); return hx(h[:]) }
func mac(k []byte, s string) []byte {
	m := hmac.New(sha256.New, k)
	m.Write([]byte(s))
	return m.Sum(nil)
}
func must(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "s3panel:", err)
		if srv != nil && srv.cmd != nil {
			srv.cmd.Process.Kill()
		}
		os.Exit(1)
	}
}

var hc = &http.Client{Timeout: 15 * time.Minute, Transport: &http.Transport{MaxIdleConnsPerHost: 64, DisableCompression: true}}

func escPath(p string) string {
	var b strings.Builder
	for i := 0; i < len(p); i++ {
		c := p[i]
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || strings.IndexByte("-_.~/", c) >= 0 {
			b.WriteByte(c)
		} else {
			fmt.Fprintf(&b, "%%%02X", c)
		}
	}
	return b.String()
}

func do(method, path string, q url.Values, body []byte, bodySum, rng string) (int, []byte, error) {
	if bodySum == "" {
		bodySum = sum(body)
	}
	now := time.Now().UTC()
	date, day := now.Format("20060102T150405Z"), now.Format("20060102")
	ep := escPath(path)
	qs := strings.ReplaceAll(q.Encode(), "+", "%20")
	canon := method + "\n" + ep + "\n" + qs + "\nhost:" + addr + "\nx-amz-content-sha256:" + bodySum + "\nx-amz-date:" + date + "\n\nhost;x-amz-content-sha256;x-amz-date\n" + bodySum
	scope := day + "/us-east-1/s3/aws4_request"
	k := mac(mac(mac(mac([]byte("AWS4"+secretKey), day), "us-east-1"), "s3"), "aws4_request")
	sig := hx(mac(k, "AWS4-HMAC-SHA256\n"+date+"\n"+scope+"\n"+sum([]byte(canon))))
	u := "http://" + addr + ep
	if qs != "" {
		u += "?" + qs
	}
	r, err := http.NewRequest(method, u, bytes.NewReader(body))
	if err != nil {
		return 0, nil, err
	}
	r.Header.Set("x-amz-date", date)
	r.Header.Set("x-amz-content-sha256", bodySum)
	r.Header.Set("Authorization", "AWS4-HMAC-SHA256 Credential="+accessKey+"/"+scope+", SignedHeaders=host;x-amz-content-sha256;x-amz-date, Signature="+sig)
	if rng != "" {
		r.Header.Set("Range", rng)
	}
	for k, v := range extraHeaders { // f56: Accept-Encoding for index requests
		r.Header.Set(k, v)
	}
	resp, err := hc.Do(r)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	var out []byte
	if resp.ContentLength > 0 && method != "HEAD" {
		out = make([]byte, resp.ContentLength)
		_, err = io.ReadFull(resp.Body, out)
	} else {
		out, err = io.ReadAll(resp.Body)
	}
	return resp.StatusCode, out, err
}

type obj struct {
	sum  string
	size int
}

// dirRoot (-sys dir) receives the objects as files; dirHook runs after each epoch.
var dirRoot, dirHook string

func del(key string) error {
	if dirRoot != "" {
		return os.Remove(filepath.Join(dirRoot, key))
	}
	c, b, err := do("DELETE", "/"+bucket+"/"+key, nil, nil, "", "")
	if err == nil && c != 204 && c != 200 {
		err = fmt.Errorf("DELETE %d %s", c, b)
	}
	return err
}

func put(key string, b []byte) (obj, error) {
	s := sum(b)
	if dirRoot != "" {
		p := filepath.Join(dirRoot, key)
		os.MkdirAll(filepath.Dir(p), 0o755)
		return obj{s, len(b)}, os.WriteFile(p, b, 0o644)
	}
	c, out, err := do("PUT", "/"+bucket+"/"+key, nil, b, s, "")
	if err == nil && c != 200 {
		err = fmt.Errorf("PUT %s: %d %.200s", key, c, out)
	}
	return obj{s, len(b)}, err
}

// ---- server process

type server struct {
	sys, bin, store string
	flags           []string
	cmd             *exec.Cmd
	log             *os.File
	listen          float64
}

var srv *server

func (s *server) start() {
	args := []string{}
	env := os.Environ()
	switch s.sys {
	case "zeros3":
		args = append([]string{"serve", "-addr", addr, "-store", s.store, "-access-key", accessKey, "-secret-key", secretKey}, s.flags...)
	case "rustfs":
		env = append(env, "RUSTFS_ACCESS_KEY="+accessKey, "RUSTFS_SECRET_KEY="+secretKey, "RUSTFS_CONSOLE_ENABLE=false", "RUSTFS_OBS_LOGGER_LEVEL=error")
		args = append([]string{"--address", addr}, append(s.flags, s.store)...)
	case "versitygw":
		args = append([]string{"--access", accessKey, "--secret", secretKey, "--port", addr, "--quiet", "posix", "--fsync"}, append(s.flags, s.store)...)
	}
	t := time.Now()
	s.cmd = exec.Command(s.bin, args...)
	s.cmd.Env, s.cmd.Stdout, s.cmd.Stderr = env, s.log, s.log
	must(s.cmd.Start())
	for i := 0; ; i++ {
		c, _, err := do("GET", "/", nil, nil, "", "")
		if err == nil && c == 200 {
			break
		}
		if i > 3000 {
			must(fmt.Errorf("%s did not serve: %d %v", s.sys, c, err))
		}
		time.Sleep(10 * time.Millisecond)
	}
	s.listen = time.Since(t).Seconds()
}

func (s *server) stop() {
	s.cmd.Process.Signal(syscall.SIGTERM)
	ch := make(chan struct{})
	go func() { s.cmd.Wait(); close(ch) }()
	select {
	case <-ch:
	case <-time.After(2 * time.Minute):
		s.cmd.Process.Kill()
		<-ch
	}
	s.cmd = nil
}

type usage struct {
	cpu            float64
	rss, hwm       int64
	wr, rd, rc, wc int64
}

func (s *server) usage() (u usage) {
	if s.cmd == nil {
		return
	}
	p := fmt.Sprintf("/proc/%d/", s.cmd.Process.Pid)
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
	u.wr, u.rd, u.rc, u.wc = field("io", "write_bytes"), field("io", "read_bytes"), field("io", "rchar"), field("io", "wchar")
	return
}

func dropCaches() {
	exec.Command("sync").Run()
	os.WriteFile("/proc/sys/vm/drop_caches", []byte("3"), 0o644)
}

// allocated bytes (512-byte blocks) by first path component, directories included, each inode once.
func allocBy(root string) map[string]int64 {
	m := map[string]int64{}
	seen := map[uint64]bool{}
	filepath.Walk(root, func(p string, fi os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		st := fi.Sys().(*syscall.Stat_t)
		if seen[st.Ino] {
			return nil
		}
		seen[st.Ino] = true
		rel, _ := filepath.Rel(root, p)
		top := strings.SplitN(rel, "/", 2)[0]
		m[top] += st.Blocks * 512
		m["total"] += st.Blocks * 512
		return nil
	})
	return m
}

func fsUsed(p string) int64 {
	var st syscall.Statfs_t
	syscall.Statfs(p, &st)
	return int64(st.Blocks-st.Bfree) * st.Bsize
}

// peak filesystem use above the level at the start (nothing else writes during a run).
func watchPeak(p string) func() int64 {
	base, stop, done := fsUsed(p), make(chan struct{}), make(chan int64)
	go func() {
		var m int64
		for {
			select {
			case <-stop:
				done <- m
				return
			case <-time.After(50 * time.Millisecond):
				m = max(m, fsUsed(p)-base)
			}
		}
	}()
	return func() int64 { close(stop); return <-done }
}

// ---- corpus

type family struct {
	name string
	rel  []string
}

func loadCorpus(dirs string) (hist, tree []family) {
	add := func(l *[]family, name, p string) {
		for i := range *l {
			if (*l)[i].name == name {
				(*l)[i].rel = append((*l)[i].rel, p)
				return
			}
		}
		*l = append(*l, family{name, []string{p}})
	}
	for _, d := range strings.Split(dirs, ",") {
		if d == "" {
			continue
		}
		for _, kind := range []string{"hist", "opaque", "tree"} {
			ps, _ := filepath.Glob(filepath.Join(d, kind, "*", "*"))
			sort.Strings(ps)
			for _, p := range ps {
				l := &hist
				if kind == "tree" {
					l = &tree
				}
				add(l, filepath.Base(filepath.Dir(p)), p)
			}
		}
		ents, _ := os.ReadDir(d) // DF20/DF54 layout: <family>-<release><ext>, wire-* are tarballs
		for _, e := range ents {
			n := e.Name()
			if e.IsDir() || n == "manifest.tsv" || strings.HasPrefix(n, "wire-") && !strings.HasPrefix(n, "wire-typescript") && !strings.HasPrefix(n, "wire-plotly") {
				continue
			}
			add(&hist, n[:strings.LastIndexByte(n, '-')], filepath.Join(d, n))
		}
	}
	return
}

func treeFiles(p string) map[string][]byte {
	z, err := zip.OpenReader(p)
	must(err)
	defer z.Close()
	m := map[string][]byte{}
	for _, f := range z.File {
		r, err := f.Open()
		must(err)
		b, err := io.ReadAll(r)
		must(err)
		r.Close()
		_, name, _ := strings.Cut(f.Name, "@") // module@version/path
		_, name, _ = strings.Cut(name, "/")
		m[name] = b
	}
	return m
}

// ---- measurement helpers

func pct(d []float64, q float64) float64 {
	if len(d) == 0 {
		return 0
	}
	s := append([]float64(nil), d...)
	sort.Float64s(s)
	return float64(int(s[min(len(s)-1, int(q*float64(len(s))))]*1e6)) / 1e3
}

func par(c int, n int, f func(i int)) {
	var next atomic.Int64
	var wg sync.WaitGroup
	for range c {
		wg.Go(func() {
			for {
				i := int(next.Add(1)) - 1
				if i >= n {
					return
				}
				f(i)
			}
		})
	}
	wg.Wait()
}

// readAll gets the keys (order given) with c clients and returns seconds per request.
func readAll(keys []string, cur map[string]obj, c int) []float64 {
	d := make([]float64, len(keys))
	par(c, len(keys), func(i int) {
		t := time.Now()
		code, b, err := do("GET", "/"+bucket+"/"+keys[i], nil, nil, "", "")
		d[i] = time.Since(t).Seconds()
		must(err)
		if o := cur[keys[i]]; code != 200 || sum(b) != o.sum {
			must(fmt.Errorf("GET %s: %d, %d bytes, not exact", keys[i], code, len(b)))
		}
	})
	return d
}

type rangeOracle map[string][]byte

func readRanges(rng *rand.Rand, keys []string, body rangeOracle, n, size, c int) []float64 {
	type rq struct {
		k   string
		off int
	}
	q := make([]rq, n)
	for i := range q {
		k := keys[rng.Intn(len(keys))]
		q[i] = rq{k, rng.Intn(max(1, len(body[k])-size))}
	}
	d := make([]float64, n)
	par(c, n, func(i int) {
		t := time.Now()
		code, b, err := do("GET", "/"+bucket+"/"+q[i].k, nil, nil, "", fmt.Sprintf("bytes=%d-%d", q[i].off, q[i].off+size-1))
		d[i] = time.Since(t).Seconds()
		must(err)
		if code != 206 || !bytes.Equal(b, body[q[i].k][q[i].off:min(len(body[q[i].k]), q[i].off+size)]) {
			must(fmt.Errorf("range %s@%d: %d not exact", q[i].k, q[i].off, code))
		}
	})
	return d
}

func list(prefix string) (n int, pages []float64) {
	tok := ""
	for {
		q := url.Values{"list-type": {"2"}, "max-keys": {"1000"}}
		if prefix != "" {
			q.Set("prefix", prefix)
		}
		if tok != "" {
			q.Set("continuation-token", tok)
		}
		t := time.Now()
		c, b, err := do("GET", "/"+bucket, q, nil, "", "")
		pages = append(pages, time.Since(t).Seconds())
		must(err)
		var r struct {
			Contents              []struct{ Key string }
			NextContinuationToken string
		}
		must(xml.Unmarshal(b, &r))
		if c != 200 {
			must(fmt.Errorf("LIST %d %.200s", c, b))
		}
		n += len(r.Contents)
		if tok = r.NextContinuationToken; tok == "" {
			return
		}
	}
}

// converge requests online passes until the optimizer has nothing pending.
func converge() (passes int, st map[string]any) { return convergeTo(0) }

// convergeTo waits until at most busy families are pending (foreground PUTs keep their own family dirty).
func convergeTo(busy float64) (passes int, st map[string]any) {
	for range 6000 {
		_, b, err := do("GET", "/_zeros3/v1/maintenance", nil, nil, "", "")
		must(err)
		st = nil
		must(json.Unmarshal(b, &st))
		opt, _ := st["optimize"].(map[string]any)
		num := func(k string) float64 { v, _ := opt[k].(float64); return v }
		running, _ := st["running"].(bool)
		orun, _ := opt["running"].(bool)
		whole, _ := opt["pending_whole_store"].(bool)
		_, cont := st["continue_at"]
		if !running && !orun {
			if passes > 0 && num("pending_families") <= busy && !whole && !cont {
				return
			}
			time.Sleep(1100 * time.Millisecond) // past the settle time
			do("POST", "/_zeros3/v1/maintenance", nil, nil, "", "")
			passes++
		}
		time.Sleep(100 * time.Millisecond)
	}
	must(fmt.Errorf("maintenance did not converge"))
	return
}

// quiet simulates a store left alone for three days: the server stops, every file's mtime moves back (the engine's
// rent and grace rules read mtimes), and after a restart online passes run until the allocation is stable.
func quiet() map[string]any {
	srv.stop()
	past := time.Now().Add(-72 * time.Hour)
	filepath.Walk(srv.store, func(p string, fi os.FileInfo, err error) error {
		if err == nil && fi.Mode().IsRegular() {
			os.Chtimes(p, past, past)
		}
		return nil
	})
	srv.start()
	t, u, last, same, passes := time.Now(), srv.usage(), int64(0), 0, 0
	for passes < 40 && same < 3 {
		n, _ := converge()
		passes += n
		if a := allocBy(srv.store)["total"]; a == last {
			same++
		} else {
			last, same = a, 0
		}
	}
	return map[string]any{"s": time.Since(t).Seconds(), "cpu": srv.usage().cpu - u.cpu, "passes": passes, "alloc": allocBy(srv.store)}
}

func s3main() {
	lane := flag.String("lane", "life", "")
	sys := flag.String("sys", "zeros3", "")
	bin := flag.String("bin", "", "")
	arm := flag.String("arm", "", "")
	work := flag.String("work", "", "")
	out := flag.String("out", "", "")
	corpus := flag.String("corpus", "", "")
	online := flag.Bool("online", false, "")
	sf := flag.String("serve-flags", "", "")
	epochs := flag.Int("epochs", 12, "")
	keep := flag.Int("keep", 3, "")
	layout := flag.String("layout", "flat", "release keys: flat rel/<family>/<e>, or vdir rel/<family>/v<e>/<family>")
	churn = flag.Bool("churn", true, "small/ and rand/ overwrites and deletes; false: append-only releases and trees, nothing is ever deleted")
	flag.BoolVar(&aged, "quiet", true, "zeros3 -online: also measure after a simulated quiet period (mtimes moved back)")
	only := flag.String("only", "", "import lane: subdirectory of -corpus")
	hook := flag.String("hook", "", "-sys dir: command run as HOOK DIR EPOCH after each epoch (backup lanes); its last output line is recorded")
	fg := flag.Bool("fg", false, "foreground GET/PUT load during maintenance")
	secs := flag.Float64("secs", 4, "serve lane: seconds per phase")
	clean := flag.Bool("clean", true, "remove the work directory at the end")
	reads = flag.Bool("reads", false, "import lane: read every object back from a fresh process after the quiet period")
	flag.Parse()
	must(os.RemoveAll(*work))
	must(os.MkdirAll(filepath.Join(*work, "store"), 0o755))
	lf, err := os.Create(filepath.Join(*work, "server.log"))
	must(err)
	flags := strings.Fields(*sf)
	if *online {
		flags = append(flags, "-maintenance", "optimize", "-maintenance-interval", "0", "-optimize-settle", "1s", "-maintenance-keep-versions", "0")
	}
	srv = &server{sys: *sys, bin: *bin, store: filepath.Join(*work, "store"), flags: flags, log: lf}
	of, err := os.OpenFile(*out, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	must(err)
	emit := func(row map[string]any) {
		row["arm"], row["lane"] = *arm, *lane
		b, _ := json.Marshal(row)
		of.Write(append(b, '\n'))
		os.Stdout.Write(append(b, '\n'))
	}
	hist, tree := loadCorpus(*corpus)
	relKey = map[string]string{"flat": "rel/%s/%02d", "vdir": "rel/%[1]s/v%[2]d.0/%[1]s"}[*layout]
	if *sys == "dir" {
		dirRoot, dirHook = filepath.Join(*work, "cur"), *hook
		life(emit, hist, tree, *epochs, *keep, false, false)
		return
	}
	srv.start()
	c, b, err := do("PUT", "/"+bucket, nil, nil, "", "")
	must(err)
	if c != 200 {
		must(fmt.Errorf("create bucket %d %s", c, b))
	}
	if *lane == "import" { // every file below -corpus/-only once, then converge (with -online): what one class costs
		var ws []string
		filepath.Walk(filepath.Join(*corpus, *only), func(p string, fi os.FileInfo, err error) error {
			if err == nil && fi.Mode().IsRegular() {
				ws = append(ws, p)
			}
			return nil
		})
		var in atomic.Int64
		var mu sync.Mutex
		cur, bodies := map[string]obj{}, rangeOracle{}
		tp, up := time.Now(), srv.usage()
		par(4, len(ws), func(i int) {
			b, err := os.ReadFile(ws[i])
			must(err)
			rel, _ := filepath.Rel(*corpus, ws[i])
			o, err := put(rel, b)
			must(err)
			in.Add(int64(len(b)))
			mu.Lock()
			cur[rel], bodies[rel] = o, b
			mu.Unlock()
		})
		putS, putCPU := time.Since(tp).Seconds(), srv.usage().cpu-up.cpu
		row := map[string]any{"objects": len(ws), "logical": in.Load(), "alloc_ingest": allocBy(srv.store), "put_s": putS, "put_cpu": putCPU}
		if *online {
			t := time.Now()
			u := srv.usage()
			converge()
			row["maint_s"], row["maint_cpu"] = time.Since(t).Seconds(), srv.usage().cpu-u.cpu
		}
		row["alloc"], row["hwm"] = allocBy(srv.store), srv.usage().hwm
		if *online && aged {
			row["quiet"] = quiet()
		}
		if *reads {
			srv.stop()
			dropCaches()
			srv.start()
			keys := make([]string, 0, len(cur))
			for k := range cur {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			u := srv.usage()
			first := readAll(keys, cur, 1)
			u1 := srv.usage()
			warm := readAll(keys, cur, 1)
			u2 := srv.usage()
			r4 := readRanges(rand.New(rand.NewSource(54)), keys, bodies, 400, 4096, 1)
			u3 := srv.usage()
			r1m := readRanges(rand.New(rand.NewSource(55)), keys, bodies, 60, 1<<20, 1)
			u4 := srv.usage()
			sumf := func(d []float64) (t float64) {
				for _, x := range d {
					t += x
				}
				return
			}
			row["reads"] = map[string]any{
				"first_whole_s": sumf(first), "first_whole_cpu": u1.cpu - u.cpu, "first_p50_ms": pct(first, .5), "first_p95_ms": pct(first, .95),
				"warm_whole_s": sumf(warm), "warm_whole_cpu": u2.cpu - u1.cpu,
				"r4k_p50_ms": pct(r4, .5), "r4k_p95_ms": pct(r4, .95), "r4k_p99_ms": pct(r4, .99), "r4k_cpu": u3.cpu - u2.cpu,
				"r1m_p50_ms": pct(r1m, .5), "r1m_p95_ms": pct(r1m, .95), "r1m_cpu": u4.cpu - u3.cpu, "hwm": u4.hwm,
			}
		}
		emit(row)
	} else if *lane == "serve" {
		serveLane(emit, tree, *secs, *online)
	} else {
		life(emit, hist, tree, *epochs, *keep, *online, *fg)
	}
	srv.stop()
	if *sys == "zeros3" {
		t := time.Now()
		o, err := exec.Command(*bin, "verify", "-store", srv.store, "-deep").CombinedOutput()
		emit(map[string]any{"phase": "verify-deep", "ok": err == nil, "wall_s": time.Since(t).Seconds(), "tail": string(o[max(0, len(o)-300):])})
	}
	if *clean {
		os.RemoveAll(filepath.Join(*work, "store"))
	}
}

var (
	churn *bool
	aged  bool
	reads *bool
)

// relKey names release e of a family.
var relKey string

func life(emit func(map[string]any), hist, tree []family, epochs, keep int, online, fg bool) {
	rng := rand.New(rand.NewSource(125125))
	cur := map[string]obj{}
	bodies := rangeOracle{} // current release bodies, for ranges
	smallN := 0
	small := func() []byte {
		b := make([]byte, 4096)
		if rng.Intn(2) == 0 {
			rng.Read(b)
			return b
		}
		rng.Read(b[:256])
		for i := 256; i < 4096; i++ {
			b[i] = b[i-256]
		}
		return b
	}
	mib := func() []byte { b := make([]byte, 1<<20); rng.Read(b); return b }
	for e := range epochs {
		type w struct {
			k string
			b []byte
		}
		var ws []w
		var dels []string
		for _, f := range hist {
			if e < len(f.rel) {
				b, err := os.ReadFile(f.rel[e])
				must(err)
				ws = append(ws, w{fmt.Sprintf(relKey, f.name, e), b})
			} else if e == len(f.rel) {
				for i := 0; i < len(f.rel)-keep; i++ {
					dels = append(dels, fmt.Sprintf(relKey, f.name, i))
				}
			}
		}
		for _, f := range tree {
			if e >= len(f.rel) {
				continue
			}
			m := treeFiles(f.rel[e])
			pre := "tree/" + f.name + "/"
			for n, b := range m {
				if cur[pre+n].sum != sum(b) {
					ws = append(ws, w{pre + n, b})
				}
			}
			for k := range cur {
				if n, ok := strings.CutPrefix(k, pre); ok {
					if _, ok := m[n]; !ok {
						dels = append(dels, k)
					}
				}
			}
		}
		live := []string{}
		for k := range cur {
			if strings.HasPrefix(k, "small/") {
				live = append(live, k)
			}
		}
		sort.Strings(live)
		n := 256
		if !*churn {
			n = 0
			if e >= 8 {
				return
			}
			dels = nil
		} else if e > 0 {
			n = 8
			rng.Shuffle(len(live), func(i, j int) { live[i], live[j] = live[j], live[i] })
			for _, k := range live[:32] {
				ws = append(ws, w{k, small()})
			}
			dels = append(dels, live[32:40]...)
			for _, i := range rng.Perm(16)[:2] {
				ws = append(ws, w{fmt.Sprintf("rand/%02d", i), mib()})
			}
		} else {
			for i := range 16 {
				ws = append(ws, w{fmt.Sprintf("rand/%02d", i), mib()})
			}
		}
		for range n {
			ws = append(ws, w{fmt.Sprintf("small/%04d", smallN), small()})
			smallN++
		}
		sort.Slice(ws, func(i, j int) bool { return ws[i].k < ws[j].k })
		rand.New(rand.NewSource(int64(e))).Shuffle(len(ws), func(i, j int) { ws[i], ws[j] = ws[j], ws[i] })
		sort.Strings(dels)
		var in int64
		for _, x := range ws {
			in += int64(len(x.b))
		}
		u0, peak := srv.usage(), watchPeak(srv.store)
		t0 := time.Now()
		os_ := make([]obj, len(ws))
		pl := make([]float64, len(ws))
		par(4, len(ws), func(i int) {
			t := time.Now()
			o, err := put(ws[i].k, ws[i].b)
			must(err)
			os_[i], pl[i] = o, time.Since(t).Seconds()
		})
		par(4, len(dels), func(i int) {
			must(del(dels[i]))
		})
		ingest := time.Since(t0).Seconds()
		for i, x := range ws {
			cur[x.k] = os_[i]
			if strings.HasPrefix(x.k, "rel/") {
				bodies[x.k] = x.b
			}
		}
		for _, k := range dels {
			delete(cur, k)
			delete(bodies, k)
		}
		u1 := srv.usage()
		var logical int64
		for _, o := range cur {
			logical += int64(o.size)
		}
		row := map[string]any{"epoch": e, "puts": len(ws), "deletes": len(dels), "in": in, "objects": len(cur), "logical": logical,
			"ingest_s": ingest, "ingest_cpu": u1.cpu - u0.cpu, "ingest_wr": u1.wr - u0.wr, "put_p50": pct(pl, .5), "put_p99": pct(pl, .99),
			"peak_ingest": peak(), "alloc_ingest": allocBy(srv.store)}
		if dirRoot != "" {
			o, err := exec.Command("bash", dirHook, dirRoot, strconv.Itoa(e)).CombinedOutput()
			if err != nil {
				must(fmt.Errorf("hook: %v %s", err, o))
			}
			ls := strings.Split(strings.TrimSpace(string(o)), "\n")
			var h map[string]any
			must(json.Unmarshal([]byte(ls[len(ls)-1]), &h))
			emit(map[string]any{"epoch": e, "logical": logical, "in": in, "objects": len(cur), "backup": h})
			continue
		}
		keys := make([]string, 0, len(cur))
		rels := []string{}
		for k := range cur {
			keys = append(keys, k)
			if strings.HasPrefix(k, "rel/") {
				rels = append(rels, k)
			}
		}
		sort.Strings(keys)
		sort.Strings(rels)
		if online {
			peak := watchPeak(srv.store)
			stop, done := make(chan struct{}), make(chan struct{})
			var fgl, fgp []float64
			if fg {
				go func() {
					defer close(done)
					r := rand.New(rand.NewSource(7))
					for i := 0; ; i++ {
						select {
						case <-stop:
							return
						default:
						}
						fgl = append(fgl, readRanges(r, rels, bodies, 1, 65536, 1)...)
						if i%4 == 0 {
							t := time.Now()
							_, err := put(fmt.Sprintf("fg/%02d", i%64), bytes.Repeat([]byte{byte(i), byte(i >> 8)}, 8192))
							must(err)
							fgp = append(fgp, time.Since(t).Seconds())
						}
						time.Sleep(5 * time.Millisecond)
					}
				}()
			}
			t := time.Now()
			busy := 0.0
			if fg {
				busy = 1
			}
			passes, st := convergeTo(busy)
			row["maint_s"], row["maint_passes"] = time.Since(t).Seconds(), passes
			if fg {
				close(stop)
				<-done
				row["fg_get64k_p50"], row["fg_get64k_p99"], row["fg_put16k_p50"], row["fg_put16k_p99"], row["fg_n"] = pct(fgl, .5), pct(fgl, .99), pct(fgp, .5), pct(fgp, .99), len(fgl)
				idle := readRanges(rand.New(rand.NewSource(7)), rels, bodies, min(300, len(fgl)+1), 65536, 1)
				row["idle_get64k_p50"], row["idle_get64k_p99"] = pct(idle, .5), pct(idle, .99)
				idle = readRanges(rand.New(rand.NewSource(7)), rels, bodies, min(300, len(fgl)+1), 65536, 1) // again: caches warm
				row["idle2_get64k_p50"], row["idle2_get64k_p99"] = pct(idle, .5), pct(idle, .99)
			}
			u2 := srv.usage()
			row["maint_cpu"], row["maint_wr"], row["maint_rchar"], row["peak_maint"] = u2.cpu-u1.cpu, u2.wr-u1.wr, u2.rc-u1.rc, peak()
			if l, ok := st["last"].(map[string]any); ok && l["error"] != nil {
				row["maint_error"] = l["error"]
			}
			if o, ok := st["optimize"].(map[string]any); ok {
				row["opt"] = o
			}
		}
		row["alloc"] = allocBy(srv.store)
		if online && aged && (e == epochs-1 || e == 7) {
			row["quiet"] = quiet()
		}
		if e == epochs-1 || e == 7 {
			// cold: fresh process, empty page cache; then the same reads warm.
			srv.stop()
			dropCaches()
			srv.start()
			row["restart_s"] = srv.listen
			for _, state := range []string{"cold", "warm"} {
				u := srv.usage()
				r := rand.New(rand.NewSource(int64(e)))
				rr := append([]string(nil), rels...)
				r.Shuffle(len(rr), func(i, j int) { rr[i], rr[j] = rr[j], rr[i] })
				t := time.Now()
				d := readRanges(r, rels, bodies, 400, 4096, 1)
				row[state+"_r4k_p50"], row[state+"_r4k_p99"] = pct(d, .5), pct(d, .99)
				t1 := time.Now()
				d = readAll(rr, cur, 1)
				row[state+"_rel_s"], row[state+"_rel_p50"], row[state+"_rel_p99"] = time.Since(t1).Seconds(), pct(d, .5), pct(d, .99)
				var rest []string
				for _, k := range keys {
					if !strings.HasPrefix(k, "rel/") {
						rest = append(rest, k)
					}
				}
				r.Shuffle(len(rest), func(i, j int) { rest[i], rest[j] = rest[j], rest[i] })
				t2 := time.Now()
				d = readAll(rest, cur, 4)
				row[state+"_small_s"], row[state+"_small_p50"], row[state+"_small_p99"], row[state+"_small_n"] = time.Since(t2).Seconds(), pct(d, .5), pct(d, .99), len(rest)
				t3 := time.Now()
				nl, _ := list("")
				row[state+"_list_s"] = time.Since(t3).Seconds()
				if nl != len(cur) && !fg {
					must(fmt.Errorf("LIST %d, want %d", nl, len(cur)))
				}
				v := srv.usage()
				row[state+"_read_cpu"], row[state+"_read_s"], row[state+"_read_bytes"] = v.cpu-u.cpu, time.Since(t).Seconds(), v.rd-u.rd
			}
		}
		u := srv.usage()
		row["rss"], row["hwm"] = u.rss, u.hwm
		emit(row)
	}
}

var opsOnly = flag.String("ops", "", "serve lane: only operations whose name contains this")

func serveLane(emit func(map[string]any), tree []family, secs float64, online bool) {
	rng := rand.New(rand.NewSource(4))
	type item struct {
		k string
		b []byte
	}
	var files []item // authentic small files, real size mix
	for _, f := range tree {
		m := treeFiles(f.rel[len(f.rel)-1])
		for n, b := range m {
			files = append(files, item{"tree/" + f.name + "/" + n, b})
		}
	}
	sort.Slice(files, func(i, j int) bool { return files[i].k < files[j].k })
	mk := func(pre string, n, size int) (l []item) {
		for i := range n {
			b := make([]byte, size)
			rng.Read(b)
			l = append(l, item{fmt.Sprintf("%s/%05d", pre, i), b})
		}
		return
	}
	k4, m1, m16 := mk("s4k", 2000, 4096), mk("m1", 64, 1<<20), mk("m16", 4, 16<<20)
	want := map[string][]byte{}
	load := func(l []item, c int) {
		t, u := time.Now(), srv.usage()
		d := make([]float64, len(l))
		var n int64
		par(c, len(l), func(i int) {
			a := time.Now()
			_, err := put(l[i].k, l[i].b)
			must(err)
			d[i] = time.Since(a).Seconds()
		})
		for _, x := range l {
			want[x.k] = x.b
			n += int64(len(x.b))
		}
		w := time.Since(t).Seconds()
		v := srv.usage()
		emit(map[string]any{"op": "load " + strings.SplitN(l[0].k, "/", 2)[0], "c": c, "n": len(l), "ops_s": float64(len(l)) / w, "mb_s": float64(n) / 1e6 / w,
			"p50": pct(d, .5), "p99": pct(d, .99), "cpu_us_op": (v.cpu - u.cpu) * 1e6 / float64(len(l)), "wr_amp": float64(v.wr-u.wr) / float64(n)})
	}
	load(files, 16)
	load(k4, 16)
	load(m1, 4)
	load(m16, 2)
	if online {
		converge()
	}
	emit(map[string]any{"op": "alloc", "alloc": allocBy(srv.store)})
	run := func(name string, c int, f func(r *rand.Rand, i int64) int) {
		if *opsOnly != "" && !strings.Contains(name, *opsOnly) {
			return
		}
		var next atomic.Int64
		var mu sync.Mutex
		var all []float64
		var n atomic.Int64
		u, t := srv.usage(), time.Now()
		var wg sync.WaitGroup
		for w := range c {
			wg.Go(func() {
				r := rand.New(rand.NewSource(int64(w)))
				var d []float64
				for time.Since(t).Seconds() < secs {
					a := time.Now()
					n.Add(int64(f(r, next.Add(1))))
					d = append(d, time.Since(a).Seconds())
				}
				mu.Lock()
				all = append(all, d...)
				mu.Unlock()
			})
		}
		wg.Wait()
		el, v := time.Since(t).Seconds(), srv.usage()
		emit(map[string]any{"op": name, "c": c, "n": len(all), "ops_s": float64(len(all)) / el, "mb_s": float64(n.Load()) / 1e6 / el, "p50": pct(all, .5), "p99": pct(all, .99),
			"p999": pct(all, .999), "cpu_us_op": (v.cpu - u.cpu) * 1e6 / float64(len(all)), "rss": v.rss})
	}
	get := func(l []item) func(*rand.Rand, int64) int {
		return func(r *rand.Rand, _ int64) int {
			x := l[r.Intn(len(l))]
			c, b, err := do("GET", "/"+bucket+"/"+x.k, nil, nil, "", "")
			must(err)
			if c != 200 || !bytes.Equal(b, x.b) {
				must(fmt.Errorf("GET %s %d", x.k, c))
			}
			return len(b)
		}
	}
	putNew := func(pre string, size int) func(*rand.Rand, int64) int {
		return func(r *rand.Rand, i int64) int {
			b := make([]byte, size)
			r.Read(b)
			_, err := put(fmt.Sprintf("%s/%07d", pre, i), b)
			must(err)
			return size
		}
	}
	run("GET file c1", 1, get(files))
	run("GET file c16", 16, get(files))
	run("GET 4K c16", 16, get(k4))
	run("GET 1M c4", 4, get(m1))
	run("GET 16M c2", 2, get(m16))
	run("range 4K of 16M c16", 16, func(r *rand.Rand, _ int64) int {
		x := m16[r.Intn(len(m16))]
		o := r.Intn(len(x.b) - 4096)
		c, b, err := do("GET", "/"+bucket+"/"+x.k, nil, nil, "", fmt.Sprintf("bytes=%d-%d", o, o+4095))
		must(err)
		if c != 206 || !bytes.Equal(b, x.b[o:o+4096]) {
			must(fmt.Errorf("range %d", c))
		}
		return 4096
	})
	run("HEAD c16", 16, func(r *rand.Rand, _ int64) int {
		c, _, err := do("HEAD", "/"+bucket+"/"+files[r.Intn(len(files))].k, nil, nil, "", "")
		must(err)
		if c != 200 {
			must(fmt.Errorf("HEAD %d", c))
		}
		return 0
	})
	run("LIST 1000 c1", 1, func(r *rand.Rand, _ int64) int {
		c, b, err := do("GET", "/"+bucket, url.Values{"list-type": {"2"}, "max-keys": {"1000"}, "start-after": {files[r.Intn(len(files))].k}}, nil, "", "")
		must(err)
		if c != 200 {
			must(fmt.Errorf("LIST %d", c))
		}
		return len(b)
	})
	run("PUT 4K c1", 1, putNew("p1", 4096))
	run("PUT 4K c16", 16, putNew("p16", 4096))
	run("PUT 1M c4", 4, putNew("pm", 1<<20))
	run("PUT 16M c2", 2, putNew("pl", 16<<20))
	run("mixed 70/30 c16", 16, func(r *rand.Rand, i int64) int {
		if r.Intn(10) < 3 {
			b := make([]byte, 16384)
			r.Read(b)
			_, err := put(fmt.Sprintf("mix/%03d", r.Intn(512)), b)
			must(err)
			return len(b)
		}
		return get(files)(r, i)
	})
}
