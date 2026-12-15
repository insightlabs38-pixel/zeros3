//go:build f36lab

// F36 lab: remote cold-tier lifecycle under history, prune and cleaning.
// Research only. Run: F36_CFG='{"workload":"edit",...}' go test -tags f36lab -run TestF36Lifecycle -v
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"math"
	"math/rand/v2"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

type f36Cfg struct {
	Workload string  `json:"workload"`
	Seed     uint64  `json:"seed"`
	Steps    int     `json:"steps"`
	Keep     int     `json:"keep"` // keep-last retention (current + Keep older)
	Keys     int     `json:"keys"`
	Size     int     `json:"size"`
	Policy   string  `json:"policy"` // pin | never | thr | cb
	Thr      float64 `json:"thr"`    // thr: clean an object whose live fraction is below thr
	// cb: clean when s*D*min(H, age) > c*L (age in steps, H horizon steps, c/s ratio in steps)
	H        float64 `json:"h"`       // cb: horizon cap, steps
	K        float64 `json:"k"`       // cb: egress price / storage price per step
	MinDur   float64 `json:"min_dur"` // cb: minimum storage duration, steps
	R0       float64 `json:"r0"`      // cb: request cost of one cleaning, in byte-steps of storage
	RealDir  string  `json:"real_dir"`
	Bundle   int64   `json:"bundle_below"` // 0: engine default 1 MiB
	Target   int64   `json:"bundle_target"`
	Out      string  `json:"out"`
	Tag      string  `json:"tag"`
	Verify   bool    `json:"verify"` // deep verify + full read-back at the end
	ReadBack bool    `json:"read_back"`
	NoRaw    bool    `json:"no_raw"`
	Window   bool    `json:"window"` // retention: versions superseded within Keep steps (else keep-last Keep per key)
	Seals    int     `json:"seals"`  // seal points per step (small packs bundle within a step)
	Arm      string  `json:"arm"`
	RTTms    float64 `json:"rtt_ms"` // read-back link emulation: RTT
	Mbps     float64 `json:"mbps"`   // read-back link emulation: bandwidth
	// ProxyBin: path to the DF80 netproxy binary. When set, all endpoint
	// traffic goes over loopback TCP through that separate process
	// (category 2, network-emulated), unshaped during the lifecycle and
	// shaped to RTTms/Mbps during the read-back; else the read-back is
	// shaped in process by the endpoint middleware (category 3).
	ProxyBin string `json:"proxy_bin"`
}

type f36Obj struct {
	K     string // key suffix (first 12 hex of the name)
	S, L  int64  // size, record-level live physical bytes
	M, LM int    // members, live members
}

type f36Step struct {
	Tag, Workload, Policy, Arm string
	Seed                       uint64
	Thr                        float64
	Step                       int
	LogicalRetained            int64 // bytes of every retained version (current + history)
	LogicalCurrent             int64
	RemoteObjects              int
	RemoteBytes                int64 // LIST sum of payload objects
	RemoteLiveBytes            int64 // record-level live physical bytes in remote objects
	RemoteDeadBytes            int64
	Objs                       []f36Obj // per remote payload object
	Gets, GetBytes             int64
	Puts, PutBytes             int64
	Heads, Lists, Deletes      int64
	Posts                      int64
	CleanedObjects             int
	CleanedPacks               int
	CleanSize, CleanLive       int64
	CollectDeleted             int
	Passes                     int
	CandidatePacks             int
	BytesWritten               int64
	RewriteSourceBytes         int64
	PacksRetired               int
	LocalAlloc                 int64
	CPUms                      float64
	WallMs                     float64
	Err                        string `json:",omitempty"`
}

func f36Must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func f36CPU() float64 {
	var ru syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &ru)
	return float64(ru.Utime.Nano()+ru.Stime.Nano()) / 1e6
}

func f36Alloc(dir string) int64 {
	var n int64
	filepath.Walk(dir, func(p string, fi os.FileInfo, err error) error {
		if err == nil && !fi.IsDir() {
			if st, ok := fi.Sys().(*syscall.Stat_t); ok {
				n += st.Blocks * 512
			}
		}
		return nil
	})
	return n
}

// ---- endpoint -------------------------------------------------------------------

