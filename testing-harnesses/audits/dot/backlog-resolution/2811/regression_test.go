package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io/fs"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"testing"
	"time"
)

func TestBacklogDurableVirtualTree2811(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	root := t.TempDir()
	s, e := OpenStore(root)
	must(e)
	must(s.CreateBucket("fixture"))
	must(s.KeepVersions("fixture"))
	hashes := []string{"678cd145fa3f38d7a72b3d9ff116bcc7cb617ea167329681420a3e94c10e6e2f", "7af05616cf462a3daa2ff43232ee8cc14ac80b4560ed35c04853cea4aa532fdb", "715d74634c72f1cf7d344bbc6ef16f546afe24fb661a635ab4fff649e7da6c93", "5ee4bb8ad13998a9d66b9e3500229c7978a09a52a3dc0c2f7974868515f035a5"}
	data := map[string][]byte{}
	pathOf := map[string]string{}
	var ops []FileTreeOp
	for i, h := range hashes {
		label := fmt.Sprintf("aligned-%d.h5", i)
		path := fmt.Sprintf("/source-%d", i)
		b, e := os.ReadFile(filepath.Join("/tmp/zs-resume/studies/2806/fixtures", label))
		must(e)
		if fmt.Sprintf("%x", sha256.Sum256(b)) != h {
			t.Fatal("actual source pin", label)
		}
		ent, e := s.PutObject("fixture", label, b, "application/x-hdf5", nil)
		must(e)
		src := ComposeSource{Bucket: "fixture", Key: label, Version: ent.manifestUUID, ETag: ent.etag}
		ops = append(ops, FileTreeOp{Op: "compose", Path: path, Ranges: []RootRange{{From: &src}}, SHA256: h})
		data[label] = b
		pathOf[label] = path
	}
	// Exact prior version remains source while current object changes.
	_, e = s.PutObject("fixture", "aligned-1.h5", []byte("different current source"), "", nil)
	must(e)
	descriptor, e := os.ReadFile("/tmp/zs-resume/studies/2808/fixtures/catalog-256.zvr")
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(descriptor)) != "8c9fc4685a87f4ce49edf864fd6cc98563c67bfa80da173131410c6796937499" {
		t.Fatal("compact descriptor pin")
	}
	ops = append(ops, FileTreeOp{Op: "put", Path: "/catalog.zvr", Data: descriptor})
	before, e := s.computeStats(statsScope{})
	must(e)
	disk := func() int64 {
		var n int64
		e := filepath.WalkDir(root, func(p string, d fs.DirEntry, e error) error {
			if e != nil {
				return e
			}
			if !d.IsDir() {
				n += allocatedBytes(p)
			}
			return nil
		})
		must(e)
		return n
	}
	physicalBefore := disk()
	id := newUUIDv7()
	at := time.Now()
	res, e := s.FileTreeApply(id, FileTreeApplyOptions{Create: true}, func(fn func(int, *FileTreeOp) error) error {
		for i := range ops {
			if e := fn(i+1, &ops[i]); e != nil {
				return e
			}
		}
		return nil
	})
	must(e)
	elapsed := time.Since(at)
	if res.Root == nil || res.Root.Gen != 1 || res.Operations != 5 {
		t.Fatal("view root create")
	}
	committed := res.Root.Commitment()
	after, e := s.computeStats(statsScope{})
	must(e)
	t.Logf("actual native existing tree-backed view root files5, source data already stored, unique reachable delta=%d file allocated delta=%d build=%s commitment=%x", after.UniqueReachableChunkBytes-before.UniqueReachableChunkBytes, disk()-physicalBefore, elapsed, committed)
	// Exact source file contents through immutable native tree before source retirement.
	r, e := s.FileTreeOpenReader(id, 1)
	must(e)
	for label, original := range data {
		f, e := r.Open(pathOf[label])
		must(e)
		b := make([]byte, len(original))
		n, e := f.ReadAt(b, 0)
		must(e)
		if n != len(b) || !bytes.Equal(b, original) {
			t.Fatal("native view independent source bytes", label)
		}
	}
	must(r.Close())
	// Actual retirement/GC of only our private ordinary fixture objects, not the tree.
	for label := range data {
		must(s.DeleteObject("fixture", label))
	}
	keep := 0
	p, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "fixture", KeepLast: &keep})
	must(e)
	must(s.ApplyHistoryPrune(&p))
	for label := range data {
		if _, _, e = s.HeadObject("fixture", label); e == nil {
			t.Fatal("ordinary current still visible")
		}
	}
	stats, e := s.computeStats(statsScope{bucket: "fixture"})
	must(e)
	if stats.CurrentObjectCount != 0 || stats.HistoricalVersionCount != 0 {
		t.Fatal("ordinary source history remains", stats.CurrentObjectCount, stats.HistoricalVersionCount)
	}
	gc, e := s.maintainOnline(t.Context(), MaintOptions{GC: true, Repack: true, Wait: time.Second, MaxSourcePacks: 64, MaxDeletes: 100000, TargetBytes: 1 << 20, MaxLivePercent: 90})
	must(e)
	if !gc.LiveSetOK {
		t.Fatal("native private GC proof")
	}
	must(s.Close())
	s, e = OpenStore(root)
	must(e)
	defer s.Close()
	got, e := s.FileTreeRootAt(id, 1)
	must(e)
	if got.Commitment() != committed {
		t.Fatal("view root commitment changed")
	}
	r, e = s.FileTreeOpenReader(id, 1)
	must(e)
	defer r.Close()
	f, e := r.Open("/catalog.zvr")
	must(e)
	raw := make([]byte, len(descriptor))
	n, e := f.ReadAt(raw, 0)
	must(e)
	if n != len(raw) || !bytes.Equal(raw, descriptor) {
		t.Fatal("root descriptor after retirement")
	}
	bound, e := decodeView2809(raw, data)
	must(e)
	handles := map[string]*FileTreeFileReader{}
	for label, path := range pathOf {
		f, e := r.Open(path)
		must(e)
		handles[label] = f
	}
	rng := rand.New(rand.NewPCG(2811, 7))
	random := make([]int, 1024)
	for i := range random {
		random[i] = rng.IntN(len(bound))
	}
	all := make([]int, len(bound))
	for i := range all {
		all[i] = i
	}
	for _, panel := range []struct {
		name string
		ids  []int
	}{{"random1024", random}, {"full", all}} {
		want := sha256.New()
		for _, i := range panel.ids {
			x := bound[i]
			want.Write(data[x.name][x.off : x.off+x.n])
		}
		for _, coalesce := range []bool{false, true} {
			s.purgeReadCaches()
			var m1, m2 runtime.MemStats
			runtime.ReadMemStats(&m1)
			at := time.Now()
			h := sha256.New()
			calls := 0
			var input int64
			for a := 0; a < len(panel.ids); a += 256 {
				ids := panel.ids[a:min(a+256, len(panel.ids))]
				order := make([]int, len(ids))
				for j := range order {
					order[j] = j
				}
				if coalesce {
					sort.Slice(order, func(i, j int) bool {
						x, y := bound[ids[order[i]]], bound[ids[order[j]]]
						if x.name != y.name {
							return x.name < y.name
						}
						return x.off < y.off
					})
				}
				streams := make([][]byte, len(ids))
				for lo := 0; lo < len(order); {
					x := bound[ids[order[lo]]]
					end := x.off + x.n
					hi := lo + 1
					for coalesce && hi < len(order) {
						y := bound[ids[order[hi]]]
						if y.name != x.name || y.off > end || max(end, y.off+y.n)-x.off > 64<<10 {
							break
						}
						end = max(end, y.off+y.n)
						hi++
					}
					buf := make([]byte, end-x.off)
					n, e := handles[x.name].ReadAt(buf, x.off)
					must(e)
					if n != len(buf) {
						t.Fatal("native root range")
					}
					for _, j := range order[lo:hi] {
						y := bound[ids[j]]
						streams[j] = buf[y.off-x.off : y.off-x.off+y.n]
					}
					calls++
					input += int64(n)
					lo = hi
				}
				for _, b := range streams {
					h.Write(b)
				}
			}
			elapsed := time.Since(at)
			runtime.ReadMemStats(&m2)
			if !bytes.Equal(h.Sum(nil), want.Sum(nil)) {
				t.Fatal("actual root view bytes after source GC")
			}
			t.Logf("actual native root-backed source view after ordinary history retirement and GC panel=%s coalesce=%t calls=%d input=%d wall=%s alloc=%d", panel.name, coalesce, calls, input, elapsed, m2.TotalAlloc-m1.TotalAlloc)
		}
	}
	verify, e := s.Verify(true)
	must(e)
	if !verify.OK() {
		t.Fatal(verify.Issues)
	}
}
