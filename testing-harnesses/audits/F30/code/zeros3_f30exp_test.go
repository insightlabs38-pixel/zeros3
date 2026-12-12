//go:build f30lab

// F30 lab: measured experiments. Every run starts a fresh store; results are
// appended as JSON lines under $F30_RAW. Runs are interleaved by repetition
// (A B C ... A B C ...) so drift hits every variant alike.
package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

var syncCount atomic.Int64

// countSyncs counts durability barriers: segment fsyncs, and journal fsyncs
// (on the split path; the unit path's journal is synced only before a seal).
func countSyncs(s *Store) func() {
	old := segSync
	segSync = func(f *os.File) error { syncCount.Add(1); return old(f) }
	oldHook := testHook
	txn := s.txnOn()
	testHook = func(p string) {
		if (p == hookAfterJournalSync && !txn) || p == hookTxnJournalSynced {
			syncCount.Add(1)
		}
		if oldHook != nil {
			oldHook(p)
		}
	}
	return func() { segSync, testHook = old, oldHook }
}

func f30CPU() time.Duration {
	var ru syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &ru)
	return time.Duration(ru.Utime.Nano() + ru.Stime.Nano())
}

func f30DirBytes(dir string) int64 {
	var n int64
	for _, v := range storeSizes(dir) {
		n += v
	}
	return n
}

func f30Pct(xs []float64, p float64) float64 {
	if len(xs) == 0 {
		return 0
	}
	s := append([]float64(nil), xs...)
	sort.Float64s(s)
	i := int(p * float64(len(s)-1))
	return s[i]
}

type bvariant struct {
	Name    string
	Whole   bool // incumbent: the volume image as one S3 object per flush
	P       xmParams
	Pol     xdPolicy
	Dynamic bool // log or tree chosen per flush from the observed write sizes
}

type bres struct {
	Workload, Variant  string
	Rep                int
	Cap                uint64
	Flushes, Writes    int
	LogicalWriteBytes  int64
	DevBytes           int64 // growth of the store's files
	Barriers           int64
	DataBytes          int64
	NodeBytes, LogB    int64
	RootBytes          int64
	DedupBytes         int64
	CPUms, Wallms      float64
	FlushP50us         float64
	FlushP99us         float64
	ReadP50us          float64
	ReadP99us          float64
	ReadRecsPerRead    float64
	ReadBytesPerRead   float64
	DigestOK           bool
	CurrentBytes       int64 // closure of the current root
	RetainedBytes      int64 // closure of every root (current, history, snapshots)
	HistoryRoots       int
	Seals              int
	DevBytesPerFlush   float64
	WriteAmp           float64 // device bytes / logical bytes written
	CPUusPerFlush      float64
	MetaBytesPerFlush  float64
	OpenUs             float64 // reopen of the volume after the run, caches dropped
	OpenBytes          int64   // record bytes read by that reopen (log overlay loads here)
	ResidentLogBytes   int64   // overlay bytes held in memory while open
	Note               string
}

// retainedBytes walks every live root's closure (current, history,
// snapshots) through the reachability scan's observer.
func retainedBytes(s *Store, bucket string) (cur, all int64, hist int) {
	seenAll := map[string]bool{}
	seenCur := map[string]bool{}
	rr, err := s.reachabilityScan(false, func(scope rootScope, b, key string, refs []chunkRef) {
		if b != bucket {
			return
		}
		for _, c := range refs {
			if !seenAll[c.SHA256] {
				seenAll[c.SHA256] = true
				all += c.Length
			}
			if scope == scopeCurrent && !seenCur[c.SHA256] {
				seenCur[c.SHA256] = true
				cur += c.Length
			}
		}
	})
	if err == nil {
		hist = rr.HistoricalRootCount
	}
	return
}

