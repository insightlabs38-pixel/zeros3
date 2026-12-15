//go:build f38lab

package main

// F38 structured-representation lab (research harness; derived from F29 TestF29Lab). Copy into a disposable engine worktree at the pin as
// zeros3_f38lab_test.go and build with -tags f38lab; never committed to the engine tree.
// Derived from F25's TestF25Lab (audit/df-f7-f14, F25/code), extended with a lifecycle and a finer
// attribution of pack records (publication units, dead records) and per-stage CPU and I/O.
//
// F38_MANIFEST: fetch25.py manifest rows (key, version_index, version, sha256, size, path). Every row is PUT
// as the next version of its key in version order (unchanged bytes are skipped).
// F38_STAGES: letters executed in order:
//   o  authority optimize, policy F38_POLICY (default | deep | strong)
//   g  online maintenance passes (defaultMaintOptions: gc, repack, raw recompression) until a pass changes nothing
//   P  history prune: keep the newest F38_KEEPLAST historical versions of every key
//   D  removal: delete every F38_DELEVERY-th key (sorted) and prune its whole history
//   s  snapshot: dissect the store (F38SNAP/F38ROW/F38FILE lines) and print the live set (F38LIVE)
//   k  offline compact (zeros3 compact defaults)
//   c  cold tier + compressing rebalance
// After the stages every live version is read back exactly (SHA-256), 4 KiB range reads of current
// objects are timed (F38READ), and verify -deep must pass (F38CHECK).
// F38_SEALMIN_KIB lowers segMinSealBytes (default 8 MiB) so a quiet small active segment can seal: the steady-state
// variant of a store whose segments roll, instead of a small store whose only segment never does.

import (
	"runtime/pprof"
	"maps"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"math/rand"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

func f38CPU() time.Duration {
	var ru syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &ru)
	return time.Duration(ru.Utime.Nano() + ru.Stime.Nano())
}

