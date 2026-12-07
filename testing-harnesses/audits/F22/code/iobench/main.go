// iobench: F22 local I/O attribution harness for the ZeroS3 engine.
//
// It drives the real engine (`zeros3 serve`) over signed S3 HTTP, or runs a CLI
// command, and records per phase: request latencies, the engine process's
// /proc/<pid>/io and CPU, the guest block-layer counters of the store's device
// (/proc/diskstats), and store allocation by file class (st_blocks*512). Every
// acknowledged object is read back and compared by SHA-256.
//
// Subcommands:
//
//	put   -bin B -store S [-n -size -conc -content -keys ...]   PUT workload on a fresh store
//	get   -bin B -store S -manifest M [-mode whole|r4k|r64k ...] read workload on an existing store
//	exec  -- cmd args...                                          one measured child process
package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"math/rand/v2"
	"net"
	"net/http"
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

func die(f string, a ...any) { fmt.Fprintf(os.Stderr, "iobench: "+f+"\n", a...); os.Exit(1) }

// ---------------- content ----------------

// Obj is one acknowledged object version. Content is regenerated from (Mode, Seed,
// Size) or read from Path; SHA is the SHA-256 the PUT sent.
type Obj struct {
	Key  string  `json:"key"`
	Mode string  `json:"mode"`
	Seed uint64  `json:"seed"`
	Size int64   `json:"size"`
	Path string  `json:"path,omitempty"`
	Ver  int     `json:"ver,omitempty"`
	Base int64   `json:"base,omitempty"` // version 0 size of an edited object
	Edit float64 `json:"edit,omitempty"` // edit fraction of versions 1..Ver
	SHA  string  `json:"sha"`
}

var words = strings.Fields(`the of and to in is that for it as with was on be by this are from at or an but not
which have has had were their one all can more been would will other when there what into about some time out
store object chunk pack journal manifest segment record index locator version history repair verify write read
func return error nil string byte int64 uint64 struct type package import const var range defer go select case`)

func gen(mode string, seed uint64, size int64) []byte {
	r := rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15))
	b := make([]byte, size)
	switch mode {
	case "rand", "dup":
		for i := 0; i+8 <= len(b); i += 8 {
			v := r.Uint64()
			for j := 0; j < 8; j++ {
				b[i+j] = byte(v >> (8 * j))
			}
		}
		for i := len(b) &^ 7; i < len(b); i++ {
			b[i] = byte(r.Uint32())
		}
	case "text":
		var w bytes.Buffer
		for int64(w.Len()) < size {
			w.WriteString(words[r.IntN(len(words))])
			if r.IntN(12) == 0 {
				w.WriteByte('\n')
			} else {
				w.WriteByte(' ')
			}
		}
		copy(b, w.Bytes())
	default:
		die("unknown content mode %q", mode)
	}
	return b
}

// edit returns base with a few small in-place edits and one insertion (a new
// version of a versioned key).
func edit(base []byte, seed uint64, frac float64) []byte {
	r := rand.New(rand.NewPCG(seed, 77))
	out := append([]byte(nil), base...)
	n := max(1, int(frac*float64(len(out))/64))
	for i := 0; i < n && len(out) > 64; i++ {
		p := r.IntN(len(out) - 64)
		for j := 0; j < 16; j++ {
			out[p+j] = byte('a' + r.IntN(26))
		}
	}
	ins := []byte(fmt.Sprintf(" rev%d ", seed))
	p := r.IntN(len(out) + 1)
	out = append(out[:p], append(ins, out[p:]...)...)
	return out
}

func (o *Obj) data(baseCache map[string][]byte) []byte {
	if o.Path != "" {
		b, err := os.ReadFile(o.Path)
		if err != nil {
			die("read %s: %v", o.Path, err)
		}
		return b
	}
	if o.Mode == "dup" {
		return gen("rand", 1, o.Size)
	}
	if o.Ver > 0 {
		b := gen("text", o.Seed, o.Base)
		for v := 1; v <= o.Ver; v++ {
			b = edit(b, o.Seed+uint64(v), o.Edit)
		}
		return b
	}
	return gen(o.Mode, o.Seed, o.Size)
}