// runBlock runs one workload against one variant on a fresh store.
func runBlock(t testing.TB, wl string, ops []bop, cap uint64, v bvariant, rep int) bres {
	dir := t.TempDir()
	defer os.RemoveAll(dir) // runs after s.Close: keeps disk use to one store
	s, x := labOpen(t, dir, true)
	defer s.Close()
	r := bres{Workload: wl, Variant: v.Name, Rep: rep, Cap: cap}
	model := newBModel(cap, uint64(max(v.P.page, 4096)))
	var vol *xvVolume
	var img []byte
	var err error
	if v.Whole {
		img = make([]byte, cap)
		if err := s.CreateBucket("whole"); err != nil {
			t.Fatal(err)
		}
	} else {
		vol, err = createVolume(x, "vol", cap, v.P, v.Pol)
		if err != nil {
			t.Fatal(err)
		}
	}
	x.st = xrStats{}
	restore := countSyncs(s)
	defer restore()
	syncCount.Store(0)
	b0 := f30DirBytes(dir)
	c0 := f30CPU()
	w0 := time.Now()
	var lat []float64
	touched := map[uint64]bool{}
	snaps := 0
	flush := func() {
		st := time.Now()
		if v.Whole {
			ing, err := s.ingestStream(bytes.NewReader(img), true, ingestOptions{size: int64(cap)})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := s.commitIngested("whole", "vol", ing, "application/octet-stream", nil, putCondition{}); err != nil {
				t.Fatal(err)
			}
		} else {
			if v.Dynamic {
				dynamicPick(vol)
			}
			if err := vol.Flush(); err != nil {
				t.Fatal(err)
			}
		}
		lat = append(lat, float64(time.Since(st).Microseconds()))
		r.Flushes++
	}
	for _, o := range ops {
		if o.Off+uint64(o.N) > cap {
			continue
		}
		model.apply(o)
		switch o.Kind {
		case 'W':
			d := bdata(o.Seed, o.Off, o.N)
			r.Writes++
			r.LogicalWriteBytes += int64(o.N)
			if v.Whole {
				copy(img[o.Off:], d)
			} else if err := vol.Write(d, o.Off, false); err != nil {
				t.Fatal(err)
			}
			if o.FUA {
				flush()
			}
		case 'Z', 'T':
			r.LogicalWriteBytes += int64(o.N)
			if v.Whole {
				if o.Kind == 'Z' {
					clear(img[o.Off : o.Off+uint64(o.N)])
				} else {
					P := uint64(model.tpage)
					a, e := (o.Off+P-1)/P*P, (o.Off+uint64(o.N))/P*P
					if e > a {
						clear(img[a:e])
					}
				}
			} else if o.Kind == 'Z' {
				err = vol.WriteZeroes(o.Off, o.N, false)
			} else {
				err = vol.Trim(o.Off, o.N)
			}
			if err != nil {
				t.Fatal(err)
			}
		case 'F':
			flush()
		case 'S':
			snaps++
			if v.Whole {
				if _, _, err := s.CopyObject(CopyObjectRequest{SrcBucket: "whole", SrcKey: "vol", DstBucket: "whole", DstKey: fmt.Sprintf("snap%d", snaps)}); err != nil {
					t.Fatal(err)
				}
			} else {
				raw, err := x.loadRoot("vol")
				if err != nil {
					t.Fatal(err)
				}
				var b xrBatch
				if err := x.commit(&b, xrRootUpdate{key: fmt.Sprintf("snap%d", snaps), root: raw}); err != nil {
					t.Fatal(err)
				}
			}
		}
		if o.Kind == 'W' || o.Kind == 'Z' || o.Kind == 'T' {
			for a := o.Off / 4096; a < (o.Off+uint64(o.N)+4095)/4096; a++ {
				touched[a] = true
			}
		}
	}
	r.Wallms = float64(time.Since(w0).Microseconds()) / 1000
	r.CPUms = float64(f30CPU()-c0) / 1e6
	r.DevBytes = f30DirBytes(dir) - b0
	r.Barriers = syncCount.Load()
	r.FlushP50us, r.FlushP99us = f30Pct(lat, 0.5), f30Pct(lat, 0.99)
	r.DataBytes, r.NodeBytes, r.LogB, r.RootBytes, r.DedupBytes = x.st.DataBytes.Load(), x.st.NodeBytes.Load(), x.st.LogBytes.Load(), x.st.RootBytes.Load(), x.st.DedupBytes.Load()
	// reads: 1000 random 4 KiB reads of written pages, caches dropped first
	var pages []uint64
	for p := range touched {
		pages = append(pages, p)
	}
	sort.Slice(pages, func(i, j int) bool { return pages[i] < pages[j] })
	if len(pages) > 0 {
		rr := rand.New(rand.NewPCG(uint64(rep), 99))
		buf := make([]byte, 4096)
		var rl []float64
		x.dropCache()
		if vol != nil {
			vol.m.dropCache()
			ob := x.st.GetBytes.Load()
			ost := time.Now()
			nv, err := openVolume(x, "vol", v.Pol)
			if err != nil {
				t.Fatal(err)
			}
			r.OpenUs = float64(time.Since(ost).Nanoseconds()) / 1000
			r.OpenBytes = x.st.GetBytes.Load() - ob
			vol = nv
			r.ResidentLogBytes = int64(vol.d.logB)
			x.dropCache()
			vol.m.dropCache()
		}
		g0, gb0 := x.st.Gets.Load(), x.st.GetBytes.Load()
		for i := 0; i < 1000; i++ {
			p := pages[rr.IntN(len(pages))]
			st := time.Now()
			if v.Whole {
				_, man, err := s.HeadObject("whole", "vol")
				if err != nil {
					t.Fatal(err)
				}
				rd := s.openObjectReader(man, byteRange{start: int64(p * 4096), end: int64(p*4096 + 4095)})
				for {
					b, err := rd.next()
					if err != nil || len(b) == 0 {
						break
					}
				}
				rd.close()
			} else if err := vol.Read(buf, p*4096); err != nil {
				t.Fatal(err)
			}
			rl = append(rl, float64(time.Since(st).Nanoseconds())/1000)
		}
		r.ReadP50us, r.ReadP99us = f30Pct(rl, 0.5), f30Pct(rl, 0.99)
		r.ReadRecsPerRead = float64(x.st.Gets.Load()-g0) / 1000
		r.ReadBytesPerRead = float64(x.st.GetBytes.Load()-gb0) / 1000
	}
	// correctness of the final state
	if !v.Whole {
		r.DigestOK = true
		buf := make([]byte, 4096)
		zero := make([]byte, 4096)
		for _, p := range pages {
			if err := vol.Read(buf, p*4096); err != nil {
				t.Fatal(err)
			}
			want := model.pages[p]
			if want == nil {
				want = zero
			}
			if !bytes.Equal(buf, want) {
				r.DigestOK = false
				break
			}
		}
		r.CurrentBytes, r.RetainedBytes, r.HistoryRoots = retainedBytes(s, xrBucket)
	} else {
		ok := true
		for _, p := range pages {
			want := model.pages[p]
			got := img[p*4096 : p*4096+4096]
			if want == nil {
				ok = ok && xAllZero(got)
			} else {
				ok = ok && bytes.Equal(got, want)
			}
		}
		r.DigestOK = ok
		r.CurrentBytes, r.RetainedBytes, r.HistoryRoots = retainedBytes(s, "whole")
	}
	if r.Flushes > 0 {
		r.DevBytesPerFlush = float64(r.DevBytes) / float64(r.Flushes)
		r.CPUusPerFlush = r.CPUms * 1000 / float64(r.Flushes)
		r.MetaBytesPerFlush = float64(r.NodeBytes+r.RootBytes) / float64(r.Flushes)
	}
	if r.LogicalWriteBytes > 0 {
		r.WriteAmp = float64(r.DevBytes) / float64(r.LogicalWriteBytes)
	}
	return r
}

