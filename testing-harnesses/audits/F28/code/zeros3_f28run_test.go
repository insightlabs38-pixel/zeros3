//go:build f28lab

package main

// F28 end-to-end decision experiments (research, not regression tests). Every row is one JSON line in F28_ROWS.
//
//	TestF28Raw     deferred-compression admission (online maintenance) at a set of thresholds, paired fixtures
//	TestF28FgBg    foreground open-loop GET/PUT latency while an online pass runs, by maintenance workers/duty
//	TestF28Cache   GET throughput/latency by cache budget split under a total budget
//
// Inputs: F28_SET=train|hold selects the data sources (hold = sources never used for training or pilots),
// F28_SEED, F28_REPS, F28_SCRATCH (scratch parent; never a live store), F28_PLANS (experiment-specific list).

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func f28Emit(row map[string]any) {
	out := os.Getenv("F28_ROWS")
	if out == "" {
		return
	}
	f, err := os.OpenFile(out, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	row["gomaxprocs"], row["cpu_quota"], row["set"] = runtime.GOMAXPROCS(0), f28CgroupCPU(), f28Getenv("F28_SET", "train")
	row["time"] = time.Now().UTC().Format(time.RFC3339)
	b, _ := json.Marshal(row)
	f.Write(append(b, '\n'))
}

func f28EnvInt(k string, d int) int {
	if v, err := strconv.Atoi(os.Getenv(k)); err == nil {
		return v
	}
	return d
}

// f28Sources returns the base material of a set: train uses this toolchain's Go sources and tools; hold uses
// the engine's own source file and an older toolchain's tools (never read by training or pilot runs).
func f28Sources(set string, n int) (text, bin []byte) {
	if set == "hold" {
		src, _ := os.ReadFile("zeros3.go")
		text = src
		for len(text) < n {
			text = append(text, src...)
		}
		filepath.WalkDir("/usr/local/go/pkg/tool", func(p string, d os.DirEntry, err error) error {
			if err == nil && !d.IsDir() && len(bin) < n {
				b, _ := os.ReadFile(p)
				bin = append(bin, b...)
			}
			return nil
		})
		for len(bin) < n {
			bin = append(bin, bin...)
		}
		return text[:n], bin[:n]
	}
	c := f28Corpus(n)
	return c["text"], c["binary"]
}

// f28Gen makes size bytes of a class from the set's material; seed picks the offsets.
type f28Gen struct {
	text, bin []byte
	r         *rand.Rand
}

func newF28Gen(set string, seed uint64) *f28Gen {
	t, b := f28Sources(set, 24<<20)
	return &f28Gen{text: t, bin: b, r: rand.New(rand.NewPCG(seed, 28))}
}

func (g *f28Gen) random(n int) []byte {
	b := make([]byte, n)
	for i := 0; i+8 <= n; i += 8 {
		v := g.r.Uint64()
		for k := range 8 {
			b[i+k] = byte(v >> (8 * k))
		}
	}
	return b
}

func (g *f28Gen) log(n int) []byte {
	var out []byte
	t0 := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC).Add(time.Duration(g.r.IntN(1e6)) * time.Second)
	for i := 0; len(out) < n; i++ {
		out = fmt.Appendf(out, "%s level=%s svc=%s req=%08x path=/v2/o/%d status=%d bytes=%d dur_ms=%d\n",
			t0.Add(time.Duration(i)*time.Millisecond*41).Format(time.RFC3339Nano), []string{"info", "info", "warn", "debug"}[g.r.IntN(4)],
			[]string{"api", "auth", "store"}[g.r.IntN(3)], g.r.Uint32(), g.r.IntN(20000), []int{200, 200, 206, 404, 503}[g.r.IntN(5)], g.r.IntN(1<<20), g.r.IntN(2000))
	}
	return out[:n]
}

func (g *f28Gen) slice(src []byte, n int) []byte {
	off := g.r.IntN(len(src) - n)
	return append([]byte(nil), src[off:off+n]...)
}

