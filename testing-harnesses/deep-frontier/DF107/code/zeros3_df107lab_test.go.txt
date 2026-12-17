//go:build df107lab

package main

// DF107 lab harness (research; derived from F34 TestF34Lab/TestF34Read). Copied into a disposable engine worktree
// (baseline or candidate) and built with -tags df107lab; it uses only APIs present in both.
//
// TestDF107Lab (DF107_MANIFEST, DF107_KEEP, DF107_POLICY=default|strong, DF107_STAGES of o=optimize, k=offline compact,
// g=online maintenance) PUTs every version of the manifest, runs the stages, reads every version back exactly and
// runs verify -deep; it prints DF107STAGE (cpu, wall, io), DF107OPT (report) and DF107BYTES (allocated store bytes).
// TestDF107Read (DF107_STORE, DF107_MANIFEST) times read classes against the original files (byte-exact oracle):
// classes r1 r4k r4ka r64k r1m edge rep near seq whole conc4; passes cold (fresh open), warm (same requests),
// fresh (new requests on the warm store).

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"maps"
	"math/rand"
	"os"
	"os/exec"
	"runtime"
	"runtime/pprof"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

func df107Range(s *Store, man manifestV1, off, end int64) ([]byte, error) {
	rd := s.openObjectReader(man, byteRange{off, end})
	defer rd.close()
	out := make([]byte, 0, end-off+1)
	for {
		b, err := rd.next()
		out = append(out, b...)
		if err != nil {
			if err.Error() == "EOF" {
				return out, nil
			}
			return out, err
		}
	}
}

func f34CPU() time.Duration {
	var ru syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &ru)
	return time.Duration(ru.Utime.Nano() + ru.Stime.Nano())
}

func f34IO() [4]int64 {
	var out [4]int64
	b, err := os.ReadFile("/proc/self/io")
	if err != nil {
		return out
	}
	for _, l := range strings.Split(string(b), "\n") {
		f := strings.Fields(l)
		if len(f) != 2 {
			continue
		}
		v, _ := strconv.ParseInt(f[1], 10, 64)
		switch f[0] {
		case "rchar:":
			out[0] = v
		case "wchar:":
			out[1] = v
		case "read_bytes:":
			out[2] = v
		case "write_bytes:":
			out[3] = v
		}
	}
	return out
}

type f34Row struct {
	key, path string
	vi        int
}

func df107Policy(name string) OptimizePolicy {
	p := defaultServeOptimizePolicy()
	switch name {
	case "", "default":
	case "strong": // archive profile plus B8 canonical, B9 executables, B10 splice, hard codecs (F34 "strong")
		p.Profile, p.Order = "archive", "oldest"
		p.MaxDepth, p.MaxBases, p.Candidates, p.MinSaving = 4, 4, 8, 0.02
		p.Canonical, p.Executables, p.Splice, p.HardCodecs = true, true, true, true
	default:
		panic("policy " + name)
	}
	return p
}

func df107Stage(name string, c0 time.Duration, w0 time.Time, io0 [4]int64, extra string) {
	io := f34IO()
	fmt.Printf("DF107STAGE\t%s\tcpu=%.3f\twall=%.3f\trchar=%d\twchar=%d\twrite_bytes=%d%s\n", name, (f34CPU() - c0).Seconds(),
		time.Since(w0).Seconds(), io[0]-io0[0], io[1]-io0[1], io[3]-io0[3], extra)
}

func df107Bytes(dir, stage string) {
	out, _ := exec.Command("du", "-sB1", dir).Output()
	app, _ := exec.Command("du", "-sb", dir).Output()
	fmt.Printf("DF107BYTES\t%s\tallocated=%s\tapparent=%s\n", stage, strings.Fields(string(out))[0], strings.Fields(string(app))[0])
}

