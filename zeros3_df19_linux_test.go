//go:build linux

package main

import (
	"archive/tar"
	"bytes"
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"math"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"runtime/metrics"
	"runtime/pprof"
	"runtime/trace"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

// DF19 drives the complete signed read path with a mixed workload over many
// distinct authentic objects. TestDF19Build writes a store once per lane;
// TestDF19Load serves a private copy of it and measures one operating point.
// Both are explicit research drivers: they skip unless their env is set.
//
// Development corpus (ZEROS3_DF19_ROOT holds DF12 "dev" and DF15 "df15"
// fetch outputs): three or five released versions of eight families, kept
// whole ("large"), plus every regular member of the grep and m4 release tars
// as its own key ("small"); members unchanged between releases share their
// chunks. The held-out corpus (df19Holdout) has the same shape.

var df19Families = []struct {
	dir, name string
	files     []string
}{
	{"dev", "mdn-json", []string{"mdn-5.5.0.json", "mdn-5.6.0.json", "mdn-5.7.0.json"}},
	{"dev", "m4-tar", []string{"m4-1.4.18.tar", "m4-1.4.19.tar", "m4-1.4.20.tar"}},
	{"dev", "busybox", []string{"busybox-1.30.1.elf", "busybox-1.35.0.elf", "busybox-1.37.0.elf"}},
	{"df15", "grep-tar", []string{"grep-3.9.tar", "grep-3.10.tar", "grep-3.11.tar"}},
	{"df15", "sqlite-so", []string{"libsqlite3-3.34.1.so", "libsqlite3-3.40.1.so", "libsqlite3-3.46.1.so"}},
	{"df15", "emoji-json", []string{"emoji-16.0.3.json", "emoji-17.0.0.json", "emoji-18.0.0.json"}},
	{"df15", "rfc-docs", []string{"rfc9110.txt", "rfc9111.txt", "rfc9112.txt", "rfc9113.txt", "rfc9114.txt"}},
	{"df15", "pythia-ckpt", []string{"pythia-14m-step141000.safetensors", "pythia-14m-step142000.safetensors", "pythia-14m-step143000.safetensors"}},
}

// df19MemberTars are split into one object per regular member.
var df19MemberTars = []string{"grep-3.9.tar", "grep-3.10.tar", "grep-3.11.tar", "m4-1.4.18.tar", "m4-1.4.19.tar", "m4-1.4.20.tar"}

// df19Holdout is the frozen confirmation corpus (DF19/fixtures.tsv, fetched
// into ZEROS3_DF19_ROOT/ho), selected with ZEROS3_DF19_CORPUS=holdout. No
// family in it was used while DF19 was developed.
var df19Holdout = []struct {
	dir, name string
	files     []string
}{
	{"ho", "typescript-js", []string{"typescript-5.7.3.js", "typescript-5.8.3.js", "typescript-5.9.3.js"}},
	{"ho", "caniuse-json", []string{"caniuse-1.0.30001700.json", "caniuse-1.0.30001750.json", "caniuse-1.0.30001800.json"}},
	{"ho", "sed-tar", []string{"sed-4.7.tar", "sed-4.8.tar", "sed-4.9.tar"}},
	{"ho", "sed-xz", []string{"sed-4.7.tar.xz", "sed-4.8.tar.xz", "sed-4.9.tar.xz"}},
	{"ho", "libcurl-so", []string{"libcurl-7.74.0.so", "libcurl-7.88.1.so", "libcurl-8.14.1.so"}},
	{"ho", "mime-json", []string{"mime-db-1.52.0.json", "mime-db-1.53.0.json", "mime-db-1.54.0.json"}},
}

var df19HoldoutTars = []string{"sed-4.7.tar", "sed-4.8.tar", "sed-4.9.tar", "gzip-1.12.tar", "gzip-1.13.tar", "gzip-1.14.tar"}

type df19Object struct {
	key   string
	raw   []byte
	small bool
	base  string // family (large) or release tar (small)
}

func df19Corpus(t *testing.T, root string) []df19Object {
	t.Helper()
	keep := func(name string) bool {
		f := os.Getenv("ZEROS3_DF19_FAMILIES")
		return f == "" || slices.Contains(strings.Split(f, ","), name)
	}
	families, tars := df19Families, df19MemberTars
	if os.Getenv("ZEROS3_DF19_CORPUS") == "holdout" {
		families, tars = df19Holdout, df19HoldoutTars
	}
	var out []df19Object
	for _, f := range families {
		if !keep(f.name) {
			continue
		}
		for _, n := range f.files {
			raw, err := os.ReadFile(filepath.Join(root, f.dir, n))
			mustOK(t, err)
			out = append(out, df19Object{key: "large/" + f.name + "/" + n, raw: raw, base: f.name})
		}
	}
	if !keep("members") {
		return out
	}
	for _, n := range tars {
		dir := "dev"
		switch {
		case strings.HasPrefix(n, "grep"):
			dir = "df15"
		case strings.HasPrefix(n, "sed"), strings.HasPrefix(n, "gzip"):
			dir = "ho"
		}
		f, err := os.Open(filepath.Join(root, dir, n))
		mustOK(t, err)
		tr := tar.NewReader(f)
		for {
			h, err := tr.Next()
			if err == io.EOF {
				break
			}
			mustOK(t, err)
			if h.Typeflag != tar.TypeReg || h.Size == 0 {
				continue
			}
			raw, err := io.ReadAll(tr)
			mustOK(t, err)
			out = append(out, df19Object{key: "small/" + strings.TrimSuffix(n, ".tar") + "/" + h.Name, raw: raw, small: true, base: n})
		}
		f.Close()
	}
	return out
}

// TestDF19Build writes the corpus into ZEROS3_DF19_BUILD with lane
// ZEROS3_DF19_LANE: cdc (ingest packs), cdc-z, cdc-blk (see below) or a DF16
// lane grammar such as delta or delta-dict-coding-alt (DF15/DF16 delta
// planning over the whole store).
func TestDF19Build(t *testing.T) {
	dir, root := os.Getenv("ZEROS3_DF19_BUILD"), os.Getenv("ZEROS3_DF19_ROOT")
	if dir == "" || root == "" {
		t.Skip("set ZEROS3_DF19_BUILD and ZEROS3_DF19_ROOT")
	}
	lane := cmp.Or(os.Getenv("ZEROS3_DF19_LANE"), "cdc")
	objs := df19Corpus(t, root)
	mustOK(t, os.MkdirAll(dir, 0o700))
	if ents, _ := os.ReadDir(dir); len(ents) != 0 {
		t.Fatalf("%s is not empty", dir)
	}
	l := &authLab{t: t, dir: dir, want: map[string][]byte{}}
	l.open()
	defer l.close()
	mustOK(t, l.s.CreateBucket("b"))
	l.s.writeBinaryManifests = true
	mustOK(t, l.s.ensureFeature(agFeature))
	start, cpu := time.Now(), fb13CPU()
	var logical int64
	for _, o := range objs {
		l.put(o.key, o.raw)
		logical += int64(len(o.raw))
	}
	putWall, putCPU := time.Since(start), fb13CPU()-cpu
	// cdc-z: the maintained form of `repack -compression auto` (DEFLATE
	// records); cdc-blk: restartable 32 KiB blocks (B5). Other lanes plan deltas.
	repack := repackOptions{TargetBytes: defaultPackTargetBytes, MaxLivePercent: 100, Compress: true, Recompress: true}
	switch lane {
	case "cdc":
	case "cdc-z":
	case "cdc-blk":
		repack.BlockLog = 15
	default:
		df3OptimizeWithin(t, l, "df19", lane, "visible", df16LanePolicy(t, lane), 60*time.Minute)
	}
	l.offline(func() {
		if lane == "cdc-z" || lane == "cdc-blk" {
			_, err := repackStore(dir, repack)
			mustOK(t, err)
		}
	})
	l.verifyOK("DF19 build")
	total, packs, manifests := fb13Allocation(t, dir)
	forms := map[string]int{}
	for _, o := range objs {
		rec, err := l.s.authLoad(sha256.Sum256(o.raw))
		mustOK(t, err)
		form := "cdc"
		if rec != nil {
			form = authFormName(rec.Form)
		}
		forms[form]++
	}
	df0Log(t, "DF19_BUILD", map[string]any{"lane": lane, "objects": len(objs), "logical": logical, "alloc": total, "packs": packs,
		"manifests": manifests, "forms": forms, "put_wall_ns": putWall.Nanoseconds(), "put_cpu_ns": putCPU.Nanoseconds(),
		"wall_ns": time.Since(start).Nanoseconds(), "cpu_ns": (fb13CPU() - cpu).Nanoseconds(), "corpus": df19Digest(objs)})
}

// df19Digest identifies the exact corpus: SHA-256 over sorted (key, object SHA-256).
func df19Digest(objs []df19Object) string {
	h := sha256.New()
	keys := make([]string, 0, len(objs))
	by := map[string][]byte{}
	for _, o := range objs {
		keys = append(keys, o.key)
		by[o.key] = o.raw
	}
	sort.Strings(keys)
	for _, k := range keys {
		s := sha256.Sum256(by[k])
		fmt.Fprintf(h, "%s\t%x\n", k, s)
	}
	return hex.EncodeToString(h.Sum(nil))
}

// A df19Mix is a weighted list of request classes:
//
//	r4k   one random 4 KiB range of a large object
//	r64k  one random 64 KiB range of a large object
//	r1m   one random 1 MiB range of a large object
//	seq   the next 1 MiB of a large object (each client walks its own cursor)
//	whole a large object whole
//	small a small object whole
type df19Class struct {
	name   string
	weight float64
}

func df19ParseMix(t *testing.T, spec string) []df19Class {
	var out []df19Class
	for part := range strings.SplitSeq(spec, ",") {
		name, w, ok := strings.Cut(part, ":")
		if !ok {
			w = "1"
		}
		f, err := strconv.ParseFloat(w, 64)
		mustOK(t, err)
		if !slices.Contains([]string{"r4k", "r64k", "r1m", "seq", "whole", "small"}, name) || f <= 0 {
			t.Fatalf("bad mix part %q", part)
		}
		out = append(out, df19Class{name, f})
	}
	return out
}

// df19Picker chooses keys within one pool. Popularity: uniform, zipf:S
// (rank r has weight 1/(r+1)^S over a per-run shuffled order) or hot (one key).
type df19Picker struct {
	cum []float64
}

func newDF19Picker(n int, pop string) df19Picker {
	w := make([]float64, n)
	switch {
	case pop == "" || pop == "uniform":
		for i := range w {
			w[i] = 1
		}
	case pop == "hot":
		w[0] = 1
	case strings.HasPrefix(pop, "zipf:"):
		s, _ := strconv.ParseFloat(pop[5:], 64)
		for i := range w {
			w[i] = 1 / math.Pow(float64(i+1), s)
		}
	}
	cum := make([]float64, n)
	acc := 0.0
	for i, x := range w {
		acc += x
		cum[i] = acc
	}
	return df19Picker{cum}
}

func (p df19Picker) pick(r *rand.Rand) int {
	x := r.Float64() * p.cum[len(p.cum)-1]
	return min(sort.SearchFloat64s(p.cum, x), len(p.cum)-1)
}

type df19Sample struct {
	class string
	ns    int64
	n     int64
	err   error
}

func df19EnvInt(key string, def int) int {
	if v, err := strconv.Atoi(os.Getenv(key)); err == nil {
		return v
	}
	return def
}

// TestDF19Load serves a private copy of ZEROS3_DF19_STORE and runs
// ZEROS3_DF19_CLIENTS closed-loop signed clients for ZEROS3_DF19_SECONDS
// (after ZEROS3_DF19_WARM seconds unmeasured) over ZEROS3_DF19_MIX with key
// popularity ZEROS3_DF19_POP. ZEROS3_DF19_COLD=1 evicts the copy's data
// pages before opening and skips warm-up. ZEROS3_DF19_PUTS=1 adds a PUT and
// DELETE writer; ZEROS3_DF19_MAINT=1 adds it with online GC and repack passes. ZEROS3_DF19_PROFILE=<dir> writes CPU, heap, mutex and block
// profiles (and an execution trace with ZEROS3_DF19_TRACE=1).
func TestDF19Load(t *testing.T) {
	src, root := os.Getenv("ZEROS3_DF19_STORE"), os.Getenv("ZEROS3_DF19_ROOT")
	if src == "" || root == "" {
		t.Skip("set ZEROS3_DF19_STORE and ZEROS3_DF19_ROOT")
	}
	clients := df19EnvInt("ZEROS3_DF19_CLIENTS", 1)
	seconds := df19EnvInt("ZEROS3_DF19_SECONDS", 10)
	warm := df19EnvInt("ZEROS3_DF19_WARM", 3)
	seed := uint64(df19EnvInt("ZEROS3_DF19_SEED", 1))
	mixSpec := cmp.Or(os.Getenv("ZEROS3_DF19_MIX"), "r4k")
	pop := os.Getenv("ZEROS3_DF19_POP")
	cold := os.Getenv("ZEROS3_DF19_COLD") == "1"
	if clients < 1 || clients > 256 || seconds < 1 || seconds > 600 {
		t.Fatal("outside the harness bounds")
	}
	mix := df19ParseMix(t, mixSpec)
	objs := df19Corpus(t, root)
	var large, small []df19Object
	for _, o := range objs {
		if o.small {
			small = append(small, o)
		} else {
			large = append(large, o)
		}
	}
	// Popularity ranks follow a seeded shuffle so "hot" is not always one family.
	shuf := rand.New(rand.NewPCG(seed, 0xdf19))
	shuf.Shuffle(len(large), func(i, j int) { large[i], large[j] = large[j], large[i] })
	shuf.Shuffle(len(small), func(i, j int) { small[i], small[j] = small[j], small[i] })
	pickLarge, pickSmall := newDF19Picker(len(large), pop), df19Picker{}
	if len(small) > 0 {
		pickSmall = newDF19Picker(len(small), pop)
	}

	l := &authLab{t: t, dir: t.TempDir(), want: map[string][]byte{}}
	mustOK(t, os.CopyFS(l.dir, os.DirFS(src)))
	var pages df0CachePages
	if cold {
		pages = df0DropPages(t, l.dir)
		warm = 0
	}
	maint := os.Getenv("ZEROS3_DF19_MAINT") == "1"
	if maint {
		s, err := openStoreWith(l.dir, true, true, true) // the maintenance owner, as a server runs it
		mustOK(t, err)
		l.s = s
	} else {
		l.open()
	}
	defer l.close()
	alloc, _, _ := fb13Allocation(t, l.dir)
	srv, signer := newTestServerAndSignerFor(t, l.s)
	ts := httptest.NewServer(srv)
	defer ts.Close()
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.MaxIdleConnsPerHost = clients + 2
	defer transport.CloseIdleConnections()
	client := &http.Client{Transport: transport, Timeout: 120 * time.Second}

	var measuring atomic.Bool
	stop := make(chan struct{})
	out := make(chan []df19Sample, clients+1)
	var wg sync.WaitGroup
	cumMix := make([]float64, len(mix))
	acc := 0.0
	for i, c := range mix {
		acc += c.weight
		cumMix[i] = acc
	}
	for worker := range clients {
		wg.Go(func() {
			r := rand.New(rand.NewPCG(seed, uint64(worker)+1))
			buf := make([]byte, 0, 1<<20)
			var mine []df19Sample
			cursor := map[int]int64{} // seq: next offset per large object
			for {
				select {
				case <-stop:
					out <- mine
					return
				default:
				}
				x := r.Float64() * acc
				class := mix[min(sort.SearchFloat64s(cumMix, x), len(mix)-1)].name
				var o df19Object
				lo, hi := int64(0), int64(-1)
				if class == "small" {
					if len(small) == 0 {
						t.Error("mix needs small objects")
						out <- mine
						return
					}
					o = small[pickSmall.pick(r)]
				} else {
					k := pickLarge.pick(r)
					o = large[k]
					size := int64(len(o.raw))
					span := map[string]int64{"r4k": 4 << 10, "r64k": 64 << 10, "r1m": 1 << 20, "seq": 1 << 20}[class]
					switch {
					case class == "whole":
					case class == "seq":
						lo = cursor[k]
						if lo >= size {
							lo = 0
						}
						hi = min(lo+span, size) - 1
						cursor[k] = hi + 1
					case size <= span:
						lo, hi = 0, size-1
					default:
						lo = r.Int64N(size - span + 1)
						hi = lo + span - 1
					}
				}
				want := o.raw
				req := mustSignedRequest(t, signer, "GET", ts.URL+"/b/"+o.key, nil)
				code := http.StatusOK
				if hi >= 0 {
					req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", lo, hi))
					want = o.raw[lo : hi+1]
					code = http.StatusPartialContent
				}
				begin := time.Now()
				resp, err := client.Do(req)
				var n int64
				if err == nil {
					buf = buf[:0]
					b := bytes.NewBuffer(buf)
					n, err = io.Copy(b, resp.Body)
					resp.Body.Close()
					buf = b.Bytes()
					if err == nil && (resp.StatusCode != code || !bytes.Equal(buf, want)) {
						err = fmt.Errorf("%s %s [%d,%d]: status %d, %d bytes, content differs", class, o.key, lo, hi, resp.StatusCode, n)
					}
				}
				if measuring.Load() {
					mine = append(mine, df19Sample{class: class, ns: time.Since(begin).Nanoseconds(), n: n, err: err})
				} else if err != nil {
					t.Error(err)
				}
				if cap(buf) > 64<<20 {
					buf = make([]byte, 0, 1<<20)
				}
			}
		})
	}
	// The optional writer exercises PUT, overwrite and DELETE through the
	// same signed server while reads run; every acknowledged PUT is read back.
	var writes, passes, reclaimed atomic.Int64
	if os.Getenv("ZEROS3_DF19_PUTS") == "1" || maint {
		wg.Go(func() {
			r := rand.New(rand.NewPCG(seed, 0x9075))
			tick := time.NewTicker(25 * time.Millisecond)
			defer tick.Stop()
			for i := 0; ; i++ {
				select {
				case <-stop:
					out <- nil
					return
				case <-tick.C:
				}
				o := large[r.IntN(len(large))]
				// A new version: a real object with a 4 KiB edit in a random place.
				data := bytes.Clone(o.raw[:min(len(o.raw), 2<<20)])
				at := r.IntN(max(1, len(data)-4096))
				for j := at; j < min(at+4096, len(data)); j++ {
					data[j] ^= byte(i)
				}
				key := fmt.Sprintf("writes/%04d", i%32)
				resp := doSignedRequest(t, client, ts.URL, signer, "PUT", "/b/"+key, data, nil)
				resp.Body.Close()
				if resp.StatusCode != http.StatusOK {
					t.Errorf("PUT %s: %d", key, resp.StatusCode)
					continue
				}
				got := doSignedRequest(t, client, ts.URL, signer, "GET", "/b/"+key, nil, nil)
				body, _ := io.ReadAll(got.Body)
				got.Body.Close()
				if !bytes.Equal(body, data) {
					t.Errorf("acknowledged PUT %s reads back differently", key)
				}
				if i%4 == 3 {
					resp := doSignedRequest(t, client, ts.URL, signer, "DELETE", "/b/"+key, nil, nil)
					resp.Body.Close()
				}
				writes.Add(1)
				// ZEROS3_DF19_MAINT: about once a second, an online GC and repack
				// pass (B4) over the garbage the overwrites and deletes leave.
				if maint && i%40 == 39 {
					o := defaultMaintOptions()
					o.Repack, o.Compress, o.Wait = true, true, 200*time.Millisecond
					rep, err := l.s.maintainOnline(t.Context(), o)
					if err != nil && !errors.Is(err, errMaintBusy) {
						t.Errorf("online maintenance: %v", err)
					}
					passes.Add(1)
					reclaimed.Add(rep.BytesReclaimed)
				}
			}
		})
	}
	if warm > 0 {
		time.Sleep(time.Duration(warm) * time.Second)
	}

	profileDir := os.Getenv("ZEROS3_DF19_PROFILE")
	if profileDir != "" {
		mustOK(t, os.MkdirAll(profileDir, 0o700))
		f, err := os.Create(filepath.Join(profileDir, "cpu.pprof"))
		mustOK(t, err)
		defer f.Close()
		mustOK(t, pprof.StartCPUProfile(f))
		runtime.SetMutexProfileFraction(5)
		runtime.SetBlockProfileRate(100_000)
		if os.Getenv("ZEROS3_DF19_TRACE") == "1" {
			tf, err := os.Create(filepath.Join(profileDir, "exec.trace"))
			mustOK(t, err)
			defer tf.Close()
			mustOK(t, trace.Start(tf))
		}
	}
	peakDone, peakOut := make(chan struct{}), make(chan [3]uint64, 1)
	go func() {
		tick := time.NewTicker(25 * time.Millisecond)
		defer tick.Stop()
		var peak [3]uint64
		sample := []metrics.Sample{{Name: "/memory/classes/heap/objects:bytes"}, {Name: "/sched/goroutines:goroutines"}}
		for {
			select {
			case <-tick.C:
				metrics.Read(sample)
				peak[0] = max(peak[0], sample[0].Value.Uint64())
				peak[1] = max(peak[1], uint64(satCounterFile("/proc/self/status")["VmRSS"])*1024)
				peak[2] = max(peak[2], sample[1].Value.Uint64())
			case <-peakDone:
				peakOut <- peak
				return
			}
		}
	}()
	var before, after runtime.MemStats
	var ruBefore, ruAfter syscall.Rusage
	runtime.ReadMemStats(&before)
	mustOK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &ruBefore))
	schedStart := satScheduler()
	ioBefore := satCounterFile("/proc/self/io")
	ccBefore := l.s.ccache.stats()
	begin := time.Now()
	measuring.Store(true)
	time.Sleep(time.Duration(seconds) * time.Second)
	measuring.Store(false)
	elapsed := time.Since(begin)
	mustOK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &ruAfter))
	runtime.ReadMemStats(&after)
	schedEnd := satScheduler()
	ioAfter := satCounterFile("/proc/self/io")
	ccAfter := l.s.ccache.stats()
	close(peakDone)
	peak := <-peakOut
	if profileDir != "" {
		pprof.StopCPUProfile()
		if os.Getenv("ZEROS3_DF19_TRACE") == "1" {
			trace.Stop()
		}
		for _, kind := range []string{"mutex", "block", "heap"} {
			f, err := os.Create(filepath.Join(profileDir, kind+".pprof"))
			mustOK(t, err)
			mustOK(t, pprof.Lookup(kind).WriteTo(f, 0))
			mustOK(t, f.Close())
		}
		runtime.SetMutexProfileFraction(0)
		runtime.SetBlockProfileRate(0)
	}
	close(stop)
	wg.Wait()
	close(out)

	lat := map[string][]int64{}
	var ops, bytesOut int64
	errs := 0
	for batch := range out {
		for _, s := range batch {
			if s.err != nil {
				if errs < 5 {
					t.Error(s.err)
				}
				errs++
				continue
			}
			lat[s.class] = append(lat[s.class], s.ns)
			lat["all"] = append(lat["all"], s.ns)
			ops++
			bytesOut += s.n
		}
	}
	classes := map[string]any{}
	for c, ns := range lat {
		q := func(p float64) float64 {
			slices.Sort(ns)
			return float64(ns[min(int(math.Ceil(float64(len(ns))*p))-1, len(ns)-1)]) / 1e6
		}
		classes[c] = map[string]any{"n": len(ns), "per_s": float64(len(ns)) / elapsed.Seconds(),
			"p50_ms": q(.50), "p95_ms": q(.95), "p99_ms": q(.99), "max_ms": q(1)}
	}
	// Runnable-wait quantiles from the runtime's scheduler latency histogram.
	var schedTotal uint64
	diff := make([]uint64, len(schedEnd.Counts))
	for i := range diff {
		diff[i] = schedEnd.Counts[i] - schedStart.Counts[i]
		schedTotal += diff[i]
	}
	schedQ := func(p float64) float64 {
		var c uint64
		for i, d := range diff {
			c += d
			if float64(c) >= p*float64(schedTotal) {
				return schedEnd.Buckets[i+1] * 1e3
			}
		}
		return 0
	}
	cpu := time.Duration(ruAfter.Utime.Nano()+ruAfter.Stime.Nano()) - time.Duration(ruBefore.Utime.Nano()+ruBefore.Stime.Nano())
	row := map[string]any{
		"store": filepath.Base(src), "mix": mixSpec, "pop": cmp.Or(pop, "uniform"), "clients": clients, "cold": cold,
		"puts": os.Getenv("ZEROS3_DF19_PUTS") == "1", "writes": writes.Load(), "maint": maint,
		"maint_passes": passes.Load(), "maint_reclaimed": reclaimed.Load(), "gomaxprocs": runtime.GOMAXPROCS(0),
		"seconds": elapsed.Seconds(), "ops": ops, "errors": errs, "ops_per_s": float64(ops) / elapsed.Seconds(),
		"mb_per_s": float64(bytesOut) / elapsed.Seconds() / 1e6, "cpu_s": cpu.Seconds(),
		"cpu_ms_per_op": cpu.Seconds() * 1e3 / float64(max(ops, 1)), "cores": cpu.Seconds() / elapsed.Seconds(),
		"classes": classes, "nvcsw": ruAfter.Nvcsw - ruBefore.Nvcsw, "nivcsw": ruAfter.Nivcsw - ruBefore.Nivcsw,
		"alloc_bytes": after.TotalAlloc - before.TotalAlloc, "mallocs": after.Mallocs - before.Mallocs,
		"gc_cycles": after.NumGC - before.NumGC, "heap_peak": peak[0], "rss_peak": peak[1], "goroutines_peak": peak[2],
		"sched_wait_p50_ms": schedQ(.5), "sched_wait_p99_ms": schedQ(.99),
		"read_bytes": ioAfter["read_bytes"] - ioBefore["read_bytes"], "rchar": ioAfter["rchar"] - ioBefore["rchar"],
		"syscr": ioAfter["syscr"] - ioBefore["syscr"], "chunk_cache": map[string]int64{
			"hits": ccAfter.Hits - ccBefore.Hits, "misses": ccAfter.Misses - ccBefore.Misses, "bytes": ccAfter.Bytes, "budget": ccAfter.Budget},
		"alloc": alloc, "pages": pages, "large": len(large), "small": len(small), "seed": seed,
		"env": df19Env(),
	}
	df0Log(t, "DF19_LOAD", row)
	if errs != 0 {
		t.Fatalf("%d failed requests", errs)
	}
}

// df19Env records the engine switches that shape a run.
func df19Env() map[string]string {
	out := map[string]string{}
	for _, kv := range os.Environ() {
		if k, v, _ := strings.Cut(kv, "="); strings.HasPrefix(k, "ZEROS3_") && !strings.HasPrefix(k, "ZEROS3_DF19_ROOT") {
			out[k] = v
		}
	}
	return out
}