// f38IO returns rchar, wchar, read_bytes, write_bytes of this process.
func f38IO() [4]int64 {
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

func f38Policy(name string) OptimizePolicy {
	p := defaultServeOptimizePolicy()
	archive := func() {
		p.Profile = "archive"
		p.Order = "oldest"
		p.MaxDepth, p.MaxBases, p.Candidates, p.MinSaving = 4, 4, 8, 0.02
	}
	strong := func() { p.Canonical, p.Executables, p.Splice, p.HardCodecs = true, true, true, true }
	switch name {
	case "", "default":
	case "codec": // default plus exact gzip/zstd representation groups (pre-B8 codec replay)
		p.CodecReplay = true
	case "archive":
		archive()
	case "strong": // archive plus every structured opt-in: B8 canonical, B9 executables, B10 splice, hard codecs
		archive()
		strong()
	case "strongmixed": // the default mixed profile with every structured opt-in
		strong()
	case "repo": // F38 counterfactual: default with delta options withheld (what the structured reps cost when used)
		p.AllowDelta = false
	case "deltao": // F38 counterfactual: default with structured reps withheld
		p.AllowRep = false
	case "noread": // F38 counterfactual: default with the archive profile (read weights 0), default order/depth
		p.Profile = "archive"
	case "strongcodec":
		archive()
		strong()
		p.CodecReplay = true
	default:
		panic("policy " + name)
	}
	if os.Getenv("F38_ORACLE") == "1" {
		p.Oracle = true
	}
	return p
}

type f38Row struct {
	key, path string
	vi        int
}

type f38Stage struct {
	name string
	c0   time.Duration
	w0   time.Time
	io0  [4]int64
}

func f38Begin(name string) f38Stage { return f38Stage{name, f38CPU(), time.Now(), f38IO()} }

func (st f38Stage) end(extra string) {
	io := f38IO()
	fmt.Printf("F38STAGE\t%s\tcpu=%.3f\twall=%.3f\trchar=%d\twchar=%d\twrite_bytes=%d%s\n", st.name, (f38CPU() - st.c0).Seconds(),
		time.Since(st.w0).Seconds(), io[0]-st.io0[0], io[1]-st.io0[1], io[3]-st.io0[3], extra)
}

func TestF38Lab(t *testing.T) {
	mf := os.Getenv("F38_MANIFEST")
	if mf == "" {
		t.Skip("set F38_MANIFEST")
	}
	raw, err := os.ReadFile(mf)
	mustOK(t, err)
	var rows []f38Row
	for _, l := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
		f := strings.Split(l, "\t")
		vi, _ := strconv.Atoi(f[1])
		rows = append(rows, f38Row{f[0], f[5], vi})
	}
	slices.SortStableFunc(rows, func(a, b f38Row) int { return a.vi - b.vi })
	if v, err := strconv.Atoi(os.Getenv("F38_SEALMIN_KIB")); err == nil && v > 0 {
		segMinSealBytes = int64(v) << 10 // research: let a quiet small segment seal (steady-state variant)
	}
	dir := t.TempDir()
	if d := os.Getenv("F38_KEEP"); d != "" {
		dir = d
	}
	s, err := openStoreWith(dir, true, true, true)
	mustOK(t, err)
	mustOK(t, s.CreateBucket("b"))
	hist := map[string][][]byte{} // key -> live versions, oldest first; the last is current
	var logical int64
	st := f38Begin("put")
	for _, r := range rows {
		b, err := os.ReadFile(r.path)
		mustOK(t, err)
		if h := hist[r.key]; len(h) > 0 && bytes.Equal(h[len(h)-1], b) {
			continue
		}
		hist[r.key] = append(hist[r.key], b)
		logical += int64(len(b))
		_, err = s.PutObject("b", r.key, b, "application/octet-stream", nil)
		mustOK(t, err)
	}
	nver := 0
	for _, h := range hist {
		nver += len(h)
	}
	st.end(fmt.Sprintf("\tkeys=%d\tversions=%d\tlogical=%d", len(hist), nver, logical))
	keepLast := 1
	if v := os.Getenv("F38_KEEPLAST"); v != "" {
		keepLast, _ = strconv.Atoi(v)
	}
	delEvery := 3
	if v := os.Getenv("F38_DELEVERY"); v != "" {
		delEvery, _ = strconv.Atoi(v)
	}
	snap := 0
	for _, stage := range os.Getenv("F38_STAGES") {
		switch stage {
		case 'o':
			pol := f38Policy(os.Getenv("F38_POLICY"))
			if pp := os.Getenv("F38_PPROF"); pp != "" {
				pf, err := os.Create(pp)
				mustOK(t, err)
				mustOK(t, pprof.StartCPUProfile(pf))
				defer func() { pprof.StopCPUProfile(); pf.Close() }()
			}
			st := f38Begin("optimize")
			rep, err := s.AuthorityOptimize(t.Context(), pol)
			mustOK(t, err)
			if os.Getenv("F38_PPROF") != "" {
				pprof.StopCPUProfile()
			}
			f38Out(t, s)
			st.end(fmt.Sprintf("\tapplied=%d\tfailed=%d\twritten=%d\tnodes=%d\toptions=%d\tpolicy=%s", rep.Applied, rep.Failed, rep.Written, rep.Nodes, rep.Options, os.Getenv("F38_POLICY")))
			j, _ := json.Marshal(struct {
				Discovery        *DiscoveryStats
				CDCOnly, Planned OptimizeState
				Oracle           *OptimizeState
				OracleParts      int
				Ablations        []OptimizeState
			}{rep.Discovery, rep.CDCOnly, rep.Planned, rep.Oracle, rep.OracleParts, rep.Ablations})
			fmt.Printf("F38OPTREP\t%s\n", j)
			j2, _ := json.Marshal(struct {
				Canon                                             *CanonStats
				Splice                                            *SpliceStats
				Encodes, Components, Bridges, Retired             int
				EncodeSeconds, CandidateSeconds, SearchSeconds    float64
				ApplySeconds, Seconds                             float64
				HeapMiB                                           int
				WorkBytes                                         int64
			}{rep.Canon, rep.Splice, rep.Encodes, rep.Components, rep.Bridges, rep.Retired, rep.EncodeSeconds, rep.CandidateSeconds, rep.SearchSeconds, rep.ApplySeconds, rep.Seconds, rep.HeapMiB, rep.WorkBytes})
			fmt.Printf("F38OPTSTAT\t%s\n", j2)
			j3, _ := json.Marshal(struct {
				Changes  []OptimizeChange
				Frontier []OptimizeState
				Model    rgModel
				Weights  [4]float64
			}{rep.Changes, rep.Frontier, rep.Model, [4]float64{rep.ReadWeight, rep.ReadBudget, rep.WholeWeight, rep.WholeBudget}})
			fmt.Printf("F38OPTCHG\t%s\n", j3)
		case 'g':
			st := f38Begin("maint")
			// passes until one changes nothing (an open segment needs one pass to rotate before it can be
			// collected or recompressed), at most 8
			passes, idle := 0, 0
			for i := 0; i < 8 && idle < 2; i++ {
				rep, err := s.maintainOnline(t.Context(), f38MaintOptions())
				mustOK(t, err)
				passes++
				j, _ := json.Marshal(rep)
				fmt.Printf("F38MAINT\t%d\t%s\n", i, j)
				var m map[string]any
				_ = json.Unmarshal(j, &m)
				busy := false
				for _, k := range []string{"packs_written", "bytes_reclaimed", "rotated_bytes", "chunks_deleted", "manifests_deleted",
					"authority_bodies_deleted", "representation_roots_deleted", "packs_retired", "records_copied"} {
					if v, ok := m[k].(float64); ok && v != 0 {
						busy = true
					}
				}
				if busy {
					idle = 0
				} else {
					idle++
				}
			}
			st.end(fmt.Sprintf("\tpasses=%d", passes))
		case 'P':
			st := f38Begin("prune")
			k := keepLast
			res, err := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: &k})
			mustOK(t, err)
			mustOK(t, s.ApplyHistoryPrune(&res))
			for key, h := range hist {
				if len(h) > keepLast+1 {
					hist[key] = h[len(h)-keepLast-1:]
				}
			}
			st.end(fmt.Sprintf("\tpruned=%d\tkeep_last=%d", res.VersionsPruned, keepLast))
		case 'D':
			st := f38Begin("delete")
			keys := slices.Sorted(func(yield func(string) bool) {
				for k := range hist {
					if !yield(k) {
						return
					}
				}
			})
			n := 0
			for i, key := range keys {
				if i%delEvery != delEvery-1 {
					continue
				}
				mustOK(t, s.DeleteObject("b", key))
				zero := 0
				res, err := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", Key: key, KeepLast: &zero})
				mustOK(t, err)
				mustOK(t, s.ApplyHistoryPrune(&res))
				delete(hist, key)
				n++
			}
			st.end(fmt.Sprintf("\tdeleted_keys=%d\tevery=%d", n, delEvery))
		case 's':
			snap++
			f38Dissect(t, s, dir, hist, fmt.Sprintf("s%d", snap))
		case 'k': // offline compact (zeros3 compact defaults): packs loose chunks and authority components
			mustOK(t, s.Close())
			st := f38Begin("compact")
			cr, err := compactStore(dir, defaultCompactOptions())
			mustOK(t, err)
			j, _ := json.Marshal(cr)
			st.end("\t" + string(j))
			s, err = openStoreWith(dir, true, true, true)
			mustOK(t, err)
		case 'c':
			mustOK(t, s.Close())
			_, err := tierInit(dir, tierCold)
			mustOK(t, err)
			for _, sc := range []string{"current", "history"} {
				_, err := tierPolicySet(dir, tierPolicyRule{Scope: sc, Tier: "cold"})
				mustOK(t, err)
			}
			st := f38Begin("cold")
			_, err = tierRebalance(dir, rebalanceOptions{Apply: true, TargetBytes: defaultPackTargetBytes, Compress: true})
			mustOK(t, err)
			st.end("")
			s, err = openStoreWith(dir, true, true, true)
			mustOK(t, err)
		}
	}
	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)
	mustOK(t, s.Close())
	s, err = openStoreWith(dir, true, true, true)
	mustOK(t, err)
	// exact reads: current and every live historical version
	nread := 0
	for key, vs := range hist {
		_, got, err := s.GetObject("b", key)
		mustOK(t, err)
		if sha256.Sum256(got) != sha256.Sum256(vs[len(vs)-1]) {
			t.Fatalf("%s: current differs", key)
		}
		nread++
		old, _, err := s.ListVersions("b", key)
		mustOK(t, err)
		if len(old) != len(vs)-1 {
			t.Fatalf("%s: %d historical versions, want %d", key, len(old), len(vs)-1)
		}
		for i, v := range old {
			man, err := s.readVerifiedManifest(v.manifestUUID, v.manifestSHA256)
			mustOK(t, err)
			b, err := s.readManifestRange(man, byteRange{0, man.TotalLength - 1})
			mustOK(t, err)
			if sha256.Sum256(b) != sha256.Sum256(vs[i]) {
				t.Fatalf("%s: historical version %d differs", key, i)
			}
			nread++
		}
	}
	mustOK(t, s.Close())
	f38Reads(t, dir, hist)
	s, err = OpenStore(dir)
	mustOK(t, err)
	v, err := s.Verify(true)
	mustOK(t, err)
	if !v.OK() {
		t.Fatalf("verify -deep: %+v", v.Issues)
	}
	mustOK(t, s.Close())
	fmt.Printf("F38CHECK\treads=%d\texact=%d\tverify_deep=ok\theap_sys=%d\n", nread, nread, ms.HeapSys)
}

