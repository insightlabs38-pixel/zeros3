//go:build f39lab

package main

// F39 compositional-reconstruction lab (research harness, derived from F38's TestF38Lab and F34's read harness).
// Copy into a disposable engine worktree at the pin as zeros3_f39lab_test.go, build with -tags f39lab; never
// committed to the engine tree. Uses the lab-only f39Hook counters when the worktree carries the F39
// instrumentation patch (f39-instrumentation.patch); without it the counters print empty.
//
// TestF39Build: F39_MANIFEST rows (key, version_index, version, sha256, size, path) are PUT in version order into
// F39_KEEP, optimized with F39_POLICY (default | strong | force | archive), dissected (F39GRAPH/F39KIND lines),
// read back whole exactly, and verify -deep must pass.
// TestF39Read: opens F39_KEEP (a fresh copy per run), reads the classes in F39_CLASSES (default all) with the
// original files as oracle. Fixed seed F39_SEED. Every class runs on a freshly opened store (cold process caches)
// and again on the same store (warm).

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"math/rand"
	"os"
	"runtime"
	"runtime/pprof"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

func f39CPU() time.Duration {
	var ru syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &ru)
	return time.Duration(ru.Utime.Nano() + ru.Stime.Nano())
}

func f39Policy(name string) OptimizePolicy {
	p := defaultServeOptimizePolicy()
	archive := func() {
		p.Profile = "archive"
		p.Order = "oldest"
		p.MaxDepth, p.MaxBases, p.Candidates, p.MinSaving = 4, 4, 8, 0.02
	}
	strong := func() { p.Canonical, p.Executables, p.Splice, p.HardCodecs = true, true, true, true }
	switch name {
	case "", "default":
	case "archive":
		archive()
	case "strong":
		archive()
		strong()
	case "strongmixed":
		strong()
	case "force": // strong plus nested containers decoded even when shared byte for byte (B10 spliceAll ablation)
		archive()
		strong()
		p.spliceAll = true
	default:
		panic("policy " + name)
	}
	return p
}

type f39Row struct {
	key, path string
	vi        int
}

// f39Load reads the manifest and returns the live history: key -> versions (oldest first), unchanged
// consecutive versions skipped exactly as the build skipped them.
func f39Load(t *testing.T) (map[string][][]byte, []f39Row) {
	raw, err := os.ReadFile(os.Getenv("F39_MANIFEST"))
	mustOK(t, err)
	var rows []f39Row
	for _, l := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
		f := strings.Split(l, "\t")
		vi, _ := strconv.Atoi(f[1])
		rows = append(rows, f39Row{f[0], f[5], vi})
	}
	slices.SortStableFunc(rows, func(a, b f39Row) int { return a.vi - b.vi })
	hist := map[string][][]byte{}
	var keep []f39Row
	for _, r := range rows {
		b, err := os.ReadFile(r.path)
		mustOK(t, err)
		if h := hist[r.key]; len(h) > 0 && bytes.Equal(h[len(h)-1], b) {
			continue
		}
		hist[r.key] = append(hist[r.key], b)
		keep = append(keep, r)
	}
	return hist, keep
}

// f39 counters (lab instrumentation hook).
var f39Ctr sync.Map // name -> *atomic.Int64

func f39Install() {
	f39Hook = func(name string, n int64) {
		v, ok := f39Ctr.Load(name + "#n")
		if !ok {
			v, _ = f39Ctr.LoadOrStore(name+"#n", new(atomic.Int64))
		}
		v.(*atomic.Int64).Add(1)
		w, ok := f39Ctr.Load(name + "#b")
		if !ok {
			w, _ = f39Ctr.LoadOrStore(name+"#b", new(atomic.Int64))
		}
		w.(*atomic.Int64).Add(n)
	}
}

func f39Drain() string {
	m := map[string]int64{}
	f39Ctr.Range(func(k, v any) bool {
		if x := v.(*atomic.Int64).Swap(0); x != 0 {
			m[k.(string)] = x
		}
		return true
	})
	var sb strings.Builder
	for _, k := range slices.Sorted(maps.Keys(m)) {
		fmt.Fprintf(&sb, " %s=%d", k, m[k])
	}
	return strings.TrimSpace(sb.String())
}