// class: text, log, binary, mix50, mix80 (that share of 4 KiB blocks random, rest text), random.
func (g *f28Gen) class(c string, n int) []byte {
	switch c {
	case "text":
		return g.slice(g.text, n)
	case "binary":
		return g.slice(g.bin, n)
	case "log":
		return g.log(n)
	case "random":
		return g.random(n)
	case "mix50", "mix80":
		p := map[string]int{"mix50": 50, "mix80": 80}[c]
		out := g.slice(g.text, n)
		for off := 0; off < n; off += 4096 {
			if g.r.IntN(100) < p {
				copy(out[off:min(n, off+4096)], g.random(4096))
			}
		}
		return out
	}
	panic(c)
}

// f28Mix is a workload's class weights (units of 4 objects).
var f28Mix = map[string][]struct {
	c string
	w int
}{
	"train": {{"text", 3}, {"log", 2}, {"binary", 2}, {"mix50", 2}, {"mix80", 2}, {"random", 1}},
	"hold":  {{"text", 2}, {"log", 1}, {"binary", 3}, {"mix50", 1}, {"mix80", 3}, {"random", 2}},
}

type f28Obj struct {
	key, class string
	size       int
}

// f28BuildRawFixture writes the set's 1 MiB objects (direct packs, raw) into dir and returns them.
func f28BuildRawFixture(t *testing.T, dir, set string, seed uint64, size int) []f28Obj {
	g := newF28Gen(set, seed)
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err := s.CreateBucket("b"); err != nil {
		t.Fatal(err)
	}
	var objs []f28Obj
	i := 0
	units := f28EnvInt("F28_UNITS", 4)
	for _, m := range f28Mix[set] {
		for range m.w * units {
			k := fmt.Sprintf("o/%03d-%s", i, m.c)
			if _, err := s.PutObject("b", k, g.class(m.c, size), "application/octet-stream", nil); err != nil {
				t.Fatal(err)
			}
			objs = append(objs, f28Obj{k, m.c, size})
			i++
		}
	}
	return objs
}

func f28Copy(t *testing.T, from, to string) {
	os.RemoveAll(to)
	if out, err := exec.Command("cp", "-a", from, to).CombinedOutput(); err != nil {
		t.Fatalf("cp: %v %s", err, out)
	}
}