// dynamicPick switches a volume between the log and the tree path at a flush
// boundary: a flush whose pending pages are mostly partially written goes to
// the log, one of mostly whole pages to the tree (folding the log first). The
// choice changes cost, never content: both paths produce the same bytes.
func dynamicPick(v *xvVolume) {
	v.mu.Lock()
	defer v.mu.Unlock()
	d := v.d
	if len(d.pend) == 0 {
		return
	}
	partial := 0
	for pi := range d.pend {
		if mergedCoverage(d.pendRng[pi]) < v.m.p.page/2 {
			partial++
		}
	}
	if partial*2 >= len(d.pend) {
		d.pol.mode = xdModeLog
	} else {
		d.pol.mode = xdModeTree
		if len(d.logs) > 0 {
			d.pol.mode = xdModeLog // keep folding through the log until its next seal
		}
	}
}

func blockVariants(set string) []bvariant {
	out := []bvariant{
		{Name: "tree-4k-f64", P: xmParams{4096, 64}, Pol: xdPolicy{mode: xdModeTree}},
		{Name: "tree-4k-f256", P: xmParams{4096, 256}, Pol: xdPolicy{mode: xdModeTree}},
		{Name: "tree-16k-f128", P: xmParams{16384, 128}, Pol: xdPolicy{mode: xdModeTree}},
		{Name: "tree-64k-f256", P: xmParams{65536, 256}, Pol: xdPolicy{mode: xdModeTree}},
		{Name: "log-16k-s1m", P: xmParams{16384, 128}, Pol: xdPolicy{mode: xdModeLog, sealBytes: 1 << 20, directMin: 16384}},
		{Name: "log-64k-s1m", P: xmParams{65536, 256}, Pol: xdPolicy{mode: xdModeLog, sealBytes: 1 << 20, directMin: 65536}},
		{Name: "log-64k-s4m", P: xmParams{65536, 256}, Pol: xdPolicy{mode: xdModeLog, sealBytes: 4 << 20, directMin: 65536}},
		{Name: "dyn-64k-s1m", P: xmParams{65536, 256}, Pol: xdPolicy{mode: xdModeLog, sealBytes: 1 << 20, directMin: 65536}, Dynamic: true},
	}
	if set == "whole" {
		return []bvariant{{Name: "whole-object", Whole: true}, {Name: "tree-4k-f64", P: xmParams{4096, 64}, Pol: xdPolicy{mode: xdModeTree}}}
	}
	return out
}

