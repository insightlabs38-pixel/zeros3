package main

// DF72 measurement harness: deferred compression under ordinary maintenance.
// Every test here is gated by ZEROS3_DF72_* environment variables.

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"
)

// df72Phys is the store's file bytes (apparent) and allocated bytes.
func df72Phys(t testing.TB, dir string) (apparent, alloc int64, files int) {
	t.Helper()
	filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		fi, err := d.Info()
		if err != nil {
			return nil
		}
		apparent += fi.Size()
		if st, ok := fi.Sys().(*syscall.Stat_t); ok {
			alloc += st.Blocks * 512
		}
		files++
		return nil
	})
	return
}

// df72GoFiles lists GOROOT .go files in a fixed order.
func df72GoFiles(t testing.TB) []string {
	root := filepath.Join(runtime.GOROOT(), "src")
	var out []string
	filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(p, ".go") {
			out = append(out, p)
		}
		return nil
	})
	slices.Sort(out)
	return out
}

type df72Obj struct {
	key  string
	body []byte
	del  bool
}

// df72Workload yields the PUT/DELETE sequence of one named workload.
func df72Workload(t testing.TB, name string, seed uint64) []df72Obj {
	r := rand.New(rand.NewPCG(seed, 72))
	files := df72GoFiles(t)
	read := func(p string) []byte {
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	randBody := func(n int) []byte {
		b := make([]byte, n)
		for i := range b {
			b[i] = byte(r.Uint32())
		}
		return b
	}
	var ops []df72Obj
	switch name {
	case "src": // every GOROOT .go file once: small compressible, all live
		for _, p := range files {
			ops = append(ops, df72Obj{key: strings.TrimPrefix(p, runtime.GOROOT()), body: read(p)})
		}
	case "rand": // incompressible control, same object count scale
		for i := range 6000 {
			ops = append(ops, df72Obj{key: fmt.Sprintf("r/%05d", i), body: randBody(2048 + r.IntN(14*1024))})
		}
	case "mixed": // source and random interleaved in the same segments
		for i, p := range files {
			ops = append(ops, df72Obj{key: "s" + strings.TrimPrefix(p, runtime.GOROOT()), body: read(p)})
			if i%2 == 0 {
				ops = append(ops, df72Obj{key: fmt.Sprintf("r/%05d", i), body: randBody(4096 + r.IntN(8192))})
			}
		}
	case "vers": // 2000 keys x 4 versions of edited source; 30% deleted at the end
		keys := files[:min(2000, len(files))]
		for v := range 4 {
			for i, p := range keys {
				b := read(p)
				if v > 0 && len(b) > 0 {
					b = slices.Clone(b)
					for range max(1, len(b)/200) {
						b[r.IntN(len(b))] = byte('a' + r.IntN(26))
					}
				}
				ops = append(ops, df72Obj{key: fmt.Sprintf("v/%04d", i), body: b})
			}
		}
		for i := range keys {
			if r.IntN(10) < 3 {
				ops = append(ops, df72Obj{key: fmt.Sprintf("v/%04d", i), del: true})
			}
		}
	case "big": // 2 MiB objects (direct packs) of concatenated source
		var buf bytes.Buffer
		for _, p := range files {
			buf.Write(read(p))
			if buf.Len() >= 24*2<<20 {
				break
			}
		}
		all := buf.Bytes()
		for i := range 24 {
			ops = append(ops, df72Obj{key: fmt.Sprintf("big/%02d", i), body: all[i*2<<20 : (i+1)*2<<20]})
		}
	default:
		t.Fatalf("unknown workload %q", name)
	}
	return ops
}

func df72Build(t testing.TB, dir, name string) (logical int64) {
	s, err := openStoreWith(dir, true, true, true)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err := s.CreateBucket("b"); err != nil {
		t.Fatal(err)
	}
	for _, o := range df72Workload(t, name, 1) {
		if o.del {
			if err := s.DeleteObject("b", o.key); err != nil {
				t.Fatal(err)
			}
			continue
		}
		if _, err := s.PutObject("b", o.key, o.body, "text/plain", nil); err != nil {
			t.Fatal(err)
		}
		logical += int64(len(o.body))
	}
	return logical
}

// TestDF72Explore builds ZEROS3_DF72_WORKLOADS (comma list) and reports the
// physical bytes after: build+close, default online passes, the opt-in raw
// recompression pass, default offline repack, explicit -recompress.
func TestDF72Explore(t *testing.T) {
	wls := os.Getenv("ZEROS3_DF72_WORKLOADS")
	if wls == "" {
		t.Skip("set ZEROS3_DF72_WORKLOADS")
	}
	base := cmp72(os.Getenv("ZEROS3_DF72_DIR"), t.TempDir())
	for _, wl := range strings.Split(wls, ",") {
		dir := filepath.Join(base, wl)
		os.RemoveAll(dir)
		logical := df72Build(t, dir, wl)
		a0, _, f0 := df72Phys(t, dir)
		line := map[string]any{"wl": wl, "logical": logical, "built": a0, "files": f0}
		// default online passes (serve -maintenance all), segments as close left them
		s, err := openStoreWith(dir, true, true, true)
		mustOK(t, err)
		for i := range 2 {
			rep, err := s.maintainOnline(context.Background(), defaultMaintOptions())
			mustOK(t, err)
			a, _, _ := df72Phys(t, dir)
			line[fmt.Sprintf("online%d", i)] = a
			line[fmt.Sprintf("online%d_cand", i)] = rep.CandidatePacks
		}
		s.sealSegments()
		a, _, _ := df72Phys(t, dir)
		line["sealed"] = a
		rep, err := s.maintainOnline(context.Background(), defaultMaintOptions())
		mustOK(t, err)
		a, _, _ = df72Phys(t, dir)
		line["online_sealed"], line["online_sealed_written"] = a, rep.PacksWritten
		mustOK(t, s.Close())
		// offline default repack
		res, err := repackStore(dir, repackOptions{TargetBytes: defaultPackTargetBytes, MaxLivePercent: defaultRepackMaxLivePercent, Compress: true})
		mustOK(t, err)
		a, _, _ = df72Phys(t, dir)
		line["repack_default"], line["repack_default_sel"] = a, res.PacksSelected
		// explicit opt-in online raw recompression with an unlimited budget
		s, err = openStoreWith(dir, true, true, true)
		mustOK(t, err)
		o := defaultMaintOptions()
		o.RecompressRaw, o.MaxRewriteBytes = true, 1<<40
		t0 := time.Now()
		rep, err = s.maintainOnline(context.Background(), o)
		mustOK(t, err)
		a, _, _ = df72Phys(t, dir)
		line["online_raw"], line["online_raw_ms"], line["online_raw_declined"] = a, time.Since(t0).Milliseconds(), rep.RawDeclined
		mustOK(t, s.Close())
		res, err = repackStore(dir, repackOptions{TargetBytes: defaultPackTargetBytes, MaxLivePercent: 100, Compress: true, Recompress: true})
		mustOK(t, err)
		a, _, _ = df72Phys(t, dir)
		line["repack_recompress100"] = a
		j, _ := json.Marshal(line)
		t.Logf("%s", j)
	}
}

func cmp72(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

func df72CPU() time.Duration {
	var ru syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &ru)
	return time.Duration(ru.Utime.Nano() + ru.Stime.Nano())
}

func df72DropCaches() {
	syscall.Sync()
	os.WriteFile("/proc/sys/vm/drop_caches", []byte("3"), 0)
}

func df72Pct(d []time.Duration) [3]time.Duration {
	slices.Sort(d)
	if len(d) == 0 {
		return [3]time.Duration{}
	}
	at := func(p float64) time.Duration { return d[min(len(d)-1, int(p*float64(len(d))))] }
	return [3]time.Duration{at(0.5), at(0.99), at(0.999)}
}

// TestDF72Reads reads every object of the store in ZEROS3_DF72_STORE (bucket
// b), cold then warm, and with ZEROS3_DF72_RANGE also 4 KiB ranges at fixed
// pseudo-random offsets; it reports wall, process CPU and latency percentiles.
func TestDF72Reads(t *testing.T) {
	dir := os.Getenv("ZEROS3_DF72_STORE")
	if dir == "" {
		t.Skip("set ZEROS3_DF72_STORE")
	}
	rounds := df19EnvInt("ZEROS3_DF72_ROUNDS", 2)
	for _, mode := range []string{"cold", "warm"} {
		df72DropCaches()
		s, err := openStoreWith(dir, false, true, false)
		mustOK(t, err)
		var keys []string
		sizes := map[string]int64{}
		ns, err := s.snapshotNamespace()
		mustOK(t, err)
		for _, e := range ns {
			keys = append(keys, e.key)
			sizes[e.key] = e.entry.size
		}
		slices.Sort(keys)
		if mode == "warm" {
			for _, k := range keys {
				_, _, err := s.GetObject("b", k)
				mustOK(t, err)
			}
		}
		for round := range rounds {
			if mode == "cold" && round > 0 {
				break
			}
			var lat []time.Duration
			var n int64
			c0, w0 := df72CPU(), time.Now()
			r := rand.New(rand.NewPCG(uint64(round), 7))
			for _, k := range keys {
				t0 := time.Now()
				if os.Getenv("ZEROS3_DF72_RANGE") != "" {
					size := sizes[k]
					off := int64(r.IntN(int(max(1, size-4096))))
					_, _, b, err := s.GetObjectRange("b", k, byteRange{start: off, end: off + 4095})
					mustOK(t, err)
					n += int64(len(b))
				} else {
					_, b, err := s.GetObject("b", k)
					mustOK(t, err)
					n += int64(len(b))
				}
				lat = append(lat, time.Since(t0))
			}
			w, c := time.Since(w0), df72CPU()-c0
			p := df72Pct(lat)
			t.Logf(`{"store":%q,"mode":%q,"round":%d,"objects":%d,"bytes":%d,"wall_ms":%.1f,"cpu_ms":%.1f,"p50_us":%.1f,"p99_us":%.1f,"p999_us":%.1f}`,
				filepath.Base(dir), mode, round, len(keys), n, float64(w.Microseconds())/1e3, float64(c.Microseconds())/1e3,
				float64(p[0].Nanoseconds())/1e3, float64(p[1].Nanoseconds())/1e3, float64(p[2].Nanoseconds())/1e3)
		}
		mustOK(t, s.Close())
	}
}

// TestDF72Build builds workload ZEROS3_DF72_BUILD into ZEROS3_DF72_STORE and
// seals its segments; ZEROS3_DF72_COMPRESS=1 then runs one online pass with
// raw recompression and an unlimited budget (the explicit reference).
func TestDF72Build(t *testing.T) {
	wl, dir := os.Getenv("ZEROS3_DF72_BUILD"), os.Getenv("ZEROS3_DF72_STORE")
	if wl == "" || dir == "" {
		t.Skip("set ZEROS3_DF72_BUILD and ZEROS3_DF72_STORE")
	}
	os.RemoveAll(dir)
	logical := df72Build(t, dir, wl)
	s, err := openStoreWith(dir, true, true, true)
	mustOK(t, err)
	s.sealSegments()
	if os.Getenv("ZEROS3_DF72_COMPRESS") != "" {
		o := defaultMaintOptions()
		o.RecompressRaw, o.MaxRewriteBytes, o.MaxSourcePacks = true, 1<<40, 0
		_, err := s.maintainOnline(context.Background(), o)
		mustOK(t, err)
	}
	mustOK(t, s.Close())
	a, al, f := df72Phys(t, dir)
	t.Logf(`{"wl":%q,"logical":%d,"apparent":%d,"alloc":%d,"files":%d}`, wl, logical, a, al, f)
}

func df72IO() (r, w int64) {
	b, _ := os.ReadFile("/proc/self/io")
	for _, l := range strings.Split(string(b), "\n") {
		var v int64
		if _, err := fmt.Sscanf(l, "read_bytes: %d", &v); err == nil {
			r = v
		}
		if _, err := fmt.Sscanf(l, "write_bytes: %d", &w); err == nil {
			_ = w
		}
	}
	return
}

// df72HeapPeak samples HeapInuse until stop is closed.
func df72HeapPeak(stop chan struct{}) func() uint64 {
	var peak uint64
	done := make(chan struct{})
	go func() {
		defer close(done)
		var ms runtime.MemStats
		tk := time.NewTicker(2 * time.Millisecond)
		defer tk.Stop()
		for {
			runtime.ReadMemStats(&ms)
			peak = max(peak, ms.HeapInuse)
			select {
			case <-stop:
				return
			case <-tk.C:
			}
		}
	}()
	return func() uint64 { <-done; return peak }
}

// df72Opts is the pass of arm ZEROS3_DF72_ARM: "default" (this binary's
// defaultMaintOptions) or "ref" (raw recompression with an unlimited budget).
func df72Opts() MaintOptions {
	o := defaultMaintOptions()
	if os.Getenv("ZEROS3_DF72_ARM") == "ref" {
		o.RecompressRaw, o.MaxRewriteBytes, o.MaxSourcePacks = true, 1<<40, 0
	}
	return o
}

// TestDF72Pass copies ZEROS3_DF72_STORE and runs scheduled passes of the arm
// on the copy until one writes and retires nothing (at most ZEROS3_DF72_PASSES),
// each from a cold page cache, then reopens it and runs one more pass.
func TestDF72Pass(t *testing.T) {
	src := os.Getenv("ZEROS3_DF72_STORE")
	if src == "" {
		t.Skip("set ZEROS3_DF72_STORE")
	}
	dir := filepath.Join(cmp72(os.Getenv("ZEROS3_DF72_WORK"), t.TempDir()), "pass")
	os.RemoveAll(dir)
	if out, err := exec.Command("cp", "-a", src, dir).CombinedOutput(); err != nil {
		t.Fatalf("cp: %v %s", err, out)
	}
	a0, _, _ := df72Phys(t, dir)
	maxPasses := df19EnvInt("ZEROS3_DF72_PASSES", 8)
	for phase := range 2 {
		s, err := openStoreWith(dir, true, true, true)
		mustOK(t, err)
		for i := range maxPasses {
			df72DropCaches()
			runtime.GC()
			var ms0, ms1 runtime.MemStats
			runtime.ReadMemStats(&ms0)
			stop := make(chan struct{})
			peak := df72HeapPeak(stop)
			r0, w0 := df72IO()
			c0, t0 := df72CPU(), time.Now()
			o := df72Opts()
			o.reuse = i > 0
			rep, err := s.maintainOnline(context.Background(), o)
			mustOK(t, err)
			wall, cpu := time.Since(t0), df72CPU()-c0
			syscall.Sync()
			r1, w1 := df72IO()
			close(stop)
			runtime.ReadMemStats(&ms1)
			a, _, _ := df72Phys(t, dir)
			t.Logf(`{"store":%q,"arm":%q,"phase":%d,"pass":%d,"wall_ms":%.1f,"cpu_ms":%.1f,"dev_read":%d,"dev_write":%d,"alloc":%d,"heap_peak":%d,"phys_before":%d,"phys":%d,"cand":%d,"written":%d,"retired":%d,"bytes_written":%d,"probe":%d,"declined":%d,"deferred":%d}`,
				filepath.Base(src), os.Getenv("ZEROS3_DF72_ARM"), phase, i, float64(wall.Microseconds())/1e3, float64(cpu.Microseconds())/1e3,
				r1-r0, w1-w0, ms1.TotalAlloc-ms0.TotalAlloc, peak(), a0, a, rep.CandidatePacks, rep.PacksWritten, rep.PacksRetired,
				rep.BytesWritten, rep.RawProbeBytes, rep.RawDeclined, rep.PacksDeferred)
			a0 = a
			if rep.PacksWritten == 0 && rep.PacksRetired == 0 && rep.PacksDeferred == 0 {
				break
			}
		}
		mustOK(t, s.Close())
	}
	if os.Getenv("ZEROS3_DF72_VERIFY") != "" {
		s, err := OpenStore(dir)
		mustOK(t, err)
		res, err := s.Verify(true)
		mustOK(t, err)
		mustOK(t, s.Close())
		if !res.OK() {
			t.Fatalf("verify: %+v", res)
		}
	}
}

// TestDF72Foreground copies ZEROS3_DF72_STORE, then runs one pass of the arm
// (ZEROS3_DF72_ARM=idle: none, a 3 s window) while one reader GETs random
// keys back to back and one writer PUTs a 8 KiB source object every 2 ms; it
// reports the latency percentiles of both during the pass.
func TestDF72Foreground(t *testing.T) {
	src := os.Getenv("ZEROS3_DF72_STORE")
	if src == "" {
		t.Skip("set ZEROS3_DF72_STORE")
	}
	dir := filepath.Join(cmp72(os.Getenv("ZEROS3_DF72_WORK"), t.TempDir()), "fg")
	os.RemoveAll(dir)
	if out, err := exec.Command("cp", "-a", src, dir).CombinedOutput(); err != nil {
		t.Fatalf("cp: %v %s", err, out)
	}
	s, err := openStoreWith(dir, true, true, true)
	mustOK(t, err)
	defer s.Close()
	ns, err := s.snapshotNamespace()
	mustOK(t, err)
	var keys []string
	for _, e := range ns {
		keys = append(keys, e.key)
	}
	slices.Sort(keys)
	for _, k := range keys { // warm, as a serving store would be
		_, _, err := s.GetObject("b", k)
		mustOK(t, err)
	}
	body := df72Workload(t, "src", 1)[100].body
	stop := make(chan struct{})
	var getLat, putLat []time.Duration
	done := make(chan struct{}, 2)
	go func() {
		r := rand.New(rand.NewPCG(1, 2))
		for {
			select {
			case <-stop:
				done <- struct{}{}
				return
			default:
			}
			t0 := time.Now()
			_, _, err := s.GetObject("b", keys[r.IntN(len(keys))])
			if err != nil {
				t.Error(err)
			}
			getLat = append(getLat, time.Since(t0))
		}
	}()
	go func() {
		tk := time.NewTicker(2 * time.Millisecond)
		defer tk.Stop()
		for i := 0; ; i++ {
			select {
			case <-stop:
				done <- struct{}{}
				return
			case <-tk.C:
			}
			t0 := time.Now()
			if _, err := s.PutObject("b", fmt.Sprintf("fg/%06d", i), body, "text/plain", nil); err != nil {
				t.Error(err)
			}
			putLat = append(putLat, time.Since(t0))
		}
	}()
	time.Sleep(200 * time.Millisecond)
	getLat, putLat = getLat[:0], putLat[:0] // racy reset is harmless: measured below after the window
	t0 := time.Now()
	var rep MaintReport
	if os.Getenv("ZEROS3_DF72_ARM") == "idle" {
		time.Sleep(time.Duration(df19EnvInt("ZEROS3_DF72_IDLE_MS", 1500)) * time.Millisecond)
	} else {
		rep, err = s.maintainOnline(context.Background(), df72Opts())
		mustOK(t, err)
	}
	wall := time.Since(t0)
	close(stop)
	<-done
	<-done
	g, p := df72Pct(getLat), df72Pct(putLat)
	us := func(d time.Duration) float64 { return float64(d.Nanoseconds()) / 1e3 }
	t.Logf(`{"store":%q,"arm":%q,"wall_ms":%.0f,"gets":%d,"get_p50_us":%.1f,"get_p99_us":%.1f,"get_p999_us":%.1f,"puts":%d,"put_p50_us":%.1f,"put_p99_us":%.1f,"put_p999_us":%.1f,"written":%d,"writer_wait_ms":%d,"reader_wait_ms":%d}`,
		filepath.Base(src), os.Getenv("ZEROS3_DF72_ARM"), float64(wall.Milliseconds()), len(getLat), us(g[0]), us(g[1]), us(g[2]),
		len(putLat), us(p[0]), us(p[1]), us(p[2]), rep.BytesWritten, rep.WriterWaitMS, rep.ReaderWaitMS)
}

// TestDF72Churn: ZEROS3_DF72_EPOCHS epochs over 3000 source keys; each epoch
// overwrites half of them with an edit, prunes history to one version and
// runs one scheduled pass of the arm. Reports per epoch and totals.
func TestDF72Churn(t *testing.T) {
	if os.Getenv("ZEROS3_DF72_CHURN") == "" {
		t.Skip("set ZEROS3_DF72_CHURN")
	}
	dir := filepath.Join(cmp72(os.Getenv("ZEROS3_DF72_WORK"), t.TempDir()), "churn")
	os.RemoveAll(dir)
	files := df72GoFiles(t)[:3000]
	bodies := make([][]byte, len(files))
	for i, p := range files {
		b, err := os.ReadFile(p)
		mustOK(t, err)
		bodies[i] = b
	}
	s, err := openStoreWith(dir, true, true, true)
	mustOK(t, err)
	defer s.Close()
	mustOK(t, s.CreateBucket("b"))
	r := rand.New(rand.NewPCG(9, 9))
	put := func(i int) {
		b := bodies[i]
		if len(b) > 0 {
			b = slices.Clone(b)
			for range max(1, len(b)/300) {
				b[r.IntN(len(b))] = byte('a' + r.IntN(26))
			}
			bodies[i] = b
		}
		_, err := s.PutObject("b", fmt.Sprintf("k/%04d", i), b, "text/plain", nil)
		mustOK(t, err)
	}
	for i := range files {
		put(i)
	}
	var cpuSum time.Duration
	var written, physSum int64
	epochs := df19EnvInt("ZEROS3_DF72_EPOCHS", 12)
	for e := range epochs {
		for _, i := range r.Perm(len(files))[:len(files)/2] {
			put(i)
		}
		s.maintPruneHistory(1)
		c0 := df72CPU()
		o := df72Opts()
		o.reuse = e > 0
		rep, err := s.maintainOnline(context.Background(), o)
		mustOK(t, err)
		cpu := df72CPU() - c0
		cpuSum += cpu
		written += rep.BytesWritten
		a, _, _ := df72Phys(t, dir)
		physSum += a
		t.Logf(`{"epoch":%d,"cpu_ms":%d,"written":%d,"retired":%d,"phys":%d,"declined":%d,"deferred":%d}`, e, cpu.Milliseconds(), rep.BytesWritten, rep.PacksRetired, a, rep.RawDeclined, rep.PacksDeferred)
	}
	a, _, _ := df72Phys(t, dir)
	t.Logf(`{"total":1,"arm":%q,"hyst":%q,"cpu_ms":%d,"written":%d,"mean_phys":%d,"final_phys":%d}`, os.Getenv("ZEROS3_DF72_ARM"), os.Getenv("ZEROS3_DF72_HYST"), cpuSum.Milliseconds(), written, physSum/int64(epochs), a)
}