func f28Scratch(t *testing.T) string {
	p := os.Getenv("F28_SCRATCH")
	if p == "" {
		return t.TempDir()
	}
	d, err := os.MkdirTemp(p, "f28run-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(d) })
	return d
}

// f28MaintToRest runs online passes until one rewrites nothing (at most 40), returning totals.
func f28MaintToRest(t *testing.T, s *Store, opt MaintOptions) map[string]any {
	c0, w0 := f28CPU(), time.Now()
	var passes, rewritten, declined, probe int64
	var wrote int64
	for passes < 40 {
		rep, err := s.maintainOnline(context.Background(), opt)
		if err != nil {
			t.Fatal(err)
		}
		passes++
		b, _ := json.Marshal(rep)
		var m map[string]any
		json.Unmarshal(b, &m)
		num := func(k string) int64 {
			v, _ := m[k].(float64)
			return int64(v)
		}
		declined += num("raw_declined")
		probe += num("raw_probe_bytes")
		n := num("packs_retired") + num("packs_written")
		wrote += num("bytes_written")
		rewritten += n
		if n == 0 && num("packs_deferred") == 0 {
			break
		}
	}
	return map[string]any{"maint_cpu_s": (f28CPU() - c0).Seconds(), "maint_wall_s": time.Since(w0).Seconds(), "passes": passes,
		"pack_changes": rewritten, "raw_declined": declined, "raw_probe_bytes": probe, "bytes_written": wrote}
}

// f28Reads measures warm random 4 KiB range GETs and whole GETs: the second of two identical sequences.
func f28Reads(t *testing.T, s *Store, objs []f28Obj, seed uint64, nRange int) map[string]any {
	type op struct {
		k   string
		off int64
	}
	r := rand.New(rand.NewPCG(seed, 99))
	ops := make([]op, nRange)
	for i := range ops {
		o := objs[r.IntN(len(objs))]
		ops[i] = op{o.key, int64(r.IntN(o.size/4096)) * 4096}
	}
	var lat []float64
	var cpu time.Duration
	for round := range 2 {
		lat = lat[:0]
		c0 := f28CPU()
		for _, o := range ops {
			t0 := time.Now()
			if _, _, _, err := s.GetObjectRange("b", o.k, byteRange{o.off, o.off + 4095}); err != nil {
				t.Fatal(err)
			}
			lat = append(lat, float64(time.Since(t0).Nanoseconds())/1e3)
		}
		if round == 1 {
			cpu = f28CPU() - c0
		}
	}
	rd := f28Dur("range4k", lat)
	var whole []float64
	var wcpu time.Duration
	for round := range 2 {
		whole = whole[:0]
		c0 := f28CPU()
		for _, o := range objs {
			t0 := time.Now()
			if _, _, err := s.GetObject("b", o.key); err != nil {
				t.Fatal(err)
			}
			whole = append(whole, float64(time.Since(t0).Nanoseconds())/1e3)
		}
		if round == 1 {
			wcpu = f28CPU() - c0
		}
	}
	wd := f28Dur("whole", whole)
	return map[string]any{"range_p50_us": rd.P50US, "range_p99_us": rd.P99US, "range_mean_us": rd.Mean, "range_cpu_us_per_op": float64(cpu.Microseconds()) / float64(nRange),
		"whole_p50_us": wd.P50US, "whole_p99_us": wd.P99US, "whole_cpu_us_per_op": float64(wcpu.Microseconds()) / float64(len(objs))}
}

// TestF28Raw: per rep, one fixture copied per plan (paired); each plan runs online passes to rest, then reopens
// and measures reads. F28_PLANS: comma list of thresholds; "off" disables RecompressRaw; "def" keeps 0.25.
func TestF28Raw(t *testing.T) {
	if os.Getenv("F28_ROWS") == "" {
		t.Skip("set F28_ROWS")
	}
	set, reps, seed := f28Getenv("F28_SET", "train"), f28EnvInt("F28_REPS", 3), uint64(f28EnvInt("F28_SEED", 1))
	plans := strings.Split(f28Getenv("F28_PLANS", "off,0,0.0625,0.125,0.25,0.375,0.5"), ",")
	t.Setenv("ZEROS3_CHUNK_CACHE_MIB", "0") // reads measure the representation, not the cache
	root := f28Scratch(t)
	defer func() { maintRawMinBenefit = archiveMinBenefit }()
	for rep := range reps {
		tmpl := filepath.Join(root, "tmpl")
		os.RemoveAll(tmpl)
		objs := f28BuildRawFixture(t, tmpl, set, seed+uint64(rep)*1000, 1<<20)
		var logical int64
		for _, o := range objs {
			logical += int64(o.size)
		}
		base := f28TreeBytes(tmpl)
		order := slices.Clone(plans)
		rand.New(rand.NewPCG(seed, uint64(rep))).Shuffle(len(order), func(i, j int) { order[i], order[j] = order[j], order[i] })
		for _, p := range order {
			dir := filepath.Join(root, "run")
			f28Copy(t, tmpl, dir)
			opt := defaultMaintOptions()
			opt.Wait = 5 * time.Second
			switch p {
			case "off":
				opt.RecompressRaw = false
			case "def":
				maintRawMinBenefit = archiveMinBenefit
			default:
				v, err := strconv.ParseFloat(p, 64)
				if strings.HasPrefix(p, "auto:") {
					cal, cerr := f28LoadCalib(os.Getenv("F28_CALIB"))
					if cerr != nil {
						t.Fatal(cerr)
					}
					d := f28PlanRaw(cal, f28Profiles[strings.TrimPrefix(p, "auto:")])
					opt.RecompressRaw, v, err = !d.Off, d.Theta, nil
					t.Logf("%s -> %+v", p, d)
				}
				if err != nil {
					t.Fatal(err)
				}
				maintRawMinBenefit = v
			}
			s, err := openStoreWith(dir, true, true, true)
			if err != nil {
				t.Fatal(err)
			}
			m := f28MaintToRest(t, s, opt)
			s.Close()
			maintRawMinBenefit = archiveMinBenefit
			after := f28TreeBytes(dir)
			s, err = OpenStore(dir)
			if err != nil {
				t.Fatal(err)
			}
			rd := f28Reads(t, s, objs, seed+uint64(rep), 400)
			s.Close()
			row := map[string]any{"exp": "raw", "plan": p, "rep": rep, "logical_bytes": logical, "alloc_before": base, "alloc_after": after}
			for k, v := range m {
				row[k] = v
			}
			for k, v := range rd {
				row[k] = v
			}
			f28Emit(row)
			t.Logf("%s rep%d: %v", p, rep, row)
		}
	}
}

// f28OpenLoop issues ops at a fixed rate from n workers and records latency from each op's scheduled start
// (no coordinated omission). It stops at stop() or dur.
func f28OpenLoop(rate float64, workers int, dur time.Duration, stop func() bool, op func(i int) error) (lat []float64, done int64, errs int64) {
	lat, _, done, errs = f28OpenLoopAt(rate, workers, dur, stop, op)
	return
}

// f28OpenLoopAt also returns each op's scheduled start (unix ns), aligned with lat.
func f28OpenLoopAt(rate float64, workers int, dur time.Duration, stop func() bool, op func(i int) error) (lat []float64, at []int64, done int64, errs int64) {
	var mu sync.Mutex
	start := time.Now()
	gap := time.Duration(float64(time.Second) / rate)
	var next atomic.Int64
	var wg sync.WaitGroup
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			var mine []float64
			var mineAt []int64
			for {
				i := next.Add(1) - 1
				at := start.Add(time.Duration(i) * gap)
				mineAt = append(mineAt, at.UnixNano())
				if at.Sub(start) > dur || stop() {
					mineAt = mineAt[:len(mineAt)-1]
					break
				}
				if d := time.Until(at); d > 0 {
					time.Sleep(d)
				}
				if op(int(i)) != nil {
					atomic.AddInt64(&errs, 1)
				}
				mine = append(mine, float64(time.Since(at).Nanoseconds())/1e3)
				atomic.AddInt64(&done, 1)
			}
			mu.Lock()
			lat = append(lat, mine...)
			at = append(at, mineAt...)
			mu.Unlock()
		}()
	}
	wg.Wait()
	return
}