// ---------------- server ----------------

type Server struct {
	cmd  *exec.Cmd
	url  string
	logf *os.File
}

func freePort() int {
	l, _ := net.Listen("tcp", "127.0.0.1:0")
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port
}

func startServer(bin, store string, sargs, env []string, wrap []string) *Server {
	port := freePort()
	addr := fmt.Sprintf("127.0.0.1:%d", port)
	args := append([]string{"serve", "-store", store, "-addr", addr, "-access-key", accessKey, "-secret-key", secretKey, "-region", region}, sargs...)
	name := bin
	if len(wrap) > 0 {
		args = append(append(wrap[1:], bin), args...)
		name = wrap[0]
	}
	cmd := exec.Command(name, args...)
	cmd.Env = append(cleanEnv(), env...)
	lf, _ := os.CreateTemp("", "iobench-srv-*.log")
	cmd.Stdout, cmd.Stderr = lf, lf
	if err := cmd.Start(); err != nil {
		die("start: %v", err)
	}
	s := &Server{cmd: cmd, url: "http://" + addr, logf: lf}
	for i := 0; i < 3000; i++ {
		c, err := net.DialTimeout("tcp", addr, 50*time.Millisecond)
		if err == nil {
			c.Close()
			return s
		}
		time.Sleep(20 * time.Millisecond)
	}
	b, _ := os.ReadFile(lf.Name())
	die("server did not start: %s", b)
	return nil
}

// enginePID is the engine process (the child of a wrapper such as strace).
func (s *Server) enginePID() int {
	pid := s.cmd.Process.Pid
	if b, err := os.ReadFile(fmt.Sprintf("/proc/%d/task/%d/children", pid, pid)); err == nil {
		if f := strings.Fields(string(b)); len(f) == 1 {
			c, _ := strconv.Atoi(f[0])
			return c
		}
	}
	return pid
}

func (s *Server) stop() {
	// A wrapper such as strace detaches on SIGTERM and leaves the engine running,
	// so stop the engine itself first and wait for it to exit.
	if epid := s.enginePID(); epid != s.cmd.Process.Pid {
		syscall.Kill(epid, syscall.SIGTERM)
		for i := 0; i < 6000; i++ {
			if _, err := os.Stat(fmt.Sprintf("/proc/%d", epid)); err != nil {
				break
			}
			if i == 5999 {
				syscall.Kill(epid, syscall.SIGKILL)
			}
			time.Sleep(20 * time.Millisecond)
		}
	}
	s.cmd.Process.Signal(syscall.SIGTERM)
	done := make(chan error, 1)
	go func() { done <- s.cmd.Wait() }()
	select {
	case <-done:
	case <-time.After(120 * time.Second):
		s.cmd.Process.Kill()
		<-done
	}
	s.logf.Close()
}

func (s *Server) log() string { b, _ := os.ReadFile(s.logf.Name()); return string(b) }

// ---------------- S3 client ----------------

type S3 struct {
	c    *http.Client
	base string
}

func newS3(base string, conc int) *S3 {
	return &S3{base: base, c: &http.Client{Transport: &http.Transport{MaxIdleConns: conc * 2, MaxIdleConnsPerHost: conc * 2,
		DisableCompression: true}, Timeout: 30 * time.Minute}}
}

func (s *S3) req(method, path string, body []byte, hdr map[string]string) (int, []byte, http.Header, error) {
	var rd io.Reader
	if body != nil {
		rd = bytes.NewReader(body)
	}
	req, _ := http.NewRequest(method, s.base+path, rd)
	payload := "UNSIGNED-PAYLOAD"
	if body != nil {
		req.ContentLength = int64(len(body))
		sum := sha256.Sum256(body)
		payload = hex.EncodeToString(sum[:])
	}
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	sign(req, payload)
	r, err := s.c.Do(req)
	if err != nil {
		return 0, nil, nil, err
	}
	b, err := io.ReadAll(r.Body)
	r.Body.Close()
	return r.StatusCode, b, r.Header, err
}

