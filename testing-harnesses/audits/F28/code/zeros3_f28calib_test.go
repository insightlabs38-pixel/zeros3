//go:build f28lab

package main

// F28 calibration prototype (research, not a regression test): go test -tags f28lab -run '^TestF28Calibrate$'.
//
//	F28_OUT      calibration JSON (written atomically)
//	F28_SCRATCH  scratch directory on the filesystem to characterise (never a live store); default t.TempDir()
//	F28_BUDGET   quick|full (default quick): sample counts and sizes
//	F28_LABEL    free-form run label (regime) recorded in the result
//
// It measures the engine's own primitives (the functions the store calls), fits fixed cost + per-byte slope
// with bootstrap intervals, fits parallel scaling (USL), probes file write+fsync and cold/warm pread on its own
// scratch files only (posix_fadvise DONTNEED on files it wrote; it never drops shared caches), and records its
// own cost (wall, CPU, peak RSS, scratch bytes). The schema is code/calib.schema.json in the F28 audit.

import (
	"bytes"
	"crypto/md5"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"hash/crc32"
	"math"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

const f28Schema = "zeros3.calibration/v0"

type f28Fit struct {
	Name     string     `json:"name"`
	Class    string     `json:"class,omitempty"`
	FixedNS  float64    `json:"fixed_ns"`
	SlopeNSB float64    `json:"slope_ns_per_byte"`
	SlopeCI  [2]float64 `json:"slope_ci95"`
	FixedCI  [2]float64 `json:"fixed_ci95"`
	R2       float64    `json:"r2"`
	Ratio    float64    `json:"ratio,omitempty"` // output/input bytes for codecs
	Points   []f28Pt    `json:"points"`
}

type f28Pt struct {
	Size   int       `json:"size"`
	MedNS  float64   `json:"med_ns"`
	P10NS  float64   `json:"p10_ns"`
	P90NS  float64   `json:"p90_ns"`
	RSD    float64   `json:"rsd"`
	N      int       `json:"n"`
	Sample []float64 `json:"-"`
}

type f28Dist struct {
	Name  string  `json:"name"`
	N     int     `json:"n"`
	P50US float64 `json:"p50_us"`
	P90US float64 `json:"p90_us"`
	P99US float64 `json:"p99_us"`
	MaxUS float64 `json:"max_us"`
	Mean  float64 `json:"mean_us"`
}

type f28Scale struct {
	Name   string    `json:"name"`
	Procs  []int     `json:"procs"`
	MBps   []float64 `json:"mb_per_s"`
	Alpha  float64   `json:"usl_alpha"` // contention
	Beta   float64   `json:"usl_beta"`  // coherency
	Peak   float64   `json:"usl_peak_n"`
	Effect int       `json:"effective_workers"` // smallest n reaching 90% of the best measured throughput
}

type f28Calib struct {
	Schema   string         `json:"schema"`
	Label    string         `json:"label"`
	Budget   string         `json:"budget"`
	Host     map[string]any `json:"host"`
	Fits     []f28Fit       `json:"fits"`
	Dists    []f28Dist      `json:"dists"`
	Scale    []f28Scale     `json:"scale"`
	Memory   map[string]any `json:"memory"`
	Cost     map[string]any `json:"calibration_cost"`
	Derived  map[string]any `json:"derived"`
	Warnings []string       `json:"warnings,omitempty"`
}

func f28Getenv(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}

func f28ReadFirst(paths ...string) string {
	for _, p := range paths {
		if b, err := os.ReadFile(p); err == nil {
			return strings.TrimSpace(string(b))
		}
	}
	return ""
}

// f28CgroupCPU returns the CPU quota in CPUs from the process's cgroup (v1 or v2), or 0 when unlimited.
func f28CgroupCPU() float64 {
	b, _ := os.ReadFile("/proc/self/cgroup")
	for _, l := range strings.Split(string(b), "\n") {
		f := strings.SplitN(l, ":", 3)
		if len(f) != 3 {
			continue
		}
		if f[0] == "0" && f[1] == "" {
			if v := f28ReadFirst("/sys/fs/cgroup" + f[2] + "/cpu.max"); v != "" {
				p := strings.Fields(v)
				if len(p) == 2 && p[0] != "max" {
					q, _ := strconv.ParseFloat(p[0], 64)
					per, _ := strconv.ParseFloat(p[1], 64)
					return q / per
				}
			}
		}
		if strings.Contains(","+f[1]+",", ",cpu,") {
			q, _ := strconv.ParseFloat(f28ReadFirst("/sys/fs/cgroup/cpu"+f[2]+"/cpu.cfs_quota_us"), 64)
			per, _ := strconv.ParseFloat(f28ReadFirst("/sys/fs/cgroup/cpu"+f[2]+"/cpu.cfs_period_us"), 64)
			if q > 0 && per > 0 {
				return q / per
			}
		}
	}
	return 0
}

func f28CgroupMem() int64 {
	b, _ := os.ReadFile("/proc/self/cgroup")
	for _, l := range strings.Split(string(b), "\n") {
		f := strings.SplitN(l, ":", 3)
		if len(f) == 3 && strings.Contains(","+f[1]+",", ",memory,") {
			v, _ := strconv.ParseInt(f28ReadFirst("/sys/fs/cgroup/memory"+f[2]+"/memory.limit_in_bytes"), 10, 64)
			if v > 0 && v < 1<<60 {
				return v
			}
		}
	}
	return 0
}

func f28Host(scratch string) map[string]any {
	h := map[string]any{}
	if b, err := os.ReadFile("/proc/cpuinfo"); err == nil {
		for _, l := range strings.Split(string(b), "\n") {
			if strings.HasPrefix(l, "model name") {
				h["cpu_model"] = strings.TrimSpace(strings.SplitN(l, ":", 2)[1])
			}
			if strings.HasPrefix(l, "flags") {
				fl := strings.Fields(strings.SplitN(l, ":", 2)[1])
				var keep []string
				for _, f := range fl {
					switch f {
					case "sha_ni", "avx2", "avx512f", "bmi2", "pclmulqdq", "sse4_2", "hypervisor":
						keep = append(keep, f)
					}
				}
				h["cpu_flags"] = keep
				break
			}
		}
	}
	h["num_cpu"], h["gomaxprocs"] = runtime.NumCPU(), runtime.GOMAXPROCS(0)
	h["cgroup_cpu_quota"], h["cgroup_mem_limit"] = f28CgroupCPU(), f28CgroupMem()
	h["gomemlimit"] = debug.SetMemoryLimit(-1)
	h["go"], h["goarch"] = runtime.Version(), runtime.GOARCH
	h["kernel"] = f28ReadFirst("/proc/sys/kernel/osrelease")
	if b, err := os.ReadFile("/proc/meminfo"); err == nil {
		for _, l := range strings.Split(string(b), "\n") {
			if strings.HasPrefix(l, "MemTotal:") || strings.HasPrefix(l, "MemAvailable:") {
				f := strings.Fields(l)
				v, _ := strconv.ParseInt(f[1], 10, 64)
				h[strings.TrimSuffix(f[0], ":")+"_kib"] = v
			}
		}
	}
	var st syscall.Statfs_t
	if syscall.Statfs(scratch, &st) == nil {
		h["fs_type"] = fmt.Sprintf("0x%x", st.Type)
		h["fs_bsize"] = st.Bsize
		h["fs_free_bytes"] = int64(st.Bavail) * st.Bsize
		h["fs_total_bytes"] = int64(st.Blocks) * st.Bsize
	}
	if fi, err := os.Stat(scratch); err == nil {
		if s, ok := fi.Sys().(*syscall.Stat_t); ok {
			h["fs_dev"] = fmt.Sprintf("%d:%d", s.Dev>>8&0xfff, s.Dev&0xff|s.Dev>>12&0xfff00)
		}
	}
	h["load_avg"] = f28ReadFirst("/proc/loadavg")
	if exe, err := os.Executable(); err == nil {
		if b, err := os.ReadFile(exe); err == nil {
			s := sha256.Sum256(b)
			h["exe_sha256_12"] = fmt.Sprintf("%x", s[:6])
		}
	}
	if out, err := exec.Command("git", "rev-parse", "--short=12", "HEAD").Output(); err == nil {
		h["engine_rev"] = strings.TrimSpace(string(out))
	}
	return h
}

// f28Corpus builds the data classes: text (Go sources), binary (toolchain executables), random, and log-like
// low-entropy records. Each is n bytes, deterministic for one toolchain.
func f28Corpus(n int) map[string][]byte {
	root := runtime.GOROOT()
	text := make([]byte, 0, n)
	filepath.WalkDir(filepath.Join(root, "src"), func(p string, d os.DirEntry, err error) error {
		if err != nil || len(text) >= n || d.IsDir() || !strings.HasSuffix(p, ".go") {
			return nil
		}
		b, _ := os.ReadFile(p)
		text = append(text, b...)
		return nil
	})
	bin := make([]byte, 0, n)
	filepath.WalkDir(filepath.Join(root, "pkg", "tool"), func(p string, d os.DirEntry, err error) error {
		if err != nil || len(bin) >= n || d.IsDir() {
			return nil
		}
		b, _ := os.ReadFile(p)
		bin = append(bin, b...)
		return nil
	})
	r := rand.New(rand.NewPCG(28, 1))
	rnd := make([]byte, n)
	for i := 0; i+8 <= n; i += 8 {
		v := r.Uint64()
		for k := range 8 {
			rnd[i+k] = byte(v >> (8 * k))
		}
	}
	var lg bytes.Buffer
	t0 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for i := 0; lg.Len() < n; i++ {
		fmt.Fprintf(&lg, "%s level=info svc=api req=%08x path=/v1/items/%d status=%d dur_ms=%d\n",
			t0.Add(time.Duration(i)*time.Millisecond*37).Format(time.RFC3339Nano), r.Uint32(), r.IntN(5000), []int{200, 200, 200, 404, 500}[r.IntN(5)], r.IntN(900))
	}
	pad := func(b []byte) []byte {
		for len(b) < n {
			b = append(b, b[:min(len(b), n-len(b))]...)
		}
		return b[:n]
	}
	return map[string][]byte{"text": pad(text), "binary": pad(bin), "random": rnd, "log": lg.Bytes()[:n]}
}

// f28Sample times f in batches of at least minDur and returns k ns-per-call samples.
func f28Sample(k int, minDur time.Duration, f func()) []float64 {
	f() // warm
	out := make([]float64, 0, k)
	iters := 1
	for len(out) < k {
		t := time.Now()
		for range iters {
			f()
		}
		d := time.Since(t)
		if d < minDur && iters < 1<<20 {
			iters *= 2
			continue
		}
		out = append(out, float64(d.Nanoseconds())/float64(iters))
	}
	return out
}

func f28Pct(s []float64, p float64) float64 {
	c := slices.Clone(s)
	sort.Float64s(c)
	if len(c) == 0 {
		return 0
	}
	i := p * float64(len(c)-1)
	lo := int(math.Floor(i))
	hi := min(lo+1, len(c)-1)
	return c[lo] + (c[hi]-c[lo])*(i-float64(lo))
}

func f28Point(size int, s []float64) f28Pt {
	m := 0.0
	for _, v := range s {
		m += v
	}
	m /= float64(len(s))
	sd := 0.0
	for _, v := range s {
		sd += (v - m) * (v - m)
	}
	sd = math.Sqrt(sd / float64(max(1, len(s)-1)))
	return f28Pt{Size: size, MedNS: f28Pct(s, .5), P10NS: f28Pct(s, .1), P90NS: f28Pct(s, .9), RSD: sd / m, N: len(s), Sample: s}
}

func f28LinFit(xs, ys []float64) (a, b, r2 float64) {
	n := float64(len(xs))
	var sx, sy, sxx, sxy float64
	for i := range xs {
		sx, sy, sxx, sxy = sx+xs[i], sy+ys[i], sxx+xs[i]*xs[i], sxy+xs[i]*ys[i]
	}
	b = (n*sxy - sx*sy) / (n*sxx - sx*sx)
	a = (sy - b*sx) / n
	m := sy / n
	var ss, sr float64
	for i := range xs {
		ss += (ys[i] - m) * (ys[i] - m)
		e := ys[i] - (a + b*xs[i])
		sr += e * e
	}
	if ss > 0 {
		r2 = 1 - sr/ss
	}
	return
}

// f28FitPoints fits fixed + slope*size on the medians and bootstraps the samples for 95% intervals.
func f28FitPoints(name, class string, pts []f28Pt) f28Fit {
	xs, ys := []float64{}, []float64{}
	for _, p := range pts {
		xs, ys = append(xs, float64(p.Size)), append(ys, p.MedNS)
	}
	a, b, r2 := f28LinFit(xs, ys)
	r := rand.New(rand.NewPCG(7, uint64(len(name))))
	var as, bs []float64
	for range 400 {
		ys2 := make([]float64, len(pts))
		for i, p := range pts {
			bs := make([]float64, len(p.Sample))
			for j := range bs {
				bs[j] = p.Sample[r.IntN(len(p.Sample))]
			}
			ys2[i] = f28Pct(bs, .5)
		}
		a2, b2, _ := f28LinFit(xs, ys2)
		as, bs = append(as, a2), append(bs, b2)
	}
	return f28Fit{Name: name, Class: class, FixedNS: a, SlopeNSB: b, R2: r2, Points: pts,
		FixedCI: [2]float64{f28Pct(as, .025), f28Pct(as, .975)}, SlopeCI: [2]float64{f28Pct(bs, .025), f28Pct(bs, .975)}}
}

func f28Dur(name string, us []float64) f28Dist {
	m := 0.0
	for _, v := range us {
		m += v
	}
	return f28Dist{Name: name, N: len(us), P50US: f28Pct(us, .5), P90US: f28Pct(us, .9), P99US: f28Pct(us, .99), MaxUS: f28Pct(us, 1), Mean: m / float64(len(us))}
}

func f28Fadvise(f *os.File) {
	syscall.Syscall6(syscall.SYS_FADVISE64, f.Fd(), 0, 0, 4 /* POSIX_FADV_DONTNEED */, 0, 0)
}

func f28CPU() time.Duration {
	var ru syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &ru)
	return time.Duration(ru.Utime.Nano() + ru.Stime.Nano())
}

