package main

// DF83 measurement harness: compression admission economics in ordinary
// maintenance. Every test here is gated by ZEROS3_DF83_* environment variables.

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"runtime/pprof"
	"slices"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

// df83Workload extends the DF72 workloads with small structured records,
// logs, repeated high-entropy fragments and binaries.
func df83Workload(t testing.TB, name string, seed uint64) []df72Obj {
	r := rand.New(rand.NewPCG(seed, 83))
	words := strings.Fields("alpha beta gamma delta request response user order item status pending done failed retry cache miss hit shard node region west east")
	switch name {
	case "json": // small records sharing a schema: each alone compresses poorly
		var ops []df72Obj
		for i := range 24000 {
			var b strings.Builder
			fmt.Fprintf(&b, `{"id":"%016x","ts":%d,"user":"u%05d","status":%q,"region":%q,"items":[`, r.Uint64(), 1797000000+r.IntN(1e6), r.IntN(50000), words[r.IntN(len(words))], words[14+r.IntN(4)])
			for j := range 1 + r.IntN(6) {
				if j > 0 {
					b.WriteByte(',')
				}
				fmt.Fprintf(&b, `{"sku":"S%06d","qty":%d,"price":%d.%02d}`, r.IntN(1e6), 1+r.IntN(9), r.IntN(500), r.IntN(100))
			}
			fmt.Fprintf(&b, `],"note":%q}`, words[r.IntN(len(words))]+" "+words[r.IntN(len(words))])
			ops = append(ops, df72Obj{key: fmt.Sprintf("j/%06d", i), body: []byte(b.String())})
		}
		return ops
	case "logs": // multi-KiB log objects
		var ops []df72Obj
		for i := range 3000 {
			var b strings.Builder
			n := 4096 + r.IntN(28<<10)
			for b.Len() < n {
				fmt.Fprintf(&b, "2026-12-%02dT%02d:%02d:%02d.%06dZ %s [%s] %s %s id=%08x lat=%dus\n", 1+r.IntN(28), r.IntN(24), r.IntN(60), r.IntN(60), r.IntN(1e6),
					[]string{"INFO", "WARN", "DEBUG", "ERROR"}[r.IntN(4)], words[12+r.IntN(8)], words[r.IntN(len(words))], words[r.IntN(len(words))], r.Uint32(), r.IntN(90000))
			}
			ops = append(ops, df72Obj{key: fmt.Sprintf("l/%05d", i), body: []byte(b.String())})
		}
		return ops
	case "rep": // repeated high-entropy fragments: random-looking, but repeats within a record
		pool := make([][]byte, 24)
		for i := range pool {
			pool[i] = make([]byte, 512)
			for j := range pool[i] {
				pool[i][j] = byte(r.Uint32())
			}
		}
		var ops []df72Obj
		for i := range 4000 {
			var b []byte
			n := 4096 + r.IntN(12<<10)
			for len(b) < n {
				b = append(b, pool[r.IntN(len(pool))]...)
			}
			ops = append(ops, df72Obj{key: fmt.Sprintf("p/%05d", i), body: b})
		}
		return ops
	case "bin": // toolchain binaries (multi-MiB direct packs)
		dirs, _ := filepath.Glob(filepath.Join(runtime.GOROOT(), "pkg", "tool", "*", "*"))
		slices.Sort(dirs)
		var ops []df72Obj
		for _, p := range dirs {
			b, err := os.ReadFile(p)
			if err != nil {
				continue
			}
			ops = append(ops, df72Obj{key: "bin/" + filepath.Base(p), body: b})
		}
		return ops
	}
	return df72Workload(t, name, seed)
}

func df83Build(t *testing.T, dir, name string) (logical int64) {
	s, err := openStoreWith(dir, true, true, true)
	mustOK(t, err)
	defer s.Close()
	mustOK(t, s.CreateBucket("b"))
	for _, o := range df83Workload(t, name, 1) {
		if o.del {
			mustOK(t, s.DeleteObject("b", o.key))
			continue
		}
		_, err := s.PutObject("b", o.key, o.body, "application/octet-stream", nil)
		mustOK(t, err)
		logical += int64(len(o.body))
	}
	s.sealSegments()
	return logical
}

