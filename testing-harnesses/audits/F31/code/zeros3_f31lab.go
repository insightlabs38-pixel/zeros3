//go:build f31lab

// F31 lab instrumentation for `zeros3 serve` (research tree only; never shipped).
// F31_LAB_OUT=<file.jsonl> samples runtime, process, cgroup, PSI and engine
// counters every F31_LAB_MS (default 100) ms. F31_LAB_CTL=<addr> serves
// /maint (kick a pass), /verify?deep=1&loop=1, /stopbg, /mark?m=, /status and
// net/http/pprof. Nothing here changes engine behaviour.
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	_ "net/http/pprof"
	"os"
	"path/filepath"
	"runtime/metrics"
	"runtime/pprof"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

var f31Marks struct {
	sync.Mutex
	s []string
}

func init() {
	if os.Getenv("F31_LAB_OUT") == "" && os.Getenv("F31_LAB_CTL") == "" {
		return
	}
	f31LabHook = func(s *Store) {
		if out := os.Getenv("F31_LAB_OUT"); out != "" {
			go f31Sample(s, out)
		}
		if ctl := os.Getenv("F31_LAB_CTL"); ctl != "" {
			go f31Control(s, ctl)
		}
	}
}

var f31BG struct {
	stop    atomic.Bool
	running atomic.Int32
	verifs  atomic.Int64
	verErrs atomic.Int64
}

func f31Control(s *Store, addr string) {
	http.HandleFunc("/maint", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, s.triggerMaintenance())
	})
	http.HandleFunc("/verify", func(w http.ResponseWriter, r *http.Request) {
		deep := r.URL.Query().Get("deep") == "1"
		loop := r.URL.Query().Get("loop") == "1"
		f31BG.stop.Store(false)
		f31BG.running.Add(1)
		go func() {
			defer f31BG.running.Add(-1)
			for !f31BG.stop.Load() {
				t0 := time.Now()
				if _, err := s.Verify(deep); err != nil {
					f31BG.verErrs.Add(1)
				}
				f31BG.verifs.Add(1)
				f31Marks.Lock()
				f31Marks.s = append(f31Marks.s, fmt.Sprintf("verify_done:%.3f", time.Since(t0).Seconds()))
				f31Marks.Unlock()
				if !loop {
					return
				}
			}
		}()
		fmt.Fprintln(w, "started")
	})
	http.HandleFunc("/stopbg", func(w http.ResponseWriter, r *http.Request) {
		f31BG.stop.Store(true)
		fmt.Fprintln(w, "stopping")
	})
	http.HandleFunc("/mark", func(w http.ResponseWriter, r *http.Request) {
		f31Marks.Lock()
		f31Marks.s = append(f31Marks.s, r.URL.Query().Get("m"))
		f31Marks.Unlock()
	})
	http.HandleFunc("/status", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]any{"maint": s.maintenanceStatus(), "ccache": s.ccache.stats(), "mcache": s.mcache.stats(),
			"verifs": f31BG.verifs.Load(), "verify_running": f31BG.running.Load()})
	})
	log.Printf("f31lab: control on %s", addr)
	log.Println(http.ListenAndServe(addr, nil))
}

var f31MetricNames = []string{
	"/memory/classes/total:bytes", "/memory/classes/heap/released:bytes", "/memory/classes/heap/objects:bytes",
	"/gc/heap/live:bytes", "/gc/cycles/total:gc-cycles", "/cpu/classes/gc/total:cpu-seconds",
	"/cpu/classes/total:cpu-seconds", "/cpu/classes/user:cpu-seconds", "/cpu/classes/idle:cpu-seconds",
	"/cpu/classes/scavenge/total:cpu-seconds", "/sync/mutex/wait/total:seconds", "/sched/goroutines:goroutines",
	"/sched/latencies:seconds", "/gc/heap/goal:bytes", "/sched/gomaxprocs:threads",
}

func f31ReadKV(path string) map[string]int64 {
	out := map[string]int64{}
	b, err := os.ReadFile(path)
	if err != nil {
		return out
	}
	for _, ln := range strings.Split(string(b), "\n") {
		f := strings.Fields(ln)
		if len(f) >= 2 {
			k := strings.TrimSuffix(f[0], ":")
			if v, err := strconv.ParseInt(f[1], 10, 64); err == nil {
				out[k] = v
			}
		}
	}
	return out
}