func (s *S3) put(bucket, key string, body []byte) error {
	st, b, _, err := s.req("PUT", "/"+bucket+"/"+key, body, nil)
	if err != nil {
		return err
	}
	if st != 200 {
		return fmt.Errorf("PUT %s: %d %s", key, st, b)
	}
	return nil
}

func (s *S3) get(bucket, key string, off, n int64) ([]byte, error) {
	h := map[string]string{}
	if n >= 0 {
		h["Range"] = fmt.Sprintf("bytes=%d-%d", off, off+n-1)
	}
	st, b, _, err := s.req("GET", "/"+bucket+"/"+key, nil, h)
	if err != nil {
		return nil, err
	}
	if st != 200 && st != 206 {
		return nil, fmt.Errorf("GET %s: %d %s", key, st, b)
	}
	return b, nil
}

// ---------------- records ----------------

type Phase struct {
	Name     string             `json:"phase"`
	T0       float64            `json:"t0,omitempty"`
	T1       float64            `json:"t1,omitempty"`
	WallS    float64            `json:"wall_s"`
	Ops      int                `json:"ops"`
	Errors   int                `json:"errors"`
	Logical  int64              `json:"logical_bytes"`
	Lat      map[string]float64 `json:"lat_ms,omitempty"`
	Proc     Proc               `json:"proc"`
	Disk     Disk               `json:"disk"`
	AllocPre int64              `json:"alloc_pre"`
	Alloc    *Alloc             `json:"alloc,omitempty"`
	Extra    map[string]any     `json:"extra,omitempty"`
}

type Run struct {
	Tool     string         `json:"tool"`
	Scenario string         `json:"scenario"`
	Label    string         `json:"label"`
	Started  string         `json:"started"`
	Bin      string         `json:"bin"`
	Env      []string       `json:"env,omitempty"`
	SArgs    []string       `json:"sargs,omitempty"`
	Params   map[string]any `json:"params"`
	Phases   []Phase        `json:"phases"`
	Verify   map[string]any `json:"verify"`
	Host     map[string]any `json:"host"`
}

func latStats(v []float64) map[string]float64 {
	if len(v) == 0 {
		return nil
	}
	sort.Float64s(v)
	p := func(q float64) float64 { return v[min(len(v)-1, int(q*float64(len(v))))] * 1000 }
	sum := 0.0
	for _, x := range v {
		sum += x
	}
	return map[string]float64{"p50": p(0.50), "p95": p(0.95), "p99": p(0.99), "max": v[len(v)-1] * 1000, "mean": sum / float64(len(v)) * 1000}
}

func hostInfo() map[string]any {
	b, _ := os.ReadFile("/proc/sys/kernel/random/boot_id")
	l, _ := os.ReadFile("/proc/loadavg")
	return map[string]any{"boot_id": strings.TrimSpace(string(b)), "loadavg": strings.TrimSpace(string(l))}
}

func emit(out string, r *Run) {
	f, err := os.OpenFile(out, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		die("%v", err)
	}
	defer f.Close()
	b, _ := json.Marshal(r)
	f.Write(append(b, '\n'))
}

// meter measures one phase of the server process.
type meter struct {
	pid   int
	store string
	dev   string
	p0    Proc
	d0    Disk
	a0    int64
	t0    time.Time
}

// presync flushes dirty pages of the store's filesystem before a measured phase
// (syncfs, unmetered), so earlier unrelated writeback is not charged to it.
func presync(store string) {
	f, err := os.Open(store)
	if err != nil {
		f, err = os.Open(filepath.Dir(store))
	}
	if err == nil {
		syscall.Syscall(306 /* SYS_SYNCFS */, f.Fd(), 0, 0)
		f.Close()
	}
}

func startMeter(pid int, store, dev string) *meter {
	presync(store)
	m := &meter{pid: pid, store: store, dev: dev}
	m.a0 = storeAlloc(store).AllocTotal
	m.p0, m.d0, m.t0 = readProc(pid), readDisk(dev), time.Now()
	return m
}

