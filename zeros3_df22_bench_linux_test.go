package main

// DF22 remote-read and open measurements (testing-harnesses/deep-frontier/DF22).
// Gated by ZEROS3_DF22_BENCH=1; receipts are appended as JSON lines to
// ZEROS3_DF22_OUT and a cell already present there is skipped, so an
// interrupted run resumes at the next cell.

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	mrand "math/rand"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

// df22Net is the simulated network between the store and its remote
// endpoint. Each request waits one RTT before it is forwarded (request
// propagation plus the response's first byte; connections are kept alive, so
// no handshake is modeled). Request and response bodies then pass a shared
// token bucket at linkBps in each direction. Loopback with this proxy is a
// controlled simulation, not a WAN measurement.
type df22Net struct {
	upstream string
	rtt      atomic.Int64 // nanoseconds
	linkBps  atomic.Int64 // bytes per second per direction; 0: unshaped
	down, up df22Bucket
	requests atomic.Int64
	gets     atomic.Int64
	bytesIn  atomic.Int64 // response bodies to the store
	bytesOut atomic.Int64 // request bodies from the store
	client   *http.Client
}

type df22Bucket struct {
	mu   sync.Mutex
	next time.Time
}

// wait reserves n bytes of a link of rate bps and sleeps until they have passed.
func (b *df22Bucket) wait(n int, bps int64) {
	if bps <= 0 || n <= 0 {
		return
	}
	b.mu.Lock()
	now := time.Now()
	if b.next.Before(now) {
		b.next = now
	}
	b.next = b.next.Add(time.Duration(float64(n) / float64(bps) * float64(time.Second)))
	until := b.next
	b.mu.Unlock()
	time.Sleep(time.Until(until))
}

func newDF22Net(upstream string) *df22Net {
	return &df22Net{upstream: upstream, client: &http.Client{Transport: &http.Transport{MaxIdleConnsPerHost: 64}}}
}

func (n *df22Net) set(rtt time.Duration, mbit int) {
	n.rtt.Store(int64(rtt))
	n.linkBps.Store(int64(mbit) * 1_000_000 / 8)
}

func (n *df22Net) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	n.requests.Add(1)
	if r.Method == http.MethodGet {
		n.gets.Add(1)
	}
	body, _ := io.ReadAll(r.Body)
	n.bytesOut.Add(int64(len(body)))
	n.up.wait(len(body), n.linkBps.Load())
	time.Sleep(time.Duration(n.rtt.Load()))
	out, _ := http.NewRequestWithContext(r.Context(), r.Method, n.upstream+r.URL.RequestURI(), bytes.NewReader(body))
	out.Header = r.Header.Clone()
	out.Host = r.Host
	resp, err := n.client.Do(out)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()
	for k, v := range resp.Header {
		w.Header()[k] = v
	}
	w.WriteHeader(resp.StatusCode)
	buf := make([]byte, 32<<10)
	for {
		k, err := resp.Body.Read(buf)
		if k > 0 {
			n.down.wait(k, n.linkBps.Load())
			n.bytesIn.Add(int64(k))
			if _, werr := w.Write(buf[:k]); werr != nil {
				return
			}
		}
		if err != nil {
			return
		}
	}
}

// df22Receipts appends cells to the receipts file and remembers which exist.
type df22Receipts struct {
	path string
	have map[string]bool
}

func openDF22Receipts(t *testing.T) *df22Receipts {
	path := os.Getenv("ZEROS3_DF22_OUT")
	if path == "" {
		path = filepath.Join(t.TempDir(), "receipts.jsonl")
	}
	r := &df22Receipts{path: path, have: map[string]bool{}}
	if f, err := os.Open(path); err == nil {
		sc := bufio.NewScanner(f)
		sc.Buffer(make([]byte, 1<<20), 1<<20)
		for sc.Scan() {
			var c struct{ Cell string }
			if json.Unmarshal(sc.Bytes(), &c) == nil {
				r.have[c.Cell] = true
			}
		}
		f.Close()
	}
	return r
}

func (r *df22Receipts) add(t *testing.T, cell string, v map[string]any) {
	v["Cell"], v["Revision"], v["Time"] = cell, os.Getenv("ZEROS3_DF22_REV"), time.Now().UTC().Format(time.RFC3339)
	data, _ := json.Marshal(v)
	f, err := os.OpenFile(r.path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	f.Write(append(data, '\n'))
	f.Close()
	r.have[cell] = true
	t.Logf("%s %s", cell, data)
}

func df22CPU() time.Duration {
	var ru syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &ru)
	return time.Duration(ru.Utime.Nano() + ru.Stime.Nano())
}