// f38Reads times 4 KiB range reads and whole reads of every live version (current and historical), on a freshly
// opened store (first touch: process caches empty, page cache warm) and then repeated (warm). Fixed seed.
func f38Reads(t *testing.T, dir string, hist map[string][][]byte) {
	s, err := openStoreWith(dir, true, true, true)
	mustOK(t, err)
	defer s.Close()
	type tgt struct {
		key string
		vi  int
	}
	var tg []tgt
	for _, k := range slices.Sorted(maps.Keys(hist)) {
		for i := range hist[k] {
			tg = append(tg, tgt{k, i})
		}
	}
	if len(tg) == 0 {
		return
	}
	man := func(x tgt) manifestV1 {
		vs := hist[x.key]
		if x.vi == len(vs)-1 {
			_, m, err := s.HeadObject("b", x.key)
			mustOK(t, err)
			return m
		}
		old, _, err := s.ListVersions("b", x.key)
		mustOK(t, err)
		m, err := s.readVerifiedManifest(old[x.vi].manifestUUID, old[x.vi].manifestSHA256)
		mustOK(t, err)
		return m
	}
	r := rand.New(rand.NewSource(3232))
	n := 64 * len(tg)
	if v, err := strconv.Atoi(os.Getenv("F38_NREADS")); err == nil && v > 0 {
		n = v
	}
	type rd struct {
		x        tgt
		off, end int64
	}
	reqs := make([]rd, n)
	for i := range reqs {
		x := tg[r.Intn(len(tg))]
		b := hist[x.key][x.vi]
		off := int64(0)
		if len(b) > 4096 {
			off = r.Int63n(int64(len(b) - 4096))
		}
		reqs[i] = rd{x, off, min(off+4095, int64(len(b))-1)}
	}
	mans := map[tgt]manifestV1{}
	for _, x := range tg {
		mans[x] = man(x)
	}
	var obsMu sync.Mutex
	var obsRS repReadStats
	var obsCT repCodecTrace
	repSourceObserver = func(st repReadStats, cw repCodecTrace) {
		obsMu.Lock()
		obsRS.Chunks += st.Chunks
		obsRS.StoredBytes += st.StoredBytes
		obsRS.LogicalBytes += st.LogicalBytes
		obsCT.add(cw)
		obsMu.Unlock()
	}
	defer func() { repSourceObserver = nil }()
	obsPrint := func(name string, k int) {
		obsMu.Lock()
		fmt.Printf("F38AMP\t%s\tn=%d\tchunks=%d\tstored=%d\tlogical=%d\trestarts=%d\tunits=%d\tunit_bytes=%d\tplain=%d\tout=%d\n", name, k,
			obsRS.Chunks, obsRS.StoredBytes, obsRS.LogicalBytes, obsCT.Restarts, obsCT.Units, obsCT.UnitBytes, obsCT.PlainBytes, obsCT.OutBytes)
		obsRS, obsCT = repReadStats{}, repCodecTrace{}
		obsMu.Unlock()
	}
	pass := func(name string, reqs []rd) {
		obsPrint("pre_"+name, 0)
		n := len(reqs)
		defer func() { obsPrint(name, n) }()
		lat := make([]float64, 0, n)
		c0 := f38CPU()
		for _, q := range reqs {
			t0 := time.Now()
			b, err := s.readManifestRange(mans[q.x], byteRange{q.off, q.end})
			mustOK(t, err)
			lat = append(lat, float64(time.Since(t0).Microseconds()))
			if !bytes.Equal(b, hist[q.x.key][q.x.vi][q.off:q.end+1]) {
				t.Fatalf("%s v%d: range differs", q.x.key, q.x.vi)
			}
		}
		cpu := float64((f38CPU() - c0).Microseconds()) / float64(len(lat))
		slices.Sort(lat)
		qf := func(p float64) float64 { return lat[min(len(lat)-1, int(p*float64(len(lat))))] }
		fmt.Printf("F38READ\t%s\tn=%d\tp50_us=%.0f\tp90_us=%.0f\tp99_us=%.0f\tmax_us=%.0f\tcpu_us_per=%.1f\n", name, len(lat), qf(0.5), qf(0.9), qf(0.99), lat[len(lat)-1], cpu)
	}
	pass("range4k_first", reqs)
	if pp := os.Getenv("F38_READPROF"); pp != "" {
		pf, err := os.Create(pp)
		mustOK(t, err)
		mustOK(t, pprof.StartCPUProfile(pf))
		pass("range4k_warm", reqs)
		pprof.StopCPUProfile()
		pf.Close()
	} else {
		pass("range4k_warm", reqs)
	}
	// F38 structure classes (new requests, warm process): metadata ranges (first and last 4 KiB of each live
	// version: SQLite header page, SST footer/index, Parquet footer), 4 KiB ranges straddling a 4 KiB boundary
	// (cross-page/cross-block), and 64 KiB ranges. Same seed discipline: generated after the 4 KiB requests.
	var meta, cross, big []rd
	for _, x := range tg {
		L := int64(len(hist[x.key][x.vi]))
		meta = append(meta, rd{x, 0, min(4095, L-1)}, rd{x, max(0, L-4096), L - 1})
	}
	for i := 0; i < n; i++ {
		x := tg[r.Intn(len(tg))]
		L := int64(len(hist[x.key][x.vi]))
		if L > 8192 {
			b := (1 + r.Int63n(L/4096-1)) * 4096
			cross = append(cross, rd{x, b - 2048, min(b+2047, L-1)})
		}
		if L > 65536 {
			o := r.Int63n(L - 65536)
			big = append(big, rd{x, o, o + 65535})
		}
	}
	if len(meta) > 0 {
		pass("meta4k", meta)
	}
	if len(cross) > 0 {
		pass("cross4k", cross)
	}
	if len(big) > 0 {
		pass("range64k", big)
	}
	// whole reads, once per live version, after the range passes
	var wl []float64
	c0 := f38CPU()
	var bytesRead int64
	for _, x := range tg {
		t0 := time.Now()
		m := mans[x]
		b, err := s.readManifestRange(m, byteRange{0, m.TotalLength - 1})
		mustOK(t, err)
		wl = append(wl, float64(time.Since(t0).Microseconds()))
		bytesRead += int64(len(b))
		if sha256.Sum256(b) != sha256.Sum256(hist[x.key][x.vi]) {
			t.Fatalf("%s v%d: whole differs", x.key, x.vi)
		}
	}
	slices.Sort(wl)
	fmt.Printf("F38READ\twhole\tn=%d\tp50_us=%.0f\tmax_us=%.0f\tcpu_s=%.3f\tMBps=%.1f\n", len(wl), wl[len(wl)/2], wl[len(wl)-1], (f38CPU() - c0).Seconds(), float64(bytesRead)/1e6/(func() float64 { t := 0.0; for _, v := range wl { t += v }; return t / 1e6 }()))
}