// f36MW wraps the in-process endpoint: a fixed delay per request and a paced
// response body emulate a link (category 3, simulated); hooks inject faults.
type f36MW struct {
	RTT      time.Duration
	BitsPerS float64
	Hook     func(w http.ResponseWriter, r *http.Request) bool // true: handled (fault injected)
	Reqs     atomic.Int64
	C        f36Counts
	Proxy    string // netproxy control URL when traffic goes through it
}

// f36Counts are counted at the endpoint: the truth whatever client instance
// issued a request.
type f36Counts struct {
	Gets, GetBytes, Puts, PutBytes, Heads, Lists, Deletes, Posts, Copies atomic.Int64
}

type f36Snap struct{ Gets, GetBytes, Puts, PutBytes, Heads, Lists, Deletes, Posts, Copies int64 }

func (c *f36Counts) snap() f36Snap {
	return f36Snap{c.Gets.Load(), c.GetBytes.Load(), c.Puts.Load(), c.PutBytes.Load(), c.Heads.Load(), c.Lists.Load(), c.Deletes.Load(), c.Posts.Load(), c.Copies.Load()}
}

func (a f36Snap) sub(b f36Snap) f36Snap {
	return f36Snap{a.Gets - b.Gets, a.GetBytes - b.GetBytes, a.Puts - b.Puts, a.PutBytes - b.PutBytes, a.Heads - b.Heads, a.Lists - b.Lists, a.Deletes - b.Deletes, a.Posts - b.Posts, a.Copies - b.Copies}
}

type f36Counting struct {
	http.ResponseWriter
	n *atomic.Int64
}

func (c f36Counting) Write(b []byte) (int, error) {
	n, err := c.ResponseWriter.Write(b)
	c.n.Add(int64(n))
	return n, err
}

type f36Paced struct {
	http.ResponseWriter
	bps float64
}

func (p f36Paced) Write(b []byte) (int, error) {
	for len(b) > 0 {
		n := min(len(b), 64<<10)
		time.Sleep(time.Duration(float64(n*8) / p.bps * float64(time.Second)))
		if _, err := p.ResponseWriter.Write(b[:n]); err != nil {
			return 0, err
		}
		b = b[n:]
	}
	return len(b), nil
}

func (m *f36MW) wrap(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		m.Reqs.Add(1)
		path := strings.TrimPrefix(r.URL.Path, "/")
		isObj := strings.Contains(path, "/")
		switch {
		case r.Method == http.MethodGet && !isObj:
			m.C.Lists.Add(1)
		case r.Method == http.MethodGet:
			m.C.Gets.Add(1)
			w = f36Counting{w, &m.C.GetBytes}
		case r.Method == http.MethodPut && r.Header.Get("x-amz-copy-source") != "":
			m.C.Copies.Add(1)
		case r.Method == http.MethodPut:
			m.C.Puts.Add(1)
			m.C.PutBytes.Add(max(r.ContentLength, 0))
		case r.Method == http.MethodHead:
			m.C.Heads.Add(1)
		case r.Method == http.MethodDelete:
			m.C.Deletes.Add(1)
		case r.Method == http.MethodPost:
			m.C.Posts.Add(1)
		}
		if m.Hook != nil && m.Hook(w, r) {
			return
		}
		if m.RTT > 0 {
			time.Sleep(m.RTT)
		}
		if m.BitsPerS > 0 {
			w = f36Paced{w, m.BitsPerS}
		}
		h.ServeHTTP(w, r)
	})
}

func f36NewRemote(t *testing.T, mw *f36MW) *df22Remote {
	t.Helper()
	oldDisk := remoteDiskCacheBytes
	remoteDiskCacheBytes = 0
	t.Cleanup(func() { remoteDiskCacheBytes = oldDisk })
	dir := t.TempDir()
	store, err := OpenStore(dir)
	f36Must(t, err)
	t.Cleanup(func() { store.Close() })
	f36Must(t, store.CreateBucket("remote-packs"))
	creds := Credentials{AccessKeyID: "AKIAF36LABREMOTEACCS1", SecretAccessKey: "F36LabRemoteSecretKeyForZeroS3Tests01234"}
	ts := httptest.NewServer(mw.wrap(NewServer(store, creds, "us-east-1")))
	t.Cleanup(ts.Close)
	t.Setenv("ZEROS3_REMOTE_ACCESS_KEY_ID", creds.AccessKeyID)
	t.Setenv("ZEROS3_REMOTE_SECRET_ACCESS_KEY", creds.SecretAccessKey)
	return &df22Remote{url: ts.URL, store: store, bucket: "remote-packs"}
}