func (m *meter) end(name string, ops, errs int, logical int64, lats []float64, withAlloc bool) Phase {
	ph := Phase{Name: name, WallS: time.Since(m.t0).Seconds(), Ops: ops, Errors: errs, Logical: logical, Lat: latStats(lats),
		T0: float64(m.t0.UnixNano()) / 1e9, T1: float64(time.Now().UnixNano()) / 1e9}
	ph.Proc = readProc(m.pid).Sub(m.p0)
	ph.Proc.RSSKB, ph.Proc.HWMKB = readProc(m.pid).RSSKB, readProc(m.pid).HWMKB
	ph.Disk = readDisk(m.dev).Sub(m.d0)
	ph.AllocPre = m.a0
	if withAlloc {
		a := storeAlloc(m.store)
		ph.Alloc = &a
	}
	return ph
}

// syncfsDrain makes the store's dirty pages durable with syncfs(2) on the store's
// filesystem and returns that phase (deferred writeback is charged, not hidden).
func syncfsDrain(store, dev string) Phase {
	d0, t0 := readDisk(dev), time.Now()
	f, err := os.Open(store)
	if err == nil {
		syscall.Syscall(306 /* SYS_SYNCFS */, f.Fd(), 0, 0)
		f.Close()
	}
	return Phase{Name: "drain-syncfs", WallS: time.Since(t0).Seconds(), Disk: readDisk(dev).Sub(d0)}
}

// evict drops the store's (clean) pages from the page cache with
// posix_fadvise(DONTNEED) per file: OS-cold for this store only.
func evict(store string) int {
	n := 0
	filepath.Walk(store, func(p string, fi os.FileInfo, err error) error {
		if err != nil || fi.IsDir() {
			return nil
		}
		f, err := os.Open(p)
		if err != nil {
			return nil
		}
		syscall.Syscall6(syscall.SYS_FADVISE64, f.Fd(), 0, 0, 4 /* DONTNEED */, 0, 0)
		f.Close()
		n++
		return nil
	})
	return n
}

func pool(n, conc int, fn func(i int) error) (errs int) {
	var next atomic.Int64
	var ec atomic.Int64
	var wg sync.WaitGroup
	for w := 0; w < conc; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				i := int(next.Add(1) - 1)
				if i >= n {
					return
				}
				if err := fn(i); err != nil {
					if ec.Add(1) <= 3 {
						fmt.Fprintln(os.Stderr, "iobench:", err)
					}
				}
			}
		}()
	}
	wg.Wait()
	return int(ec.Load())
}

// ---------------- verification ----------------

// verifyAll GETs the current version of every key and compares SHA-256 with the
// newest acknowledged version of that key; deleted keys must be absent.
func verifyAll(s *S3, bucket string, objs []Obj, deleted map[string]bool, conc int) map[string]any {
	cur := map[string]Obj{}
	for _, o := range objs {
		if p, ok := cur[o.Key]; !ok || o.Ver >= p.Ver {
			cur[o.Key] = o
		}
	}
	keys := make([]string, 0, len(cur))
	for k := range cur {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var bad atomic.Int64
	var bytesRead atomic.Int64
	errs := pool(len(keys), conc, func(i int) error {
		o := cur[keys[i]]
		b, err := s.get(bucket, o.Key, 0, -1)
		if deleted[o.Key] {
			if err == nil {
				bad.Add(1)
				return fmt.Errorf("deleted key %s still readable", o.Key)
			}
			return nil
		}
		if err != nil {
			bad.Add(1)
			return err
		}
		sum := sha256.Sum256(b)
		bytesRead.Add(int64(len(b)))
		if hex.EncodeToString(sum[:]) != o.SHA {
			bad.Add(1)
			return fmt.Errorf("SHA mismatch %s", o.Key)
		}
		return nil
	})
	return map[string]any{"keys": len(keys), "bad": bad.Load(), "errors": errs, "bytes": bytesRead.Load()}
}

// cleanEnv is the harness environment without AWS_* variables, so the engine
// never sees host credentials (it is given the example development keys).
func cleanEnv() []string {
	var out []string
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, "AWS_") {
			out = append(out, kv)
		}
	}
	return out
}