func f28MaxRSS() int64 {
	var ru syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &ru)
	return ru.Maxrss << 10
}

// f28USL fits the universal scalability law to relative capacity C(n) = X(n)/X(1):
// n/C - 1 = alpha (n-1) + beta n (n-1), least squares through the origin.
func f28USL(procs []int, x []float64) (alpha, beta, peak float64) {
	var a11, a12, a22, b1, b2 float64
	for i, n := range procs {
		if n == 1 {
			continue
		}
		c := x[i] / x[0]
		y := float64(n)/c - 1
		u, v := float64(n-1), float64(n*(n-1))
		a11, a12, a22, b1, b2 = a11+u*u, a12+u*v, a22+v*v, b1+u*y, b2+v*y
	}
	det := a11*a22 - a12*a12
	if det == 0 {
		return 0, 0, 0
	}
	alpha, beta = (b1*a22-b2*a12)/det, (a11*b2-a12*b1)/det
	if beta > 0 {
		peak = math.Sqrt((1 - math.Max(alpha, 0)) / beta)
	} else {
		peak = -1 // no coherency penalty measured
	}
	return
}

func TestF28Calibrate(t *testing.T) {
	outPath := os.Getenv("F28_OUT")
	if outPath == "" {
		t.Skip("set F28_OUT")
	}
	budget := f28Getenv("F28_BUDGET", "quick")
	scratch := os.Getenv("F28_SCRATCH")
	if scratch == "" {
		scratch = t.TempDir()
	} else {
		var err error
		if scratch, err = os.MkdirTemp(scratch, "f28calib-"); err != nil {
			t.Fatal(err)
		}
		defer os.RemoveAll(scratch)
	}
	w0, c0 := time.Now(), f28CPU()
	k, minDur := 9, 2*time.Millisecond
	sizes := []int{4 << 10, 64 << 10, 256 << 10, 1 << 20}
	if budget == "full" {
		k, minDur = 25, 5*time.Millisecond
	}
	cal := &f28Calib{Schema: f28Schema, Label: os.Getenv("F28_LABEL"), Budget: budget, Host: f28Host(scratch),
		Memory: map[string]any{}, Cost: map[string]any{}, Derived: map[string]any{}}
	// Refuse to fill the device: keep scratch use far below free space and a 5% floor.
	if free, _ := cal.Host["fs_free_bytes"].(int64); free > 0 {
		if tot, _ := cal.Host["fs_total_bytes"].(int64); free < tot/20+(256<<20) {
			t.Skipf("scratch filesystem below 5%% + 256 MiB free (%d bytes): refusing to calibrate I/O", free)
		}
	}
	corpus := f28Corpus(8 << 20)
	text := corpus["text"]

	// Digests and checksums: data-independent; one class.
	for _, h := range []struct {
		name string
		f    func([]byte)
	}{
		{"sha256", func(b []byte) { sha256.Sum256(b) }},
		{"md5", func(b []byte) { md5.Sum(b) }},
		{"crc32c", func(b []byte) { crc32.Checksum(b, castagnoliTable) }},
		{"copy", func(b []byte) { dst := make([]byte, len(b)); copy(dst, b) }},
	} {
		var pts []f28Pt
		for _, sz := range sizes {
			b := text[:sz]
			pts = append(pts, f28Point(sz, f28Sample(k, minDur, func() { h.f(b) })))
		}
		cal.Fits = append(cal.Fits, f28FitPoints(h.name, "any", pts))
	}
	// CDC boundary search over whole buffers, per class.
	for _, cls := range []string{"text", "binary", "random", "log"} {
		var pts []f28Pt
		var chunks int
		for _, sz := range []int{1 << 20, 4 << 20, 8 << 20} {
			d := corpus[cls][:sz]
			pts = append(pts, f28Point(sz, f28Sample(k, minDur, func() {
				chunks = 0
				for p := 0; p < len(d); {
					p += findCDCBoundary(d[p:])
					chunks++
				}
			})))
		}
		f := f28FitPoints("cdc", cls, pts)
		f.Ratio = float64(8<<20) / float64(chunks) // mean chunk bytes
		cal.Fits = append(cal.Fits, f)
	}
	// Pack record codecs: adaptive DEFLATE (packCompressor) and the engine's inflate; LZRC encode/decode.
	for _, cls := range []string{"text", "binary", "random", "log"} {
		pc := newPackCompressor()
		var encPts, decPts []f28Pt
		var in, outB int
		for _, sz := range []int{4 << 10, 64 << 10, 256 << 10} {
			d := corpus[cls][sz : 2*sz]
			var payload []byte
			var codec byte
			encPts = append(encPts, f28Point(sz, f28Sample(k, minDur, func() { payload, codec = pc.encode(d) })))
			payload = slices.Clone(payload)
			in, outB = in+sz, outB+len(payload)
			if codec != 0 {
				dst := make([]byte, sz)
				decPts = append(decPts, f28Point(sz, f28Sample(k, minDur, func() {
					if err := inflateExact(dst, payload, nil); err != nil {
						t.Fatal(err)
					}
				})))
			}
		}
		f := f28FitPoints("deflate_encode", cls, encPts)
		f.Ratio = float64(outB) / float64(in)
		cal.Fits = append(cal.Fits, f)
		if len(decPts) >= 2 {
			cal.Fits = append(cal.Fits, f28FitPoints("inflate", cls, decPts))
		}
		e := newLZRCEncoder()
		e.setDict(nil, nil)
		encPts, decPts, in, outB = nil, nil, 0, 0
		for _, sz := range []int{4 << 10, 64 << 10} {
			d := corpus[cls][sz : 2*sz]
			var out []byte
			var ok bool
			encPts = append(encPts, f28Point(sz, f28Sample(max(5, k/2), minDur, func() { out, ok = e.encodeBlock(nil, d, len(d)) })))
			in += sz
			if !ok {
				outB += sz
				continue
			}
			outB += len(out)
			out = slices.Clone(out)
			win := make([]byte, sz)
			decPts = append(decPts, f28Point(sz, f28Sample(k, minDur, func() {
				var m lzrcModel
				m.reset()
				if err := lzrcDecode(win, 0, out, &m); err != nil {
					t.Fatal(err)
				}
			})))
		}
		f = f28FitPoints("lzrc_encode", cls, encPts)
		f.Ratio = float64(outB) / float64(in)
		cal.Fits = append(cal.Fits, f)
		if len(decPts) >= 2 {
			cal.Fits = append(cal.Fits, f28FitPoints("lzrc_decode", cls, decPts))
		}
	}
	// Memory: copy bandwidth by working set and dependent random-access latency (pointer chase).
	{
		bw := map[string]float64{}
		lat := map[string]float64{}
		maxWS := 256 << 20
		if budget == "quick" {
			maxWS = 128 << 20
		}
		for ws := 16 << 10; ws <= maxWS; ws *= 4 {
			src, dst := make([]byte, ws), make([]byte, ws)
			s := f28Sample(max(5, k/2), minDur, func() { copy(dst, src) })
			bw[strconv.Itoa(ws>>10)+"KiB"] = float64(ws) / f28Pct(s, .5) // bytes per ns = GB/s
			n := ws / 64
			idx := make([]int32, n*16)
			perm := rand.New(rand.NewPCG(3, uint64(ws))).Perm(n)
			for i := range n {
				idx[perm[i]*16] = int32(perm[(i+1)%n] * 16)
			}
			steps := 1 << 16
			var sink int32
			s = f28Sample(max(5, k/2), minDur, func() {
				p := int32(0)
				for range steps {
					p = idx[p]
				}
				sink += p
			})
			lat[strconv.Itoa(ws>>10)+"KiB"] = f28Pct(s, .5) / float64(steps)
			_ = sink
		}
		cal.Memory["copy_gbps_by_ws"] = bw
		cal.Memory["chase_ns_by_ws"] = lat
		as := f28Sample(k, minDur, func() { b := make([]byte, 64<<10); b[0] = 1 })
		cal.Memory["alloc_64k_ns"] = f28Pct(as, .5)
	}
	// Parallel scaling of the two CPU-bound ingest/maintenance primitives.
	for _, sc := range []struct {
		name string
		f    func([]byte)
	}{
		{"sha256", func(b []byte) { sha256.Sum256(b) }},
		{"deflate_encode_text", func() func([]byte) {
			pool := sync.Pool{New: func() any { return newPackCompressor() }}
			return func(b []byte) { c := pool.Get().(*packCompressor); c.encode(b); pool.Put(c) }
		}()},
	} {
		procs := []int{}
		for n := 1; n <= max(runtime.GOMAXPROCS(0), runtime.NumCPU()); n++ {
			procs = append(procs, n)
		}
		var mbps []float64
		blk := 256 << 10
		for _, n := range procs {
			var best float64
			for range 3 {
				per := 24
				if budget == "full" {
					per = 64
				}
				var wg sync.WaitGroup
				t0 := time.Now()
				for w := range n {
					wg.Add(1)
					go func() {
						defer wg.Done()
						for i := range per {
							off := ((w*per + i) * blk) % (len(text) - blk)
							sc.f(text[off : off+blk])
						}
					}()
				}
				wg.Wait()
				best = math.Max(best, float64(n*per*blk)/time.Since(t0).Seconds()/1e6)
			}
			mbps = append(mbps, best)
		}
		a, b, pk := f28USL(procs, mbps)
		eff := 1
		top := slices.Max(mbps)
		for i, v := range mbps {
			if v >= 0.9*top {
				eff = procs[i]
				break
			}
		}
		cal.Scale = append(cal.Scale, f28Scale{Name: sc.name, Procs: procs, MBps: mbps, Alpha: a, Beta: b, Peak: pk, Effect: eff})
	}
	// File I/O on the scratch filesystem: write+fsync latency by size, directory fsync, warm and cold 4 KiB pread.
	var scratchBytes int64
	{
		n := 60
		if budget == "full" {
			n = 200
		}
		for _, sz := range []int{4 << 10, 64 << 10, 1 << 20} {
			var us []float64
			buf := corpus["random"][:sz]
			for i := range n {
				p := filepath.Join(scratch, fmt.Sprintf("w%d-%d", sz, i))
				t0 := time.Now()
				f, err := os.OpenFile(p, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
				if err != nil {
					t.Fatal(err)
				}
				f.Write(buf)
				f.Sync()
				f.Close()
				us = append(us, float64(time.Since(t0).Nanoseconds())/1e3)
				scratchBytes += int64(sz)
				os.Remove(p)
			}
			cal.Dists = append(cal.Dists, f28Dur(fmt.Sprintf("write_fsync_%dKiB", sz>>10), us))
		}
		var us []float64
		d, _ := os.Open(scratch)
		for range n {
			t0 := time.Now()
			d.Sync()
			us = append(us, float64(time.Since(t0).Nanoseconds())/1e3)
		}
		d.Close()
		cal.Dists = append(cal.Dists, f28Dur("dir_fsync", us))
		// One 64 MiB file: warm and (own-file DONTNEED) cold random 4 KiB preads.
		big := filepath.Join(scratch, "pread")
		f, err := os.Create(big)
		if err != nil {
			t.Fatal(err)
		}
		for range 8 {
			f.Write(corpus["random"])
		}
		f.Sync()
		scratchBytes += 64 << 20
		r := rand.New(rand.NewPCG(9, 9))
		buf := make([]byte, 4096)
		var warm, cold []float64
		for range n * 4 {
			off := int64(r.IntN(16383)) * 4096
			t0 := time.Now()
			f.ReadAt(buf, off)
			warm = append(warm, float64(time.Since(t0).Nanoseconds())/1e3)
		}
		for range n * 2 {
			f28Fadvise(f)
			off := int64(r.IntN(16383)) * 4096
			t0 := time.Now()
			f.ReadAt(buf, off)
			cold = append(cold, float64(time.Since(t0).Nanoseconds())/1e3)
		}
		// Sequential cold read throughput.
		f28Fadvise(f)
		t0 := time.Now()
		seq := make([]byte, 1<<20)
		for off := int64(0); off < 64<<20; off += 1 << 20 {
			f.ReadAt(seq, off)
		}
		cal.Derived["cold_seq_read_mbps"] = 64 / time.Since(t0).Seconds()
		f.Close()
		os.Remove(big)
		cal.Dists = append(cal.Dists, f28Dur("pread4k_warm", warm), f28Dur("pread4k_cold_own_fadvise", cold))
	}
	// Store probes on a scratch store: small PUT (durable) and warm small GET; the namespace/locator/pack path.
	{
		dir := filepath.Join(scratch, "store")
		s, err := OpenStore(dir)
		if err != nil {
			t.Fatal(err)
		}
		if err := s.CreateBucket("b"); err != nil {
			t.Fatal(err)
		}
		n := 150
		if budget == "full" {
			n = 400
		}
		var put, get, put256 []float64
		for i := range n {
			body := corpus["text"][i*4096 : i*4096+4096]
			t0 := time.Now()
			if _, err := s.PutObject("b", fmt.Sprintf("k/%05d", i), body, "application/octet-stream", nil); err != nil {
				t.Fatal(err)
			}
			put = append(put, float64(time.Since(t0).Nanoseconds())/1e3)
		}
		for i := range n / 5 {
			body := corpus["binary"][i*(256<<10)%(7<<20):][:256<<10]
			t0 := time.Now()
			if _, err := s.PutObject("b", fmt.Sprintf("m/%05d", i), body, "application/octet-stream", nil); err != nil {
				t.Fatal(err)
			}
			put256 = append(put256, float64(time.Since(t0).Nanoseconds())/1e3)
		}
		r := rand.New(rand.NewPCG(5, 5))
		for range n * 2 {
			t0 := time.Now()
			if _, _, err := s.GetObject("b", fmt.Sprintf("k/%05d", r.IntN(n))); err != nil {
				t.Fatal(err)
			}
			get = append(get, float64(time.Since(t0).Nanoseconds())/1e3)
		}
		s.Close()
		alloc := f28TreeBytes(dir)
		scratchBytes += alloc
		os.RemoveAll(dir)
		cal.Dists = append(cal.Dists, f28Dur("store_put_4KiB", put), f28Dur("store_put_256KiB", put256), f28Dur("store_get_4KiB_warm", get))
	}
	// Derived facts a planner consumes.
	byName := func(n, c string) *f28Fit {
		for i := range cal.Fits {
			if cal.Fits[i].Name == n && (c == "" || cal.Fits[i].Class == c) {
				return &cal.Fits[i]
			}
		}
		return nil
	}
	if f := byName("sha256", ""); f != nil {
		cal.Derived["sha256_ns_per_byte"] = f.SlopeNSB
	}
	if f := byName("inflate", "text"); f != nil {
		cal.Derived["inflate_text_ns_per_byte"] = f.SlopeNSB
	}
	if f := byName("deflate_encode", "text"); f != nil {
		cal.Derived["deflate_text_ns_per_byte"], cal.Derived["deflate_text_ratio"] = f.SlopeNSB, f.Ratio
	}
	for _, d := range cal.Dists {
		if d.Name == "write_fsync_4KiB" {
			cal.Derived["fsync_4k_p50_us"], cal.Derived["fsync_4k_p99_us"] = d.P50US, d.P99US
		}
		if d.Name == "pread4k_cold_own_fadvise" {
			cal.Derived["cold_record_us"] = d.P50US
		}
	}
	for _, s := range cal.Scale {
		cal.Derived["effective_workers_"+s.Name] = s.Effect
	}
	for _, f := range cal.Fits {
		for _, p := range f.Points {
			if p.RSD > 0.15 {
				cal.Warnings = append(cal.Warnings, fmt.Sprintf("%s/%s at %d B: rsd %.2f", f.Name, f.Class, p.Size, p.RSD))
			}
		}
	}
	cal.Cost["wall_s"] = time.Since(w0).Seconds()
	cal.Cost["cpu_s"] = (f28CPU() - c0).Seconds()
	cal.Cost["peak_rss_mib"] = float64(f28MaxRSS()) / (1 << 20)
	cal.Cost["scratch_bytes_written"] = scratchBytes
	b, err := json.MarshalIndent(cal, "", " ")
	if err != nil {
		t.Fatal(err)
	}
	tmp := outPath + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(tmp, outPath); err != nil {
		t.Fatal(err)
	}
	t.Logf("calibration %s: %.1fs wall, %.1fs CPU, %.0f MiB peak", outPath, cal.Cost["wall_s"], cal.Cost["cpu_s"], cal.Cost["peak_rss_mib"])
}

// f28TreeBytes is the allocated size of a directory tree (st_blocks).
func f28TreeBytes(dir string) int64 {
	var n int64
	filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err == nil {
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
