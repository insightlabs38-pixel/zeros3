package main

// DF31 service-continuity lanes (testing-harnesses/deep-frontier/DF31).
// Gated by ZEROS3_DF31_BENCH=1; JSON lines go to ZEROS3_DF31_OUT.
//
// One store, one shaped remote (df22Net), foreground SigV4 clients on the real
// S3 handler. The same placement work (history to cold, offload, collection)
// is done either online by maintenance passes while the clients run, or in the
// exclusive window an operator needs without them: stop the server, `tier
// rebalance -apply` (which offloads), `remote collect -apply`, start again.

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"math/rand/v2"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

var df31Creds = Credentials{AccessKeyID: "AKIADF31SERVICE00001", SecretAccessKey: "DF31ServiceContinuitySecretKey0123456789"}

// df31Doc is version v of key k: a text-like body (compressible) whose regions
// change by about 15% per version, so versions share CDC chunks.
func df31Doc(k, v, size int) []byte {
	words := []string{"alpha", "bravo", "charlie", "delta", "echo", "foxtrot", "golf", "hotel", "india", "juliet",
		"kilo", "lima", "mike", "november", "oscar", "papa", "quebec", "romeo", "sierra", "tango"}
	out := make([]byte, 0, size+16)
	region := 0
	for len(out) < size {
		// Region r of version v differs from version v-1 when (r+v) % 7 == 0.
		gen := 0
		for u := 1; u <= v; u++ {
			if (region+u)%7 == 0 {
				gen = u
			}
		}
		rng := rand.New(rand.NewPCG(uint64(k*1000+region), uint64(gen)))
		for n := 0; n < 4096 && len(out) < size; {
			if rng.IntN(8) == 0 {
				b := byte(rng.IntN(256))
				out = append(out, b)
				n++
				continue
			}
			w := words[rng.IntN(len(words))]
			out = append(out, w...)
			out = append(out, ' ')
			n += len(w) + 1
		}
		region++
	}
	return out[:size]
}

type df31Op struct {
	at   time.Time // completion
	dur  time.Duration
	kind string // get, range, put
	ok   bool
}

type df31Client struct {
	url  string
	http *http.Client
}

func (c *df31Client) do(method, key string, body []byte, rng string) (*http.Response, []byte, error) {
	var rd io.Reader = http.NoBody
	payload := emptySHA256Hex
	if body != nil {
		rd = bytes.NewReader(body)
		sum := sha256.Sum256(body)
		payload = fmt.Sprintf("%x", sum)
	}
	req, err := http.NewRequest(method, c.url+"/b/"+key, rd)
	if err != nil {
		return nil, nil, err
	}
	if rng != "" {
		req.Header.Set("Range", rng)
	}
	if err := signSigV4Request(req, df31Creds, "us-east-1", payload, time.Now()); err != nil {
		return nil, nil, err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, nil, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	return resp, data, err
}

// df31Server serves a store on a fixed address across restarts.
type df31Server struct {
	addr  string
	ln    net.Listener
	srv   *http.Server
	store *Store
}

func (sv *df31Server) start(t *testing.T, dir string) {
	t.Helper()
	s, err := openStoreWith(dir, true, true, true)
	mustOK(t, err)
	ln, err := net.Listen("tcp", sv.addr)
	mustOK(t, err)
	sv.addr, sv.ln, sv.store = ln.Addr().String(), ln, s
	sv.srv = &http.Server{Handler: NewServer(s, df31Creds, "us-east-1")}
	go sv.srv.Serve(ln)
}

func (sv *df31Server) stop(t *testing.T) {
	t.Helper()
	sv.srv.Close()
	mustOK(t, sv.store.Close())
}

// df31Load is the foreground: readers of whole objects and ranges, and one
// writer of new versions. Reads are checked against every body acknowledged
// (or in flight) for their key.
type df31Load struct {
	keys   []string
	mu     sync.Mutex
	bodies map[string][][]byte
	ops    []df31Op
	bad    atomic.Int64
	// DF37 corpus lanes: the writer's bodies and a reader range bound
	next   func(i int) (key string, body []byte)
	maxOff map[string]int
	pause  atomic.Bool // the writer idles (equal-outcome lanes)
	idle   atomic.Bool // the readers idle too (maintenance CPU alone)
}

func (l *df31Load) record(op df31Op) {
	l.mu.Lock()
	l.ops = append(l.ops, op)
	l.mu.Unlock()
}

func (l *df31Load) admissible(key string, off int, got []byte) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, b := range l.bodies[key] {
		if off+len(got) <= len(b) && bytes.Equal(b[off:off+len(got)], got) {
			return true
		}
	}
	return false
}