// df83Store returns a sealed store of workload wl under base, building it once.
func df83Store(t *testing.T, base, wl string) string {
	dir := filepath.Join(base, "store-"+wl)
	if _, err := os.Stat(filepath.Join(dir, ".df83-built")); err == nil {
		return dir
	}
	os.RemoveAll(dir)
	logical := df83Build(t, dir, wl)
	mustOK(t, os.WriteFile(filepath.Join(dir, ".df83-built"), []byte(fmt.Sprint(logical)), 0o644))
	return dir
}

func df83Copy(t testing.TB, src, dst string) {
	os.RemoveAll(dst)
	if out, err := exec.Command("cp", "-a", src, dst).CombinedOutput(); err != nil {
		t.Fatalf("cp: %v %s", err, out)
	}
}

type df83PackEst struct {
	id                string
	size, liveLogical int64
	reclaim           int64
	est, indep        float64 // sampler estimate; exact per-record independent saving
	actual            float64 // physical saving fraction of the pack after an admit-all carry
	actualBytes       int64   // physical bytes the pack's live records occupy after the carry
	sampled           int64
	sampleNS, indepNS int64
}

// TestDF83Oracle compares, for every fully raw pack of each workload in
// ZEROS3_DF83_WORKLOADS, the DF72 sampler estimate with the per-record
// independent saving and the actual physical saving of an admit-all carry
// (repack -recompress of every raw pack), record by record.
func TestDF83Oracle(t *testing.T) {
	wls := os.Getenv("ZEROS3_DF83_WORKLOADS")
	if wls == "" {
		t.Skip("set ZEROS3_DF83_WORKLOADS")
	}
	base := cmp72(os.Getenv("ZEROS3_DF83_DIR"), t.TempDir())
	for _, wl := range strings.Split(wls, ",") {
		src := df83Store(t, base, wl)
		dir := filepath.Join(base, "oracle-"+wl)
		df83Copy(t, src, dir)
		s, err := openStoreWith(dir, true, true, true)
		mustOK(t, err)
		rr, err := s.reachabilityScan(false, nil)
		mustOK(t, err)
		live := rr.liveSet()
		st := s.packSnap()
		var ests []df83PackEst
		recPack := map[[32]byte]int{}
		comp := newBlockCompressor(true, 0)
		for _, u := range s.packUsagesLive(live) {
			if !u.rawCandidate() {
				continue
			}
			r := newRawSampler(st, live, 0)
			t0 := time.Now()
			f, err := r.saving(u, math.MaxInt64)
			mustOK(t, err)
			e := df83PackEst{id: u.ID, size: u.Size, liveLogical: u.LiveLogicalBytes, reclaim: u.Reclaimable, est: f, sampled: r.read, sampleNS: time.Since(t0).Nanoseconds()}
			_, es, err := loadPackFile(st.packs[u.idx].path)
			mustOK(t, err)
			var in, saved int64
			t0 = time.Now()
			for _, pe := range es {
				if isPackDict(pe.codec) || !live.has(pe.sha) {
					continue
				}
				loc := packLoc{pack: u.idx, tier: u.tier, codec: pe.codec, logical: pe.logical, stored: pe.stored, off: pe.off}
				data, err := st.readPackedH(pe.sha, loc, &r.handles)
				mustOK(t, err)
				in += int64(len(data))
				if out, c := comp.encode(data); c != packCodecRaw {
					saved += int64(len(data) - len(out))
				}
				recPack[pe.sha] = len(ests)
			}
			e.indepNS = time.Since(t0).Nanoseconds()
			e.indep = float64(saved) / float64(max(1, in))
			r.close()
			ests = append(ests, e)
		}
		c0, w0 := df72CPU(), time.Now()
		res, err := s.repack(&rr, repackOptions{TargetBytes: defaultPackTargetBytes, MaxLivePercent: 100, Compress: true, Recompress: true})
		mustOK(t, err)
		cpu, wall := df72CPU()-c0, time.Since(w0)
		// Attribute every replacement pack's bytes to the source packs of its records.
		st2 := s.packSnap()
		perPack := make([]float64, len(st2.packs))
		for _, loc := range st2.primaries() {
			if isPackDict(loc.codec) {
				continue
			}
			perPack[loc.pack] += float64(loc.stored)
		}
		for sum, loc := range st2.primaries() {
			i, ok := recPack[*sum]
			if !ok || isPackDict(loc.codec) {
				continue
			}
			p := st2.packs[loc.pack]
			// record + framing + a stored-byte share of the pack's fixed and dictionary overhead
			share := float64(loc.stored) / max(1, perPack[loc.pack])
			ests[i].actualBytes += int64(float64(loc.stored) + float64(p.recordBytes()) + share*float64(packFixedBytes+p.dictBytes+int64(p.dicts)*p.recordBytes()))
		}
		var sumSize, sumEst, sumAct, sumIndep float64
		var falseAdmit, falseReject, both int
		for i := range ests {
			e := &ests[i]
			e.actual = float64(e.size-e.actualBytes) / float64(e.size)
			estGain := float64(e.reclaim) + e.est*float64(e.liveLogical)
			admit := estGain >= archiveMinBenefit*float64(e.size)
			worth := e.actual >= archiveMinBenefit
			if admit && !worth {
				falseAdmit++
			}
			if !admit && worth {
				falseReject++
			}
			if admit && worth {
				both++
			}
			sumSize += float64(e.size)
			sumEst += estGain
			sumAct += float64(e.size - e.actualBytes)
			sumIndep += float64(e.reclaim) + e.indep*float64(e.liveLogical)
			if os.Getenv("ZEROS3_DF83_PERPACK") != "" {
				t.Logf(`{"wl":%q,"pack":%q,"size":%d,"est":%.4f,"indep":%.4f,"actual":%.4f,"sampled":%d,"sample_us":%d,"indep_us":%d}`,
					wl, e.id[:12], e.size, e.est, e.indep, e.actual, e.sampled, e.sampleNS/1000, e.indepNS/1000)
			}
		}
		var sampled, sNS int64
		for _, e := range ests {
			sampled += e.sampled
			sNS += e.sampleNS
		}
		t.Logf(`{"wl":%q,"raw_packs":%d,"raw_bytes":%.0f,"est_gain":%.4f,"indep_gain":%.4f,"actual_gain":%.4f,"admit_ok":%d,"false_admit":%d,"false_reject":%d,"sampled":%d,"sample_ms":%.1f,"carry_cpu_ms":%d,"carry_wall_ms":%d,"written":%d}`,
			wl, len(ests), sumSize, sumEst/max(1, sumSize), sumIndep/max(1, sumSize), sumAct/max(1, sumSize), both, falseAdmit, falseReject, sampled, float64(sNS)/1e6, cpu.Milliseconds(), wall.Milliseconds(), res.BytesWritten)
		mustOK(t, s.Close())
	}
}