func df22Pct(d []time.Duration, p float64) float64 {
	if len(d) == 0 {
		return 0
	}
	s := slices.Clone(d)
	slices.Sort(s)
	return float64(s[min(len(s)-1, int(p*float64(len(s))))]) / 1e6
}

// df22Object is one object of a measured workload.
type df22Object struct {
	key  string
	size int64
}

// df22Corpus loads the workload: the DF20 histories in ZEROS3_DF22_CORPUS
// (families ingested oldest version first, so later versions reuse earlier
// packs), or a synthetic edit history otherwise.
func df22Corpus(t *testing.T, s *Store, set string) []df22Object {
	t.Helper()
	var objs []df22Object
	put := func(key string, body []byte) {
		if _, err := s.PutObject("b", key, body, "application/octet-stream", nil); err != nil {
			t.Fatal(err)
		}
		objs = append(objs, df22Object{key, int64(len(body))})
	}
	if dir := os.Getenv("ZEROS3_DF22_CORPUS"); dir != "" && set != "synthetic" {
		table, err := os.ReadFile("testing-harnesses/deep-frontier/DF20/fixtures.tsv")
		if err != nil {
			t.Fatal(err)
		}
		for _, line := range strings.Split(strings.TrimSpace(string(table)), "\n")[1:] {
			f := strings.Split(line, "\t")
			if f[2] != set && set != "all" {
				continue
			}
			body, err := os.ReadFile(filepath.Join(dir, f[0]))
			if err != nil {
				t.Fatal(err)
			}
			put(f[0], body)
		}
		return objs
	}
	rng := rand.New(rand.NewPCG(2022, 7))
	random := func(n int) []byte {
		b := make([]byte, n)
		for i := range b {
			b[i] = byte(rng.Uint32())
		}
		return b
	}
	for fam := range 4 {
		cur := random(6 << 20)
		for v := range 6 {
			if v > 0 {
				next := slices.Clone(cur)
				for range 4 {
					off := rng.IntN(len(next) - 64<<10)
					copy(next[off:], random(32<<10))
					at := rng.IntN(len(next))
					next = slices.Concat(next[:at], random(8<<10), next[at:])
				}
				cur = next
			}
			put(fmt.Sprintf("fam%d/v%d", fam, v), cur)
		}
	}
	return objs
}

// df22Fixture builds a store whose packs are all offloaded through the
// simulated network, and returns its directory and objects.
func df22Fixture(t *testing.T, set string) (string, []df22Object, *df22Net, RemoteOffloadReport) {
	t.Helper()
	r := newDF22Remote(t)
	net := newDF22Net(r.url)
	proxy := httptest.NewServer(net)
	t.Cleanup(proxy.Close)
	dir := t.TempDir()
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.CreateBucket("b"); err != nil {
		t.Fatal(err)
	}
	objs := df22Corpus(t, s, set)
	s.Close()
	if _, err := tierMove(dir, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true}); err != nil {
		t.Fatal(err)
	}
	if err := RemoteInit(dir, remoteConfig{Endpoint: proxy.URL, Bucket: r.bucket, Region: "us-east-1"}); err != nil {
		t.Fatal(err)
	}
	s, err = OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	opt := DefaultRemoteOffloadOptions()
	opt.Apply = true
	if v := os.Getenv("ZEROS3_DF22_BUNDLE_BELOW"); v != "" {
		fmt.Sscan(v, &opt.BundleBelow)
	}
	rep, err := s.remoteOffload(opt)
	if err != nil {
		t.Fatal(err)
	}
	s.Close()
	return dir, objs, net, rep
}

// df22Config is one setting of the remote read tunables.
type df22Config struct {
	name               string
	page, cache, gap   int64
	ahead, maxGet      int64
	fanout             int
	runStored, pipeRun int
	adaptive           bool // DF23: read-ahead and gaps follow the measured link
}

// df22Default is the engine's DF22 operating point; "pilot" is the first
// candidate (64 KiB pages, 16 MiB read-ahead) it replaced.
var df22Default = df22Config{name: "default", page: 16 << 10, cache: 64 << 20, gap: 256 << 10, ahead: 4 << 20, maxGet: 8 << 20, fanout: 8}