func (l *df31Load) run(c *df31Client, stop <-chan struct{}, wg *sync.WaitGroup, readers int) {
	for w := range readers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			rng := rand.New(rand.NewPCG(uint64(w), 31))
			for {
				select {
				case <-stop:
					return
				default:
				}
				if l.idle.Load() {
					time.Sleep(10 * time.Millisecond)
					continue
				}
				key := l.keys[rng.IntN(len(l.keys))]
				start := time.Now()
				kind, hdr, off := "get", "", 0
				if rng.IntN(10) < 3 {
					lim := 150_000
					if l.maxOff != nil { // corpus lanes: within the shortest admissible body
						l.mu.Lock()
						n := len(l.bodies[key][0])
						for _, b := range l.bodies[key] {
							n = min(n, len(b))
						}
						l.mu.Unlock()
						lim = max(1, n/2)
					}
					kind, off = "range", rng.IntN(lim)
					hdr = fmt.Sprintf("bytes=%d-%d", off, off+65535)
				}
				resp, data, err := c.do("GET", key, nil, hdr)
				ok := err == nil && (resp.StatusCode == 200 || resp.StatusCode == 206)
				if ok && !l.admissible(key, off, data) {
					l.bad.Add(1)
					ok = false
				}
				l.record(df31Op{time.Now(), time.Since(start), kind, ok})
				if !ok {
					time.Sleep(20 * time.Millisecond) // a refused connection fails at once
				}
			}
		}()
	}
	wg.Add(1)
	go func() {
		defer wg.Done()
		rng := rand.New(rand.NewPCG(99, 31))
		for i := 0; ; i++ {
			select {
			case <-stop:
				return
			case <-time.After(50 * time.Millisecond):
			}
			if l.pause.Load() {
				continue
			}
			key := l.keys[rng.IntN(len(l.keys))]
			body := df31Doc(500+i, 0, 256<<10)
			if l.next != nil {
				key, body = l.next(i)
			}
			l.mu.Lock()
			l.bodies[key] = append(l.bodies[key], body)
			l.mu.Unlock()
			start := time.Now()
			resp, _, err := c.do("PUT", key, body, "")
			l.record(df31Op{time.Now(), time.Since(start), "put", err == nil && resp.StatusCode == 200})
		}
	}()
}

func df31Pct(d []time.Duration, p float64) float64 {
	if len(d) == 0 {
		return 0
	}
	slices.Sort(d)
	return float64(d[min(len(d)-1, int(p*float64(len(d))))].Microseconds()) / 1000
}

// df31Phase summarizes the operations completed in [from, to).
func (l *df31Load) phase(from, to time.Time) map[string]any {
	l.mu.Lock()
	defer l.mu.Unlock()
	var get, rng, put []time.Duration
	var done []time.Time
	failed := 0
	for _, op := range l.ops {
		if op.at.Before(from) || !op.at.Before(to) {
			continue
		}
		if !op.ok {
			failed++
			continue
		}
		done = append(done, op.at)
		switch op.kind {
		case "get":
			get = append(get, op.dur)
		case "range":
			rng = append(rng, op.dur)
		default:
			put = append(put, op.dur)
		}
	}
	slices.SortFunc(done, func(a, b time.Time) int { return a.Compare(b) })
	stall, prev := time.Duration(0), from
	for _, at := range append(done, to) {
		stall = max(stall, at.Sub(prev))
		prev = at
	}
	secs := to.Sub(from).Seconds()
	return map[string]any{"secs": secs, "ok_ops": len(done), "ops_per_s": float64(len(done)) / secs, "failed": failed,
		"longest_stall_ms": stall.Milliseconds(),
		"get_n":            len(get), "get_p50_ms": df31Pct(get, .5), "get_p95_ms": df31Pct(get, .95), "get_p99_ms": df31Pct(get, .99), "get_max_ms": df31Pct(get, 1),
		"range_n": len(rng), "range_p50_ms": df31Pct(rng, .5), "range_p99_ms": df31Pct(rng, .99),
		"put_n": len(put), "put_p50_ms": df31Pct(put, .5), "put_p99_ms": df31Pct(put, .99), "put_max_ms": df31Pct(put, 1)}
}