func split(s string) []string {
	if s == "" {
		return nil
	}
	return strings.Split(s, ",")
}

func main() {
	if len(os.Args) < 2 {
		die("usage: iobench put|get|exec ...")
	}
	switch os.Args[1] {
	case "put":
		cmdPut(os.Args[2:])
	case "get":
		cmdGet(os.Args[2:])
	case "exec":
		cmdExec(os.Args[2:])
	default:
		die("unknown subcommand %s", os.Args[1])
	}
}

type common struct {
	bin, store, out, label, dev, env, sargs, wrap string
}

func addCommon(fs *flag.FlagSet) *common {
	c := &common{}
	fs.StringVar(&c.bin, "bin", "", "engine binary")
	fs.StringVar(&c.store, "store", "", "store directory")
	fs.StringVar(&c.out, "out", "", "JSONL receipt file")
	fs.StringVar(&c.label, "label", "", "run label")
	fs.StringVar(&c.dev, "dev", "vda", "block device of the store")
	fs.StringVar(&c.env, "env", "", "comma-separated KEY=VAL for the engine")
	fs.StringVar(&c.sargs, "sargs", "", "extra serve arguments (space separated)")
	fs.StringVar(&c.wrap, "wrap", "", "wrapper command (space separated), e.g. strace options")
	return c
}

// ---------------- put ----------------