func (c df22Config) apply(t *testing.T) {
	old := []any{remotePageBytes, remoteCacheBytes, remoteGapBytes, remoteAheadBytes, remoteMaxGetBytes, remoteFanout}
	remotePageBytes, remoteCacheBytes, remoteGapBytes, remoteAheadBytes, remoteMaxGetBytes, remoteFanout = c.page, c.cache, c.gap, c.ahead, c.maxGet, c.fanout
	oldAdaptive := remoteAdaptive
	remoteAdaptive = c.adaptive
	t.Cleanup(func() {
		remoteAdaptive = oldAdaptive
		remotePageBytes, remoteCacheBytes, remoteGapBytes = old[0].(int64), old[1].(int64), old[2].(int64)
		remoteAheadBytes, remoteMaxGetBytes, remoteFanout = old[3].(int64), old[4].(int64), old[5].(int)
	})
}

func df22Configs() map[string]df22Config {
	m := map[string]df22Config{}
	add := func(name string, f func(*df22Config)) {
		c := df22Default
		c.name = name
		f(&c)
		m[name] = c
	}
	// naive: every ReadAt one exact ranged GET, the DF21 zero-gap model.
	add("naive", func(c *df22Config) { c.cache, c.ahead, c.gap = 0, 0, 0 })
	add("cache", func(c *df22Config) { c.ahead = 0 })
	add("default", func(c *df22Config) {}) // DF22's fixed operating point
	add("adaptive", func(c *df22Config) { c.adaptive = true })
	add("pilot", func(c *df22Config) { c.page, c.ahead = 64<<10, 16<<20 })
	add("gap0", func(c *df22Config) { c.gap = 0 })
	add("gap64k", func(c *df22Config) { c.gap = 64 << 10 })
	add("gap1m", func(c *df22Config) { c.gap = 1 << 20 })
	add("page16k", func(c *df22Config) { c.page = 16 << 10 })
	add("page256k", func(c *df22Config) { c.page = 256 << 10 })
	add("fanout2", func(c *df22Config) { c.fanout = 2 })
	add("fanout16", func(c *df22Config) { c.fanout = 16 })
	add("ahead4m", func(c *df22Config) { c.ahead = 4 << 20 })
	return m
}

func df22ReadRange(s *Store, key string, lo, hi int64) (int64, error) {
	entry, sm, err := s.headServed("b", key)
	if err != nil {
		return 0, err
	}
	hi = min(hi, entry.size-1)
	rd := s.newStreamReader(sm, byteRange{lo, hi})
	defer rd.close()
	var n int64
	for {
		d, err := rd.next()
		if err == io.EOF {
			return n, nil
		}
		if err != nil {
			return n, err
		}
		n += int64(len(d))
	}
}