func TestF39Build(t *testing.T) {
	if os.Getenv("F39_MANIFEST") == "" || os.Getenv("F39_KEEP") == "" {
		t.Skip("set F39_MANIFEST and F39_KEEP")
	}
	f39Install()
	defer func() { f39Hook = nil }()
	hist, rows := f39Load(t)
	dir := os.Getenv("F39_KEEP")
	s, err := openStoreWith(dir, true, true, true)
	mustOK(t, err)
	mustOK(t, s.CreateBucket("b"))
	var logical int64
	c0, w0 := f39CPU(), time.Now()
	idx := map[string]int{}
	for _, r := range rows {
		b := hist[r.key][idx[r.key]]
		idx[r.key]++
		logical += int64(len(b))
		_, err = s.PutObject("b", r.key, b, "application/octet-stream", nil)
		mustOK(t, err)
	}
	fmt.Printf("F39STAGE\tput\tcpu=%.3f\twall=%.3f\tversions=%d\tlogical=%d\n", (f39CPU() - c0).Seconds(), time.Since(w0).Seconds(), len(rows), logical)
	pol := f39Policy(os.Getenv("F39_POLICY"))
	if pp := os.Getenv("F39_PPROF"); pp != "" {
		pf, err := os.Create(pp)
		mustOK(t, err)
		mustOK(t, pprof.StartCPUProfile(pf))
	}
	c0, w0 = f39CPU(), time.Now()
	rep, err := s.AuthorityOptimize(t.Context(), pol)
	mustOK(t, err)
	if os.Getenv("F39_PPROF") != "" {
		pprof.StopCPUProfile()
	}
	fmt.Printf("F39STAGE\toptimize\tcpu=%.3f\twall=%.3f\tapplied=%d\tfailed=%d\twritten=%d\tpolicy=%s\tctr=%s\n", (f39CPU() - c0).Seconds(), time.Since(w0).Seconds(), rep.Applied, rep.Failed, rep.Written, os.Getenv("F39_POLICY"), f39Drain())
	j, _ := json.Marshal(struct {
		Canon    *CanonStats
		Splice   *SpliceStats
		Planned  OptimizeState
		HeapMiB  int
		WorkByte int64
	}{rep.Canon, rep.Splice, rep.Planned, rep.HeapMiB, rep.WorkBytes})
	fmt.Printf("F39OPT\t%s\n", j)
	// online maintenance until a pass changes nothing (at most 8), then offline compact: physical bytes as a
	// steady store holds them
	if os.Getenv("F39_NOCOMPACT") == "" {
		c0, w0 = f39CPU(), time.Now()
		idle := 0
		for i := 0; i < 8 && idle < 2; i++ {
			mr, err := s.maintainOnline(t.Context(), defaultMaintOptions())
			mustOK(t, err)
			jm, _ := json.Marshal(mr)
			var mm map[string]any
			_ = json.Unmarshal(jm, &mm)
			busy := false
			for _, k := range []string{"packs_written", "bytes_reclaimed", "rotated_bytes", "chunks_deleted", "manifests_deleted",
				"authority_bodies_deleted", "representation_roots_deleted", "packs_retired", "records_copied"} {
				if v, ok := mm[k].(float64); ok && v != 0 {
					busy = true
				}
			}
			if busy {
				idle = 0
			} else {
				idle++
			}
		}
		mustOK(t, s.Close())
		_, err = compactStore(dir, defaultCompactOptions())
		mustOK(t, err)
		s, err = openStoreWith(dir, true, true, true)
		mustOK(t, err)
		fmt.Printf("F39STAGE\tmaint+compact\tcpu=%.3f\twall=%.3f\tdisk=%d\tplan=%d\n", (f39CPU() - c0).Seconds(), time.Since(w0).Seconds(), f39Du(dir), f39Du(dir+"/plan-cache"))
	}
	f39Dissect(t, s, hist)
	// exact whole readback of every live version
	n := 0
	for _, k := range slices.Sorted(maps.Keys(hist)) {
		for vi, want := range hist[k] {
			m := f39Man(t, s, k, vi, len(hist[k]))
			b, err := s.readManifestRange(m, byteRange{0, m.TotalLength - 1})
			mustOK(t, err)
			if !bytes.Equal(b, want) {
				t.Fatalf("%s v%d: whole readback differs", k, vi)
			}
			n++
		}
	}
	mustOK(t, s.Close())
	s, err = OpenStore(dir)
	mustOK(t, err)
	v, err := s.Verify(true)
	mustOK(t, err)
	if !v.OK() {
		t.Fatalf("verify -deep: %+v", v.Issues)
	}
	mustOK(t, s.Close())
	du := int64(0)
	if out, err := os.ReadFile("/proc/self/io"); err == nil {
		_ = out
	}
	fmt.Printf("F39CHECK\treads=%d\texact=%d\tverify_deep=ok\tdisk=%d\n", n, n, f39Du(dir)+du)
}

