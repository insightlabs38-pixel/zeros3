package main

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"fmt"
	"io"
	"io/fs"
	"math"
	"math/rand/v2"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"syscall"
	"testing"
	"time"
)

// df27CacheAlloc is the allocated size of the disposable plan cache.
func df27CacheAlloc(root string) int64 {
	var n int64
	filepath.WalkDir(filepath.Join(root, rgPlanCacheDir), func(_ string, d fs.DirEntry, err error) error {
		if err == nil && d.Type().IsRegular() {
			if fi, err := d.Info(); err == nil {
				if st, ok := fi.Sys().(*syscall.Stat_t); ok {
					n += st.Blocks * 512
				}
			}
		}
		return nil
	})
	return n
}

// TestDF27Lifecycle replays the DF20 histories of ZEROS3_DF27_SET from
// ZEROS3_DF27_ROOT over staggered epochs through signed PUTs, with the native
// scheduler (section 13d4) and maintenance runner on a virtual clock: one
// epoch is one hour, after which every due slice runs, then the hourly
// maintenance pass. ZEROS3_DF27_POLICY selects the scheduler:
//
//	none      no optimizer (maintenance only)
//	eager     settle 0: every changed family is optimized after its epoch
//	quiet     settle ZEROS3_DF27_SETTLE epochs (default 2), no maximum delay
//	bounded   settle as quiet, maximum delay ZEROS3_DF27_MAXDELAY epochs (default 3)
//	deferred  nothing until the end
//
// Every optimizing policy ends by draining what is pending (equal final work),
// then all prune to two versions per key, run a final pass, verify deeply and
// read every retained version back. Rows report allocation after each epoch's
// background work (store and plan cache separately), CPU, device writes and
// the age of pending work.
func TestDF27Lifecycle(t *testing.T) {
	root := os.Getenv("ZEROS3_DF27_ROOT")
	if root == "" {
		t.Skip("set ZEROS3_DF27_ROOT")
	}
	set := cmp.Or(os.Getenv("ZEROS3_DF27_SET"), "dev")
	policy := cmp.Or(os.Getenv("ZEROS3_DF27_POLICY"), "bounded")
	stagger := df19EnvInt("ZEROS3_DF27_STAGGER", 4)
	settle := df19EnvInt("ZEROS3_DF27_SETTLE", 2)
	maxDelay := df19EnvInt("ZEROS3_DF27_MAXDELAY", 3)
	workMiB := df19EnvInt("ZEROS3_DF27_WORK_MIB", 256)
	const epoch = time.Hour
	fams := df20Load(t, root, set, nil)
	epochs := df20Schedule(fams, stagger)
	dir := t.TempDir()
	s, err := openStoreWith(dir, true, true, true)
	mustOK(t, err)
	defer func() { s.Close() }()
	mustOK(t, s.CreateBucket("b"))
	c, stop := newDF20Client(t, s, 1)
	defer stop()

	clock := &df27Clock{t: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
	var q *optSched
	switch policy {
	case "none":
	case "eager":
		settle, maxDelay = 0, 0
	case "quiet":
		maxDelay = 0
	case "bounded":
	case "deferred":
		settle, maxDelay = math.MaxInt32, 0
	default:
		t.Fatalf("unknown policy %q", policy)
	}
	if policy != "none" {
		pol := defaultServeOptimizePolicy()
		pol.WorkBudget = int64(workMiB) << 20
		q = newOptSched(pol, time.Duration(settle)*epoch, time.Duration(maxDelay)*epoch, 0)
		q.now = clock.now
		q.attach(s)
		q.mu.Lock()
		q.all = nil // a fresh store has nothing to reconstruct
		q.mu.Unlock()
	}
	r := &maintRunner{s: s, opt: df20Maint(), keepLast: -1, sched: q}

	var logical, byteEpochs, peak int64
	var bgCPU, fgCPU time.Duration
	io0 := df20ReadIO(t)
	nslices := 0
	runDue := func() {
		for q != nil && r.optimizeDue(t.Context()) {
			nslices++
		}
	}
	for e, arrivals := range epochs {
		cpu0 := fb13CPU()
		for _, a := range arrivals {
			raw := fams[a[0]].versions[a[1]]
			mustOK(t, c.put(fmt.Sprintf("h/%s/v", fams[a[0]].name), raw, 0))
			logical += int64(len(raw))
		}
		cpu1 := fb13CPU()
		clock.add(epoch)
		runDue()
		if !s.maintIdle() {
			r.pass(t.Context())
		}
		cpu2 := fb13CPU()
		fgCPU += cpu1 - cpu0
		bgCPU += cpu2 - cpu1
		alloc, _, _ := fb13Allocation(t, dir)
		cache := df27CacheAlloc(dir)
		byteEpochs += alloc - cache
		peak = max(peak, alloc)
		row := map[string]any{"set": set, "policy": policy, "epoch": e, "arrivals": len(arrivals), "logical_in": logical,
			"alloc_store": alloc - cache, "alloc_cache": cache, "fg_cpu_ns": (cpu1 - cpu0).Nanoseconds(), "bg_cpu_ns": (cpu2 - cpu1).Nanoseconds()}
		if q != nil {
			st := q.status()
			row["pending_families"], row["pending_epochs"], row["slices"] = st.PendingFams, st.OldestPending/epoch.Seconds(), st.Slices
		}
		df20Emit(t, "DF27_EPOCH", row)
	}
	// Equal final work: whatever is still pending is optimized now.
	cpu0 := fb13CPU()
	var maxWaited float64
	if q != nil {
		q.mu.Lock()
		maxWaited = q.st.MaxWaited
		q.settle = 0
		q.mu.Unlock()
		runDue()
	}
	s.maintPruneHistory(2)
	r.pass(t.Context())
	drainCPU := fb13CPU() - cpu0
	ioEnd := df20ReadIO(t).sub(io0)
	res, err := s.Verify(true)
	if err != nil || !res.OK() {
		t.Fatalf("deep verify: %v %v", err, res.Issues)
	}
	retained := 0
	for _, f := range fams {
		vs, err := df20Versions(s, "h/"+f.name+"/v")
		mustOK(t, err)
		for _, v := range vs {
			got := df20ReadVersion(t, s, v)
			ok := false
			for _, want := range f.versions {
				ok = ok || bytes.Equal(got, want)
			}
			if !ok {
				t.Fatalf("%s: a retained version reads back no acknowledged content", f.name)
			}
			retained++
		}
	}
	forms := map[string]int{}
	for _, f := range fams {
		for _, v := range f.versions {
			rec, err := s.authLoad(sha256.Sum256(v))
			mustOK(t, err)
			name := "cdc"
			if rec != nil {
				name = authFormName(rec.Form)
			}
			forms[name]++
		}
	}
	alloc, _, _ := fb13Allocation(t, dir)
	cache := df27CacheAlloc(dir)
	row := map[string]any{"set": set, "policy": policy, "stagger": stagger, "settle": settle, "max_delay": maxDelay, "work_mib": workMiB,
		"epochs": len(epochs), "logical_in": logical, "byte_epochs": byteEpochs, "mean_store": byteEpochs / int64(len(epochs)), "peak_alloc": peak,
		"final_store": alloc - cache, "final_cache": cache, "write_amp": float64(ioEnd.WriteB-ioEnd.Cancelled) / float64(logical),
		"fg_cpu_ns": fgCPU.Nanoseconds(), "bg_cpu_ns": bgCPU.Nanoseconds(), "drain_cpu_ns": drainCPU.Nanoseconds(), "slices": nslices,
		"max_waited_epochs": maxWaited / epoch.Seconds(), "retained": retained, "forms": forms, "vm_hwm": df20HWM()}
	if q != nil {
		st := q.status()
		row["sched"] = map[string]any{"converged": st.Converged, "deferred": st.DeferredSlices, "failures": st.Failures, "overflows": st.Overflows}
		if st.Failures != 0 {
			t.Fatalf("scheduler failures: %+v last %+v", st, st.Last)
		}
	}
	df20Emit(t, "DF27_LIFECYCLE", row)
}

// TestDF27Foreground measures signed GET latency while the scheduler
// optimizes a backlog on a live store. The DF20 histories of ZEROS3_DF27_SET
// are written as distinct keys with nothing scheduled; ZEROS3_DF27_READERS
// clients (default 4) then read random keys whole or by 64 KiB ranges for
// ZEROS3_DF27_WINDOW seconds (default 90), each read checked against its
// SHA-256. ZEROS3_DF27_LANE: idle (no optimizer), sched (the optimizer becomes
// due 10 s into the window), with ZEROS3_DF27_YIELD=adaptive for the existing
// adaptive background yield, ZEROS3_DF27_WORK_MIB per slice and
// ZEROS3_DF27_DUTY percent between deferred slices.
func TestDF27Foreground(t *testing.T) {
	root := os.Getenv("ZEROS3_DF27_ROOT")
	if root == "" {
		t.Skip("set ZEROS3_DF27_ROOT")
	}
	set := cmp.Or(os.Getenv("ZEROS3_DF27_SET"), "dev")
	lane := cmp.Or(os.Getenv("ZEROS3_DF27_LANE"), "sched")
	readers := df19EnvInt("ZEROS3_DF27_READERS", 4)
	window := time.Duration(df19EnvInt("ZEROS3_DF27_WINDOW", 90)) * time.Second
	workMiB := df19EnvInt("ZEROS3_DF27_WORK_MIB", 256)
	duty := df19EnvInt("ZEROS3_DF27_DUTY", 0)
	yield := os.Getenv("ZEROS3_DF27_YIELD")
	fams := df20Load(t, root, set, nil)
	dir := t.TempDir()
	s, err := openStoreWith(dir, true, true, true)
	mustOK(t, err)
	defer func() { s.Close() }()
	mustOK(t, s.CreateBucket("b"))
	if yield != "" && yield != "off" {
		s.backgroundYield = yield
	}
	c, stop := newDF20Client(t, s, readers+1)
	defer stop()
	type obj struct {
		key string
		sha [32]byte
		n   int
	}
	var objs []obj
	for _, f := range fams {
		for i, v := range f.versions {
			key := fmt.Sprintf("h/%s/%02d", f.name, i)
			mustOK(t, c.put(key, v, 0))
			objs = append(objs, obj{key, sha256.Sum256(v), len(v)})
		}
	}
	var q *optSched
	if lane == "sched" {
		pol := defaultServeOptimizePolicy()
		pol.WorkBudget = int64(workMiB) << 20
		q = newOptSched(pol, 1000*time.Hour, 0, duty)
		opt := df20Maint()
		mustOK(t, s.startMaintenanceWith(opt, 0, -1, q))
		defer s.stopMaintenance()
	}
	type sample struct {
		at, lat time.Duration
		bg      bool
		whole   bool
	}
	start := time.Now()
	results := make([][]sample, readers)
	var wg sync.WaitGroup
	for r := range readers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			rnd := rand.New(rand.NewPCG(uint64(r), 27))
			for time.Since(start) < window {
				o := objs[rnd.IntN(len(objs))]
				whole := rnd.IntN(2) == 0
				path := "/b/" + o.key
				var hdr map[string]string
				var off int
				if !whole {
					off = rnd.IntN(max(1, o.n-(64<<10)))
					hdr = map[string]string{"Range": fmt.Sprintf("bytes=%d-%d", off, min(off+64<<10, o.n)-1)}
				}
				bg := q != nil && (q.status().Running || s.maintenanceStatus().Running)
				t0 := time.Now()
				got, err := c.doHeaders("GET", path, nil, hdr)
				lat := time.Since(t0)
				if err != nil {
					t.Errorf("GET %s: %v", o.key, err)
					return
				}
				if whole && sha256.Sum256(got) != o.sha || !whole && len(got) != min(off+64<<10, o.n)-off {
					t.Errorf("GET %s returned wrong bytes", o.key)
					return
				}
				results[r] = append(results[r], sample{t0.Sub(start), lat, bg || q != nil && (q.status().Running || s.maintenanceStatus().Running), whole})
			}
		}()
	}
	if q != nil {
		time.Sleep(10 * time.Second)
		q.mu.Lock()
		q.settle = 0
		q.mu.Unlock()
		q.wake()
	}
	wg.Wait()
	var converged time.Duration
	if q != nil {
		st := q.status()
		if st.Converged > 0 && st.PendingFams == 0 && !st.PendingWhole && st.Last != nil {
			converged = st.Last.Started.Add(time.Duration(st.Last.Seconds * float64(time.Second))).Sub(start)
		}
	}
	pct := func(xs []time.Duration, p float64) float64 {
		if len(xs) == 0 {
			return 0
		}
		slices.Sort(xs)
		return xs[min(len(xs)-1, int(p*float64(len(xs))))].Seconds() * 1000
	}
	phases := map[string][]time.Duration{}
	for _, rs := range results {
		for _, x := range rs {
			ph := "before"
			switch {
			case x.bg:
				ph = "during"
			case q != nil && x.at > 10*time.Second && (converged == 0 || x.at < converged):
				ph = "gap"
			case q != nil && converged > 0 && x.at >= converged:
				ph = "after"
			case q == nil:
				ph = "idle"
			}
			k := ph + map[bool]string{true: "/whole", false: "/range"}[x.whole]
			phases[k] = append(phases[k], x.lat)
		}
	}
	row := map[string]any{"set": set, "lane": lane, "yield": yield, "work_mib": workMiB, "duty": duty, "readers": readers,
		"window_s": window.Seconds(), "converged_s": converged.Seconds()}
	for k, xs := range phases {
		row[k] = map[string]any{"n": len(xs), "p50_ms": pct(xs, .5), "p95_ms": pct(xs, .95), "p99_ms": pct(xs, .99)}
	}
	if q != nil {
		st := q.status()
		row["slices"], row["failures"] = st.Slices, st.Failures
		mustOK(t, func() error {
			if st.Failures != 0 {
				return fmt.Errorf("scheduler failures: %+v", st.Last)
			}
			return nil
		}())
	}
	df20Emit(t, "DF27_FOREGROUND", row)
}

// doHeaders is do with extra unsigned request headers (Range).
func (c *df20Client) doHeaders(method, path string, body []byte, hdr map[string]string) ([]byte, error) {
	req, err := http.NewRequest(method, c.base+path, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	signTestRequest(c.t, req, c.signer, req.URL.Path, req.URL.RawQuery, body, time.Now(), nil)
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err == nil && resp.StatusCode/100 != 2 {
		err = fmt.Errorf("%s %s: status %d: %.200s", method, path, resp.StatusCode, data)
	}
	return data, err
}