// TestDF22BenchRemoteReads measures one workload under the configurations
// and networks named by ZEROS3_DF22_CONFIGS and ZEROS3_DF22_NETS
// ("rtt_ms:mbit,...").
func TestDF22BenchRemoteReads(t *testing.T) {
	if os.Getenv("ZEROS3_DF22_BENCH") != "1" {
		t.Skip("set ZEROS3_DF22_BENCH=1")
	}
	set := cmpOr(os.Getenv("ZEROS3_DF22_SET"), "synthetic")
	rec := openDF22Receipts(t)
	dir, objs, net, rep := df22Fixture(t, set)
	var logical int64
	for _, o := range objs {
		logical += o.size
	}
	rec.add(t, fmt.Sprintf("fixture/%s/%d", set, time.Now().UnixNano()), map[string]any{"Set": set, "Objects": len(objs), "Logical": logical, "Offload": rep})
	configs := df22Configs()
	names := strings.Split(cmpOr(os.Getenv("ZEROS3_DF22_CONFIGS"), "naive,cache,default"), ",")
	nets := strings.Split(cmpOr(os.Getenv("ZEROS3_DF22_NETS"), "20:100"), ",")
	ops := strings.Split(cmpOr(os.Getenv("ZEROS3_DF22_OPS"), "whole,r4k,r64k,r1m,zipf"), ",")
	samples := 150
	fmt.Sscan(cmpOr(os.Getenv("ZEROS3_DF22_SAMPLES"), "150"), &samples)
	for _, nv := range nets {
		var rttMS, mbit int
		fmt.Sscanf(nv, "%d:%d", &rttMS, &mbit)
		for _, name := range names {
			cfg, ok := configs[name]
			if !ok {
				t.Fatalf("unknown config %s", name)
			}
			for _, op := range ops {
				cell := fmt.Sprintf("read/%s/%s/rtt%d-%dmbit/%s", set, name, rttMS, mbit, op)
				if rec.have[cell] {
					continue
				}
				t.Run(strings.ReplaceAll(cell, "/", "_"), func(t *testing.T) {
					cfg.apply(t)
					net.set(0, 0)
					s, err := OpenStore(dir)
					if err != nil {
						t.Fatal(err)
					}
					defer s.Close()
					rs, err := remoteStoreFor(dir)
					if err != nil {
						t.Fatal(err)
					}
					net.set(time.Duration(rttMS)*time.Millisecond, mbit)
					rng := mrand.New(mrand.NewSource(int64(len(op)) * 7919))
					zipf := mrand.NewZipf(rng, 1.2, 1, uint64(len(objs)-1))
					type sample struct {
						key    string
						lo, hi int64
					}
					var plan []sample
					switch op {
					case "whole":
						for _, o := range objs {
							plan = append(plan, sample{o.key, 0, o.size - 1})
						}
					case "zipf":
						for range samples {
							o := objs[zipf.Uint64()]
							lo := (rng.Int63n(max(1, o.size/(64<<10)))) * (64 << 10)
							plan = append(plan, sample{o.key, lo, lo + 64<<10 - 1})
						}
					default:
						var size int64 = map[string]int64{"r4k": 4 << 10, "r64k": 64 << 10, "r1m": 1 << 20}[op]
						for range samples {
							o := objs[rng.Intn(len(objs))]
							lo := rng.Int63n(max(1, o.size-size))
							plan = append(plan, sample{o.key, lo, lo + size - 1})
						}
					}
					before, req0, in0 := rs.snapshot(), net.requests.Load(), net.bytesIn.Load()
					var ms runtime.MemStats
					runtime.ReadMemStats(&ms)
					alloc0, cpu0, t0 := ms.TotalAlloc, df22CPU(), time.Now()
					var lat []time.Duration
					var useful int64
					for _, p := range plan {
						st := time.Now()
						n, err := df22ReadRange(s, p.key, p.lo, p.hi)
						if err != nil {
							t.Fatal(err)
						}
						lat = append(lat, time.Since(st))
						useful += n
					}
					wall := time.Since(t0)
					runtime.ReadMemStats(&ms)
					d := remoteStatsDelta(rs.snapshot(), before)
					inBytes := net.bytesIn.Load() - in0
					rec.add(t, cell, map[string]any{"Set": set, "Config": name, "RTTms": rttMS, "Mbit": mbit, "Op": op, "N": len(plan),
						"P50ms": df22Pct(lat, .5), "P95ms": df22Pct(lat, .95), "P99ms": df22Pct(lat, .99), "MaxMs": df22Pct(lat, 1),
						"WallMs": wall.Milliseconds(), "MBps": float64(useful) / wall.Seconds() / 1e6,
						"Gets": d.Gets, "GetBytes": d.GetBytes, "NetRequests": net.requests.Load() - req0, "NetBytesIn": inBytes,
						"Useful": useful, "Overfetch": float64(inBytes) / float64(max(1, useful)), "GetsPerOp": float64(d.Gets) / float64(len(plan)),
						"PageHits": d.PageHits, "PageMisses": d.PageMisses, "Waits": d.Waits, "Evictions": d.Evictions, "Retries": d.Retries,
						"CacheBytes": d.CacheBytes, "CPUms": (df22CPU() - cpu0).Milliseconds(), "AllocMB": float64(ms.TotalAlloc-alloc0) / 1e6})
				})
			}
		}
	}
}