// TestF28FgBg: one raw fixture; per plan (workers/duty), a copy runs online passes to rest while foreground
// clients issue 4 KiB range GETs and 64 KiB PUTs open-loop; a no-maintenance baseline gives the floor.
// F28_PLANS: comma list of w<workers>d<duty> or "none".
func TestF28FgBg(t *testing.T) {
	if os.Getenv("F28_ROWS") == "" {
		t.Skip("set F28_ROWS")
	}
	set, reps, seed := f28Getenv("F28_SET", "train"), f28EnvInt("F28_REPS", 3), uint64(f28EnvInt("F28_SEED", 1))
	plans := strings.Split(f28Getenv("F28_PLANS", "none,w1d0,w2d0,w4d0,w1d50,w2d50"), ",")
	rate, _ := strconv.ParseFloat(f28Getenv("F28_RATE", "1500"), 64)
	t.Setenv("ZEROS3_CHUNK_CACHE_MIB", "0")
	root := f28Scratch(t)
	for rep := range reps {
		tmpl := filepath.Join(root, "tmpl")
		os.RemoveAll(tmpl)
		objs := f28BuildRawFixture(t, tmpl, set, seed+uint64(rep)*1000, 1<<20)
		order := slices.Clone(plans)
		rand.New(rand.NewPCG(seed, uint64(rep)+77)).Shuffle(len(order), func(i, j int) { order[i], order[j] = order[j], order[i] })
		for _, p := range order {
			dir := filepath.Join(root, "run")
			f28Copy(t, tmpl, dir)
			s, err := openStoreWith(dir, true, true, true)
			if err != nil {
				t.Fatal(err)
			}
			g := newF28Gen(set, seed+uint64(rep))
			putBodies := make([][]byte, 64)
			for i := range putBodies {
				putBodies[i] = g.class([]string{"text", "log", "binary", "random"}[i%4], 64<<10)
			}
			var mdone atomic.Bool
			var mStart, mEnd atomic.Int64
			var mrow map[string]any
			var mwg sync.WaitGroup
			workers, duty := 0, 0
			if p != "none" {
				auto := p == "auto"
				if !auto {
					fmt.Sscanf(p, "w%dd%d", &workers, &duty)
				}
				opt := defaultMaintOptions()
				opt.Wait, opt.DutyPercent = 5*time.Second, duty
				mwg.Add(1)
				go func() {
					defer mwg.Done()
					c0, w0 := f28CPU(), time.Now()
					time.Sleep(time.Second) // foreground reaches steady state; auto observes its CPU meanwhile
					if auto {
						cal, err := f28LoadCalib(os.Getenv("F28_CALIB"))
						if err != nil {
							t.Error(err)
							return
						}
						fg := (f28CPU() - c0).Seconds() / time.Since(w0).Seconds()
						workers, _ = f28PlanWorkers(cal, runtime.GOMAXPROCS(0), f28CgroupCPU(), fg)
						t.Logf("auto: fg %.2f CPU -> %d workers", fg, workers)
					}
					os.Setenv("ZEROS3_MAINT_WORKERS", strconv.Itoa(workers))
					mStart.Store(time.Now().UnixNano())
					mrow = f28MaintToRest(t, s, opt)
					mEnd.Store(time.Now().UnixNano())
					os.Unsetenv("ZEROS3_MAINT_WORKERS")
					mdone.Store(true)
				}()
			}
			r := rand.New(rand.NewPCG(seed, uint64(rep)))
			keys := make([]string, 1<<16)
			offs := make([]int64, len(keys))
			for i := range keys {
				o := objs[r.IntN(len(objs))]
				keys[i], offs[i] = o.key, int64(r.IntN(o.size/4096))*4096
			}
			dur := 60 * time.Second
			if p == "none" {
				dur = 8 * time.Second
			}
			var pl []float64
			var pat []int64
			var pwg sync.WaitGroup
			pwg.Add(1)
			go func() {
				defer pwg.Done()
				pl, pat, _, _ = f28OpenLoopAt(rate/30, 2, dur, func() bool { return p != "none" && mdone.Load() }, func(i int) error {
					_, err := s.PutObject("b", fmt.Sprintf("fg/%d-%d", rep, i), putBodies[i%len(putBodies)], "application/octet-stream", nil)
					return err
				})
			}()
			c0 := f28CPU()
			gl, gat, gdone, gerr := f28OpenLoopAt(rate, 8, dur, func() bool { return p != "none" && mdone.Load() }, func(i int) error {
				_, _, _, err := s.GetObjectRange("b", keys[i%len(keys)], byteRange{offs[i%len(keys)], offs[i%len(keys)] + 4095})
				return err
			})
			pwg.Wait()
			mwg.Wait()
			cpu := (f28CPU() - c0).Seconds()
			s.Close()
			// Latency over the maintenance window only (the whole run for "none").
			win := func(l []float64, a []int64) []float64 {
				if p == "none" {
					return l
				}
				var w []float64
				for i := range l {
					if a[i] >= mStart.Load() && a[i] <= mEnd.Load() {
						w = append(w, l[i])
					}
				}
				if len(w) == 0 {
					return []float64{0}
				}
				return w
			}
			gl, pl = win(gl, gat), win(pl, pat)
			gd, pd := f28Dur("get", gl), f28Dur("put", pl)
			row := map[string]any{"exp": "fgbg", "plan": p, "rep": rep, "workers": workers, "duty": duty, "rate": rate,
				"get_n": gdone, "get_err": gerr, "get_p50_us": gd.P50US, "get_p99_us": gd.P99US, "get_p999_us": f28Pct(gl, .999), "get_max_us": gd.MaxUS,
				"put_n": len(pl), "put_p50_us": pd.P50US, "put_p99_us": pd.P99US, "cpu_s": cpu, "alloc_after": f28TreeBytes(dir)}
			for k, v := range mrow {
				row[k] = v
			}
			f28Emit(row)
			t.Logf("%s rep%d: get p50 %.0f p99 %.0f put p99 %.0f maint %v", p, rep, gd.P50US, gd.P99US, pd.P99US, mrow["maint_wall_s"])
		}
	}
}