func f39Du(dir string) int64 {
	var tot int64
	var walk func(string)
	walk = func(p string) {
		es, err := os.ReadDir(p)
		if err != nil {
			return
		}
		for _, e := range es {
			q := p + "/" + e.Name()
			if e.IsDir() {
				walk(q)
				continue
			}
			var st syscall.Stat_t
			if syscall.Stat(q, &st) == nil {
				tot += st.Blocks * 512
			}
		}
	}
	walk(dir)
	return tot
}

func f39Man(t *testing.T, s *Store, key string, vi, nv int) manifestV1 {
	if vi == nv-1 {
		_, m, err := s.HeadObject("b", key)
		mustOK(t, err)
		return m
	}
	old, _, err := s.ListVersions("b", key)
	mustOK(t, err)
	m, err := s.readVerifiedManifest(old[vi].manifestUUID, old[vi].manifestSHA256)
	mustOK(t, err)
	return m
}

// f39Walk describes the reconstruction graph of one authority record: record forms and bases, representation
// kinds, derived children, splice segments and bodies, recursively; it accumulates the record closure.
type f39Walk struct {
	s       *Store
	recs    map[[32]byte]int64 // record closure: sha -> size
	kinds   map[string]int
	maxD    int
	segs    [4]int
	segOut  [4]int64
	repKids map[repKind]int
}

func (w *f39Walk) rec(sha [32]byte, depth int) string {
	if depth > w.maxD {
		w.maxD = depth
	}
	if depth > 12 {
		return "…"
	}
	r, err := w.s.authLoad(sha)
	if err != nil || r == nil {
		return "cdc"
	}
	first := false
	if _, ok := w.recs[sha]; !ok {
		w.recs[sha] = r.Size
		first = true
	}
	switch r.Form {
	case authFormPin:
		w.kinds["pin"]++
		return "pin"
	case authFormDelta:
		w.kinds["delta"]++
		var sb strings.Builder
		fmt.Fprintf(&sb, "delta(%d:", len(r.Bases))
		for i, b := range r.Bases {
			if i > 0 {
				sb.WriteString(",")
			}
			sb.WriteString(w.rec(b.SHA, depth+1))
		}
		sb.WriteString(")")
		return sb.String()
	case authFormRep:
		src := w.s.newRepSource(r.Root.Descs, nil)
		defer src.close()
		env := &repEnv{Src: src, Limits: repProdLimits}
		obj, err := env.loadRep(r.Root.Rep)
		if err != nil {
			return "rep?"
		}
		return w.rep(env, src, obj, depth, first)
	}
	return "?"
}

func (w *f39Walk) rep(env *repEnv, src repSource, obj *repObject, depth int, count bool) string {
	w.kinds[fmt.Sprintf("rep%d", obj.Kind)]++
	var sb strings.Builder
	fmt.Fprintf(&sb, "k%d[", obj.Kind)
	roles := [5]int{}
	kids := map[string]int{}
	var bodies []string
	for i, m := range obj.Members {
		if int(m.Role) < len(roles) {
			roles[m.Role]++
		}
		switch m.Role {
		case repDerived:
			c, err := env.loadRep(m.Child)
			if err != nil {
				kids["?"]++
				continue
			}
			if count {
				w.repKids[c.Kind]++
			}
			kids[w.rep(env, src, c, depth+1, count)]++
		case repBody:
			bodies = append(bodies, w.rec(m.SHA, depth+1))
		}
		_ = i
	}
	fmt.Fprintf(&sb, "s%d d%d b%d", roles[repStored], roles[repDerived], roles[repBody])
	if obj.Kind == repKindSplice && count {
		w.splSegs(src, obj)
	}
	for _, k := range slices.Sorted(maps.Keys(kids)) {
		fmt.Fprintf(&sb, " %dx%s", kids[k], k)
	}
	for _, b := range bodies {
		sb.WriteString(" body:" + b)
	}
	sb.WriteString("]")
	return sb.String()
}