func TestDF107Lab(t *testing.T) {
	mf := os.Getenv("DF107_MANIFEST")
	if mf == "" {
		t.Skip("set DF107_MANIFEST")
	}
	hist := f34LoadHist(t, mf)
	dir := t.TempDir()
	if d := os.Getenv("DF107_KEEP"); d != "" {
		dir = d
	}
	s, err := openStoreWith(dir, true, true, true)
	mustOK(t, err)
	reuse := os.Getenv("DF107_REUSE") == "1" // run the stages on an existing store built from the same manifest
	if !reuse {
		mustOK(t, s.CreateBucket("b"))
	}
	c0, w0, io0 := f34CPU(), time.Now(), f34IO()
	var logical int64
	nver := 0
	for _, k := range slices.Sorted(maps.Keys(hist)) {
		for _, b := range hist[k] {
			if reuse {
				break
			}
			_, err = s.PutObject("b", k, b, "application/octet-stream", nil)
			mustOK(t, err)
			logical += int64(len(b))
			nver++
		}
	}
	df107Stage("put", c0, w0, io0, fmt.Sprintf("\tkeys=%d\tversions=%d\tlogical=%d", len(hist), nver, logical))
	mustOK(t, s.Close())
	df107Bytes(dir, "put")
	s, err = openStoreWith(dir, true, true, true)
	mustOK(t, err)
	for _, stage := range os.Getenv("DF107_STAGES") {
		switch stage {
		case 'o':
			pol := df107Policy(os.Getenv("DF107_POLICY"))
			var hwm0 runtime.MemStats
			runtime.ReadMemStats(&hwm0)
			c0, w0, io0 := f34CPU(), time.Now(), f34IO()
			if pp := os.Getenv("DF107_PPROF"); pp != "" {
				pf, err := os.Create(pp)
				mustOK(t, err)
				mustOK(t, pprof.StartCPUProfile(pf))
			}
			rep, err := s.AuthorityOptimize(t.Context(), pol)
			if os.Getenv("DF107_PPROF") != "" {
				pprof.StopCPUProfile()
			}
			mustOK(t, err)
			df107Stage("optimize", c0, w0, io0, fmt.Sprintf("\tapplied=%d\tfailed=%d\twritten=%d\tpolicy=%s\theap_mib=%d", rep.Applied, rep.Failed, rep.Written, os.Getenv("DF107_POLICY"), rep.HeapMiB))
			j, _ := json.Marshal(struct {
				Canon *CanonStats
				Planned OptimizeState
			}{rep.Canon, rep.Planned})
			fmt.Printf("DF107OPT\t%s\n", j)
		case 'g':
			c0, w0, io0 := f34CPU(), time.Now(), f34IO()
			for range 4 {
				_, err := s.maintainOnline(t.Context(), defaultMaintOptions())
				mustOK(t, err)
			}
			df107Stage("maint", c0, w0, io0, "")
		case 'k':
			mustOK(t, s.Close())
			c0, w0, io0 := f34CPU(), time.Now(), f34IO()
			_, err := compactStore(dir, defaultCompactOptions())
			mustOK(t, err)
			df107Stage("compact", c0, w0, io0, "")
			s, err = openStoreWith(dir, true, true, true)
			mustOK(t, err)
		}
		mustOK(t, s.Close())
		df107Bytes(dir, string(stage))
		s, err = openStoreWith(dir, true, true, true)
		mustOK(t, err)
	}
	nread := 0
	for key, vs := range hist {
		old, _, err := s.ListVersions("b", key)
		mustOK(t, err)
		for i := range vs {
			var man manifestV1
			if i == len(vs)-1 {
				_, man, err = s.HeadObject("b", key)
			} else {
				man, err = s.readVerifiedManifest(old[i].manifestUUID, old[i].manifestSHA256)
			}
			mustOK(t, err)
			b, err := df107Range(s, man, 0, man.TotalLength-1)
			mustOK(t, err)
			if !bytes.Equal(b, vs[i]) {
				t.Fatalf("%s v%d differs", key, i)
			}
			nread++
		}
	}
	mustOK(t, s.Close())
	s, err = OpenStore(dir)
	mustOK(t, err)
	c0, w0, io0 = f34CPU(), time.Now(), f34IO()
	v, err := s.Verify(true)
	mustOK(t, err)
	if !v.OK() {
		t.Fatalf("verify -deep: %+v", v.Issues)
	}
	df107Stage("verify", c0, w0, io0, "")
	mustOK(t, s.Close())
	fmt.Printf("DF107CHECK\treads=%d\texact=%d\tverify_deep=ok\tpeak_rss_kib=%d\n", nread, nread, f34HWM())
}

