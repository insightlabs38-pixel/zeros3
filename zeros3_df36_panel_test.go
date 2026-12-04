//go:build df33bench && df36bench

package main

// DF36 read-path panel: signed GET/HEAD/range traffic and internal historical reads on authentic stores in
// four placements (hot CDC, delta-optimized, cold LZRC packs, cold offloaded to a shaped local S3 endpoint).
// Every whole read is SHA-256 checked against the corpus; every range against the verified whole body.
// Rows: one JSON line per (family, lane, workload) in DF36_OUT. Engine CPU is the process's rusage minus nothing:
// the client runs in the same process, so rows also report a client-only control (cpu_client) measured on
// a memory server returning the same bytes.

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"runtime/pprof"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

type df36Obj struct {
	key   string
	man   manifestV1
	sum   string
	cur   bool
	whole []byte
}

type df36Stat struct {
	n        int
	wall     float64
	cpu      float64
	mallocs  uint64
	allocB   uint64
	lat      []time.Duration
	gets     int64
	bytesIn  int64
	reqBytes int64
}

var df36Bufs = sync.Pool{New: func() any { b := make([]byte, 256<<10); return &b }}

func df36Measure(fn func() []time.Duration) df36Stat {
	var m0, m1 runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&m0)
	c0, t0 := df33CPU(), time.Now()
	lat := fn()
	st := df36Stat{wall: time.Since(t0).Seconds(), cpu: df33CPU() - c0, lat: lat, n: len(lat)}
	runtime.ReadMemStats(&m1)
	st.mallocs, st.allocB = m1.Mallocs-m0.Mallocs, m1.TotalAlloc-m0.TotalAlloc
	return st
}

func df36Row(st df36Stat) map[string]any {
	slices.Sort(st.lat)
	q := func(p float64) float64 {
		if len(st.lat) == 0 {
			return 0
		}
		return float64(st.lat[min(len(st.lat)-1, int(p*float64(len(st.lat))))].Microseconds())
	}
	n := float64(max(1, st.n))
	return map[string]any{"n": st.n, "wall_s": st.wall, "cpu_s": st.cpu, "cpu_us_op": st.cpu * 1e6 / n,
		"allocs_op": float64(st.mallocs) / n, "alloc_b_op": float64(st.allocB) / n,
		"p50_us": q(0.5), "p90_us": q(0.9), "p99_us": q(0.99), "max_us": q(1),
		"gets": st.gets, "bytes_in": st.bytesIn, "req_bytes": st.reqBytes}
}

func df36Purge(s *Store) {
	s.purgeReadCaches()
	s.authInvalidate()
	if rc := s.repCache(); rc != nil {
		rc.purge()
	}
	df33ResetDictCache()
}