// TestF30BlockExp: F30_BLOCK_SET=dev|confirm|whole, F30_REPS (default 3).
func TestF30BlockExp(t *testing.T) {
	set := os.Getenv("F30_BLOCK_SET")
	if set == "" {
		t.Skip("set F30_BLOCK_SET")
	}
	reps := envInt("F30_REPS", 3)
	type wl struct {
		name string
		cap  uint64
		ops  []bop
	}
	var wls []wl
	gen := func(name, prof string, seed uint64, cap uint64, n int) {
		wls = append(wls, wl{name, cap, genBlock(prof, seed, cap, n)})
	}
	switch set {
	case "dev":
		for _, p := range []string{"rand4k", "rand512", "seq", "burst", "churn", "mixed", "snap"} {
			gen(p, p, 11, 1<<30, 4000)
		}
		gen("sparse", "sparse", 11, 1<<40, 2000)
		gen("rand4k_sync", "rand4k_sync", 11, 1<<30, 1000)
		for _, tr := range strings.Fields(os.Getenv("F30_DEV_TRACES")) {
			ops, err := traceBlock(tr, ".db", 1<<30)
			if err != nil {
				t.Fatal(err)
			}
			wls = append(wls, wl{"trace:" + filepath.Base(tr), 1 << 30, ops})
		}
	case "confirm":
		for _, p := range []string{"rand4k", "rand512", "seq", "burst", "churn", "mixed", "snap"} {
			gen(p, p, 1011, 1<<30, 4000)
		}
		gen("sparse", "sparse", 1011, 1<<40, 2000)
		gen("rand4k_sync", "rand4k_sync", 1011, 1<<30, 1000)
		for _, tr := range strings.Fields(os.Getenv("F30_CONFIRM_TRACES")) {
			ops, err := traceBlock(tr, ".db", 1<<30)
			if err != nil {
				t.Fatal(err)
			}
			wls = append(wls, wl{"trace:" + filepath.Base(tr), 1 << 30, ops})
		}
	case "whole":
		for _, c := range []uint64{16 << 20, 64 << 20, 256 << 20} {
			ops := genBlock("rand4k", 21, c, 160)
			wls = append(wls, wl{fmt.Sprintf("rand4k-%dMiB", c>>20), c, ops})
		}
	}
	vs := blockVariants(set)
	if f := os.Getenv("F30_VARIANTS"); f != "" {
		var keep []bvariant
		for _, v := range vs {
			if strings.Contains(f, v.Name) {
				keep = append(keep, v)
			}
		}
		vs = keep
	}
	for _, w := range wls {
		for rep := 0; rep < reps; rep++ {
			// rotate the variant order per repetition (interleaving)
			for i := range vs {
				v := vs[(i+rep)%len(vs)]
				res := runBlock(t, w.name, w.ops, w.cap, v, rep)
				appendRaw(t, "block_"+set+".jsonl", res)
				t.Logf("%s %s rep%d dev/flush=%.0f wa=%.2f meta/flush=%.0f cpu/flush=%.0fus flush p50=%.0fus p99=%.0fus read p50=%.1fus recs/read=%.2f open=%.0fus/%dB resident=%d ok=%v hist=%d retained=%d cur=%d",
					w.name, v.Name, rep, res.DevBytesPerFlush, res.WriteAmp, res.MetaBytesPerFlush, res.CPUusPerFlush, res.FlushP50us, res.FlushP99us, res.ReadP50us, res.ReadRecsPerRead, res.OpenUs, res.OpenBytes, res.ResidentLogBytes, res.DigestOK, res.HistoryRoots, res.RetainedBytes, res.CurrentBytes)
				if !res.DigestOK {
					t.Errorf("%s %s: final state differs from the oracle", w.name, v.Name)
				}
			}
		}
	}
}

// ---------------------------------------------------------------------------
// file system experiments: per-sync cost of the namespace publication choices

type fres struct {
	Workload, Variant string
	Rep               int
	Ops, OkOps, Syncs int
	DevBytes          int64
	Barriers          int64
	DataBytes         int64
	NodeBytes         int64
	RootBytes         int64
	RootsPublished    int64
	CPUms, Wallms     float64
	SyncP50us         float64
	SyncP99us         float64
	DumpOK            bool
	DevBytesPerSync   float64
	MetaBytesPerSync  float64
	ModeledJournalB   int64 // modeled: one journal frame per namespace op (see README)
}