func cmdPut(argv []string) {
	fs := flag.NewFlagSet("put", flag.ExitOnError)
	c := addCommon(fs)
	n := fs.Int("n", 1000, "objects (or keys for -versions>1)")
	size := fs.Int64("size", 1024, "object size (fixed); see -sizes")
	sizes := fs.String("sizes", "", "comma list of sizes cycled per object (mixed workload)")
	conc := fs.Int("conc", 1, "concurrent requests")
	content := fs.String("content", "rand", "rand|text|dup|files")
	files := fs.String("files", "", "file list (one path per line) for -content files")
	versions := fs.Int("versions", 1, "versions per key (overwrites with small edits; text content)")
	editFrac := fs.Float64("edit", 0.02, "edited fraction per new version")
	deleteFrac := fs.Float64("delete", 0, "fraction of keys deleted after the last version")
	keep := fs.Bool("keep", false, "reuse an existing store (default: start fresh)")
	keyPrefix := fs.String("keyprefix", "k", "object key prefix (distinct prefixes let -keep runs coexist)")
	drain := fs.Bool("drain", true, "charge a syncfs drain phase after the workload")
	manifest := fs.String("manifest", "", "write acknowledged objects as JSON here")
	seed0 := fs.Uint64("seed", 1, "seed offset")
	fs.Parse(argv)
	if !*keep {
		os.RemoveAll(c.store)
	}
	os.MkdirAll(filepath.Dir(c.store), 0o755)
	var wrap []string
	if c.wrap != "" {
		wrap = strings.Fields(c.wrap)
	}
	srv := startServer(c.bin, c.store, strings.Fields(c.sargs), split(c.env), wrap)
	s3 := newS3(srv.url, *conc)
	if st, b, _, err := s3.req("PUT", "/b", nil, nil); err != nil || (st != 200 && st != 409) {
		die("create bucket: %d %s %v", st, b, err)
	}
	pid := srv.enginePID()
	run := &Run{Tool: "iobench", Scenario: "put", Label: c.label, Started: time.Now().UTC().Format(time.RFC3339), Bin: c.bin,
		Env: split(c.env), SArgs: strings.Fields(c.sargs), Host: hostInfo(),
		Params: map[string]any{"n": *n, "size": *size, "sizes": *sizes, "conc": *conc, "content": *content, "versions": *versions,
			"edit": *editFrac, "delete": *deleteFrac, "wrap": c.wrap, "keep": *keep}}
	// plan the object list
	var szs []int64
	for _, x := range split(*sizes) {
		v, _ := strconv.ParseInt(x, 10, 64)
		szs = append(szs, v)
	}
	var paths []string
	if *content == "files" {
		b, err := os.ReadFile(*files)
		if err != nil {
			die("%v", err)
		}
		for _, l := range strings.Split(strings.TrimSpace(string(b)), "\n") {
			if l != "" {
				paths = append(paths, l)
			}
		}
		*n = len(paths)
	}
	objs := make([]Obj, *n)
	for i := range objs {
		sz := *size
		if len(szs) > 0 {
			sz = szs[i%len(szs)]
		}
		objs[i] = Obj{Key: fmt.Sprintf("%s%07d", *keyPrefix, i), Mode: *content, Seed: *seed0 + uint64(i)*1000003, Size: sz}
		if *content == "files" {
			objs[i].Path = paths[i]
			objs[i].Key = fmt.Sprintf("f%06d/%s", i, filepath.Base(paths[i]))
		}
	}
	var acked []Obj
	var ackMu sync.Mutex
	putPhase := func(name string, batch []Obj, bodies func(i int) []byte) {
		lats := make([]float64, len(batch))
		var logical atomic.Int64
		m := startMeter(pid, c.store, c.dev)
		errs := pool(len(batch), *conc, func(i int) error {
			body := bodies(i)
			sum := sha256.Sum256(body)
			t0 := time.Now()
			err := s3.put("b", batch[i].Key, body)
			lats[i] = time.Since(t0).Seconds()
			if err != nil {
				return err
			}
			logical.Add(int64(len(body)))
			o := batch[i]
			o.SHA, o.Size = hex.EncodeToString(sum[:]), int64(len(body))
			ackMu.Lock()
			acked = append(acked, o)
			ackMu.Unlock()
			return nil
		})
		ph := m.end(name, len(batch), errs, logical.Load(), lats, true)
		run.Phases = append(run.Phases, ph)
		if *drain {
			run.Phases = append(run.Phases, syncfsDrain(c.store, c.dev))
		}
	}
	if *versions <= 1 {
		putPhase("put", objs, func(i int) []byte { return objs[i].data(nil) })
	} else {
		// version 0: text bases; versions 1..V-1: cumulative edits
		cur := make([][]byte, len(objs))
		for i := range objs {
			objs[i].Mode = "text"
			cur[i] = gen("text", objs[i].Seed, objs[i].Size)
		}
		for v := 0; v < *versions; v++ {
			batch := make([]Obj, len(objs))
			for i := range objs {
				if v > 0 {
					cur[i] = edit(cur[i], objs[i].Seed+uint64(v), *editFrac)
				}
				batch[i] = objs[i]
				batch[i].Ver = v
				batch[i].Base, batch[i].Edit = objs[i].Size, *editFrac
			}
			putPhase(fmt.Sprintf("put-v%d", v), batch, func(i int) []byte { return cur[i] })
		}
	}
	deleted := map[string]bool{}
	if *deleteFrac > 0 {
		nd := int(*deleteFrac * float64(len(objs)))
		m := startMeter(pid, c.store, c.dev)
		lats := make([]float64, nd)
		errs := pool(nd, *conc, func(i int) error {
			t0 := time.Now()
			st, b, _, err := s3.req("DELETE", "/b/"+objs[i*len(objs)/nd].Key, nil, nil)
			lats[i] = time.Since(t0).Seconds()
			if err != nil || st != 204 {
				return fmt.Errorf("DELETE: %d %s %v", st, b, err)
			}
			return nil
		})
		for i := 0; i < nd; i++ {
			deleted[objs[i*len(objs)/nd].Key] = true
		}
		run.Phases = append(run.Phases, m.end("delete", nd, errs, 0, lats, true))
		if *drain {
			run.Phases = append(run.Phases, syncfsDrain(c.store, c.dev))
		}
	}
	run.Verify = verifyAll(s3, "b", acked, deleted, 8)
	pStop := readProc(pid)
	d0 := readDisk(c.dev)
	srv.stop()
	run.Phases = append(run.Phases, Phase{Name: "stop", Disk: readDisk(c.dev).Sub(d0), Proc: pStop})
	a := storeAlloc(c.store)
	run.Phases = append(run.Phases, Phase{Name: "final", Alloc: &a})
	if *manifest != "" {
		b, _ := json.Marshal(map[string]any{"objects": acked, "deleted": deleted})
		os.WriteFile(*manifest, b, 0o644)
	}
	if lg := srv.log(); strings.Contains(lg, "panic") || strings.Contains(lg, "DATA RACE") {
		run.Verify["server_log_alarm"] = true
	}
	emit(c.out, run)
	fmt.Printf("%s put n=%d conc=%d verify=%v phases=%d\n", c.label, *n, *conc, run.Verify, len(run.Phases))
}