type f38Rec struct {
	stored, logical int64
	codec           byte
	hdr             int64
	magic           string
}

func f38Dissect(t *testing.T, s *Store, dir string, hist map[string][][]byte, phase string) {
	recs := map[[32]byte]f38Rec{}
	var packFile, packRec, packAlloc int64
	other := map[string][2]int64{}
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		var sst syscall.Stat_t
		mustOK(t, syscall.Stat(p, &sst))
		rel, _ := filepath.Rel(dir, p)
		if strings.HasSuffix(p, ".pack") {
			f, err := os.Open(p)
			mustOK(t, err)
			es, _, err := readPackLayout(f, sst.Size)
			if err != nil {
				f.Close()
				other["badpack"] = [2]int64{other["badpack"][0] + sst.Size, other["badpack"][1] + sst.Blocks*512}
				return nil
			}
			packFile += sst.Size
			packAlloc += sst.Blocks * 512
			for _, e := range es {
				h := e.recHdr() + packIndexEntrySize
				m := ""
				if e.codec == packCodecRaw && e.stored >= 4 {
					var b [4]byte
					if _, err := f.ReadAt(b[:], int64(e.off)); err == nil {
						m = string(b[:])
					}
				}
				if old, ok := recs[e.sha]; ok { // the same digest in two packs: count both copies
					old.stored += int64(e.stored)
					old.hdr += h
					recs[e.sha] = old
				} else {
					recs[e.sha] = f38Rec{int64(e.stored), int64(e.logical), e.codec, h, m}
				}
				packRec += int64(e.stored) + h
			}
			f.Close()
			return nil
		}
		parts := strings.Split(rel, string(filepath.Separator))
		top := parts[0]
		if len(parts) > 1 && (top == "journal" || top == "segments" || top == "authority") {
			top = top + "/" + strings.SplitN(parts[1], ".", 2)[0]
		}
		if strings.HasPrefix(top, "cas") && len(parts) == 1 {
			top = "cas"
		}
		o := other[top]
		other[top] = [2]int64{o[0] + sst.Size, o[1] + sst.Blocks*512}
		return nil
	})
	mustOK(t, err)
	role := map[[32]byte]string{}
	files, err := s.authFiles()
	mustOK(t, err)
	forms := map[string]int{}
	for _, f := range files {
		r, err := s.authLoad(f)
		mustOK(t, err)
		if r == nil {
			continue
		}
		fn := [...]string{"", "pin", "rep", "delta"}[r.Form]
		forms[fn]++
		if r.Form == authFormRep && r.Root != nil {
			src := s.newRepSource(r.Root.Descs, nil)
			if obj, err := (&repEnv{Src: src, Limits: repProdLimits}).loadRep(r.Root.Rep); err == nil {
				forms[fmt.Sprintf("rep%d", obj.Kind)]++
			}
			src.close()
		}
		cs, err := s.authRecordChunks(r)
		mustOK(t, err)
		for _, c := range cs {
			sum, _ := decodeHexSHA256(c.SHA256)
			if _, ok := role[sum]; !ok {
				role[sum] = fn
			}
		}
	}
	nchunkRefs, nman := 0, 0
	keys := slices.Sorted(func(yield func(string) bool) {
		for k := range hist {
			if !yield(k) {
				return
			}
		}
	})
	for _, key := range keys {
		var mans []manifestV1
		oe, cur, err := s.HeadObject("b", key)
		if err == nil {
			mans = append(mans, cur)
			role[oe.manifestSHA256] = "manifest"
			fmt.Printf("F38LIVE\t%s\t%s\t%s\n", phase, key, hex.EncodeToString(f38Sum(hist[key][len(hist[key])-1])))
		}
		old, _, err := s.ListVersions("b", key)
		mustOK(t, err)
		for i, v := range old {
			role[v.manifestSHA256] = "manifest"
			man, err := s.readVerifiedManifest(v.manifestUUID, v.manifestSHA256)
			mustOK(t, err)
			mans = append(mans, man)
			if i < len(hist[key])-1 {
				fmt.Printf("F38LIVE\t%s\t%s\t%s\n", phase, key, hex.EncodeToString(f38Sum(hist[key][i])))
			}
		}
		for _, m := range mans {
			nman++
			nchunkRefs += len(m.Chunks)
			for _, c := range m.Chunks {
				sum, _ := decodeHexSHA256(c.SHA256)
				if _, ok := role[sum]; !ok {
					role[sum] = "cdc"
				}
			}
		}
	}
	type acc struct{ n, stored, logical, phys int64 }
	by := map[string]*acc{}
	codecs := map[string]*acc{}
	for sum, r := range recs {
		k := role[sum]
		if k == "" {
			switch {
			case r.magic == txnMagic:
				k = "unit"
			default:
				k = "other"
			}
		}
		a := by[k]
		if a == nil {
			a = &acc{}
			by[k] = a
		}
		a.n++
		a.stored += r.stored
		a.logical += r.logical
		a.phys += r.stored + r.hdr
		ck := fmt.Sprintf("%s\tcodec=%d", k, r.codec)
		c := codecs[ck]
		if c == nil {
			c = &acc{}
			codecs[ck] = c
		}
		c.n++
		c.stored += r.stored
		c.logical += r.logical
	}
	for _, k := range slices.Sorted(maps.Keys(codecs)) {
		c := codecs[k]
		fmt.Printf("F38CODEC\t%s\trole=%s\tn=%d\tstored=%d\tlogical=%d\n", phase, k, c.n, c.stored, c.logical)
	}
	for _, k := range slices.Sorted(func(yield func(string) bool) {
		for k := range by {
			if !yield(k) {
				return
			}
		}
	}) {
		a := by[k]
		fmt.Printf("F38ROW\t%s\trole=%s\tn=%d\tstored=%d\tlogical=%d\tphys=%d\n", phase, k, a.n, a.stored, a.logical, a.phys)
	}
	fmt.Printf("F38ROW\t%s\trole=packframe\tfile=%d\trecords=%d\tframe=%d\talloc=%d\n", phase, packFile, packRec, packFile-packRec, packAlloc)
	var oF, oA int64
	for _, k := range slices.Sorted(func(yield func(string) bool) {
		for k := range other {
			if !yield(k) {
				return
			}
		}
	}) {
		fmt.Printf("F38FILE\t%s\t%s\tsize=%d\talloc=%d\n", phase, k, other[k][0], other[k][1])
		oF += other[k][0]
		oA += other[k][1]
	}
	planF, planA := other["plan-cache"][0], other["plan-cache"][1]
	fmt.Printf("F38SNAP\t%s\tfile=%d\talloc=%d\tphys_noplan=%d\tplan_alloc=%d\tplan_file=%d\tmanifests=%d\tchunk_refs=%d\tforms=%v\n", phase, packFile+oF, packAlloc+oA, packAlloc+oA-planA, planA, planF, nman, nchunkRefs, forms)
}