// TestDF83Pass copies each workload store and runs default scheduled passes
// until quiet, with a CPU profile per workload (ZEROS3_DF83_PROF dir); it
// reports per-pass cost and the physical result.
func TestDF83Pass(t *testing.T) {
	wls := os.Getenv("ZEROS3_DF83_PASS")
	if wls == "" {
		t.Skip("set ZEROS3_DF83_PASS")
	}
	base := cmp72(os.Getenv("ZEROS3_DF83_DIR"), t.TempDir())
	for _, wl := range strings.Split(wls, ",") {
		src := df83Store(t, base, wl)
		dir := filepath.Join(base, "pass"+os.Getenv("ZEROS3_DF83_BLOCKLOG")+"-"+wl)
		df83Copy(t, src, dir)
		a0, _, _ := df72Phys(t, dir)
		s, err := openStoreWith(dir, true, true, true)
		mustOK(t, err)
		if p := os.Getenv("ZEROS3_DF83_PROF"); p != "" {
			f, err := os.Create(filepath.Join(p, wl+".cpu"))
			mustOK(t, err)
			pprof.StartCPUProfile(f)
		}
		var cpuSum time.Duration
		for i := range 12 {
			df72DropCaches()
			c0, t0 := df72CPU(), time.Now()
			o := defaultMaintOptions()
			o.reuse = i > 0
			if bl := os.Getenv("ZEROS3_DF83_BLOCKLOG"); bl != "" {
				fmt.Sscan(bl, &o.BlockLog)
			}
			rep, err := s.maintainOnline(context.Background(), o)
			mustOK(t, err)
			cpu := df72CPU() - c0
			cpuSum += cpu
			a, _, _ := df72Phys(t, dir)
			t.Logf(`{"wl":%q,"pass":%d,"wall_ms":%d,"cpu_ms":%d,"phys":%d,"written":%d,"retired":%d,"probe":%d,"declined":%d,"deferred":%d,"cand_bytes":%d}`,
				wl, i, time.Since(t0).Milliseconds(), cpu.Milliseconds(), a, rep.BytesWritten, rep.PacksRetired, rep.RawProbeBytes, rep.RawDeclined, rep.PacksDeferred, rep.RawCandidateBytes)
			if rep.PacksWritten == 0 && rep.PacksRetired == 0 && rep.PacksDeferred == 0 {
				break
			}
		}
		if os.Getenv("ZEROS3_DF83_PROF") != "" {
			pprof.StopCPUProfile()
		}
		mustOK(t, s.Close())
		a, _, _ := df72Phys(t, dir)
		b, _ := json.Marshal(map[string]any{"wl": wl, "phys0": a0, "phys": a, "cpu_ms": cpuSum.Milliseconds()})
		t.Log(string(b))
	}
}