func runFS(t testing.TB, name string, ops []fop, variant string, rep int) fres {
	dir := t.TempDir()
	defer os.RemoveAll(dir)
	s, x := labOpen(t, dir, true)
	defer s.Close()
	o := xfsOpts{page: xmParams{4096, 64}, maxNode: 4096}
	switch variant {
	case "single-root":
	case "per-inode-roots":
		o.partitioned = true
	case "single-root-16k":
		o.page = xmParams{16384, 128}
	case "single-root-node16k":
		o.maxNode = 16384
	}
	f, err := mkfs(x, "fs", o)
	if err != nil {
		t.Fatal(err)
	}
	x.st = xrStats{}
	restore := countSyncs(s)
	defer restore()
	syncCount.Store(0)
	r := fres{Workload: name, Variant: variant, Rep: rep, Ops: len(ops)}
	m := newFSModel()
	slots := map[int]int{}
	b0 := f30DirBytes(dir)
	c0 := f30CPU()
	w0 := time.Now()
	var lat []float64
	r.DumpOK = true
	for _, op := range ops {
		e1 := m.apply(op, nil)
		st := time.Now()
		e2 := applyFS(f, slots, op)
		if errClass(e1) != errClass(e2) {
			r.DumpOK = false
			t.Errorf("%s %s: %+v model %v fs %v", name, variant, op, e1, e2)
			break
		}
		if e1 == nil {
			r.OkOps++
			switch op.Kind {
			case "mkdir", "create", "unlink", "rmdir", "rename", "link", "chmod", "trunc":
				r.ModeledJournalB += 64 + int64(len(op.P)+len(op.Q)) // frame header + names + inode fields
			case "write":
				r.ModeledJournalB += 48 // extent pointer update; data bytes counted separately
			}
		}
		if isSync(op) && e2 == nil {
			lat = append(lat, float64(time.Since(st).Microseconds()))
			r.Syncs++
		}
	}
	r.Wallms = float64(time.Since(w0).Microseconds()) / 1000
	r.CPUms = float64(f30CPU()-c0) / 1e6
	r.DevBytes = f30DirBytes(dir) - b0
	r.Barriers = syncCount.Load()
	r.SyncP50us, r.SyncP99us = f30Pct(lat, 0.5), f30Pct(lat, 0.99)
	r.DataBytes, r.NodeBytes, r.RootBytes = x.st.DataBytes.Load(), x.st.NodeBytes.Load(), x.st.RootBytes.Load()
	r.RootsPublished = x.st.RootPut.Load()
	if r.DumpOK {
		got, err := dumpFS(f)
		r.DumpOK = err == nil && got == m.dump()
	}
	if r.Syncs > 0 {
		r.DevBytesPerSync = float64(r.DevBytes) / float64(r.Syncs)
		r.MetaBytesPerSync = float64(r.NodeBytes+r.RootBytes) / float64(r.Syncs)
	}
	return r
}

// genStorm: rename/unlink storm over a populated tree (the "storm" workload).
func genStorm(seed uint64, files, rounds int) []fop {
	r := rand.New(rand.NewPCG(seed, 0x5707))
	var ops []fop
	for d := 0; d < 16; d++ {
		ops = append(ops, fop{Kind: "mkdir", P: fmt.Sprintf("/d%02d", d), Mode: 0o755})
	}
	for i := 0; i < files; i++ {
		p := fmt.Sprintf("/d%02d/f%05d", i%16, i)
		ops = append(ops, fop{Kind: "create", P: p, Mode: 0o644, FD: i}, fop{Kind: "write", FD: i, N: 1 + r.IntN(8192), Seed: uint64(i)}, fop{Kind: "close", FD: i})
	}
	ops = append(ops, fop{Kind: "sync"})
	slot := files
	for k := 0; k < rounds; k++ {
		i := r.IntN(files)
		j := r.IntN(files)
		a := fmt.Sprintf("/d%02d/f%05d", i%16, i)
		b := fmt.Sprintf("/d%02d/f%05d", j%16, j)
		switch r.IntN(4) {
		case 0, 1: // atomic replace (the editor/save pattern): write temp, fsync, rename over
			tmp := fmt.Sprintf("/d%02d/.tmp%d", j%16, k)
			ops = append(ops, fop{Kind: "create", P: tmp, Mode: 0o644, FD: slot}, fop{Kind: "write", FD: slot, N: 1 + r.IntN(8192), Seed: uint64(k)},
				fop{Kind: "fsync", FD: slot}, fop{Kind: "close", FD: slot}, fop{Kind: "rename", P: tmp, Q: b}, fop{Kind: "sync"})
			slot++
		case 2:
			ops = append(ops, fop{Kind: "rename", P: a, Q: b})
		default:
			ops = append(ops, fop{Kind: "unlink", P: a}, fop{Kind: "create", P: a, Mode: 0o644, FD: slot}, fop{Kind: "close", FD: slot})
			slot++
		}
		if k%16 == 15 {
			ops = append(ops, fop{Kind: "sync"})
		}
	}
	ops = append(ops, fop{Kind: "sync"})
	return ops
}

