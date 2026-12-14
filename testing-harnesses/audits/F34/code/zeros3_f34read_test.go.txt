//go:build f34lab

package main

// F34 read-workload harness (research; copy into a disposable worktree of the pinned engine with
// zeros3_f34lab_test.go and build with -tags f34lab; never committed to the engine tree).
//
// TestF34Read opens an existing store built by TestF34Lab (F34_STORE, copied by the caller per run) and runs a
// matrix of read classes against every live version listed by F34_MANIFEST. The oracle is the original input file
// of each version (read from disk, independent of the store). Every byte returned is compared with the oracle; a
// mismatch fails the run.
//
// Classes (F34_CLASSES, comma list; default all):
//   r1     1-byte reads at random offsets          r4k   4 KiB at random unaligned offsets
//   r4ka   4 KiB at 4 KiB-aligned offsets          r64k  64 KiB random      r1m  1 MiB random
//   edge   first byte, last byte, last 4 KiB, a range crossing the middle of each target
//   rep    one random 4 KiB range read 8 times     near  8 reads of 4 KiB at anchor + i*32 KiB
//   seq    16 consecutive 64 KiB reads             whole every target once
//   conc4  4 goroutines of r4k reads at once
// Each class runs on a freshly opened store (process caches empty) twice: pass "cold" (F34_DROP=1 also drops the
// OS page cache first) and pass "warm" (the same requests again); F34 pass "fresh" (F34_PASSES=cold,warm,fresh)
// then issues a different request set of the class on the same warm store. Per pass: latency quantiles, process CPU per op,
// Go allocation per op, store-side stored/logical bytes and replay work (repSourceObserver), syscall read bytes
// (rchar) per op and peak RSS (VmHWM after clear_refs).

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"maps"
	"math/rand"
	"os"
	"runtime"
	"runtime/pprof"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

type f34Tgt struct {
	key string
	vi  int
}

type f34Req struct {
	x        f34Tgt
	off, end int64 // inclusive end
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
		if h := hist[r.key]; len(h) > 0 && bytes.Equal(h[len(h)-1], b) {
			continue
		}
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

func TestF34Read(t *testing.T) {
	store, mf := os.Getenv("F34_STORE"), os.Getenv("F34_MANIFEST")
	if store == "" || mf == "" {
		t.Skip("set F34_STORE and F34_MANIFEST")
	}
	hist := f34LoadHist(t, mf)
	var tg []f34Tgt
	for _, k := range slices.Sorted(maps.Keys(hist)) {
		for i := range hist[k] {
			tg = append(tg, f34Tgt{k, i})
		}
	}
	classes := strings.Split(f34Or(os.Getenv("F34_CLASSES"), "r1,r4k,r4ka,r64k,r1m,edge,rep,near,seq,whole,conc4"), ",")
	seed := int64(f34Env("F34_SEED", 3434))
	maxOps := f34Env("F34_MAXOPS", 64)
	maxSec := float64(f34Env("F34_MAXSEC", 90))
	passes := strings.Split(f34Or(os.Getenv("F34_PASSES"), "cold,warm"), ",")
	fmt.Printf("F34RUN\tstore=%s\ttargets=%d\tclasses=%s\tseed=%d\tmaxops=%d\tgomaxprocs=%d\n", store, len(tg), strings.Join(classes, ","), seed, maxOps, runtime.GOMAXPROCS(0))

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
				t.Fatalf("F34EXACT FAIL class=%s key=%s v%d range %d-%d: got %d bytes, sha %x want %x", class, q.x.key, q.x.vi, q.off, q.end, len(b), sha256.Sum256(b), sha256.Sum256(want))
			}
		}
		for _, pass := range passes {
			reqs := reqs
			if pass == "fresh" { // warm process and page caches, different requests (seeded apart)
				reqs = f34Requests(class, seed+int64(ci)*7919+104729, tg, hist, maxOps)
			}
			if pass == "cold" && os.Getenv("F34_DROP") == "1" {
				runtime.GC()
				os.WriteFile("/proc/sys/vm/drop_caches", []byte("1"), 0)
			}
			var prof *os.File
			if pp := os.Getenv("F34_PROF"); pp != "" && (os.Getenv("F34_PROFPASS") == "" || os.Getenv("F34_PROFPASS") == pass+":"+class) {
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
							b, err := s.readManifestRange(mans[q.x], byteRange{q.off, q.end})
							d := float64(time.Since(t0).Microseconds())
							if err != nil {
								t.Errorf("F34READERR class=%s: %v", class, err)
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
					b, err := s.readManifestRange(mans[q.x], byteRange{q.off, q.end})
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
				fmt.Printf("F34READ\t%s\t%s\tn=0\n", class, pass)
				continue
			}
			obsMu.Lock()
			rs, ct, on := obsRS, obsCT, obsN
			obsMu.Unlock()
			n := float64(len(lat))
			slices.Sort(lat)
			qf := func(p float64) float64 { return lat[min(len(lat)-1, int(p*n))] }
			fmt.Printf("F34READ\t%s\t%s\tn=%d\tp50_us=%.0f\tp95_us=%.0f\tp99_us=%.0f\tmax_us=%.0f\tmean_us=%.1f\tcpu_us=%.1f\talloc_b=%.0f\tmallocs=%.0f\tstored_b=%.0f\tlogical_b=%.0f\tchunks=%.2f\tunits=%.2f\tunit_b=%.0f\tplain_b=%.0f\tout_b=%.0f\trestarts=%.2f\tsources=%d\trchar_b=%.0f\tread_b=%.0f\tbytes_out=%.0f\thwm_kib=%d\twall_s=%.3f\theap_inuse=%d\n",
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