func f38Sum(b []byte) []byte { h := sha256.Sum256(b); return h[:] }

// f38Out prints a digest of every authority record's canonical bytes, sorted: two runs whose optimize chose the
// same forms, bases, depths and pieces print the same digest (the exactness check for compute-only patches).
func f38Out(t *testing.T, s *Store) {
	files, err := s.authFiles()
	mustOK(t, err)
	var all [][]byte
	forms := [4]int{}
	for _, f := range files {
		r, err := s.authLoad(f)
		mustOK(t, err)
		if r == nil {
			continue
		}
		b, err := r.marshal()
		mustOK(t, err)
		all = append(all, b)
		forms[r.Form]++
	}
	slices.SortFunc(all, bytes.Compare)
	h := sha256.New()
	for _, b := range all {
		h.Write(b)
	}
	fmt.Printf("F38OUT\trecords=%d\tpin=%d\trep=%d\tdelta=%d\tdigest=%x\n", len(all), forms[1], forms[2], forms[3], h.Sum(nil)[:12])
}

// f38MaintOptions is the default online maintenance with F38_MAXLIVE (0..100) replacing the repack live-share
// threshold when set: the public MaxLivePercent option, not a code change.
func f38MaintOptions() MaintOptions {
	o := defaultMaintOptions()
	if v := os.Getenv("F38_MAXLIVE"); v != "" {
		n, err := strconv.Atoi(v)
		if err == nil && n >= 0 && n <= 100 {
			o.MaxLivePercent = n
		}
	}
	return o
}