// df36Lane prepares dir (a copy of the family's reclaimed CDC store) for one placement.
func df36Lane(t *testing.T, bin, dir, lane string) {
	switch lane {
	case "hot":
	case "opt":
		out, err := exec.Command(bin, "authority", "optimize", "-store", dir, "-apply").CombinedOutput()
		if err != nil {
			t.Fatalf("optimize: %v\n%s", err, out)
		}
	case "cold", "remote":
		if _, err := tierInit(dir, tierCold); err != nil {
			t.Fatal(err)
		}
		for _, sc := range []string{"current", "history"} {
			if _, err := tierPolicySet(dir, tierPolicyRule{Scope: sc, Tier: "cold"}); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := tierRebalance(dir, rebalanceOptions{Apply: true, TargetBytes: defaultPackTargetBytes, Compress: true}); err != nil {
			t.Fatal(err)
		}
	default:
		t.Fatalf("lane %q", lane)
	}
}

func TestDF36Panel(t *testing.T) {
	corpus, fx, out, bin := os.Getenv("DF36_CORPUS"), os.Getenv("DF36_FX"), os.Getenv("DF36_OUT"), os.Getenv("DF36_BIN")
	if corpus == "" || fx == "" || bin == "" {
		t.Skip("DF36_CORPUS, DF36_FX and DF36_BIN unset")
	}
	variant := os.Getenv("DF36_VARIANT")
	fams, err := df33Families(corpus)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{}
	for _, f := range strings.Split(os.Getenv("DF36_FAMILIES"), ",") {
		if f != "" {
			want[f] = true
		}
	}
	lanes := strings.Split(os.Getenv("DF36_LANES"), ",")
	if os.Getenv("DF36_LANES") == "" {
		lanes = []string{"hot", "opt", "cold", "remote"}
	}
	reps, _ := strconv.Atoi(os.Getenv("DF36_REPS"))
	reps = max(reps, 1)
	scratch := os.Getenv("DF36_SCRATCH")
	if scratch == "" {
		scratch = t.TempDir()
	}
	var w *os.File
	if out != "" {
		if w, err = os.OpenFile(out, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644); err != nil {
			t.Fatal(err)
		}
		defer w.Close()
	}
	creds := Credentials{AccessKeyID: "AKIADF36SIGNEDREAD01", SecretAccessKey: "DF36SignedReadSecretKey0123456789abcdef"}
	signer := testSigner{accessKey: creds.AccessKeyID, secretKey: creds.SecretAccessKey, region: "us-east-1"}
	for _, f := range fams {
		if len(want) > 0 && !want[f.name] {
			continue
		}
		base := df33Build(t, fx, f)
		corpusSum := map[string]bool{}
		for _, o := range f.objs {
			corpusSum[o.sha] = true
		}
		for _, lane := range lanes {
			dir := filepath.Join(scratch, "df36-"+f.name+"-"+lane)
			os.RemoveAll(dir)
			df33CopyTree(t, base, dir)
			t0 := time.Now()
			df36Lane(t, bin, dir, lane)
			prep := time.Since(t0).Seconds()
			var shaper *df22Net
			var remoteTS *httptest.Server
			var s *Store
			if lane == "remote" {
				r := newDF22Remote(t)
				shaper = newDF22Net(r.url)
				remoteTS = httptest.NewServer(shaper)
				shaper.set(20*time.Millisecond, 200)
				if d := os.Getenv("DF36_RTT_MS"); d != "" {
					ms, _ := strconv.Atoi(d)
					mb, _ := strconv.Atoi(os.Getenv("DF36_MBIT"))
					shaper.set(time.Duration(ms)*time.Millisecond, max(mb, 1))
				}
				s = df23Offload(t, dir, r, remoteTS.URL)
				s.Close()
				df33DropRemote(dir)
			}
			s, err = OpenStore(dir)
			if err != nil {
				t.Fatal(err)
			}
			alloc := df33Alloc(dir)
			objs := df36Objects(t, s, corpusSum)
			ts := httptest.NewServer(NewServer(s, creds, "us-east-1"))
			client := &http.Client{Transport: &http.Transport{MaxIdleConnsPerHost: 64}}
			emit := func(work string, st df36Stat, extra map[string]any) {
				row := df36Row(st)
				for k, v := range extra {
					row[k] = v
				}
				row["variant"], row["family"], row["lane"], row["work"] = variant, f.name, lane, work
				row["objects"], row["store_alloc"], row["prep_s"] = len(objs), alloc, prep
				b, _ := json.Marshal(row)
				t.Logf("%s", b)
				if w != nil {
					w.Write(append(b, '\n'))
				}
			}
			for rep := range reps {
				df36Workloads(t, s, ts.URL, client, signer, objs, shaper, dir, rep, emit)
			}
			ts.Close()
			client.CloseIdleConnections()
			vr, err := s.Verify(true)
			s.Close()
			if err != nil || len(vr.Issues) != 0 {
				t.Fatalf("%s/%s verify -deep: %v %v", f.name, lane, err, vr.Issues)
			}
			if remoteTS != nil {
				df33DropRemote(dir)
				shaper.client.CloseIdleConnections()
				remoteTS.Close()
			}
			if os.Getenv("DF36_KEEP") == "" {
				os.RemoveAll(dir)
			}
		}
	}
}

// df36Objects lists every current object and retained version, reads each whole once (verifying SHA-256 against
// the corpus) and keeps the bytes as the range oracle.
func df36Objects(t *testing.T, s *Store, corpusSum map[string]bool) []df36Obj {
	t.Helper()
	page, err := s.ListObjectsV2("b", "", "", "", 100000)
	if err != nil {
		t.Fatal(err)
	}
	var objs []df36Obj
	for _, o := range page.contents {
		vs, err := df20Versions(s, o.key)
		if err != nil {
			t.Fatal(err)
		}
		_, cur, err := s.HeadObject("b", o.key)
		if err != nil {
			t.Fatal(err)
		}
		for _, v := range vs {
			man, err := s.readVerifiedManifest(v.manifestUUID, v.manifestSHA256)
			if err != nil {
				t.Fatal(err)
			}
			data, err := s.readManifestRange(man, byteRange{0, man.TotalLength - 1})
			if err != nil && man.TotalLength > 0 {
				t.Fatalf("%s: %v", o.key, err)
			}
			h := sha256.Sum256(data)
			sum := hex.EncodeToString(h[:])
			if !corpusSum[sum] {
				t.Fatalf("%s: version %s is not a corpus object", o.key, sum[:12])
			}
			objs = append(objs, df36Obj{key: o.key, man: man, sum: sum, cur: man.ManifestUUID == cur.ManifestUUID, whole: data})
		}
	}
	return objs
}

func df36Workloads(t *testing.T, s *Store, url string, client *http.Client, signer testSigner, objs []df36Obj,
	shaper *df22Net, dir string, rep int, emit func(string, df36Stat, map[string]any)) {
	var cur, hist []int
	for i, o := range objs {
		if o.cur {
			cur = append(cur, i)
		} else {
			hist = append(hist, i)
		}
	}
	reset := func() {
		df36Purge(s)
		if shaper != nil {
			df33DropRemote(dir)
		}
	}
	do := func(method string, i int, rng *byteRange, miss bool) (time.Duration, error) {
		o := objs[i]
		key := o.key
		if miss {
			key += ".df36-missing"
		}
		req := mustSignedRequest(t, signer, method, url+"/b/"+key, nil)
		if rng != nil {
			req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", rng.start, rng.end))
		}
		t0 := time.Now()
		resp, err := client.Do(req)
		if err != nil {
			return 0, err
		}
		// The client reuses one pooled buffer and hashes whole bodies as they stream, so its allocations stay
		// out of the per-operation figures.
		bp := df36Bufs.Get().(*[]byte)
		defer df36Bufs.Put(bp)
		var got []byte
		var gotSum [32]byte
		if method == http.MethodGet && rng == nil && !miss && resp.StatusCode == 200 {
			h := sha256.New()
			_, err = io.CopyBuffer(h, resp.Body, *bp)
			h.Sum(gotSum[:0])
		} else {
			var n int
			n, err = io.ReadFull(resp.Body, *bp)
			if err == io.ErrUnexpectedEOF || err == io.EOF {
				err = nil
			}
			got = (*bp)[:n]
		}
		resp.Body.Close()
		d := time.Since(t0)
		if err != nil {
			return d, err
		}
		switch {
		case miss:
			if resp.StatusCode != http.StatusNotFound {
				return d, fmt.Errorf("miss status %d", resp.StatusCode)
			}
		case method == http.MethodHead:
			if resp.StatusCode != 200 || resp.Header.Get("Content-Length") != strconv.FormatInt(o.man.TotalLength, 10) {
				return d, fmt.Errorf("head status %d", resp.StatusCode)
			}
		case rng != nil:
			if resp.StatusCode != http.StatusPartialContent || string(got) != string(o.whole[rng.start:rng.end+1]) {
				return d, fmt.Errorf("range status %d inexact", resp.StatusCode)
			}
		default:
			if resp.StatusCode != 200 || hex.EncodeToString(gotSum[:]) != o.sum {
				return d, fmt.Errorf("get status %d inexact", resp.StatusCode)
			}
		}
		return d, nil
	}
	remote := func(st *df36Stat, g0, b0 int64) {
		if shaper != nil {
			st.gets, st.bytesIn = shaper.gets.Load()-g0, shaper.bytesIn.Load()-b0
		}
	}
	snap := func() (int64, int64) {
		if shaper == nil {
			return 0, 0
		}
		return shaper.gets.Load(), shaper.bytesIn.Load()
	}
	ranges := func(seed uint64, n int, size int64, pool []int) ([]int, []byteRange) {
		r := rand.New(rand.NewPCG(seed, uint64(rep)))
		var idx []int
		var rs []byteRange
		for len(idx) < n && len(pool) > 0 {
			i := pool[r.IntN(len(pool))]
			l := objs[i].man.TotalLength
			if l == 0 {
				continue
			}
			sz := min(size, l)
			off := r.Int64N(l - sz + 1)
			idx = append(idx, i)
			rs = append(rs, byteRange{off, off + sz - 1})
		}
		return idx, rs
	}
	run := func(work string, fn func() ([]time.Duration, error), extra map[string]any) {
		if ws := os.Getenv("DF36_WORKS"); ws != "" && !slices.ContainsFunc(strings.Split(ws, ","), func(p string) bool { return strings.HasPrefix(work, p) }) {
			return
		}
		g0, b0 := snap()
		var err error
		prof := ""
		if pd := os.Getenv("DF36_PROFDIR"); pd != "" && slices.ContainsFunc(strings.Split(os.Getenv("DF36_PROF"), ","), func(p string) bool { return p != "" && strings.HasPrefix(work, p) }) {
			prof = filepath.Join(pd, fmt.Sprintf("%s-%s-%d.prof", filepath.Base(dir), work, rep))
		}
		st := df36Measure(func() []time.Duration {
			if prof != "" {
				if f, perr := os.Create(prof); perr == nil {
					pprof.StartCPUProfile(f)
					defer func() { pprof.StopCPUProfile(); f.Close() }()
				}
			}
			var l []time.Duration
			l, err = fn()
			return l
		})
		if err != nil {
			t.Fatalf("%s: %v", work, err)
		}
		remote(&st, g0, b0)
		if extra == nil {
			extra = map[string]any{}
		}
		extra["rep"] = rep
		emit(work, st, extra)
	}
	seq := func(method string, idx []int, rs []byteRange, miss bool) func() ([]time.Duration, error) {
		return func() ([]time.Duration, error) {
			var lat []time.Duration
			for k, i := range idx {
				var rp *byteRange
				if rs != nil {
					rp = &rs[k]
				}
				d, err := do(method, i, rp, miss)
				if err != nil {
					return lat, fmt.Errorf("%s %s: %w", method, objs[i].key, err)
				}
				lat = append(lat, d)
			}
			return lat, nil
		}
	}
	// cold: caches purged once, then a sequence (sparse after restart); warm: the same sequence again
	reset()
	run("head-cold", seq(http.MethodHead, cur, nil, false), nil)
	run("head-warm", seq(http.MethodHead, cur, nil, false), nil)
	run("miss", seq(http.MethodGet, cur, nil, true), nil)
	reset()
	run("whole-cold", seq(http.MethodGet, cur, nil, false), nil)
	run("whole-warm", seq(http.MethodGet, cur, nil, false), nil)
	for _, sz := range []int64{4 << 10, 64 << 10} {
		idx, rs := ranges(36+uint64(sz), 300, sz, cur)
		reset()
		run(fmt.Sprintf("range%dk-cold", sz>>10), seq(http.MethodGet, idx, rs, false), nil)
		run(fmt.Sprintf("range%dk-warm", sz>>10), seq(http.MethodGet, idx, rs, false), nil)
	}
	// clustered: 32 neighbouring 4 KiB ranges in each of 8 objects (DF23's raw clustered regression shape)
	{
		r := rand.New(rand.NewPCG(3636, uint64(rep)))
		var idx []int
		var rs []byteRange
		for range 8 {
			i := cur[r.IntN(len(cur))]
			l := objs[i].man.TotalLength
			if l < 4096 {
				continue
			}
			base := r.Int64N(max(1, l-32*8192))
			for k := range int64(32) {
				off := min(base+k*8192, l-4096)
				idx = append(idx, i)
				rs = append(rs, byteRange{off, off + 4095})
			}
		}
		reset()
		run("clustered4k-cold", seq(http.MethodGet, idx, rs, false), nil)
	}
	// historical versions (internal reader: the S3 API has no versionId), whole then 4 KiB ranges
	if len(hist) > 0 {
		hread := func(idx []int, rs []byteRange) func() ([]time.Duration, error) {
			return func() ([]time.Duration, error) {
				var lat []time.Duration
				for k, i := range idx {
					o := objs[i]
					rg := byteRange{0, o.man.TotalLength - 1}
					if rs != nil {
						rg = rs[k]
					}
					t0 := time.Now()
					data, err := s.readManifestRange(o.man, rg)
					lat = append(lat, time.Since(t0))
					if err != nil || string(data) != string(o.whole[rg.start:rg.end+1]) {
						return lat, fmt.Errorf("history %s: %v", o.key, err)
					}
				}
				return lat, nil
			}
		}
		reset()
		run("hist-whole-cold", hread(hist, nil), nil)
		run("hist-whole-warm", hread(hist, nil), nil)
		idx, rs := ranges(37, 300, 4<<10, hist)
		reset()
		run("hist-range4k-cold", hread(idx, rs), nil)
	}
	// concurrent mixed: Zipf popularity over current objects, 70% 4 KiB ranges / 20% whole / 10% HEAD
	for _, clients := range []int{4, 16} {
		reset()
		r := rand.New(rand.NewPCG(38, uint64(clients*100+rep)))
		z := rand.NewZipf(r, 1.1, 1, uint64(len(cur)-1))
		type op struct {
			m  string
			i  int
			rg *byteRange
		}
		var ops []op
		for range 1200 {
			i := cur[z.Uint64()]
			l := objs[i].man.TotalLength
			switch p := r.IntN(10); {
			case p < 7 && l > 0:
				sz := min(4096, l)
				off := r.Int64N(l - sz + 1)
				ops = append(ops, op{http.MethodGet, i, &byteRange{off, off + sz - 1}})
			case p < 9:
				ops = append(ops, op{http.MethodGet, i, nil})
			default:
				ops = append(ops, op{http.MethodHead, i, nil})
			}
		}
		run(fmt.Sprintf("mixed-c%d", clients), func() ([]time.Duration, error) {
			var mu sync.Mutex
			var lat []time.Duration
			var first error
			var wg sync.WaitGroup
			next := make(chan op)
			for range clients {
				wg.Add(1)
				go func() {
					defer wg.Done()
					for o := range next {
						d, err := do(o.m, o.i, o.rg, false)
						mu.Lock()
						lat = append(lat, d)
						if err != nil && first == nil {
							first = err
						}
						mu.Unlock()
					}
				}()
			}
			for _, o := range ops {
				next <- o
			}
			close(next)
			wg.Wait()
			return lat, first
		}, map[string]any{"clients": clients})
	}
	_ = sort.Ints
	_ = context.Background
}

// TestDF36RangeProfile reads DF36_N random ranges of DF36_SIZE bytes (default 4 KiB) from every current object of
// the store DF36_STORE through the engine's reader (no HTTP), warm, and reports CPU and allocations per read. Run
// with -test.cpuprofile/-test.memprofile to attribute the engine's own cost.
func TestDF36RangeProfile(t *testing.T) {
	dir := os.Getenv("DF36_STORE")
	if dir == "" {
		t.Skip("DF36_STORE unset")
	}
	n, _ := strconv.Atoi(os.Getenv("DF36_N"))
	n = max(n, 1)
	size, _ := strconv.ParseInt(os.Getenv("DF36_SIZE"), 10, 64)
	if size <= 0 {
		size = 4096
	}
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	page, err := s.ListObjectsV2("b", "", "", "", 100000)
	if err != nil {
		t.Fatal(err)
	}
	var mans []manifestV1
	for _, o := range page.contents {
		_, man, err := s.HeadObject("b", o.key)
		if err != nil {
			t.Fatal(err)
		}
		mans = append(mans, man)
	}
	r := rand.New(rand.NewPCG(36, 36))
	buf := make([]byte, 256<<10)
	read := func() {
		m := mans[r.IntN(len(mans))]
		if m.TotalLength == 0 {
			return
		}
		sz := min(size, m.TotalLength)
		off := r.Int64N(m.TotalLength - sz + 1)
		rd := s.openObjectReader(m, byteRange{off, off + sz - 1})
		got := 0
		for {
			b, err := rd.next()
			copy(buf, b)
			got += len(b)
			if err == io.EOF {
				break
			}
			if err != nil {
				t.Fatal(err)
			}
		}
		rd.close()
		if int64(got) != sz {
			t.Fatalf("short read %d of %d", got, sz)
		}
	}
	for range min(n, 200) {
		read()
	}
	st := df36Measure(func() []time.Duration {
		var lat []time.Duration
		for range n {
			t0 := time.Now()
			read()
			lat = append(lat, time.Since(t0))
		}
		return lat
	})
	b, _ := json.Marshal(df36Row(st))
	t.Logf("%s %s", dir, b)
}