var _ = syscall.Sync

// TestDF83Foreground copies workload store ZEROS3_DF83_FG and runs one pass of
// arm ZEROS3_DF83_ARM (idle, default, adaptive, w1, duty50) while a reader
// GETs random keys back to back and a writer PUTs an 8 KiB object every 2 ms,
// both marked foreground as the HTTP server marks them. Reports latency
// percentiles over the pass and the pass's cost.
func TestDF83Foreground(t *testing.T) {
	wl := os.Getenv("ZEROS3_DF83_FG")
	if wl == "" {
		t.Skip("set ZEROS3_DF83_FG")
	}
	arm := os.Getenv("ZEROS3_DF83_ARM")
	base := cmp72(os.Getenv("ZEROS3_DF83_DIR"), t.TempDir())
	src := df83Store(t, base, wl)
	dir := filepath.Join(base, "fg-"+wl)
	df83Copy(t, src, dir)
	s, err := openStoreWith(dir, true, true, true)
	mustOK(t, err)
	defer s.Close()
	o := defaultMaintOptions()
	switch arm {
	case "adaptive":
		s.backgroundYield = "adaptive"
	case "w1":
		maintWorkerCap.Store(1)
		defer maintWorkerCap.Store(0)
	case "duty50":
		o.DutyPercent = 50
	}
	ns, err := s.snapshotNamespace()
	mustOK(t, err)
	var keys []string
	for _, e := range ns {
		keys = append(keys, e.key)
	}
	slices.Sort(keys)
	for _, k := range keys {
		_, _, err := s.GetObject("b", k)
		mustOK(t, err)
	}
	body := df72Workload(t, "src", 1)[100].body
	stop := make(chan struct{})
	var getLat, putLat []time.Duration
	var measuring atomic.Bool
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
			s.fg.enter()
			_, _, err := s.GetObject("b", keys[r.IntN(len(keys))])
			s.fg.exit()
			if err != nil {
				t.Error(err)
			}
			if measuring.Load() {
				getLat = append(getLat, time.Since(t0))
			}
			time.Sleep(200 * time.Microsecond)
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
			s.fg.enter()
			_, err := s.PutObject("b", fmt.Sprintf("fg/%06d", i), body, "text/plain", nil)
			s.fg.exit()
			if err != nil {
				t.Error(err)
			}
			if measuring.Load() {
				putLat = append(putLat, time.Since(t0))
			}
		}
	}()
	time.Sleep(300 * time.Millisecond)
	measuring.Store(true)
	c0, t0 := df72CPU(), time.Now()
	var rep MaintReport
	if arm == "idle" {
		time.Sleep(1500 * time.Millisecond)
	} else {
		rep, err = s.maintainOnline(context.Background(), o)
		mustOK(t, err)
	}
	wall, cpu := time.Since(t0), df72CPU()-c0
	measuring.Store(false)
	close(stop)
	<-done
	<-done
	g, p := df72Pct(getLat), df72Pct(putLat)
	us := func(d time.Duration) float64 { return float64(d.Nanoseconds()) / 1e3 }
	a, _, _ := df72Phys(t, dir)
	t.Logf(`{"wl":%q,"arm":%q,"wall_ms":%d,"cpu_ms":%d,"gets":%d,"get_p50_us":%.1f,"get_p99_us":%.1f,"puts":%d,"put_p50_us":%.1f,"put_p99_us":%.1f,"put_p999_us":%.1f,"written":%d,"phys":%d,"yield_ms":%d,"pace_ms":%d}`,
		wl, arm, wall.Milliseconds(), cpu.Milliseconds(), len(getLat), us(g[0]), us(g[1]), len(putLat), us(p[0]), us(p[1]), us(p[2]), rep.BytesWritten, a, rep.YieldMicros/1000, rep.PaceMicros/1000)
}