// ---- workloads ---------------------------------------------------------------

type f36Work struct {
	rng    *rand.Rand
	cur    map[string][]byte
	next   int
	cfg    f36Cfg
	real   []string // real: version directories
	pool   [][]byte // fanout: shared blocks
	picks  map[string][]int
	counts map[string]int
}

func f36Rand(rng *rand.Rand, n int) []byte {
	b := make([]byte, n)
	for i := 0; i+8 <= n; i += 8 {
		v := rng.Uint64()
		for k := range 8 {
			b[i+k] = byte(v >> (8 * k))
		}
	}
	for i := n - n%8; i < n; i++ {
		b[i] = byte(rng.Uint32())
	}
	return b
}

func (w *f36Work) newKey(prefix string) string {
	w.next++
	return fmt.Sprintf("%s/%06d", prefix, w.next)
}

func (w *f36Work) fanBody(k string) []byte {
	var b []byte
	for _, i := range w.picks[k] {
		b = append(b, w.pool[i]...)
	}
	return append(b, f36Rand(w.rng, 8<<10)...)
}

// step returns the PUTs and DELETEs of step t (t=0 is the initial load).
func (w *f36Work) step(t int) (puts map[string][]byte, dels []string) {
	puts = map[string][]byte{}
	rng, c := w.rng, w.cfg
	keys := slices.Sorted(func(yield func(string) bool) {
		for k := range w.cur {
			if !yield(k) {
				return
			}
		}
	})
	switch c.Workload {
	case "edit": // localized edits to a fraction of keys
		if t == 0 {
			for range c.Keys {
				puts[w.newKey("e")] = f36Rand(rng, c.Size/2+rng.IntN(c.Size))
			}
			break
		}
		for _, k := range keys {
			if rng.Float64() >= 0.5 {
				continue
			}
			b := slices.Clone(w.cur[k])
			for range 1 + rng.IntN(4) {
				n := 4<<10 + rng.IntN(60<<10)
				off := rng.IntN(max(1, len(b)-n))
				if rng.IntN(3) == 0 { // insertion
					b = slices.Insert(b, off, f36Rand(rng, n)...)
				} else {
					copy(b[off:], f36Rand(rng, min(n, len(b)-off)))
				}
			}
			puts[k] = b
		}
	case "append": // log-like files: each version appends a tail
		if t == 0 {
			for range c.Keys {
				puts[w.newKey("a")] = f36Rand(rng, c.Size/4+rng.IntN(c.Size/4))
			}
			break
		}
		for _, k := range keys {
			if rng.Float64() < 0.7 {
				puts[k] = append(slices.Clone(w.cur[k]), f36Rand(rng, c.Size/8+rng.IntN(c.Size/4))...)
			}
		}
	case "churn": // whole-object rewrites, deletes and new keys
		if t == 0 {
			for range c.Keys {
				puts[w.newKey("c")] = f36Rand(rng, c.Size/2+rng.IntN(c.Size))
			}
			break
		}
		for _, k := range keys {
			switch r := rng.Float64(); {
			case r < 0.1:
				dels = append(dels, k)
			case r < 0.4:
				puts[k] = f36Rand(rng, c.Size/2+rng.IntN(c.Size))
			}
		}
		for range len(dels) {
			puts[w.newKey("c")] = f36Rand(rng, c.Size/2+rng.IntN(c.Size))
		}
	case "immutable": // large write-once objects, oldest-biased deletes
		if t == 0 {
			for range c.Keys {
				puts[w.newKey("i")] = f36Rand(rng, c.Size+rng.IntN(c.Size))
			}
			break
		}
		for _, k := range keys {
			if rng.Float64() < 0.15 {
				dels = append(dels, k)
			}
		}
		for range max(1, len(dels)) {
			puts[w.newKey("i")] = f36Rand(rng, c.Size+rng.IntN(c.Size))
		}
	case "fanout": // shared 64 KiB blocks referenced by many keys
		if t == 0 {
			for range 4 * c.Keys {
				w.pool = append(w.pool, f36Rand(rng, 64<<10))
			}
			w.picks = map[string][]int{}
			for range c.Keys {
				k := w.newKey("f")
				for range c.Size / (64 << 10) {
					w.picks[k] = append(w.picks[k], rng.IntN(len(w.pool)))
				}
				puts[k] = w.fanBody(k)
			}
			break
		}
		// retire some shared blocks for good: replace them in the pool
		for range len(w.pool) / 10 {
			w.pool[rng.IntN(len(w.pool))] = f36Rand(rng, 64<<10)
		}
		for _, k := range keys {
			if rng.Float64() < 0.5 {
				p := w.picks[k]
				for range 1 + len(p)/4 {
					p[rng.IntN(len(p))] = rng.IntN(len(w.pool))
				}
				puts[k] = w.fanBody(k)
			}
		}
	case "small": // many small objects (bundles)
		if t == 0 {
			for range c.Keys {
				puts[w.newKey("s")] = f36Rand(rng, 4<<10+rng.IntN(c.Size))
			}
			break
		}
		for _, k := range keys {
			switch r := rng.Float64(); {
			case r < 0.05:
				dels = append(dels, k)
			case r < 0.25:
				puts[k] = f36Rand(rng, 4<<10+rng.IntN(c.Size))
			}
		}
		for range len(dels) {
			puts[w.newKey("s")] = f36Rand(rng, 4<<10+rng.IntN(c.Size))
		}
	case "real": // versions of real files: RealDir/<step>/<file>
		if t >= len(w.real) {
			break
		}
		ents, err := os.ReadDir(w.real[t])
		if err != nil {
			panic(err)
		}
		seen := map[string]bool{}
		for _, e := range ents {
			b, err := os.ReadFile(filepath.Join(w.real[t], e.Name()))
			if err != nil {
				panic(err)
			}
			k := "r/" + e.Name()
			seen[k] = true
			if old, ok := w.cur[k]; !ok || string(old) != string(b) {
				puts[k] = b
			}
		}
		for _, k := range keys {
			if !seen[k] {
				dels = append(dels, k)
			}
		}
	default:
		panic("workload " + c.Workload)
	}
	for k, b := range puts {
		w.cur[k] = b
	}
	for _, k := range dels {
		delete(w.cur, k)
	}
	return puts, dels
}