// ---------------- get ----------------

func cmdGet(argv []string) {
	fs := flag.NewFlagSet("get", flag.ExitOnError)
	c := addCommon(fs)
	manifest := fs.String("manifest", "", "objects JSON written by put -manifest")
	conc := fs.Int("conc", 4, "concurrent requests")
	mode := fs.String("mode", "whole", "whole|r4k|r64k|r1m")
	reps := fs.Int("reps", 1, "passes over the objects")
	cold := fs.Bool("cold", false, "evict the store's pages (fadvise DONTNEED) before the pass")
	seed := fs.Uint64("seed", 7, "range offset seed")
	fs.Parse(argv)
	b, err := os.ReadFile(*manifest)
	if err != nil {
		die("%v", err)
	}
	var mf struct {
		Objects []Obj           `json:"objects"`
		Deleted map[string]bool `json:"deleted"`
	}
	json.Unmarshal(b, &mf)
	cur := map[string]Obj{}
	for _, o := range mf.Objects {
		if mf.Deleted[o.Key] {
			continue
		}
		if p, ok := cur[o.Key]; !ok || o.Ver >= p.Ver {
			cur[o.Key] = o
		}
	}
	var list []Obj
	for _, o := range cur {
		list = append(list, o)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].Key < list[j].Key })
	var wrap []string
	if c.wrap != "" {
		wrap = strings.Fields(c.wrap)
	}
	if *cold {
		evict(c.store)
	}
	srv := startServer(c.bin, c.store, strings.Fields(c.sargs), split(c.env), wrap)
	s3 := newS3(srv.url, *conc)
	pid := srv.enginePID()
	run := &Run{Tool: "iobench", Scenario: "get", Label: c.label, Started: time.Now().UTC().Format(time.RFC3339), Bin: c.bin,
		Env: split(c.env), SArgs: strings.Fields(c.sargs), Host: hostInfo(),
		Params: map[string]any{"conc": *conc, "mode": *mode, "reps": *reps, "cold": *cold, "objects": len(list)}}
	// expected bytes per object for range checks (regenerated once)
	want := make([][]byte, len(list))
	for i := range list {
		want[i] = list[i].data(nil)
		sum := sha256.Sum256(want[i])
		if hex.EncodeToString(sum[:]) != list[i].SHA {
			die("manifest content mismatch for %s", list[i].Key)
		}
	}
	for rep := 0; rep < *reps; rep++ {
		if *cold && rep > 0 {
			evict(c.store)
		}
		r := rand.New(rand.NewPCG(*seed, uint64(rep)))
		offs := make([]int64, len(list))
		ln := int64(-1)
		switch *mode {
		case "r4k":
			ln = 4096
		case "r64k":
			ln = 65536
		case "r1m":
			ln = 1 << 20
		}
		for i := range list {
			if ln > 0 && list[i].Size > ln {
				offs[i] = r.Int64N(list[i].Size - ln)
			}
		}
		lats := make([]float64, len(list))
		var logical atomic.Int64
		var bad atomic.Int64
		m := startMeter(pid, c.store, c.dev)
		errs := pool(len(list), *conc, func(i int) error {
			n := ln
			if n > list[i].Size || n < 0 {
				n = -1
			}
			t0 := time.Now()
			got, err := s3.get("b", list[i].Key, offs[i], n)
			lats[i] = time.Since(t0).Seconds()
			if err != nil {
				bad.Add(1)
				return err
			}
			var exp []byte
			if n < 0 {
				exp = want[i]
			} else {
				exp = want[i][offs[i] : offs[i]+n]
			}
			if !bytes.Equal(got, exp) {
				bad.Add(1)
				return fmt.Errorf("content mismatch %s", list[i].Key)
			}
			logical.Add(int64(len(got)))
			return nil
		})
		ph := m.end(fmt.Sprintf("get-%s-rep%d", *mode, rep), len(list), errs, logical.Load(), lats, false)
		ph.Extra = map[string]any{"bad": bad.Load()}
		run.Phases = append(run.Phases, ph)
	}
	srv.stop()
	run.Verify = map[string]any{"bad": 0}
	for _, p := range run.Phases {
		if p.Extra != nil {
			run.Verify["bad"] = run.Verify["bad"].(int) + int(p.Extra["bad"].(int64))
		}
	}
	emit(c.out, run)
	fmt.Printf("%s get mode=%s verify=%v\n", c.label, *mode, run.Verify)
}