// TestDF83HTTPReads serves ZEROS3_DF83_STORE through the signed S3 handler
// in process (no socket) and reports warm GET latency and CPU per request.
func TestDF83HTTPReads(t *testing.T) {
	dir := os.Getenv("ZEROS3_DF83_STORE")
	if dir == "" {
		t.Skip("set ZEROS3_DF83_STORE")
	}
	s, err := openStoreWith(dir, false, true, false)
	mustOK(t, err)
	defer s.Close()
	srv, signer := newTestServerAndSignerFor(t, s)
	ns, err := s.snapshotNamespace()
	mustOK(t, err)
	var keys []string
	for _, e := range ns {
		keys = append(keys, e.key)
	}
	slices.Sort(keys)
	get := func(k string) time.Duration {
		target := "/b/" + k
		req, rawPath, rawQuery := mustAuthTestRequest(http.MethodGet, target, nil)
		signTestRequest(t, req, signer, rawPath, rawQuery, nil, time.Now(), nil)
		w := httptest.NewRecorder()
		t0 := time.Now()
		srv.ServeHTTP(w, req)
		d := time.Since(t0)
		if w.Code != 200 {
			t.Fatalf("%s: %d", k, w.Code)
		}
		return d
	}
	for _, k := range keys {
		get(k)
	}
	trace := keys
	if z := os.Getenv("ZEROS3_DF83_ZIPF"); z != "" { // skewed trace over a shuffled key order
		var sk float64
		fmt.Sscan(z, &sk)
		r := rand.New(rand.NewPCG(83, 1))
		perm := r.Perm(len(keys))
		zf := rand.NewZipf(r, sk, 1, uint64(len(keys)-1))
		trace = make([]string, 4*len(keys))
		for i := range trace {
			trace[i] = keys[perm[zf.Uint64()]]
		}
		for _, k := range trace[:len(keys)] {
			get(k)
		}
	}
	for round := range 3 {
		var lat []time.Duration
		c0 := df72CPU()
		for _, k := range trace {
			lat = append(lat, get(k))
		}
		c := df72CPU() - c0
		p := df72Pct(lat)
		t.Logf(`{"store":%q,"round":%d,"n":%d,"cpu_us_per_get":%.1f,"p50_us":%.1f,"p99_us":%.1f}`, filepath.Base(dir), round, len(keys),
			float64(c.Microseconds())/float64(len(trace)), float64(p[0].Nanoseconds())/1e3, float64(p[1].Nanoseconds())/1e3)
	}
}