func TestF30FSExp(t *testing.T) {
	set := os.Getenv("F30_FS_SET")
	if set == "" {
		t.Skip("set F30_FS_SET")
	}
	reps := envInt("F30_REPS", 3)
	type wl struct {
		name string
		ops  []fop
	}
	var wls []wl
	seed := uint64(21)
	tracesEnv := "F30_DEV_FSTRACES"
	if set == "confirm" {
		seed, tracesEnv = 1021, "F30_CONFIRM_FSTRACES"
	}
	wls = append(wls, wl{"random", genFS(seed, 3000, 20)}, wl{"storm", genStorm(seed, 2000, 1500)})
	for _, tr := range strings.Fields(os.Getenv(tracesEnv)) {
		ops, err := traceFS(tr, "/tmp/f30t")
		if err != nil {
			t.Fatal(err)
		}
		wls = append(wls, wl{"trace:" + filepath.Base(tr), ops})
	}
	vs := []string{"single-root", "per-inode-roots", "single-root-16k", "single-root-node16k"}
	for _, w := range wls {
		for rep := 0; rep < reps; rep++ {
			for i := range vs {
				v := vs[(i+rep)%len(vs)]
				res := runFS(t, w.name, w.ops, v, rep)
				appendRaw(t, "fs_"+set+".jsonl", res)
				t.Logf("%s %s rep%d ops=%d ok=%d syncs=%d dev/sync=%.0f meta/sync=%.0f roots=%d barriers=%d sync p50=%.0fus p99=%.0fus cpu=%.0fms modeledJ=%d ok=%v",
					w.name, v, rep, res.Ops, res.OkOps, res.Syncs, res.DevBytesPerSync, res.MetaBytesPerSync, res.RootsPublished, res.Barriers, res.SyncP50us, res.SyncP99us, res.CPUms, res.ModeledJournalB, res.DumpOK)
			}
		}
	}
}

// ---------------------------------------------------------------------------
// lifecycle: GC with and without the closure, history retention and prune

type gres struct {
	Closure            bool
	Flushes            int
	HistoryBefore      int
	CurrentBytes       int64
	RetainedBefore     int64
	RetainedAfterPrune int64
	StoreBytesBefore   int64
	StoreBytesAfterGC  int64
	GCIssues           int
	GCErr              string
	VolumeOK           bool
	VolumeErr          string
	PruneKeepLast      int
}

func TestF30GCExp(t *testing.T) {
	if os.Getenv("F30_GC") == "" {
		t.Skip("set F30_GC=1")
	}
	for _, keep := range []int{-1, 0, 4} {
		for _, closure := range []bool{false, true} {
			dir := t.TempDir()
			s, x := labOpen(t, dir, true)
			cap := uint64(256 << 20)
			v, err := createVolume(x, "vol", cap, xmParams{4096, 64}, xdPolicy{mode: xdModeTree})
			if err != nil {
				t.Fatal(err)
			}
			m := newBModel(cap, 4096)
			ops := genBlock("churn", 31, cap, 3000)
			g := gres{Closure: closure, PruneKeepLast: keep}
			for _, o := range ops {
				m.apply(o)
				switch o.Kind {
				case 'W':
					err = v.Write(bdata(o.Seed, o.Off, o.N), o.Off, false)
				case 'Z':
					err = v.WriteZeroes(o.Off, o.N, false)
				case 'T':
					err = v.Trim(o.Off, o.N)
				case 'F':
					err = v.Flush()
					g.Flushes++
				}
				if err != nil {
					t.Fatal(err)
				}
			}
			// an ordinary S3 object beside the volume, to show it is untouched
			ing, err := s.ingestStream(bytes.NewReader(bdata(5, 0, 1<<20)), true, ingestOptions{size: 1 << 20})
			if err != nil {
				t.Fatal(err)
			}
			s.CreateBucket("plain")
			if _, err := s.commitIngested("plain", "obj", ing, "application/octet-stream", nil, putCondition{}); err != nil {
				t.Fatal(err)
			}
			g.CurrentBytes, g.RetainedBefore, g.HistoryBefore = retainedBytes(s, xrBucket)
			if keep >= 0 {
				k := keep
				plan, err := s.PlanHistoryPrune(historyPruneOptions{Bucket: xrBucket, KeepLast: &k})
				if err != nil {
					t.Fatal(err)
				}
				if err := s.ApplyHistoryPrune(&plan); err != nil {
					t.Fatal(err)
				}
			}
			_, g.RetainedAfterPrune, _ = retainedBytes(s, xrBucket)
			s.Close()
			g.StoreBytesBefore = f30DirBytes(dir)
			setClosure(closure)
			gr, err := gcCollect(dir, true)
			if err != nil {
				g.GCErr = err.Error()
			}
			g.GCIssues = len(gr.Issues)
			if err == nil {
				if _, err := repackStore(dir, repackOptions{TargetBytes: defaultPackTargetBytes, MaxLivePercent: 90}); err != nil {
					g.GCErr = "repack: " + err.Error()
				}
			}
			g.StoreBytesAfterGC = f30DirBytes(dir)
			setClosure(true)
			s2, x2 := labOpen(t, dir, true)
			v2, err := openVolume(x2, "vol", xdPolicy{mode: xdModeTree})
			if err == nil {
				got, derr := volumeDigest(v2, cap)
				g.VolumeOK = derr == nil && got == m.digest()
				if derr != nil {
					g.VolumeErr = derr.Error()
				}
			} else {
				g.VolumeErr = err.Error()
			}
			// the plain object still reads back
			if _, man, err := s2.HeadObject("plain", "obj"); err != nil || man.TotalLength != 1<<20 {
				g.VolumeErr += "; plain object: " + fmt.Sprint(err)
			}
			s2.Close()
			appendRaw(t, "gc.jsonl", g)
			t.Logf("%+v", g)
		}
	}
}