// TestF28Cache: the joint representation x memory decision. One raw fixture per rep (small objects in segments,
// large 1 MiB objects); per admission threshold a copy runs online passes to rest; then per cache split the same
// closed-loop Zipf GET stream (4 clients) runs on a fresh open. F28_PLANS: comma list of "<theta>:<chunk>-<manifest>"
// with theta off|def|<number>|auto:<profile> and MiB budgets; "default" = def with the cache env unset.
func TestF28Cache(t *testing.T) {
	if os.Getenv("F28_ROWS") == "" {
		t.Skip("set F28_ROWS")
	}
	set, reps, seed := f28Getenv("F28_SET", "train"), f28EnvInt("F28_REPS", 3), uint64(f28EnvInt("F28_SEED", 1))
	plans := strings.Split(f28Getenv("F28_PLANS", "default,def:8-0,def:0-8,def:0-0"), ",")
	nOps, nSmall, nLarge := f28EnvInt("F28_OPS", 40000), f28EnvInt("F28_SMALL", 20000), f28EnvInt("F28_LARGE", 64)
	zs, _ := strconv.ParseFloat(f28Getenv("F28_ZIPF", "1.1"), 64)
	smallShare := f28EnvInt("F28_SMALL_PCT", 60)
	root := f28Scratch(t)
	groups := map[string][]string{}
	var thetas []string
	for _, p := range plans {
		th := "def"
		if p != "default" {
			th = p[:strings.LastIndex(p, ":")]
		}
		if groups[th] == nil {
			thetas = append(thetas, th)
		}
		groups[th] = append(groups[th], p)
	}
	defer func() { maintRawMinBenefit = archiveMinBenefit }()
	for rep := range reps {
		tmpl := filepath.Join(root, "tmpl")
		os.RemoveAll(tmpl)
		g := newF28Gen(set, seed+uint64(rep)*1000)
		s, err := OpenStore(tmpl)
		if err != nil {
			t.Fatal(err)
		}
		s.CreateBucket("b")
		var logical int64
		smallCls := []string{"text", "log", "random"}
		largeCls := []string{"text", "binary", "log", "mix50", "random"}
		for i := range nSmall {
			b := g.class(smallCls[i%len(smallCls)], 4096+g.r.IntN(12288))
			logical += int64(len(b))
			if _, err := s.PutObject("b", fmt.Sprintf("s/%06d", i), b, "", nil); err != nil {
				t.Fatal(err)
			}
		}
		for i := range nLarge {
			logical += 1 << 20
			if _, err := s.PutObject("b", fmt.Sprintf("l/%04d", i), g.class(largeCls[i%len(largeCls)], 1<<20), "", nil); err != nil {
				t.Fatal(err)
			}
		}
		s.Close()
		zr := rand.New(rand.NewPCG(seed+uint64(rep), 5))
		zSmall := newF28Zipf(zr, zs, nSmall)
		zLarge := newF28Zipf(zr, zs, nLarge*256)
		type op struct {
			k   string
			off int64
		}
		ops := make([]op, nOps)
		for i := range ops {
			if zr.IntN(100) < smallShare {
				ops[i] = op{fmt.Sprintf("s/%06d", zSmall.next()), -1}
			} else {
				v := zLarge.next()
				ops[i] = op{fmt.Sprintf("l/%04d", v%nLarge), int64(v/nLarge) * 4096}
			}
		}
		order := slices.Clone(thetas)
		rand.New(rand.NewPCG(seed, uint64(rep)+5)).Shuffle(len(order), func(i, j int) { order[i], order[j] = order[j], order[i] })
		for _, th := range order {
			dir := filepath.Join(root, "run")
			f28Copy(t, tmpl, dir)
			opt := defaultMaintOptions()
			opt.Wait = 5 * time.Second
			thv := archiveMinBenefit
			switch {
			case th == "off":
				opt.RecompressRaw = false
			case th == "def":
			case strings.HasPrefix(th, "auto:"):
				cal, err := f28LoadCalib(os.Getenv("F28_CALIB"))
				if err != nil {
					t.Fatal(err)
				}
				d := f28PlanRaw(cal, f28Profiles[strings.TrimPrefix(th, "auto:")])
				opt.RecompressRaw, thv = !d.Off, d.Theta
			default:
				thv, err = strconv.ParseFloat(th, 64)
				if err != nil {
					t.Fatal(err)
				}
			}
			maintRawMinBenefit = thv
			s, err := openStoreWith(dir, true, true, true)
			if err != nil {
				t.Fatal(err)
			}
			mrow := f28MaintToRest(t, s, opt)
			s.Close()
			maintRawMinBenefit = archiveMinBenefit
			alloc := f28TreeBytes(dir)
			sub := slices.Clone(groups[th])
			rand.New(rand.NewPCG(seed, uint64(rep)+9)).Shuffle(len(sub), func(i, j int) { sub[i], sub[j] = sub[j], sub[i] })
			for _, p := range sub {
				for _, k := range []string{"ZEROS3_CHUNK_CACHE_MIB", "ZEROS3_MANIFEST_CACHE_MIB"} {
					os.Unsetenv(k)
				}
				c, m := 32, 32
				if p != "default" {
					fmt.Sscanf(p[strings.LastIndex(p, ":")+1:], "%d-%d", &c, &m)
					os.Setenv("ZEROS3_CHUNK_CACHE_MIB", strconv.Itoa(c))
					os.Setenv("ZEROS3_MANIFEST_CACHE_MIB", strconv.Itoa(m))
				}
				runtime.GC()
				s, err := OpenStore(dir)
				if err != nil {
					t.Fatal(err)
				}
				for _, o := range ops[:nOps/2] { // warm
					if o.off < 0 {
						s.GetObject("b", o.k)
					} else {
						s.GetObjectRange("b", o.k, byteRange{o.off, o.off + 4095})
					}
				}
				var next atomic.Int64
				lat := make([]float64, nOps)
				var wg sync.WaitGroup
				c0, w0 := f28CPU(), time.Now()
				for range 4 {
					wg.Add(1)
					go func() {
						defer wg.Done()
						for {
							i := int(next.Add(1) - 1)
							if i >= nOps {
								return
							}
							o := ops[i]
							t0 := time.Now()
							var err error
							if o.off < 0 {
								_, _, err = s.GetObject("b", o.k)
							} else {
								_, _, _, err = s.GetObjectRange("b", o.k, byteRange{o.off, o.off + 4095})
							}
							if err != nil {
								t.Error(err)
								return
							}
							lat[i] = float64(time.Since(t0).Nanoseconds()) / 1e3
						}
					}()
				}
				wg.Wait()
				wall, cpu := time.Since(w0).Seconds(), (f28CPU() - c0).Seconds()
				var ms runtime.MemStats
				runtime.ReadMemStats(&ms)
				s.Close()
				var sl, ll []float64
				for i, o := range ops {
					if o.off < 0 {
						sl = append(sl, lat[i])
					} else {
						ll = append(ll, lat[i])
					}
				}
				sd, ld, ad := f28Dur("small", sl), f28Dur("large", ll), f28Dur("all", lat)
				row := map[string]any{"exp": "cache", "plan": p, "theta": th, "theta_v": thv, "recompress": opt.RecompressRaw, "rep": rep, "chunk": c, "manifest": m,
					"ops": nOps, "zipf": zs, "small_pct": smallShare, "logical_bytes": logical, "alloc_after": alloc,
					"ops_per_s": float64(nOps) / wall, "cpu_us_per_op": cpu * 1e6 / float64(nOps), "p50_us": ad.P50US, "p99_us": ad.P99US,
					"small_p50_us": sd.P50US, "small_p99_us": sd.P99US, "large_p50_us": ld.P50US, "large_p99_us": ld.P99US,
					"heap_inuse_mib": float64(ms.HeapInuse) / (1 << 20)}
				for k, v := range mrow {
					row[k] = v
				}
				f28Emit(row)
				t.Logf("%s rep%d: %.0f ops/s cpu %.0f us/op p99 %.0f alloc %.1f MiB maint %.2fs", p, rep, row["ops_per_s"], row["cpu_us_per_op"], ad.P99US, float64(alloc)/(1<<20), mrow["maint_cpu_s"])
			}
		}
	}
}

type f28Zipf struct {
	cdf  []float64
	r    *rand.Rand
	perm []int
}

// newF28Zipf draws ranks 0..n-1 with P(k) ∝ 1/(k+1)^s, mapped through a fixed permutation so hot keys are scattered.
func newF28Zipf(r *rand.Rand, s float64, n int) *f28Zipf {
	z := &f28Zipf{cdf: make([]float64, n), r: r, perm: r.Perm(n)}
	acc := 0.0
	for k := range n {
		acc += 1 / math.Pow(float64(k+1), s)
		z.cdf[k] = acc
	}
	for k := range n {
		z.cdf[k] /= acc
	}
	return z
}

func (z *f28Zipf) next() int {
	u := z.r.Float64()
	k, _ := slices.BinarySearch(z.cdf, u)
	return z.perm[min(k, len(z.perm)-1)]
}