func f31PSI(kind string) (some, full int64) {
	b, _ := os.ReadFile("/proc/pressure/" + kind)
	for _, ln := range strings.Split(string(b), "\n") {
		i := strings.Index(ln, "total=")
		if i < 0 {
			continue
		}
		v, _ := strconv.ParseInt(strings.TrimSpace(ln[i+6:]), 10, 64)
		if strings.HasPrefix(ln, "some") {
			some = v
		} else {
			full = v
		}
	}
	return
}

func f31CgroupPath(ctrl string) string {
	b, _ := os.ReadFile("/proc/self/cgroup")
	for _, ln := range strings.Split(string(b), "\n") {
		f := strings.SplitN(ln, ":", 3)
		if len(f) == 3 && strings.Contains(","+f[1]+",", ","+ctrl+",") {
			return filepath.Join("/sys/fs/cgroup", ctrl, f[2])
		}
	}
	return ""
}

func f31DirBytes(root string) (n int64, files int64) {
	filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			if fi, e := d.Info(); e == nil {
				n += fi.Size()
				files++
			}
		}
		return nil
	})
	return
}

// histogram quantile over the delta of two cumulative samples.
func f31HistQ(prev, cur *metrics.Float64Histogram, q float64) float64 {
	if cur == nil {
		return 0
	}
	var tot uint64
	d := make([]uint64, len(cur.Counts))
	for i := range cur.Counts {
		d[i] = cur.Counts[i]
		if prev != nil && i < len(prev.Counts) {
			d[i] -= prev.Counts[i]
		}
		tot += d[i]
	}
	if tot == 0 {
		return 0
	}
	want := uint64(q * float64(tot))
	var acc uint64
	for i, c := range d {
		acc += c
		if acc > want {
			return cur.Buckets[i+1]
		}
	}
	return cur.Buckets[len(cur.Buckets)-1]
}