// ---------------------------------------------------------------------------
// mixed-interface contention: object PUTs, a sync-heavy volume and a file
// system on one store at once, against each alone.

type mres struct {
	Mode, Iface    string
	Rep            int
	N              int
	P50us, P99us   float64
	OpsPerSec      float64
	StoreBarriers  int64
}

func TestF30MixedExp(t *testing.T) {
	if os.Getenv("F30_MIXED") == "" {
		t.Skip("set F30_MIXED=1")
	}
	reps := envInt("F30_REPS", 3)
	dur := time.Duration(envInt("F30_MIXED_SECS", 6)) * time.Second
	run := func(mode string, rep int, ifaces []string) {
		dir := t.TempDir()
		s, x := labOpen(t, dir, true)
		defer s.Close()
		s.CreateBucket("plain")
		restore := countSyncs(s)
		defer restore()
		syncCount.Store(0)
		var wg sync.WaitGroup
		res := map[string]*[]float64{}
		var mu sync.Mutex
		stop := time.Now().Add(dur)
		for _, iface := range ifaces {
			lat := &[]float64{}
			res[iface] = lat
			wg.Add(1)
			go func(iface string) {
				defer wg.Done()
				rr := rand.New(rand.NewPCG(uint64(rep), uint64(len(iface))))
				record := func(st time.Time) {
					mu.Lock()
					*lat = append(*lat, float64(time.Since(st).Microseconds()))
					mu.Unlock()
				}
				switch iface {
				case "object":
					for i := 0; time.Now().Before(stop); i++ {
						st := time.Now()
						ing, err := s.ingestStream(bytes.NewReader(bdata(uint64(i), 0, 256<<10)), true, ingestOptions{size: 256 << 10})
						if err == nil {
							_, err = s.commitIngested("plain", fmt.Sprintf("o%d", i%64), ing, "application/octet-stream", nil, putCondition{})
						}
						if err != nil {
							t.Error(err)
							return
						}
						record(st)
					}
				case "volume":
					v, err := createVolume(x, "vol", 1<<30, xmParams{65536, 256}, xdPolicy{mode: xdModeLog, sealBytes: 1 << 20, directMin: 65536})
					if err != nil {
						t.Error(err)
						return
					}
					for i := 0; time.Now().Before(stop); i++ {
						st := time.Now()
						if err := v.Write(bdata(uint64(i), 0, 4096), rr.Uint64N(1<<18)*4096, true); err != nil {
							t.Error(err)
							return
						}
						record(st)
					}
				case "fs":
					f, err := mkfs(x, "fs", xfsOpts{page: xmParams{4096, 64}, maxNode: 4096})
					if err != nil {
						t.Error(err)
						return
					}
					for i := 0; time.Now().Before(stop); i++ {
						st := time.Now()
						p := fmt.Sprintf("/f%d", i%512)
						fd, err := f.Create(p+".tmp", 0o644, false, true)
						if err == nil {
							err = f.Write(fd, bdata(uint64(i), 0, 2048), 0)
						}
						if err == nil {
							err = f.Fsync(fd)
						}
						if err == nil {
							err = f.Close(fd)
						}
						if err == nil {
							err = f.Rename(p+".tmp", p)
						}
						if err == nil {
							err = f.Sync()
						}
						if err != nil {
							t.Error(err)
							return
						}
						record(st)
					}
				}
			}(iface)
		}
		wg.Wait()
		for iface, lat := range res {
			r := mres{Mode: mode, Iface: iface, Rep: rep, N: len(*lat), P50us: f30Pct(*lat, 0.5), P99us: f30Pct(*lat, 0.99),
				OpsPerSec: float64(len(*lat)) / dur.Seconds(), StoreBarriers: syncCount.Load()}
			appendRaw(t, "mixed.jsonl", r)
			t.Logf("%+v", r)
		}
	}
	for rep := 0; rep < reps; rep++ {
		order := []string{"object", "volume", "fs", "mixed"}
		for i := range order {
			m := order[(i+rep)%len(order)]
			if m == "mixed" {
				run("mixed", rep, []string{"object", "volume", "fs"})
			} else {
				run("alone", rep, []string{m})
			}
		}
	}
}