func f34LoadHist(t *testing.T, mf string) map[string][][]byte {
	raw, err := os.ReadFile(mf)
	mustOK(t, err)
	var rows []f34Row
	for _, l := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
		f := strings.Split(l, "\t")
		vi, _ := strconv.Atoi(f[1])
		rows = append(rows, f34Row{f[0], f[5], vi})
	}
	slices.SortStableFunc(rows, func(a, b f34Row) int { return a.vi - b.vi })
	hist := map[string][][]byte{}
	for _, r := range rows {
		b, err := os.ReadFile(r.path)
		mustOK(t, err)
		hist[r.key] = append(hist[r.key], b)
	}
	return hist
}

func f34Env(name string, def int) int {
	if v, err := strconv.Atoi(os.Getenv(name)); err == nil {
		return v
	}
	return def
}

func f34HWMReset() { os.WriteFile("/proc/self/clear_refs", []byte("5"), 0) }

func f34HWM() int64 {
	b, _ := os.ReadFile("/proc/self/status")
	for _, l := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(l, "VmHWM:") {
			f := strings.Fields(l)
			v, _ := strconv.ParseInt(f[1], 10, 64)
			return v
		}
	}
	return 0
}

type f34Tgt struct {
	key string
	vi  int
}

type f34Req struct {
	x        f34Tgt
	off, end int64 // inclusive end
}




func f34Requests(class string, seed int64, tg []f34Tgt, hist map[string][][]byte, maxOps int) []f34Req {
	r := rand.New(rand.NewSource(seed))
	size := func(x f34Tgt) int64 { return int64(len(hist[x.key][x.vi])) }
	pick := func() f34Tgt { return tg[r.Intn(len(tg))] }
	rnd := func(x f34Tgt, n int64) f34Req {
		sz := size(x)
		n = min(n, sz)
		off := int64(0)
		if sz > n {
			off = r.Int63n(sz - n + 1)
		}
		return f34Req{x, off, off + n - 1}
	}
	var out []f34Req
	switch class {
	case "r1":
		for range maxOps {
			out = append(out, rnd(pick(), 1))
		}
	case "r4k", "conc4":
		for range maxOps {
			out = append(out, rnd(pick(), 4096))
		}
	case "r4ka":
		for range maxOps {
			x := pick()
			sz := size(x)
			off := int64(0)
			if sz > 4096 {
				off = r.Int63n(sz/4096) * 4096
			}
			out = append(out, f34Req{x, off, min(off+4095, sz-1)})
		}
	case "r64k":
		for range maxOps {
			out = append(out, rnd(pick(), 64<<10))
		}
	case "r1m":
		for range max(1, maxOps/4) {
			out = append(out, rnd(pick(), 1<<20))
		}
	case "edge":
		for _, x := range tg {
			sz := size(x)
			out = append(out, f34Req{x, 0, 0}, f34Req{x, sz - 1, sz - 1}, f34Req{x, max(0, sz-4096), sz - 1})
			if sz > 8192 {
				out = append(out, f34Req{x, sz/2 - 2048, sz/2 + 2047})
			}
		}
	case "rep":
		for range max(1, maxOps/8) {
			q := rnd(pick(), 4096)
			for range 8 {
				out = append(out, q)
			}
		}
	case "near":
		for range max(1, maxOps/8) {
			x := pick()
			sz := size(x)
			a := int64(0)
			if sz > 8*32<<10 {
				a = r.Int63n(sz - 8*32<<10)
			}
			for i := range int64(8) {
				off := min(a+i*32<<10, max(0, sz-4096))
				out = append(out, f34Req{x, off, min(off+4095, sz-1)})
			}
		}
	case "seq":
		for range max(1, maxOps/16) {
			x := pick()
			sz := size(x)
			a := int64(0)
			if sz > 16*64<<10 {
				a = r.Int63n(sz - 16*64<<10)
			}
			for i := range int64(16) {
				off := a + i*64<<10
				if off >= sz {
					break
				}
				out = append(out, f34Req{x, off, min(off+64<<10-1, sz-1)})
			}
		}
	case "whole":
		for _, x := range tg {
			out = append(out, f34Req{x, 0, size(x) - 1})
		}
	default:
		panic("class " + class)
	}
	return out
}