// ---- lifecycle -----------------------------------------------------------------

func f36Policy(c f36Cfg, born map[string]int, now *int) func(o f36RemoteObject) bool {
	switch c.Policy {
	case "pin":
		return nil
	case "never":
		return func(f36RemoteObject) bool { return false }
	case "thr":
		return func(o f36RemoteObject) bool { return float64(o.LivePhysical) < c.Thr*float64(o.Size) }
	case "cb":
		// Economic, per object, in storage-weeks of one byte (prices divide out):
		// keeping costs dead*horizon; cleaning costs K*(1+1)*live (carry read plus
		// read-back verify of the new object, K = egress price / weekly storage
		// price) plus what deleting early forfeits, size*max(0, MinDur-age).
		// The horizon is the object's age (an object that survived a weeks is
		// expected to survive about a more), capped at H.
		return func(o f36RemoteObject) bool {
			age := 0.0
			if b, ok := born[path.Base(o.Key)]; ok {
				age = float64(*now - b)
			}
			h := math.Min(c.H, math.Max(age, 1))
			dead := float64(o.Size - o.LivePhysical)
			cost := c.K*2*float64(o.LivePhysical) + c.R0 + float64(o.Size)*math.Max(0, c.MinDur-age)
			return dead*h > cost
		}
	}
	panic("policy " + c.Policy)
}