// TestDF22BenchOpen measures opening a store whose packs are offloaded, with
// the index stubs (the engine) and with the index read remotely too (the
// naive control), against the same store with local packs.
func TestDF22BenchOpen(t *testing.T) {
	if os.Getenv("ZEROS3_DF22_BENCH") != "1" {
		t.Skip("set ZEROS3_DF22_BENCH=1")
	}
	rec := openDF22Receipts(t)
	packs := 400
	fmt.Sscan(cmpOr(os.Getenv("ZEROS3_DF22_OPEN_PACKS"), "400"), &packs)
	r := newDF22Remote(t)
	net := newDF22Net(r.url)
	proxy := httptest.NewServer(net)
	t.Cleanup(proxy.Close)
	old := smallObjectSegments
	smallObjectSegments = false // one arrival pack per object, the DF21 small-pack case
	t.Cleanup(func() { smallObjectSegments = old })
	dir := t.TempDir()
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	s.CreateBucket("b")
	rng := rand.New(rand.NewPCG(4, 4))
	body := make([]byte, 300<<10)
	for i := range packs {
		for k := range body {
			body[k] = byte(rng.Uint32())
		}
		if _, err := s.PutObject("b", fmt.Sprintf("o%05d", i), body, "", nil); err != nil {
			t.Fatal(err)
		}
	}
	s.Close()
	if _, err := tierMove(dir, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true}); err != nil {
		t.Fatal(err)
	}
	timeOpen := func() (time.Duration, int64, int64) {
		req0, in0 := net.requests.Load(), net.bytesIn.Load()
		t0 := time.Now()
		s, err := OpenStore(dir)
		if err != nil {
			t.Fatal(err)
		}
		d := time.Since(t0)
		s.Close()
		return d, net.requests.Load() - req0, net.bytesIn.Load() - in0
	}
	timeOpen()
	local, _, _ := timeOpen()
	if err := RemoteInit(dir, remoteConfig{Endpoint: proxy.URL, Bucket: r.bucket, Region: "us-east-1"}); err != nil {
		t.Fatal(err)
	}
	s, _ = OpenStore(dir)
	opt := DefaultRemoteOffloadOptions()
	opt.Apply, opt.BundleBelow = true, 0
	rep, err := s.remoteOffload(opt)
	if err != nil {
		t.Fatal(err)
	}
	st := s.remoteStatus()
	s.Close()
	for _, rtt := range []int{0, 20, 50} {
		net.set(time.Duration(rtt)*time.Millisecond, 100)
		stub, stubReq, stubBytes := timeOpen()
		remoteIndexRemote = true
		naive, naiveReq, naiveBytes := timeOpen()
		remoteIndexRemote = false
		rec.add(t, fmt.Sprintf("open/packs%d/rtt%d", st.RemotePacks, rtt), map[string]any{"Packs": st.RemotePacks, "KeptMetadata": rep.KeptMetadata,
			"RTTms": rtt, "Mbit": 100, "LocalMs": local.Seconds() * 1e3, "StubMs": stub.Seconds() * 1e3, "StubRequests": stubReq, "StubBytes": stubBytes,
			"NaiveMs": naive.Seconds() * 1e3, "NaiveRequests": naiveReq, "NaiveBytes": naiveBytes, "StubAllocated": st.StubBytes, "RemotePackBytes": st.RemoteBytes})
	}
	net.set(0, 0)
	_ = sort.Ints
}