// ---------------- exec ----------------

// cmdExec runs one child and records its own /proc io (read before reaping),
// rusage, wall, and the device and store deltas.
func cmdExec(argv []string) {
	fs := flag.NewFlagSet("exec", flag.ExitOnError)
	c := addCommon(fs)
	fs.Parse(argv)
	args := fs.Args()
	if len(args) == 0 {
		die("exec: no command")
	}
	a0 := int64(0)
	if c.store != "" {
		a0 = storeAlloc(c.store).AllocTotal
	}
	presync(c.store)
	d0, t0 := readDisk(c.dev), time.Now()
	if c.wrap != "" { // e.g. strace: the proc counters are then the wrapper's, use the trace
		args = append(strings.Fields(c.wrap), args...)
	}
	cmd := exec.CommandContext(context.Background(), args[0], args[1:]...)
	cmd.Env = append(cleanEnv(), split(c.env)...)
	var outb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &outb, &outb
	if err := cmd.Start(); err != nil {
		die("%v", err)
	}
	pid := cmd.Process.Pid
	var last Proc
	if err := waitNoReap(pid); err == nil {
		last = readProc(pid)
	}
	werr := cmd.Wait()
	wall := time.Since(t0).Seconds()
	d1 := readDisk(c.dev)
	ph := Phase{Name: "exec", WallS: wall, Proc: last, Disk: d1.Sub(d0), AllocPre: a0}
	if ru, ok := cmd.ProcessState.SysUsage().(*syscall.Rusage); ok {
		ph.Proc.UserS = float64(ru.Utime.Sec) + float64(ru.Utime.Usec)/1e6
		ph.Proc.SysS = float64(ru.Stime.Sec) + float64(ru.Stime.Usec)/1e6
		ph.Proc.HWMKB = ru.Maxrss
		ph.Extra = map[string]any{"ru_inblock": ru.Inblock, "ru_oublock": ru.Oublock}
	}
	run := &Run{Tool: "iobench", Scenario: "exec", Label: c.label, Started: t0.UTC().Format(time.RFC3339), Bin: args[0],
		Env: split(c.env), Params: map[string]any{"argv": args, "exit_ok": werr == nil}, Host: hostInfo()}
	run.Phases = append(run.Phases, ph)
	if c.store != "" {
		run.Phases = append(run.Phases, syncfsDrain(c.store, c.dev))
		a := storeAlloc(c.store)
		run.Phases = append(run.Phases, Phase{Name: "final", Alloc: &a})
	}
	out := outb.String()
	if len(out) > 4000 {
		out = out[:2000] + "\n...\n" + out[len(out)-2000:]
	}
	run.Verify = map[string]any{"exit_ok": werr == nil, "output": out}
	emit(c.out, run)
	fmt.Printf("%s exec ok=%v wall=%.2fs\n", c.label, werr == nil, wall)
	if werr != nil {
		fmt.Fprintln(os.Stderr, out)
	}
}