func df31Alloc(dir string) (total, cold int64) {
	filepath.Walk(dir, func(p string, fi os.FileInfo, err error) error {
		if err == nil && !fi.IsDir() {
			if st, ok := fi.Sys().(*syscall.Stat_t); ok {
				total += st.Blocks * 512
				if rel, _ := filepath.Rel(tierRoot(dir, tierCold), p); rel != "" && rel[0] != '.' {
					cold += st.Blocks * 512
				}
			}
		}
		return nil
	})
	return
}

func df31CPU() time.Duration {
	var ru syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &ru)
	return time.Duration(ru.Utime.Nano() + ru.Stime.Nano())
}

func TestDF31BenchServiceContinuity(t *testing.T) {
	if os.Getenv("ZEROS3_DF31_BENCH") != "1" {
		t.Skip("set ZEROS3_DF31_BENCH=1 (DF31 lanes)")
	}
	out, err := os.OpenFile(cmpOr(os.Getenv("ZEROS3_DF31_OUT"), filepath.Join(t.TempDir(), "df31.jsonl")), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	mustOK(t, err)
	defer out.Close()
	lanes := []string{"online-idle", "online-quiet", "exclusive", "online", "exclusive", "online-quiet", "online-idle", "online", "online-duty50"}
	if l := os.Getenv("ZEROS3_DF31_LANES"); l != "" {
		lanes = nil
		json.Unmarshal([]byte(l), &lanes)
	}
	for i, lane := range lanes {
		t.Run(fmt.Sprintf("%d-%s", i, lane), func(t *testing.T) {
			rec := df31Lane(t, lane)
			rec["lane"], rec["order"] = lane, i
			rec["corpus"], rec["families"], rec["pool"] = filepath.Base(os.Getenv("ZEROS3_DF37_CORPUS")), os.Getenv("ZEROS3_DF37_FAMILIES"), os.Getenv("ZEROS3_DF37_POOL")
			line, _ := json.Marshal(rec)
			out.Write(append(line, '\n'))
			t.Logf("%s", line)
		})
	}
}

func df31Lane(t *testing.T, lane string) map[string]any {
	// Remote endpoint behind the shaped link.
	r := newDF22Remote(t)
	link := newDF22Net(r.url)
	link.set(20*time.Millisecond, 200)
	shaped := httptest.NewServer(link)
	t.Cleanup(shaped.Close)

	// Fixture: 20 keys x 5 versions, 200 KB - 3 MB, written as a server writes.
	dir := t.TempDir()
	s, err := openStoreWith(dir, true, true, false)
	mustOK(t, err)
	mustOK(t, s.CreateBucket("b"))
	load := &df31Load{bodies: map[string][][]byte{}}
	var logical int64
	if c := os.Getenv("ZEROS3_DF37_CORPUS"); c != "" {
		logical = df37CorpusFixture(t, s, load, c)
	}
	for v := range 5 {
		if load.next != nil {
			break
		}
		for k := range 20 {
			key := fmt.Sprintf("doc-%02d", k)
			body := df31Doc(k, v, 200_000+k*150_000)
			_, err := s.PutObject("b", key, body, "text/plain", nil)
			mustOK(t, err)
			logical += int64(len(body))
			if v == 4 {
				load.keys = append(load.keys, key)
				load.bodies[key] = [][]byte{body}
			}
		}
	}
	mustOK(t, s.Close())
	if err := RemoteInit(dir, remoteConfig{Endpoint: shaped.URL, Bucket: r.bucket, Prefix: "df31", Region: "us-east-1"}); err != nil {
		t.Fatal(err)
	}
	df38Manage(t, dir)
	alloc0, _ := df31Alloc(dir)

	sv := &df31Server{addr: "127.0.0.1:0"}
	sv.start(t, dir)
	client := &df31Client{url: "http://" + sv.addr, http: &http.Client{Transport: &http.Transport{MaxIdleConnsPerHost: 16}, Timeout: 2 * time.Minute}}
	stop := make(chan struct{})
	var wg sync.WaitGroup
	load.run(client, stop, &wg, 4)
	const steady = 5 * time.Second
	time.Sleep(steady)
	t1 := time.Now()
	cpu0 := df31CPU()
	in0, out0 := link.bytesIn.Load(), link.bytesOut.Load()
	rec := map[string]any{"logical_bytes": logical, "alloc_before": alloc0}
	// Equal-outcome lanes keep the writer idle while the work runs; "online"
	// and "online-duty50" keep writing, so their work grows meanwhile.
	quiet := lane == "exclusive" || lane == "online-quiet" || lane == "online-idle" || lane == "runner" || lane == "runner-off"
	load.pause.Store(quiet)
	load.idle.Store(lane == "online-idle")
	var written int64
	passes := 0
	switch lane {
	case "online", "online-quiet", "online-idle", "online-duty50":
		opt := defaultMaintOptions()
		opt.Placement, opt.Wait = true, time.Minute
		if lane == "online-duty50" {
			opt.DutyPercent = 50
		}
		if n, err := strconv.Atoi(os.Getenv("ZEROS3_DF31_MAX_PACKS")); err == nil { // DF37 screening knob
			opt.MaxSourcePacks = n
		}
		var per []map[string]any
		for passes < 60 {
			g0 := link.bytesIn.Load()
			rep, err := sv.store.maintainOnline(context.Background(), opt)
			passes++
			if err != nil {
				t.Fatalf("pass %d: %v", passes, err)
			}
			written += rep.BytesWritten
			p := rep.Placement
			pp := map[string]any{"ms": rep.Finished.Sub(rep.Started).Milliseconds(), "misplaced": p.MisplacedPacks, "placed": p.Packs,
				"compact": p.CompactPacks, "written": rep.BytesWritten, "retired": rep.PacksRetired, "remote_get": link.bytesIn.Load() - g0,
				"mark_us": rep.MarkMicros, "freeze_us": rep.FreezeMicros, "swap_us": rep.SwapMicros, "scan_ms": rep.ScanMS}
			if o := p.Offload; o != nil {
				written += o.StubBytes
				pp["offload_objects"], pp["offload_bytes"], pp["offload_pending"] = o.Objects, o.ObjectBytes, o.PendingPacks
			}
			if c := p.Collect; c != nil {
				pp["collected"] = len(c.Deleted)
			}
			pp["classify_us"], pp["eligible_active"], pp["rotated"], pp["remote_us"] = p.ClassifyMicros, p.ActiveEligibleBytes, p.RotatedBytes, p.RemoteMicros
			per = append(per, pp)
			if rep.Deferred == "" && p.MisplacedPacks+p.CompactPacks == 0 && p.RotatedBytes == 0 && !p.RotateWaiting && (p.Offload == nil || p.Offload.Packs+p.Offload.PendingPacks == 0) {
				break
			}
		}
		rec["per_pass"] = per
	case "runner", "runner-off":
		// DF37: the background runner at a (scaled) interval drains the same
		// work; runner-off disables rotation and continuation (DF36 behaviour).
		if lane == "runner-off" {
			oldRot, oldCont := segRotateMinBytes, maintContinue
			segRotateMinBytes, maintContinue = math.MaxInt64, false
			defer func() { segRotateMinBytes, maintContinue = oldRot, oldCont }()
		}
		every := 15 * time.Second
		if v, err := time.ParseDuration(os.Getenv("ZEROS3_DF37_INTERVAL")); err == nil {
			every = v
		}
		opt := defaultMaintOptions()
		opt.Placement, opt.Wait = true, time.Minute
		mustOK(t, sv.store.startMaintenance(opt, every, -1))
		sv.store.triggerMaintenance()
		var per []map[string]any
		var seen uint64
		deadline := time.Now().Add(20 * time.Minute)
		for time.Now().Before(deadline) {
			time.Sleep(50 * time.Millisecond)
			st := sv.store.maintenanceStatus()
			if st.Last == nil || st.Passes == seen || st.Running {
				continue
			}
			seen = st.Passes
			rep := st.Last
			p := rep.Placement
			written += rep.BytesWritten
			pp := map[string]any{"at_s": time.Since(t1).Seconds(), "ms": rep.Finished.Sub(rep.Started).Milliseconds(), "misplaced": p.MisplacedPacks, "placed": p.Packs,
				"pending": p.PendingPacks, "rotated": p.RotatedBytes, "waiting": p.RotateWaiting, "eligible_active": p.ActiveEligibleBytes, "continue": st.ContinueAt != nil, "remote_us": p.RemoteMicros, "classify_us": p.ClassifyMicros}
			if o := p.Offload; o != nil {
				written += o.StubBytes
				pp["offload_objects"], pp["offload_pending"] = o.Objects, o.PendingPacks
			}
			per = append(per, pp)
			if rep.Deferred == "" && p.MisplacedPacks+p.CompactPacks == 0 && p.RotatedBytes == 0 && !p.RotateWaiting && (p.Offload == nil || p.Offload.Packs+p.Offload.PendingPacks == 0) {
				break
			}
		}
		st := sv.store.maintenanceStatus()
		passes = int(st.Passes)
		rec["per_pass"], rec["continued"], rec["interval_s"] = per, st.Continued, every.Seconds()
		sv.store.stopMaintenance()
	case "exclusive":
		sv.stop(t)
		res, err := tierRebalance(dir, rebalanceOptions{Apply: true, TargetBytes: defaultPackTargetBytes, Compress: true, Offload: true})
		mustOK(t, err)
		if res.OffloadError != "" {
			t.Fatalf("offload: %s", res.OffloadError)
		}
		written = res.BytesWritten
		if res.Offload != nil {
			written += res.Offload.StubBytes
		}
		func() {
			lock, err := acquireStoreLock(dir, true)
			mustOK(t, err)
			defer lock.release()
			cs, err := OpenStore(dir)
			mustOK(t, err)
			defer cs.Close()
			_, err = cs.remoteCollect(remoteGrace, true)
			mustOK(t, err)
		}()
		sv.start(t, dir)
		rec["rebalance"] = map[string]any{"packs_rewritten": res.PacksRewritten, "packs_moved": res.PacksMoved, "bytes_written": res.BytesWritten, "offload": res.Offload}
	}
	t2 := time.Now()
	cpu := df31CPU() - cpu0
	rec["remote_put_bytes"], rec["remote_get_bytes"] = link.bytesOut.Load()-out0, link.bytesIn.Load()-in0
	load.pause.Store(false)
	load.idle.Store(false)
	time.Sleep(steady)
	t3 := time.Now()
	close(stop)
	wg.Wait()
	st := sv.store.remoteStatus()
	{
		snap := sv.store.packSnap()
		live := 0
		for i, p := range snap.packs {
			if p.tier == tierHot && !snap.isGone(uint32(i)) {
				live++
			}
		}
		rec["hot_live_packs"] = live
	}
	_, cold, stubs := df31Census(sv.store)
	res, err := sv.store.Verify(true)
	if err != nil || !res.OK() {
		t.Fatalf("deep verify: %v %+v", err, res.Issues)
	}
	sv.stop(t)
	alloc1, cold1 := df31Alloc(dir)
	parts := map[string]int64{}
	ents, _ := os.ReadDir(dir)
	for _, e := range ents {
		parts[e.Name()], _ = df31Alloc(filepath.Join(dir, e.Name()))
	}
	hot, _ := df31Alloc(filepath.Join(dir, "packs"))
	parts["packs"] = hot
	rec["alloc_parts"] = parts
	files, _ := filepath.Glob(filepath.Join(dir, "packs", "*"))
	rec["hot_files"] = len(files)
	var desc []string
	for _, f := range files {
		_, entries, err := loadPackFile(f)
		raw, logical := 0, int64(0)
		for _, e := range entries {
			if e.codec == packCodecRaw {
				raw++
			}
			logical += int64(e.logical)
		}
		fi, _ := os.Stat(f)
		desc = append(desc, fmt.Sprintf("%d recs %d raw logical %d size %d %v", len(entries), raw, logical, fi.Size(), err))
	}
	rec["hot_desc"] = desc
	if n := load.bad.Load(); n > 0 {
		t.Fatalf("%d reads returned bytes never acknowledged", n)
	}
	rec["before"], rec["during"], rec["after"] = load.phase(t1.Add(-steady), t1), load.phase(t1, t2), load.phase(t2, t3)
	rec["maint_wall_s"], rec["maint_cpu_s"], rec["passes"] = t2.Sub(t1).Seconds(), cpu.Seconds(), passes
	rec["maint_bytes_written"] = written
	rec["remote_objects"], rec["remote_packs"], rec["local_cold_packs"], rec["stubs"] = st.RemoteObjects, st.RemotePacks, cold, stubs
	rec["alloc_after"], rec["cold_alloc_after"] = alloc1, cold1
	rec["bad_reads"] = load.bad.Load()
	if page, err := r.store.ListObjectsV2(r.bucket, "", "", "", 100000); err == nil { // DF37 R6
		rec["remote_bucket_objects"] = len(page.contents)
	}
	return rec
}