func TestF36Lifecycle(t *testing.T) {
	var c f36Cfg
	f36Must(t, json.Unmarshal([]byte(os.Getenv("F36_CFG")), &c))
	if c.Steps == 0 {
		c.Steps = 12
	}
	out, err := os.OpenFile(c.Out, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	f36Must(t, err)
	defer out.Close()
	emit := func(st f36Step) {
		b, _ := json.Marshal(st)
		out.Write(append(b, '\n'))
	}

	mw := &f36MW{}
	r := f36NewRemote(t, mw) // in-process S3 endpoint, disk cache off
	if c.ProxyBin != "" {
		r.url, mw.Proxy = f36StartProxy(t, c.ProxyBin, r.url, filepath.Join(t.TempDir(), "proxy.jsonl"))
	}
	dir := t.TempDir()
	s0, err := OpenStore(dir)
	f36Must(t, err)
	f36Must(t, s0.CreateBucket("b"))
	f36Must(t, s0.Close())
	df22Init(t, dir, r, "f36")
	f36Must(t, saveTierPolicy(dir, tierPolicy{rules: []tierPolicyRule{{Scope: "current", Bucket: "b", Tier: "cold"}, {Scope: "history", Bucket: "b", Tier: "cold"}}}))
	oldGrace := remoteGrace
	remoteGrace = 0
	t.Cleanup(func() { remoteGrace = oldGrace })
	if c.Bundle > 0 {
		f36OffloadOverride = func(o *RemoteOffloadOptions) {
			o.BundleBelow = c.Bundle
			if c.Target > 0 {
				o.BundleTarget = c.Target
			}
		}
		t.Cleanup(func() { f36OffloadOverride = nil })
	}
	s, err := openStoreWith(dir, true, true, true)
	f36Must(t, err)
	defer func() { s.Close() }()
	reopen := func() { // cold: no handle, page or usage state survives
		f36Must(t, s.Close())
		closeRemoteStore(dir)
		s, err = openStoreWith(dir, true, true, true)
		f36Must(t, err)
	}

	born := map[string]int{}
	now := 0
	f36RemotePolicy = f36Policy(c, born, &now)
	t.Cleanup(func() { f36RemotePolicy, f36Usages, f36Selected = nil, nil, nil })
	w := &f36Work{rng: rand.New(rand.NewPCG(c.Seed, 36)), cur: map[string][]byte{}, cfg: c, counts: map[string]int{}}
	if c.Workload == "real" {
		ents, err := os.ReadDir(c.RealDir)
		f36Must(t, err)
		for _, e := range ents {
			w.real = append(w.real, filepath.Join(c.RealDir, e.Name()))
		}
		sort.Strings(w.real)
		if c.Steps > len(w.real) {
			c.Steps = len(w.real)
		}
	}
	base := time.Now().Add(-time.Duration(c.Steps+1) * 7 * 24 * time.Hour)
	stamped := map[string]bool{}
	var stepWall []time.Time
	versions := map[string][]int{} // key -> sizes of retained versions, newest last
	for step := 0; step < c.Steps; step++ {
		now = step
		rec := f36Step{Arm: c.Arm, Tag: c.Tag, Workload: c.Workload, Policy: c.Policy, Seed: c.Seed, Thr: c.Thr, Step: step}
		puts, dels := w.step(step)
		reopen() // cold caches: each step reads the remote as if a week had passed
		before := mw.C.snap()
		cpu0, wall0 := f36CPU(), time.Now()
		converge := func() {
			opt := defaultMaintOptions()
			opt.Placement, opt.Wait = true, time.Minute
			if c.NoRaw {
				opt.RecompressRaw = false
			}
			if c.Policy == "pin" {
				opt.MaxLivePercent = 50
			}
			for pass := 0; pass < 40; pass++ {
				rep, err := s.maintainOnline(context.Background(), opt)
				rec.Passes++
				if err != nil {
					rec.Err = err.Error()
					break
				}
				p := rep.Placement
				if os.Getenv("F36_DEBUG") != "" {
					b, _ := json.Marshal(rep)
					t.Logf("step %d pass %d: %s", step, pass, b)
				}
				if p == nil || p.PolicyError != "" || p.RemoteError != "" || p.OffloadError != "" || p.CollectError != "" {
					rec.Err = fmt.Sprintf("placement report: %+v", p)
					break
				}
				rec.CleanedPacks += p.CompactPacks
				rec.RewriteSourceBytes += rep.RewriteSourceBytes
				rec.PacksRetired += rep.PacksRetired
				rec.CandidatePacks += rep.CandidatePacks
				rec.BytesWritten += rep.BytesWritten
				rec.CleanedObjects += len(f36Selected)
				for _, o := range f36Selected {
					rec.CleanSize += o.Size
					rec.CleanLive += o.LivePhysical
				}
				f36Selected = nil
				if p.Collect != nil {
					rec.CollectDeleted += len(p.Collect.Deleted)
				}
				idle := rep.Deferred == "" && p.MisplacedPacks+p.CompactPacks == 0 && (p.Offload == nil || p.Offload.Packs == 0 && p.Offload.PendingPacks == 0)
				if idle && pass > 0 {
					break
				}
			}
		}
		stepWall = append(stepWall, time.Now())
		vt := base.Add(time.Duration(step) * 7 * 24 * time.Hour)
		stamp := func(i int) { // virtual time: weeks apart, seals minutes apart
			for _, p := range s.packSnap().packs {
				if !stamped[p.path] {
					stamped[p.path] = true
					at := vt.Add(time.Duration(i) * time.Minute)
					os.Chtimes(p.path, at, at)
				}
			}
		}
		keys := slices.Sorted(maps.Keys(puts))
		seals := max(1, c.Seals)
		for i, k := range keys {
			_, err := s.PutObject("b", k, puts[k], "application/octet-stream", nil)
			f36Must(t, err)
			versions[k] = append(versions[k], len(puts[k]))
			if seals > 1 && (i+1)%max(1, (len(keys)+seals-1)/seals) == 0 {
				s.sealSegments()
				stamp(i)
				converge() // a pass between write bursts (serve runs one an hour)
			}
		}
		for _, k := range dels {
			f36Must(t, s.DeleteObject("b", k))
			versions[k] = append(versions[k], 0)
		}
		if c.Keep >= 0 && step > 0 {
			if c.Window {
				// keep every version superseded within the last Keep steps
				if step-c.Keep >= 0 {
					for _, b := range s.bucketNames() {
						res, err := s.PlanHistoryPrune(historyPruneOptions{Bucket: b, OlderThan: time.Since(stepWall[step-c.Keep])})
						f36Must(t, err)
						if len(res.Versions) > 0 {
							f36Must(t, s.ApplyHistoryPrune(&res))
						}
					}
				}
			} else {
				s.maintPruneHistory(c.Keep)
				for k, v := range versions {
					if len(v) > c.Keep+1 {
						versions[k] = v[len(v)-c.Keep-1:]
					}
				}
			}
		}
		s.sealSegments()
		stamp(len(keys) + 1)
		converge()
		rec.CPUms, rec.WallMs = f36CPU()-cpu0, float64(time.Since(wall0).Microseconds())/1000
		d := mw.C.snap().sub(before)
		rec.Gets, rec.GetBytes, rec.Puts, rec.PutBytes = d.Gets, d.GetBytes, d.Puts, d.PutBytes
		rec.Heads, rec.Lists, rec.Deletes, rec.Posts = d.Heads, d.Lists, d.Deletes, d.Posts
		// remote state
		page, err := r.store.ListObjectsV2(r.bucket, "", "", "", 100000)
		f36Must(t, err)
		for _, o := range page.contents {
			if os.Getenv("F36_KEYS") != "" {
				t.Logf("step %d key %s %d", step, o.key, o.entry.size)
			}
			rec.RemoteObjects++
			rec.RemoteBytes += o.entry.size
			if _, ok := born[path.Base(o.key)]; !ok && !strings.Contains(o.key, "/meta/") {
				born[path.Base(o.key)] = step
			}
			if !strings.HasPrefix(o.key, "f36/") {
				t.Fatalf("object outside the lab prefix: %s", o.key)
			}
		}
		rr, err := s.reachabilityScan(false, nil)
		f36Must(t, err)
		st := s.packSnap()
		objs, _ := f36RemoteObjects(st, packUsagesForState(st, rr.liveSet()))
		for _, o := range objs {
			rec.RemoteLiveBytes += o.LivePhysical
			rec.RemoteDeadBytes += o.Size - o.LivePhysical
			k := path.Base(o.Key)
			rec.Objs = append(rec.Objs, f36Obj{K: k[:min(12, len(k))], S: o.Size, L: o.LivePhysical, M: o.Members, LM: o.LiveMembers})
		}
		sort.Slice(rec.Objs, func(i, j int) bool { return rec.Objs[i].K < rec.Objs[j].K })
		for k, v := range versions {
			for i, n := range v {
				rec.LogicalRetained += int64(n)
				if i == len(v)-1 {
					rec.LogicalCurrent += int64(n)
				}
			}
			if v[len(v)-1] == 0 && len(v) == 1 {
				delete(versions, k)
			}
		}
		rec.LocalAlloc = f36Alloc(dir)
		emit(rec)
		if rec.Err != "" {
			t.Fatalf("step %d: %s", step, rec.Err)
		}
	}
	// correctness: every current object reads back exactly; deep verify
	for k, want := range w.cur {
		got, err := df31Read(s, k)
		f36Must(t, err)
		if string(got) != string(want) {
			t.Fatalf("%s: content differs", k)
		}
	}
	if c.ReadBack {
		f36ReadBack(t, func() *Store { reopen(); return s }, w.cur, mw, c, emit2(out))
	}
	if c.Verify {
		res, err := s.Verify(true)
		f36Must(t, err)
		if !res.OK() {
			t.Fatalf("deep verify: %+v", res.Issues)
		}
	}
}

type f36Read struct {
	Tag, Workload, Policy, Kind, Arm string
	Seed                             uint64
	Key                              string
	Bytes                            int64 // logical bytes asked
	Gets, GetBytes                   int64
	Ms, TtfbMs                       float64
}

func emit2(out *os.File) func(any) {
	return func(v any) {
		b, _ := json.Marshal(v)
		out.Write(append(b, '\n'))
	}
}

// f36ReadBack reads every current object cold (memory cache reset, no disk
// cache): once whole and once as a 64 KiB range at a seeded offset.
func f36ReadBack(t *testing.T, cold func() *Store, cur map[string][]byte, mw *f36MW, c f36Cfg, emit func(any)) {
	rng := rand.New(rand.NewPCG(c.Seed, 99))
	if c.RTTms > 0 && mw.Proxy != "" {
		f36ProxySet(t, mw.Proxy, fmt.Sprintf(`{"rtt_ms":%g,"up_mbit":%g,"down_mbit":%g,"label":"read"}`, c.RTTms, c.Mbps, c.Mbps))
		defer f36ProxySet(t, mw.Proxy, `{}`)
	} else if c.RTTms > 0 {
		mw.RTT = time.Duration(c.RTTms * float64(time.Millisecond))
		mw.BitsPerS = c.Mbps * 1e6
		defer func() { mw.RTT, mw.BitsPerS = 0, 0 }()
	}
	for _, k := range slices.Sorted(maps.Keys(cur)) {
		want := cur[k]
		for _, kind := range []string{"full", "range64k"} {
			var br byteRange
			if kind == "full" {
				br = byteRange{0, int64(len(want)) - 1}
			} else {
				if len(want) <= 64<<10 {
					continue
				}
				off := int64(rng.IntN(len(want) - 64<<10))
				br = byteRange{off, off + 64<<10 - 1}
			}
			s := cold()
			b0 := mw.C.snap()
			t0 := time.Now()
			_, sm, err := s.headServed("b", k)
			f36Must(t, err)
			rd := s.openServedReader(sm, br)
			var got []byte
			var ttfb float64
			for {
				d, err := rd.next()
				if ttfb == 0 && len(d) > 0 {
					ttfb = float64(time.Since(t0).Microseconds()) / 1000
				}
				if err == io.EOF {
					break
				}
				f36Must(t, err)
				got = append(got, d...)
			}
			rd.close()
			ms := float64(time.Since(t0).Microseconds()) / 1000
			if string(got) != string(want[br.start:br.end+1]) {
				t.Fatalf("%s %s: content differs", k, kind)
			}
			d := mw.C.snap().sub(b0)
			emit(f36Read{Arm: c.Arm, Tag: c.Tag, Workload: c.Workload, Policy: c.Policy, Kind: kind, Seed: c.Seed, Key: k, Bytes: br.end - br.start + 1, Gets: d.Gets, GetBytes: d.GetBytes, Ms: ms, TtfbMs: ttfb})
		}
	}
}

// f36StartProxy runs the DF80 netproxy as a separate process in front of
// upstream and returns its data URL and control URL.
func f36StartProxy(t *testing.T, bin, upstream, logPath string) (string, string) {
	t.Helper()
	free := func() string {
		l, err := net.Listen("tcp", "127.0.0.1:0")
		f36Must(t, err)
		a := l.Addr().String()
		l.Close()
		return a
	}
	data, ctl := free(), free()
	cmd := exec.Command(bin, "-listen", data, "-control", ctl, "-upstream", upstream, "-log", logPath)
	cmd.Stderr = os.Stderr
	f36Must(t, cmd.Start())
	t.Cleanup(func() { cmd.Process.Kill(); cmd.Wait() })
	for range 100 {
		if c, err := net.Dial("tcp", data); err == nil {
			c.Close()
			if c2, err := net.Dial("tcp", ctl); err == nil {
				c2.Close()
				return "http://" + data, "http://" + ctl
			}
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("netproxy did not start")
	return "", ""
}

func f36ProxySet(t *testing.T, ctl, cfg string) {
	resp, err := http.Post(ctl+"/set", "application/json", strings.NewReader(cfg))
	f36Must(t, err)
	io.Copy(io.Discard, resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("netproxy set: %s", resp.Status)
	}
}