func (w *f39Walk) splSegs(src repSource, r *repObject) {
	nc, k1 := binary_Uvarint(r.Recipe)
	nt, _ := binary_Uvarint(r.Recipe[k1:])
	var table []byte
	for i := int(nc); i < int(nc+nt) && i < len(r.Members); i++ {
		m := r.Members[i]
		b := make([]byte, m.Size)
		if _, err := src.ReadAt(m.SHA, b, 0); err != nil {
			return
		}
		table = append(table, b...)
	}
	t, err := splParse(table, r, int(nc), r.Members[len(r.Members)-1].Size)
	if err != nil {
		return
	}
	for _, s := range t.segs {
		w.segs[s.kind]++
		w.segOut[s.kind] += s.outLen
	}
}

func f39Dissect(t *testing.T, s *Store, hist map[string][][]byte) {
	all := &f39Walk{s: s, recs: map[[32]byte]int64{}, kinds: map[string]int{}, repKids: map[repKind]int{}}
	for _, k := range slices.Sorted(maps.Keys(hist)) {
		for vi, b := range hist[k] {
			sha := sha256.Sum256(b)
			w := &f39Walk{s: s, recs: map[[32]byte]int64{}, kinds: map[string]int{}, repKids: map[repKind]int{}}
			tree := strings.ReplaceAll(w.rec(sha, 1), "body:cdc]", "body:slice]")
			var cl int64
			for _, n := range w.recs {
				cl += n
			}
			if len(tree) > 600 {
				tree = tree[:600] + "…"
			}
			fmt.Printf("F39GRAPH\t%s\tv%d\tsize=%d\tdepth=%d\tclosure_recs=%d\tclosure_logical=%d\tsegs=C%d/R%d/P%d\tsegout=C%d/R%d/P%d\tkids=%v\t%s\n", k, vi, len(b), w.maxD, len(w.recs), cl,
				w.segs[splCopy], w.segs[splRep], w.segs[splPage], w.segOut[splCopy], w.segOut[splRep], w.segOut[splPage], w.repKids, tree)
			all.rec(sha, 1)
		}
	}
	var cl int64
	for _, n := range all.recs {
		cl += n
	}
	fmt.Printf("F39KIND\trecords=%d\tlogical=%d\tkinds=%v\trepkids=%v\n", len(all.recs), cl, all.kinds, all.repKids)
}

func binary_Uvarint(b []byte) (uint64, int) {
	var x uint64
	var s uint
	for i, c := range b {
		if c < 0x80 {
			return x | uint64(c)<<s, i + 1
		}
		x |= uint64(c&0x7f) << s
		s += 7
	}
	return 0, 0
}

// ---- reads ----

type f39Tgt struct {
	key string
	vi  int
}

type f39Req struct {
	x        f39Tgt
	off, end int64
}

// f39Units returns unit boundaries of an object from its original bytes (oracle side, independent of the store):
// tar member data starts and ends (one level, plus the members of a gzip-compressed tar member's own tar are not
// object offsets and are skipped), ZIP entry data starts and ends.
func f39Units(b []byte) []int64 {
	var out []int64
	if len(b) > 262 && string(b[257:262]) == "ustar" {
		tr := tar.NewReader(bytes.NewReader(b))
		cr := &f39Counter{r: bytes.NewReader(b)}
		tr = tar.NewReader(cr)
		for {
			h, err := tr.Next()
			if err != nil {
				break
			}
			st := cr.n
			out = append(out, st, st+h.Size)
		}
		return out
	}
	if len(b) > 4 && string(b[:4]) == "PK\x03\x04" {
		zr, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
		if err == nil {
			for _, f := range zr.File {
				if o, err := f.DataOffset(); err == nil {
					out = append(out, o, o+int64(f.CompressedSize64))
				}
			}
		}
	}
	return out
}