func TestDF107Read(t *testing.T) {
	store, mf := os.Getenv("DF107_STORE"), os.Getenv("DF107_MANIFEST")
	if store == "" || mf == "" {
		t.Skip("set DF107_STORE and DF107_MANIFEST")
	}
	hist := f34LoadHist(t, mf)
	var tg []f34Tgt
	for _, k := range slices.Sorted(maps.Keys(hist)) {
		for i := range hist[k] {
			tg = append(tg, f34Tgt{k, i})
		}
	}
	classes := strings.Split(f34Or(os.Getenv("DF107_CLASSES"), "r1,r4k,r4ka,r64k,r1m,edge,rep,near,seq,whole,conc4"), ",")
	seed := int64(f34Env("DF107_SEED", 3434))
	maxOps := f34Env("DF107_MAXOPS", 64)
	maxSec := float64(f34Env("DF107_MAXSEC", 90))
	passes := strings.Split(f34Or(os.Getenv("DF107_PASSES"), "cold,warm"), ",")
	fmt.Printf("DF107RUN\tstore=%s\ttargets=%d\tclasses=%s\tseed=%d\tmaxops=%d\tgomaxprocs=%d\n", store, len(tg), strings.Join(classes, ","), seed, maxOps, runtime.GOMAXPROCS(0))

	var obsMu sync.Mutex
	var obsRS repReadStats
	var obsCT repCodecTrace
	var obsN int64
	repSourceObserver = func(st repReadStats, cw repCodecTrace) {
		obsMu.Lock()
		obsRS.Chunks += st.Chunks
		obsRS.StoredBytes += st.StoredBytes
		obsRS.LogicalBytes += st.LogicalBytes
		obsCT.add(cw)
		obsN++
		obsMu.Unlock()
	}
	defer func() { repSourceObserver = nil }()

	for ci, class := range classes {
		reqs := f34Requests(class, seed+int64(ci)*7919, tg, hist, maxOps)
		s, err := openStoreWith(store, true, true, false)
		mustOK(t, err)
		mans := map[f34Tgt]manifestV1{}
		for _, x := range tg {
			vs := hist[x.key]
			if x.vi == len(vs)-1 {
				_, m, err := s.HeadObject("b", x.key)
				mustOK(t, err)
				mans[x] = m
				continue
			}
			old, _, err := s.ListVersions("b", x.key)
			mustOK(t, err)
			m, err := s.readVerifiedManifest(old[x.vi].manifestUUID, old[x.vi].manifestSHA256)
			mustOK(t, err)
			mans[x] = m
		}
		check := func(q f34Req, b []byte) {
			want := hist[q.x.key][q.x.vi][q.off : q.end+1]
			if !bytes.Equal(b, want) {
				t.Fatalf("DF107EXACT FAIL class=%s key=%s v%d range %d-%d: got %d bytes, sha %x want %x", class, q.x.key, q.x.vi, q.off, q.end, len(b), sha256.Sum256(b), sha256.Sum256(want))
			}
		}
		for _, pass := range passes {
			reqs := reqs
			if pass == "fresh" { // warm process and page caches, different requests (seeded apart)
				reqs = f34Requests(class, seed+int64(ci)*7919+104729, tg, hist, maxOps)
			}
			if pass == "cold" && os.Getenv("DF107_DROP") == "1" {
				runtime.GC()
				os.WriteFile("/proc/sys/vm/drop_caches", []byte("1"), 0)
			}
			var prof *os.File
			if pp := os.Getenv("DF107_PROF"); pp != "" && (os.Getenv("DF107_PROFPASS") == "" || os.Getenv("DF107_PROFPASS") == pass+":"+class) {
				prof, err = os.Create(fmt.Sprintf("%s.%s.%s.pprof", pp, class, pass))
				mustOK(t, err)
				mustOK(t, pprof.StartCPUProfile(prof))
			}
			obsMu.Lock()
			obsRS, obsCT, obsN = repReadStats{}, repCodecTrace{}, 0
			obsMu.Unlock()
			var m0, m1 runtime.MemStats
			runtime.ReadMemStats(&m0)
			f34HWMReset()
			io0 := f34IO()
			c0 := f34CPU()
			w0 := time.Now()
			var lat []float64
			var latMu sync.Mutex
			var outBytes int64
			deadline := w0.Add(time.Duration(maxSec * float64(time.Second)))
			if class == "conc4" {
				var wg sync.WaitGroup
				for g := range 4 {
					wg.Add(1)
					go func(g int) {
						defer wg.Done()
						for i := g; i < len(reqs); i += 4 {
							if time.Now().After(deadline) {
								return
							}
							q := reqs[i]
							t0 := time.Now()
							b, err := df107Range(s, mans[q.x], q.off, q.end)
							d := float64(time.Since(t0).Microseconds())
							if err != nil {
								t.Errorf("DF107READERR class=%s: %v", class, err)
								return
							}
							check(q, b)
							latMu.Lock()
							lat = append(lat, d)
							outBytes += int64(len(b))
							latMu.Unlock()
						}
					}(g)
				}
				wg.Wait()
			} else {
				for _, q := range reqs {
					if time.Now().After(deadline) && len(lat) > 0 {
						break
					}
					t0 := time.Now()
					b, err := df107Range(s, mans[q.x], q.off, q.end)
					d := float64(time.Since(t0).Microseconds())
					mustOK(t, err)
					check(q, b)
					lat = append(lat, d)
					outBytes += int64(len(b))
				}
			}
			wall := time.Since(w0).Seconds()
			cpu := f34CPU() - c0
			io1 := f34IO()
			runtime.ReadMemStats(&m1)
			hwm := f34HWM()
			if prof != nil {
				pprof.StopCPUProfile()
				prof.Close()
			}
			if len(lat) == 0 {
				fmt.Printf("DF107READ\t%s\t%s\tn=0\n", class, pass)
				continue
			}
			obsMu.Lock()
			rs, ct, on := obsRS, obsCT, obsN
			obsMu.Unlock()
			n := float64(len(lat))
			slices.Sort(lat)
			qf := func(p float64) float64 { return lat[min(len(lat)-1, int(p*n))] }
			fmt.Printf("DF107READ\t%s\t%s\tn=%d\tp50_us=%.0f\tp95_us=%.0f\tp99_us=%.0f\tmax_us=%.0f\tmean_us=%.1f\tcpu_us=%.1f\talloc_b=%.0f\tmallocs=%.0f\tstored_b=%.0f\tlogical_b=%.0f\tchunks=%.2f\tunits=%.2f\tunit_b=%.0f\tplain_b=%.0f\tout_b=%.0f\trestarts=%.2f\tsources=%d\trchar_b=%.0f\tread_b=%.0f\tbytes_out=%.0f\thwm_kib=%d\twall_s=%.3f\theap_inuse=%d\n",
				class, pass, len(lat), qf(0.5), qf(0.95), qf(0.99), lat[len(lat)-1], func() float64 {
					s := 0.0
					for _, v := range lat {
						s += v
					}
					return s / n
				}(),
				float64(cpu.Microseconds())/n, float64(m1.TotalAlloc-m0.TotalAlloc)/n, float64(m1.Mallocs-m0.Mallocs)/n,
				float64(rs.StoredBytes)/n, float64(rs.LogicalBytes)/n, float64(rs.Chunks)/n, float64(ct.Units)/n, float64(ct.UnitBytes)/n,
				float64(ct.PlainBytes)/n, float64(ct.OutBytes)/n, float64(ct.Restarts)/n, on, float64(io1[0]-io0[0])/n, float64(io1[2]-io0[2])/n,
				float64(outBytes)/n, hwm, wall, m1.HeapInuse)
		}
		mustOK(t, s.Close())
	}
}

func f34Or(a, b string) string {
	if a != "" {
		return a
	}
	return b
}