// TestDF83PresetTrials: for each workload store, take every live record of
// its fully raw packs as one batch, choose the small-record context as a
// carry would, and count per record whether the preset or the independent
// coding wins, with the bytes the independent trial saves over the preset.
func TestDF83PresetTrials(t *testing.T) {
	wls := os.Getenv("ZEROS3_DF83_TRIALS")
	if wls == "" {
		t.Skip("set ZEROS3_DF83_TRIALS")
	}
	base := cmp72(os.Getenv("ZEROS3_DF83_DIR"), t.TempDir())
	for _, wl := range strings.Split(wls, ",") {
		dir := df83Store(t, base, wl)
		s, err := openStoreWith(dir, false, true, false)
		mustOK(t, err)
		rr, err := s.reachabilityScan(false, nil)
		mustOK(t, err)
		live := rr.liveSet()
		st := s.packSnap()
		var batch []compactCandidate
		for sum, loc := range st.primaries() {
			if live.has(*sum) && !isPackDict(loc.codec) && st.packs[loc.pack].deflated == 0 {
				batch = append(batch, compactCandidate{sum: *sum, size: int64(loc.logical)})
			}
		}
		slices.SortFunc(batch, func(a, b compactCandidate) int { return strings.Compare(string(a.sum[:]), string(b.sum[:])) })
		if len(batch) > 20000 {
			batch = batch[:20000]
		}
		read := func(sum [32]byte) ([]byte, error) { return s.casRead(sum) }
		comp := newBlockCompressor(true, 0)
		t0 := time.Now()
		d := chooseSmallRecordContext(batch, read, comp)
		chooseNS := time.Since(t0)
		if d == nil {
			t.Logf(`{"wl":%q,"context":false}`, wl)
			mustOK(t, s.Close())
			continue
		}
		comp.blk, comp.preset = d, true
		var nSmall, presetWin, indepWin, neither, presetFail int
		var gap, small, out int64
		var indepNS, presetNS time.Duration
		for _, c := range batch {
			data, err := read(c.sum)
			mustOK(t, err)
			if len(data) > packPresetMaxRecord {
				continue
			}
			nSmall++
			small += int64(len(data))
			t1 := time.Now()
			ind, codec := comp.encodeIndependent(data)
			indepNS += time.Since(t1)
			il := len(ind)
			if codec == packCodecRaw {
				il = len(data)
			}
			t1 = time.Now()
			pre := comp.encodePreset(data, len(data)+1) // unconstrained by the incumbent
			presetNS += time.Since(t1)
			switch {
			case pre == nil && codec == packCodecRaw:
				neither++
				out += int64(len(data))
			case pre == nil:
				presetFail++
				out += int64(il)
			case len(pre) < il:
				presetWin++
				out += int64(len(pre))
			default:
				indepWin++
				gap += int64(len(pre) - il)
				out += int64(il)
			}
		}
		t.Logf(`{"wl":%q,"ctx_bytes":%d,"choose_ms":%.1f,"small":%d,"small_bytes":%d,"out":%d,"preset_win":%d,"indep_win":%d,"indep_gap_bytes":%d,"preset_fail":%d,"neither":%d,"indep_ms":%.1f,"preset_ms":%.1f}`,
			wl, len(d.data), float64(chooseNS.Microseconds())/1e3, nSmall, small, out, presetWin, indepWin, gap, presetFail, neither, float64(indepNS.Microseconds())/1e3, float64(presetNS.Microseconds())/1e3)
		mustOK(t, s.Close())
	}
}