func cmpOr(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

// df22Peer is one replication endpoint behind its own simulated network.
type df22Peer struct {
	lab *authLab
	net *df22Net
	cfg syncClientConfig
}

func newDF22Peer(t *testing.T, label string) *df22Peer {
	t.Helper()
	l := newAuthLab(t)
	c := Credentials{AccessKeyID: label + "-df22", SecretAccessKey: label + "-df22-local-fixture"}
	srv := NewServer(l.s, c, defaultRegion)
	srv.projections = &projectionCache{}
	direct := httptest.NewServer(srv)
	t.Cleanup(direct.Close)
	net := newDF22Net(direct.URL)
	proxy := httptest.NewServer(net)
	t.Cleanup(proxy.Close)
	return &df22Peer{lab: l, net: net, cfg: syncClientConfig{Endpoint: proxy.URL, Bucket: "b", Creds: c, Region: defaultRegion}}
}

func df22NamespaceBody(i, version int) []byte {
	size := 8 << 10
	if i%4 == 0 {
		size = 256 << 10
	}
	return genRandomBytes(int64(i*1009+version*7), size)
}

// TestDF22BenchReplication compares recursive replication lanes under RTT:
// per-object M8C, native batches (-protocol3) and warm or cold FB-16
// projections, over the change scenarios of DF22's plan.
func TestDF22BenchReplication(t *testing.T) {
	if os.Getenv("ZEROS3_DF22_BENCH") != "1" {
		t.Skip("set ZEROS3_DF22_BENCH=1")
	}
	rec := openDF22Receipts(t)
	objects := 400
	fmt.Sscan(cmpOr(os.Getenv("ZEROS3_DF22_NS_OBJECTS"), "400"), &objects)
	lanes := strings.Split(cmpOr(os.Getenv("ZEROS3_DF22_LANES"), "m8c,p3,p3inc,p3inccold"), ",")
	scenarios := strings.Split(cmpOr(os.Getenv("ZEROS3_DF22_SCENARIOS"), "empty,identical,one,few,meta,add"), ",")
	nets := strings.Split(cmpOr(os.Getenv("ZEROS3_DF22_NETS"), "0:0,20:100,50:100"), ",")
	for _, nv := range nets {
		var rttMS, mbit int
		fmt.Sscanf(nv, "%d:%d", &rttMS, &mbit)
		for _, sc := range scenarios {
			for _, lane := range lanes {
				cell := fmt.Sprintf("repl/n%d/%s/%s/rtt%d-%dmbit", objects, sc, lane, rttMS, mbit)
				if rec.have[cell] {
					continue
				}
				t.Run(strings.ReplaceAll(cell, "/", "_"), func(t *testing.T) {
					src, dst := newDF22Peer(t, "from"), newDF22Peer(t, "to")
					for i := range objects {
						src.lab.put(fmt.Sprintf("k/%05d", i), df22NamespaceBody(i, 0))
						if sc != "empty" {
							dst.lab.put(fmt.Sprintf("k/%05d", i), df22NamespaceBody(i, 0))
						}
					}
					cfg := namespaceReplicateConfig{Source: src.cfg, Dest: dst.cfg, IfUnchanged: true,
						NativeBatch: lane != "m8c", Incremental: strings.HasPrefix(lane, "p3inc")}
					if lane == "p3inc" { // warm: both servers already hold the projection
						if _, _, err := namespaceReplicationObjects(cfg); err != nil {
							t.Fatal(err)
						}
					}
					changed := map[string]bool{}
					switch sc {
					case "one", "few":
						n := map[string]int{"one": 1, "few": objects / 20}[sc]
						for i := range n {
							k := i * (objects / max(1, n))
							key := fmt.Sprintf("k/%05d", k)
							src.lab.put(key, df22NamespaceBody(k, 1))
							changed[key] = true
						}
					case "meta":
						for i := range objects / 40 {
							key := fmt.Sprintf("k/%05d", i*40)
							if _, err := src.lab.s.PutObject("b", key, df22NamespaceBody(i*40, 0), "text/plain", map[string]string{"rev": "2"}); err != nil {
								t.Fatal(err)
							}
							changed[key] = true
						}
					case "add":
						for i := range objects / 20 {
							key := fmt.Sprintf("k/new%05d", i)
							src.lab.put(key, df22NamespaceBody(objects+i, 0))
							changed[key] = true
						}
					}
					for _, p := range []*df22Peer{src, dst} {
						p.net.set(time.Duration(rttMS)*time.Millisecond, mbit)
					}
					reqs := func() int64 { return src.net.requests.Load() + dst.net.requests.Load() }
					r0, sIn0, dOut0 := reqs(), src.net.bytesIn.Load(), dst.net.bytesOut.Load()
					sr0, dr0 := src.net.requests.Load(), dst.net.requests.Load()
					sOut0, dIn0 := src.net.bytesOut.Load(), dst.net.bytesIn.Load()
					cpu0, t0 := df22CPU(), time.Now()
					result, err := replicateNamespace(cfg)
					wall := time.Since(t0)
					if err != nil || !result.OK() {
						t.Fatalf("replicate: %+v %v", result, err)
					}
					for key, want := range src.lab.want {
						_, got, err := dst.lab.s.GetObject("b", key)
						if err != nil || !bytes.Equal(got, want) {
							t.Fatalf("%s differs after replication (%v)", key, err)
						}
					}
					rec.add(t, cell, map[string]any{"Objects": objects, "Scenario": sc, "Lane": lane, "RTTms": rttMS, "Mbit": mbit, "Changed": len(changed),
						"WallMs": float64(wall.Microseconds()) / 1e3, "Requests": reqs() - r0,
						"SourceRequests": src.net.requests.Load() - sr0, "DestRequests": dst.net.requests.Load() - dr0,
						"SourceDown": src.net.bytesIn.Load() - sIn0, "SourceUp": src.net.bytesOut.Load() - sOut0,
						"DestDown": dst.net.bytesIn.Load() - dIn0, "DestUp": dst.net.bytesOut.Load() - dOut0,
						"Discovered": result.Discovered, "Replicated": result.Replicated, "Unchanged": result.Stats.Unchanged,
						"UploadedBytes": result.Stats.UploadedBytes, "CPUmsAllProcesses": (df22CPU() - cpu0).Milliseconds()})
				})
			}
		}
	}
}

// TestDF22BenchSizing measures remote object grouping over an authentic
// history (ZEROS3_DF22_CORPUS, set ZEROS3_DF22_SET) ingested in release order
// across families: object count, write amplification, GETs per whole read,
// and the dead bytes each policy retains remotely after pruning to the last
// two versions (or deleting every other family) and collecting. "time8m"
// ignores the owning-root cohorts and groups by arrival time alone.
func TestDF22BenchSizing(t *testing.T) {
	set := cmpOr(os.Getenv("ZEROS3_DF22_SET"), "dev")
	if os.Getenv("ZEROS3_DF22_BENCH") != "1" || os.Getenv("ZEROS3_DF22_CORPUS") == "" && set != "synthetic" {
		t.Skip("set ZEROS3_DF22_BENCH=1 and ZEROS3_DF22_CORPUS")
	}
	rec := openDF22Receipts(t)
	// Small objects and small version deltas form arrival packs of their own
	// (no segments), the DF21 condition under which small packs dominate.
	oldSeg := smallObjectSegments
	smallObjectSegments = false
	t.Cleanup(func() { smallObjectSegments = oldSeg })
	families := map[string][]string{}
	bodies := map[string][]byte{}
	var order []string
	if set == "synthetic" {
		// Eight families of eight releases: each release overwrites and
		// inserts a few small regions, so its new chunks fill a sub-MiB pack.
		rng := rand.New(rand.NewPCG(2203, 1))
		random := func(n int) []byte {
			b := make([]byte, n)
			for i := range b {
				b[i] = byte(rng.Uint32())
			}
			return b
		}
		for f := range 8 {
			fam := fmt.Sprintf("fam%d", f)
			order = append(order, fam)
			cur := random(2<<20 + f*(256<<10))
			for v := range 8 {
				if v > 0 {
					cur = slices.Clone(cur)
					for range 3 {
						copy(cur[rng.IntN(len(cur)-(48<<10)):], random(48<<10))
					}
				}
				name := fmt.Sprintf("%s-v%d", fam, v)
				families[fam] = append(families[fam], name)
				bodies[name] = cur
			}
		}
	} else {
		table, err := os.ReadFile("testing-harnesses/deep-frontier/DF20/fixtures.tsv")
		if err != nil {
			t.Fatal(err)
		}
		for _, line := range strings.Split(strings.TrimSpace(string(table)), "\n")[1:] {
			f := strings.Split(line, "\t")
			if f[2] != set {
				continue
			}
			if _, ok := families[f[1]]; !ok {
				order = append(order, f[1])
			}
			families[f[1]] = append(families[f[1]], f[0])
		}
	}
	type policy struct {
		name          string
		below, target int64
		mixed         bool
	}
	for _, p := range []policy{{"separate", 0, 0, false}, {"bundle1m", 1 << 20, 1 << 20, false}, {"bundle4m", 1 << 20, 4 << 20, false},
		{"bundle8m", 1 << 20, 8 << 20, false}, {"time8m", 1 << 20, 8 << 20, true}} {
		prune := cmpOr(os.Getenv("ZEROS3_DF22_PRUNE"), "keep2")
		cell := fmt.Sprintf("sizing/%s/%s", set, p.name)
		if prune != "keep2" {
			cell += "/" + prune
		}
		if rec.have[cell] {
			continue
		}
		t.Run(p.name, func(t *testing.T) {
			r := newDF22Remote(t)
			net := newDF22Net(r.url)
			proxy := httptest.NewServer(net)
			defer proxy.Close()
			dir := t.TempDir()
			s, err := OpenStore(dir)
			if err != nil {
				t.Fatal(err)
			}
			s.CreateBucket("b")
			latest := map[string][]byte{}
			for v := 0; ; v++ {
				any := false
				for _, fam := range order {
					if v >= len(families[fam]) {
						continue
					}
					any = true
					body, ok := bodies[families[fam][v]]
					if !ok {
						var err error
						if body, err = os.ReadFile(filepath.Join(os.Getenv("ZEROS3_DF22_CORPUS"), families[fam][v])); err != nil {
							t.Fatal(err)
						}
					}
					if _, err := s.PutObject("b", fam, body, "", nil); err != nil {
						t.Fatal(err)
					}
					latest[fam] = body
				}
				if !any {
					break
				}
			}
			s.Close()
			if _, err := tierMove(dir, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true}); err != nil {
				t.Fatal(err)
			}
			packs, _ := filepath.Glob(filepath.Join(tierPackDir(dir, tierCold), "*.pack"))
			var sizes []int64
			for _, path := range packs {
				fi, _ := os.Stat(path)
				sizes = append(sizes, fi.Size())
			}
			slices.Sort(sizes)
			small := 0
			for _, sz := range sizes {
				if sz < 1<<20 {
					small++
				}
			}
			if err := RemoteInit(dir, remoteConfig{Endpoint: proxy.URL, Bucket: r.bucket, Region: "us-east-1"}); err != nil {
				t.Fatal(err)
			}
			df38Manage(t, dir)
			s, _ = OpenStore(dir)
			opt := RemoteOffloadOptions{Apply: true, BundleBelow: p.below, BundleTarget: p.target, BundleSpan: 24 * time.Hour, ignoreCohorts: p.mixed}
			off, err := s.remoteOffload(opt)
			if err != nil {
				t.Fatal(err)
			}
			s.Close()
			// Whole reads of the latest versions from a cold cache.
			s, _ = OpenStore(dir)
			rs, _ := remoteStoreFor(dir)
			net.set(20*time.Millisecond, 100)
			b0, t0 := rs.snapshot(), time.Now()
			for fam, want := range latest {
				entry, sm, _ := s.headServed("b", fam)
				rd := s.newStreamReader(sm, byteRange{0, entry.size - 1})
				var got []byte
				for {
					d, err := rd.next()
					if err != nil {
						if err != io.EOF {
							t.Fatal(err)
						}
						break
					}
					got = append(got, d...)
				}
				rd.close()
				if !bytes.Equal(got, want) {
					t.Fatalf("%s differs", fam)
				}
			}
			readWall, rd := time.Since(t0), remoteStatsDelta(rs.snapshot(), b0)
			net.set(0, 0)
			s.Close()
			two, zero := 2, 0
			if prune == "families" { // every other family is deleted with its whole history
				s, _ = OpenStore(dir)
				for i, fam := range order {
					if i%2 == 0 {
						if err := s.DeleteObject("b", fam); err != nil {
							t.Fatal(err)
						}
						delete(latest, fam)
					}
				}
				s.Close()
				for i, fam := range order {
					if i%2 == 0 {
						if _, err := pruneHistoryStore(dir, historyPruneOptions{Bucket: "b", Key: fam, KeepLast: &zero}, true); err != nil {
							t.Fatal(err)
						}
					}
				}
			}
			if _, err := pruneHistoryStore(dir, historyPruneOptions{Bucket: "b", KeepLast: &two}, true); err != nil {
				t.Fatal(err)
			}
			if _, err := gcCollect(dir, true); err != nil {
				t.Fatal(err)
			}
			s, _ = OpenStore(dir)
			defer s.Close()
			col, err := s.remoteCollect(0, true)
			if err != nil {
				t.Fatal(err)
			}
			objs, err := rs.list(t.Context(), "")
			if err != nil {
				t.Fatal(err)
			}
			var remoteBytes int64
			for _, o := range objs {
				remoteBytes += o.Size
			}
			st := s.remoteStatus()
			rec.add(t, cell, map[string]any{"Set": set, "Policy": p.name, "Packs": len(sizes), "PacksUnder1MiB": small,
				"PackMedian": sizes[len(sizes)/2], "Offload": off, "WriteAmp": float64(off.ObjectBytes+off.VerifyBytes) / float64(max(1, off.PackBytes)),
				"ReadGets": rd.Gets, "ReadGetBytes": rd.GetBytes, "ReadWallMs": readWall.Milliseconds(), "Latest": len(latest),
				"DeletedObjects": len(col.Deleted), "RemoteObjectsAfter": len(objs), "RemoteBytesAfter": remoteBytes,
				"Prune": prune, "LivePackBytesAfter": st.RemoteBytes, "DeadRemoteBytes": remoteBytes - st.RemoteBytes, "RemotePacksAfter": st.RemotePacks})
		})
	}
}