type f39Counter struct {
	r *bytes.Reader
	n int64
}

func (c *f39Counter) Read(p []byte) (int, error) {
	k, err := c.r.Read(p)
	c.n += int64(k)
	return k, err
}

var _ = gzip.NewReader

func TestF39Read(t *testing.T) {
	dir := os.Getenv("F39_KEEP")
	if os.Getenv("F39_MANIFEST") == "" || dir == "" {
		t.Skip("set F39_MANIFEST and F39_KEEP")
	}
	f39Install()
	defer func() { f39Hook = nil }()
	hist, _ := f39Load(t)
	var tg []f39Tgt
	for _, k := range slices.Sorted(maps.Keys(hist)) {
		for i := range hist[k] {
			tg = append(tg, f39Tgt{k, i})
		}
	}
	seed := int64(3939)
	if v, err := strconv.ParseInt(os.Getenv("F39_SEED"), 10, 64); err == nil {
		seed = v
	}
	r := rand.New(rand.NewSource(seed))
	n := 24 * len(tg)
	if v, err := strconv.Atoi(os.Getenv("F39_NREADS")); err == nil && v > 0 {
		n = v
	}
	rnd := func(sz int64) []f39Req {
		var out []f39Req
		for i := 0; i < n; i++ {
			x := tg[r.Intn(len(tg))]
			L := int64(len(hist[x.key][x.vi]))
			off := int64(0)
			if L > sz {
				off = r.Int63n(L - sz)
			}
			out = append(out, f39Req{x, off, min(off+sz, L) - 1})
		}
		return out
	}
	classes := map[string][]f39Req{}
	classes["r4k"] = rnd(4096)
	classes["r64k"] = rnd(65536)
	n1m := n
	n = max(len(tg), n/8)
	classes["r1m"] = rnd(1 << 20)
	n = n1m
	var edge []f39Req
	for _, x := range tg {
		b := hist[x.key][x.vi]
		L := int64(len(b))
		edge = append(edge, f39Req{x, 0, min(4095, L-1)}, f39Req{x, max(0, L-4096), L - 1}, f39Req{x, L - 1, L - 1})
		us := f39Units(b)
		r.Shuffle(len(us), func(i, j int) { us[i], us[j] = us[j], us[i] })
		for _, u := range us[:min(len(us), 16)] {
			if u > 2048 && u+2048 < L {
				edge = append(edge, f39Req{x, u - 2048, u + 2047})
			}
		}
	}
	classes["edge"] = edge
	// repeated: one 4 KiB range read 8 times in a row; serial: a 1 MiB region as 16 consecutive 64 KiB requests
	var repq, serq []f39Req
	for i := 0; i < max(1, n/8); i++ {
		q := classes["r4k"][r.Intn(len(classes["r4k"]))]
		for j := 0; j < 8; j++ {
			repq = append(repq, q)
		}
		x := tg[r.Intn(len(tg))]
		L := int64(len(hist[x.key][x.vi]))
		off := int64(0)
		if L > 1<<20 {
			off = r.Int63n(L - 1<<20)
		}
		for j := int64(0); j < 16 && off+j*65536 < L; j++ {
			serq = append(serq, f39Req{x, off + j*65536, min(off+(j+1)*65536, L) - 1})
		}
	}
	classes["rep"] = repq
	classes["serial"] = serq
	var whole []f39Req
	for _, x := range tg {
		whole = append(whole, f39Req{x, 0, int64(len(hist[x.key][x.vi])) - 1})
	}
	classes["whole"] = whole
	conc := classes["r4k"][:min(len(classes["r4k"]), n/2)]

	want := []string{"edge", "r4k", "rep", "serial", "r64k", "r1m", "conc4", "whole"}
	if v := os.Getenv("F39_CLASSES"); v != "" {
		want = strings.Split(v, ",")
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
	obs := func() string {
		obsMu.Lock()
		defer obsMu.Unlock()
		s := fmt.Sprintf("chunks=%d stored=%d logical=%d restarts=%d units=%d unit_bytes=%d plain=%d out=%d", obsRS.Chunks, obsRS.StoredBytes, obsRS.LogicalBytes,
			obsCT.Restarts, obsCT.Units, obsCT.UnitBytes, obsCT.PlainBytes, obsCT.OutBytes)
		obsRS, obsCT = repReadStats{}, repCodecTrace{}
		return s
	}
	for _, cname := range want {
		for _, pass := range []string{"cold", "warm"} {
			_ = pass
		}
		s, err := openStoreWith(dir, true, true, false)
		mustOK(t, err)
		mans := map[f39Tgt]manifestV1{}
		for _, x := range tg {
			mans[x] = f39Man(t, s, x.key, x.vi, len(hist[x.key]))
		}
		for _, pass := range []string{"cold", "warm"} {
			obs()
			f39Drain()
			runtime.GC()
			var m0, m1 runtime.MemStats
			runtime.ReadMemStats(&m0)
			c0, w0 := f39CPU(), time.Now()
			var lat []float64
			var bytesOut int64
			capped := false
			capS, _ := strconv.ParseFloat(os.Getenv("F39_CAP_S"), 64)
			do := func(q f39Req) float64 {
				t0 := time.Now()
				b, err := s.readManifestRange(mans[q.x], byteRange{q.off, q.end})
				mustOK(t, err)
				d := float64(time.Since(t0).Microseconds())
				if !bytes.Equal(b, hist[q.x.key][q.x.vi][q.off:q.end+1]) {
					t.Fatalf("%s %s v%d [%d,%d]: range differs", cname, q.x.key, q.x.vi, q.off, q.end)
				}
				atomic.AddInt64(&bytesOut, int64(len(b)))
				return d
			}
			prof := os.Getenv("F39_PROF")
			if prof != "" && strings.HasPrefix(prof, cname+"."+pass+":") {
				pf, err := os.Create(strings.TrimPrefix(prof, cname+"."+pass+":"))
				mustOK(t, err)
				mustOK(t, pprof.StartCPUProfile(pf))
			}
			mprof := os.Getenv("F39_MEMPROF")
			if mprof != "" && strings.HasPrefix(mprof, cname+"."+pass+":") {
				runtime.MemProfileRate = 64 << 10
			}
			if cname == "conc4" {
				var mu sync.Mutex
				for i := 0; i < len(conc); i += 4 {
					var wg sync.WaitGroup
					for j := i; j < min(i+4, len(conc)); j++ {
						wg.Add(1)
						go func(q f39Req) {
							defer wg.Done()
							d := do(q)
							mu.Lock()
							lat = append(lat, d)
							mu.Unlock()
						}(conc[j])
					}
					wg.Wait()
				}
			} else {
				for _, q := range classes[cname] {
					if capS > 0 && time.Since(w0).Seconds() > capS {
						capped = true
						break
					}
					lat = append(lat, do(q))
				}
			}
			if prof != "" && strings.HasPrefix(prof, cname+"."+pass+":") {
				pprof.StopCPUProfile()
			}
			if mprof != "" && strings.HasPrefix(mprof, cname+"."+pass+":") {
				mf, err := os.Create(strings.TrimPrefix(mprof, cname+"."+pass+":"))
				mustOK(t, err)
				mustOK(t, pprof.Lookup("allocs").WriteTo(mf, 0))
				mf.Close()
				runtime.MemProfileRate = 512 << 10
			}
			wall := time.Since(w0).Seconds()
			cpu := (f39CPU() - c0).Seconds()
			runtime.ReadMemStats(&m1)
			slices.Sort(lat)
			qf := func(p float64) float64 { return lat[min(len(lat)-1, int(p*float64(len(lat))))] }
			fmt.Printf("F39READ\t%s\t%s\tcapped=%v\tn=%d\tbytes=%d\twall_s=%.3f\tcpu_s=%.3f\tp50_us=%.0f\tp90_us=%.0f\tmax_us=%.0f\talloc=%d\t%s\tctr=%s\n", cname, pass, capped, len(lat), bytesOut, wall, cpu,
				qf(0.5), qf(0.9), lat[len(lat)-1], m1.TotalAlloc-m0.TotalAlloc, obs(), f39Drain())
			_ = capped
		}
		mustOK(t, s.Close())
	}
	_ = hex.EncodeToString
	_ = io.EOF
}