func f31Sample(s *Store, out string) {
	f, err := os.Create(out)
	if err != nil {
		log.Printf("f31lab: %v", err)
		return
	}
	w := bufio.NewWriterSize(f, 1<<16)
	ms := 100
	if v, _ := strconv.Atoi(os.Getenv("F31_LAB_MS")); v > 0 {
		ms = v
	}
	samples := make([]metrics.Sample, len(f31MetricNames))
	for i := range samples {
		samples[i].Name = f31MetricNames[i]
	}
	cpuStat := filepath.Join(f31CgroupPath("cpu"), "cpu.stat")
	memCg := f31CgroupPath("memory")
	var prevLat *metrics.Float64Histogram
	var dirN, dirF int64
	heapAt, _ := strconv.ParseInt(os.Getenv("F31_LAB_HEAPAT"), 10, 64)
	heapN := 0
	tick := time.NewTicker(time.Duration(ms) * time.Millisecond)
	k := 0
	for now := range tick.C {
		metrics.Read(samples)
		rec := map[string]any{"t": float64(now.UnixNano()) / 1e9}
		for _, sm := range samples {
			key := strings.TrimPrefix(sm.Name, "/")
			switch sm.Value.Kind() {
			case metrics.KindUint64:
				rec[key] = sm.Value.Uint64()
			case metrics.KindFloat64:
				rec[key] = sm.Value.Float64()
			case metrics.KindFloat64Histogram:
				h := sm.Value.Float64Histogram()
				cp := &metrics.Float64Histogram{Counts: append([]uint64(nil), h.Counts...), Buckets: h.Buckets}
				rec["sched_lat_p99"] = f31HistQ(prevLat, cp, 0.99)
				rec["sched_lat_p50"] = f31HistQ(prevLat, cp, 0.50)
				prevLat = cp
			}
		}
		var ru syscall.Rusage
		syscall.Getrusage(syscall.RUSAGE_SELF, &ru)
		rec["utime"] = float64(ru.Utime.Sec) + float64(ru.Utime.Usec)/1e6
		rec["stime"] = float64(ru.Stime.Sec) + float64(ru.Stime.Usec)/1e6
		rec["majflt"] = ru.Majflt
		st := f31ReadKV("/proc/self/status")
		rec["rss_kb"], rec["hwm_kb"], rec["threads"] = st["VmRSS"], st["VmHWM"], st["Threads"]
		io := f31ReadKV("/proc/self/io")
		rec["io_r"], rec["io_w"], rec["io_rchar"], rec["io_wchar"] = io["read_bytes"], io["write_bytes"], io["rchar"], io["wchar"]
		if ents, err := os.ReadDir("/proc/self/fd"); err == nil {
			rec["fds"] = len(ents)
		}
		cs := f31ReadKV(cpuStat)
		rec["cg_nr_throttled"], rec["cg_throttled_ns"] = cs["nr_throttled"], cs["throttled_time"]
		if memCg != "" {
			ms := f31ReadKV(filepath.Join(memCg, "memory.stat"))
			rec["cg_cache"], rec["cg_rss"], rec["cg_dirty"] = ms["cache"], ms["rss"], ms["dirty"]
		}
		for _, kind := range []string{"cpu", "memory", "io"} {
			a, b := f31PSI(kind)
			rec["psi_"+kind+"_some"], rec["psi_"+kind+"_full"] = a, b
		}
		if heapAt > 0 && heapN < 3 {
			if live, ok := rec["gc/heap/live:bytes"].(uint64); ok && int64(live) > heapAt<<20 {
				if hf, err := os.Create(fmt.Sprintf("%s.heap%d", out, heapN)); err == nil {
					pprof.Lookup("heap").WriteTo(hf, 0)
					hf.Close()
				}
				heapN++
				heapAt += 64
			}
		}
		cc, mc := s.ccache.stats(), s.mcache.stats()
		rec["cc_bytes"], rec["cc_hits"], rec["cc_miss"], rec["cc_admit"], rec["cc_evict"], rec["cc_thr"] = cc.Bytes, cc.Hits, cc.Misses, cc.Admits, cc.Evictions, cc.MaxThrottle
		rec["mc_bytes"], rec["mc_hits"], rec["mc_miss"], rec["mc_evict"] = mc.Bytes, mc.Hits, mc.Misses, mc.Evictions
		rec["fg_n"], rec["fg_seen"] = s.fg.n.Load(), s.fg.seen.Load()
		rec["ingest_waits"], rec["ingest_shed"] = s.ingestSlots.waits.Load(), s.ingestSlots.shed.Load()
		mst := s.maintenanceStatus()
		rec["maint_running"], rec["maint_passes"], rec["maint_cont"] = mst.Running, mst.Passes, mst.Continued
		if mst.Optimize != nil {
			b, _ := json.Marshal(mst.Optimize)
			var m map[string]any
			json.Unmarshal(b, &m)
			rec["opt"] = m
		}
		rec["verifs"], rec["verify_running"] = f31BG.verifs.Load(), f31BG.running.Load()
		if g := &bgGov; g.on.Load() {
			var ad, wt, fo, wn [bgClasses]int64
			for c := 0; c < bgClasses; c++ {
				ad[c], wt[c], fo[c], wn[c] = g.Admits[c].Load(), g.Waited[c].Load(), g.Forced[c].Load(), g.WaitNs[c].Load()
			}
			rec["gov"] = map[string]any{"ticks": g.Ticks.Load(), "capsum": g.CapSum.Load(), "cap": g.capN.Load(), "inflight": g.inflight.Load(),
				"paused": g.PausedTicks.Load(), "decs": g.Decs.Load(), "incs": g.Incs.Load(), "tick_ns": g.TickNs.Load(),
				"admits": ad, "waited": wt, "forced": fo, "wait_ns": wn}
		}
		if g := &memGov; g.on.Load() {
			var gr, us, pk [memAccts]int64
			for i := 0; i < memAccts; i++ {
				gr[i], us[i], pk[i] = g.Grant[i].Load(), g.Used[i].Load(), g.Peak[i].Load()
			}
			rec["mem"] = map[string]any{"total": g.Total.Load(), "base": g.Base.Load(), "grant": gr, "used": us, "peak": pk,
				"ghost_hits": []int64{g.GhostHits[0].Load(), g.GhostHits[1].Load()}, "marginal": []int64{g.Marginal[0].Load(), g.Marginal[1].Load()},
				"cons": g.Constructing.Load(), "borr": g.Borrowed.Load(), "ret": g.Retained.Load(), "nofit": g.NoFit.Load(),
				"revoked": g.Revoked.Load(), "pressure": g.PressureTicks.Load(), "scale": g.ScalePermil.Load(), "ticks": g.Ticks.Load(), "tick_ns": g.TickNs.Load()}
		}
		if k%20 == 0 { // store footprint every 2 s at the default period
			dirN, dirF = f31DirBytes(s.root)
		}
		rec["store_bytes"], rec["store_files"] = dirN, dirF
		f31Marks.Lock()
		if len(f31Marks.s) > 0 {
			rec["marks"] = f31Marks.s
			f31Marks.s = nil
		}
		f31Marks.Unlock()
		b, _ := json.Marshal(rec)
		w.Write(b)
		w.WriteByte('\n')
		if k%10 == 0 {
			w.Flush()
		}
		k++
	}
}