// policy chooser: screen every legal variant on the first quarter of a
// workload, pick the least device bytes per logical byte whose read p50 is
// within 1.5x of the fastest screened read, then run the whole workload.
func choosePolicy(t testing.TB, ops []bop, cap uint64, vs []bvariant) (bvariant, []bres) {
	n := len(ops) / 4
	pre := append(append([]bop(nil), ops[:n]...), bop{Kind: 'F'})
	var rs []bres
	best := -1
	fastest := 0.0
	for _, v := range vs {
		r := runBlock(t, "screen", pre, cap, v, 0)
		rs = append(rs, r)
		if fastest == 0 || r.ReadP50us < fastest {
			fastest = r.ReadP50us
		}
	}
	for i, r := range rs {
		if r.ReadP50us > 1.5*fastest {
			continue
		}
		if best < 0 || r.WriteAmp < rs[best].WriteAmp {
			best = i
		}
	}
	return vs[best], rs
}

func TestF30PolicyExp(t *testing.T) {
	set := os.Getenv("F30_POLICY_SET")
	if set == "" {
		t.Skip("set F30_POLICY_SET=dev|confirm")
	}
	seed := uint64(41)
	tracesEnv := "F30_DEV_TRACES"
	if set == "confirm" {
		seed, tracesEnv = 1041, "F30_CONFIRM_TRACES"
	}
	vs := blockVariants("dev")
	type wl struct {
		name string
		cap  uint64
		ops  []bop
	}
	var wls []wl
	for _, p := range []string{"rand4k", "rand512", "seq", "burst", "churn", "mixed"} {
		wls = append(wls, wl{p, 1 << 30, genBlock(p, seed, 1<<30, 4000)})
	}
	wls = append(wls, wl{"rand4k_sync", 1 << 30, genBlock("rand4k_sync", seed, 1<<30, 1000)})
	for _, tr := range strings.Fields(os.Getenv(tracesEnv)) {
		ops, err := traceBlock(tr, ".db", 1<<30)
		if err != nil {
			t.Fatal(err)
		}
		wls = append(wls, wl{"trace:" + filepath.Base(tr), 1 << 30, ops})
	}
	for _, w := range wls {
		pick, screen := choosePolicy(t, w.ops, w.cap, vs)
		full := map[string]bres{}
		for _, v := range vs {
			full[v.Name] = runBlock(t, w.name, w.ops, w.cap, v, 0)
		}
		bestName := ""
		for n, r := range full {
			if bestName == "" || r.WriteAmp < full[bestName].WriteAmp {
				bestName = n
			}
		}
		rec := map[string]any{
			"workload": w.name, "picked": pick.Name, "best_fixed": bestName,
			"picked_wa": full[pick.Name].WriteAmp, "best_wa": full[bestName].WriteAmp,
			"default_wa": full["tree-4k-f64"].WriteAmp,
			"picked_read_p50": full[pick.Name].ReadP50us, "best_read_p50": full[bestName].ReadP50us,
			"default_read_p50": full["tree-4k-f64"].ReadP50us,
			"screen_wa": func() map[string]float64 {
				o := map[string]float64{}
				for i, r := range screen {
					o[vs[i].Name] = r.WriteAmp
				}
				return o
			}(),
			"full_wa": func() map[string]float64 {
				o := map[string]float64{}
				for n, r := range full {
					o[n] = r.WriteAmp
				}
				return o
			}(),
			"all_digests_ok": func() bool {
				for _, r := range full {
					if !r.DigestOK {
						return false
					}
				}
				return true
			}(),
		}
		appendRaw(t, "policy_"+set+".jsonl", rec)
		t.Logf("%s: picked %s (wa %.2f) best %s (wa %.2f) default wa %.2f", w.name, pick.Name, full[pick.Name].WriteAmp, bestName, full[bestName].WriteAmp, full["tree-4k-f64"].WriteAmp)
	}
}

var _ = sha256.Sum256
