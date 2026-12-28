package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestBacklogNativeDatasetView2812(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	dir := "/tmp/zs-resume/studies/2806/fixtures"
	catalog, e := os.ReadFile(filepath.Join(dir, "catalog.json"))
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(catalog)) != "40a3fab20640d08c795a459d3d6025be7aa3b0a779c01b9f00feb14690a3295d" {
		t.Fatal("catalog pin")
	}
	root := t.TempDir()
	s, e := openStoreWith(root, true, nsCheckpointDefault(), true)
	must(e)
	must(s.CreateBucket("fixture"))
	must(s.KeepVersions("fixture"))
	hashes := []string{"678cd145fa3f38d7a72b3d9ff116bcc7cb617ea167329681420a3e94c10e6e2f", "7af05616cf462a3daa2ff43232ee8cc14ac80b4560ed35c04853cea4aa532fdb", "715d74634c72f1cf7d344bbc6ef16f546afe24fb661a635ab4fff649e7da6c93", "5ee4bb8ad13998a9d66b9e3500229c7978a09a52a3dc0c2f7974868515f035a5"}
	data := map[string][]byte{}
	bindings := map[string]ComposeSource{}
	for i, h := range hashes {
		label := fmt.Sprintf("aligned-%d.h5", i)
		b, e := os.ReadFile(filepath.Join(dir, label))
		must(e)
		if fmt.Sprintf("%x", sha256.Sum256(b)) != h {
			t.Fatal("source pin", label)
		}
		ent, e := s.PutObject("fixture", label, b, "application/x-hdf5", nil)
		must(e)
		data[label] = b
		bindings[label] = ComposeSource{Bucket: "fixture", Key: label, Version: ent.manifestUUID, ETag: ent.etag}
	}
	_, e = s.PutObject("fixture", "aligned-1.h5", []byte("later unrelated version"), "", nil)
	must(e)
	var doc struct {
		Refs map[string]json.RawMessage `json:"refs"`
	}
	must(json.Unmarshal(catalog, &doc))
	if len(doc.Refs) != 20077 {
		t.Fatal("actual entries", len(doc.Refs))
	}
	// Independent exact expected byte sequences from physical source offsets.
	want := map[string][]byte{}
	keys := []string{}
	for k, raw := range doc.Refs {
		var a []json.RawMessage
		if json.Unmarshal(raw, &a) == nil && len(a) == 3 {
			var label string
			var off, n int
			must(json.Unmarshal(a[0], &label))
			must(json.Unmarshal(a[1], &off))
			must(json.Unmarshal(a[2], &n))
			want[k] = data[label][off : off+n]
		} else {
			var x string
			if json.Unmarshal(raw, &x) == nil {
				want[k] = []byte(x)
			} else {
				want[k] = raw
			}
		}
		keys = append(keys, k)
	}
	sort.Strings(keys)
	disk := func() int64 {
		var n int64
		must(filepath.WalkDir(root, func(p string, d fs.DirEntry, e error) error {
			if e != nil {
				return e
			}
			if !d.IsDir() {
				n += allocatedBytes(p)
			}
			return nil
		}))
		return n
	}
	before, e := s.computeStats(statsScope{})
	must(e)
	phys := disk()
	id := newUUIDv7()
	start := time.Now()
	r, e := s.DatasetViewCreate(t.Context(), id, catalog, bindings)
	must(e)
	elapsed := time.Since(start)
	commit := r.Commitment()
	after, e := s.computeStats(statsScope{})
	must(e)
	t.Logf("actual aligned multi-file native view references=%d source bodies=4 additional reachable=%d allocated=%d create=%s", len(keys), after.UniqueReachableChunkBytes-before.UniqueReachableChunkBytes, disk()-phys, elapsed)
	if r.Gen != 1 {
		t.Fatal("initial gen")
	}
	if _, e = s.DatasetViewCreate(t.Context(), id, catalog, bindings); e == nil {
		t.Fatal("overwrote existing root")
	}
	// Invalid binding or out-of-range catalog never publishes.
	for _, bad := range [][]byte{[]byte(`{"x":["unknown",0,1]}`), []byte(`{"x":["aligned-0.h5",9223372036854775807,1]}`), []byte(`{"x":["aligned-0.h5",-1,1]}`)} {
		bid := newUUIDv7()
		if _, e = s.DatasetViewCreate(t.Context(), bid, bad, bindings); e == nil {
			t.Fatal("invalid catalog")
		}
		if _, e = s.FileTreeRootAt(bid, 0); !errors.Is(e, errNoSuchFileTree) {
			t.Fatal("partial publication", e)
		}
	}
	var wrong [32]byte
	wrong[0] = 1
	if _, e = s.DatasetViewOpen(id, 1, wrong); e == nil {
		t.Fatal("wrong commitment")
	}
	// Direct native source histories are retired only in our temporary fixture.
	for label := range data {
		must(s.DeleteObject("fixture", label))
	}
	keep := 0
	p, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "fixture", KeepLast: &keep})
	must(e)
	must(s.ApplyHistoryPrune(&p))
	stats, e := s.computeStats(statsScope{bucket: "fixture"})
	must(e)
	if stats.CurrentObjectCount != 0 || stats.HistoricalVersionCount != 0 {
		t.Fatal("source history was not retired")
	}
	gc, e := s.maintainOnline(t.Context(), MaintOptions{GC: true, Repack: true, Wait: time.Second, MaxSourcePacks: 64, MaxDeletes: 100000, TargetBytes: 1 << 20, MaxLivePercent: 90})
	must(e)
	if !gc.LiveSetOK {
		t.Fatal("GC live set")
	}
	must(s.Close())
	s, e = OpenStore(root)
	must(e)
	defer s.Close()
	v, e := s.DatasetViewOpen(id, 1, commit)
	must(e)
	defer v.Close()
	must(v.VerifyAll(t.Context()))
	if v.Root().Commitment() != commit || !sort.StringsAreSorted(v.Keys()) || len(v.Keys()) != len(keys) {
		t.Fatal("view root/key inventory")
	}
	for i, src := range v.Sources() {
		if src.SHA256 != hashes[i] || src.Source != bindings[src.Label] || src.Resolved.Version != bindings[src.Label].Version {
			t.Fatal("source receipt", src)
		}
	}
	rng := rand.New(rand.NewPCG(2812, 5))
	random := make([]string, 1024)
	for i := range random {
		random[i] = keys[rng.IntN(len(keys))]
	}
	for _, panel := range []struct {
		name string
		keys []string
	}{{"random1024", random}, {"full", keys}} {
		runtime.GC()
		var a, b runtime.MemStats
		runtime.ReadMemStats(&a)
		now := time.Now()
		i := 0
		var n int64
		must(v.ReadMany(t.Context(), panel.keys, func(k string, r io.Reader, size int64) error {
			got, e := io.ReadAll(r)
			if e != nil {
				return e
			}
			if k != panel.keys[i] || size != int64(len(want[k])) || !bytes.Equal(got, want[k]) {
				t.Fatalf("exact bytes/order %q", k)
			}
			i++
			n += size
			return nil
		}))
		runtime.ReadMemStats(&b)
		if i != len(panel.keys) {
			t.Fatal("missing output")
		}
		t.Logf("actual native durable virtual view panel=%s exact=%d logical=%d wall=%s allocation=%d", panel.name, i, n, time.Since(now), b.TotalAlloc-a.TotalAlloc)
	}
	called := false
	if e = v.ReadMany(t.Context(), []string{keys[0], "not-present"}, func(string, io.Reader, int64) error { called = true; return nil }); !errors.Is(e, fs.ErrNotExist) || called {
		t.Fatal("unknown key precheck", e)
	}
	// Concurrent immutable reads exercise independent request buffers and reader locks.
	var wg sync.WaitGroup
	for j := 0; j < 4; j++ {
		wg.Add(1)
		go func(q []string) {
			defer wg.Done()
			if err := v.ReadMany(t.Context(), q, func(k string, r io.Reader, _ int64) error {
				b, e := io.ReadAll(r)
				if e != nil {
					return e
				}
				if !bytes.Equal(b, want[k]) {
					return errors.New("concurrent exact read")
				}
				return nil
			}); err != nil {
				t.Error(err)
			}
		}(random[j*64 : (j+1)*64])
	}
	wg.Wait()
	must(v.Close())
	verified, e := s.Verify(true)
	must(e)
	if !verified.OK() {
		t.Fatal(verified.Issues)
	}
}

func TestBacklogDatasetViewBoundaries2812(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	// Actual typed source tree and inline catalog, no original object source.
	source := newUUIDv7()
	b := bytes.Repeat([]byte("source-data-"), 10000)
	res, e := s.FileTreeApply(source, FileTreeApplyOptions{Create: true}, func(fn func(int, *FileTreeOp) error) error { return fn(1, &FileTreeOp{Op: "put", Path: "/a", Data: b}) })
	must(e)
	src := ComposeSource{Tree: source, Generation: res.Root.Gen, Commitment: fmt.Sprintf("%x", res.Root.Commitment()), Path: "/a"}
	catalog := []byte(`{"whole":["local"],"first":["local",0,123],"touch":["local",123,53],"overlap":["local",100,150],"zero":["local",120000,0],"inline":"hello","empty":"","encoded":"base64:AAEC"}`)
	id := newUUIDv7()
	r, e := s.DatasetViewCreate(t.Context(), id, catalog, map[string]ComposeSource{"local": src})
	must(e)
	v, e := s.DatasetViewOpen(id, 1, r.Commitment())
	must(e)
	defer v.Close()
	must(v.VerifyAll(t.Context()))
	want := map[string][]byte{"whole": b, "first": b[:123], "touch": b[123:176], "overlap": b[100:250], "zero": {}, "inline": []byte("hello"), "empty": {}, "encoded": {0, 1, 2}}
	keys := []string{}
	for i := 0; i < 50; i++ {
		keys = append(keys, "overlap", "first", "touch", "first", "empty", "encoded")
	}
	keys = append(keys, "whole", "zero", "inline")
	i := 0
	must(v.ReadMany(t.Context(), keys, func(k string, r io.Reader, n int64) error {
		got, e := io.ReadAll(r)
		if e != nil {
			return e
		}
		if k != keys[i] || n != int64(len(want[k])) || !bytes.Equal(got, want[k]) {
			t.Fatal("order/edge", i, k, n)
		}
		i++
		return nil
	}))
	if i != len(keys) {
		t.Fatal("missing")
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if e = v.ReadMany(ctx, keys, func(string, io.Reader, int64) error { t.Fatal("canceled output"); return nil }); !errors.Is(e, context.Canceled) {
		t.Fatal(e)
	}
	if _, e = s.DatasetViewCreate(ctx, newUUIDv7(), catalog, map[string]ComposeSource{"local": src}); !errors.Is(e, context.Canceled) {
		t.Fatal(e)
	}
	stop := errors.New("consumer stopped")
	if e = v.ReadMany(t.Context(), keys, func(string, io.Reader, int64) error { return stop }); !errors.Is(e, stop) {
		t.Fatal(e)
	}
	// An unrelated ordinary tree is not a view.
	if _, e = s.DatasetViewOpen(source, 1, res.Root.Commitment()); e == nil {
		t.Fatal("ordinary tree opened as view")
	}
}

// Invoke actual dataset dispatch in a fresh process; the parent does not share
// Store state, file descriptors or Go globals across CLI operations.
func TestBacklogDatasetViewCLIHelper2814(t *testing.T) {
	if os.Getenv("ZERO_VIEW_CLI_2814") != "1" {
		return
	}
	args := os.Args
	sep := 0
	for i, a := range args {
		if a == "--" {
			sep = i + 1
			break
		}
	}
	if sep == 0 {
		os.Exit(97)
	}
	runDataset(args[sep:])
	os.Exit(0)
}

func TestBacklogDatasetViewCLI2814(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	root := t.TempDir()
	s, e := OpenStore(root)
	must(e)
	must(s.CreateBucket("data"))
	b := bytes.Repeat([]byte("test data "), 10000)
	ent, e := s.PutObject("data", "obj", b, "", nil)
	must(e)
	must(s.Close())
	cat := filepath.Join(t.TempDir(), "catalog.json")
	bind := filepath.Join(t.TempDir(), "bindings.json")
	must(os.WriteFile(cat, []byte(`{"a":["source",3,70000],"b":"hello","empty":["source",100000,0]}`), 0600))
	bindings, _ := json.Marshal(map[string]ComposeSource{"source": {Bucket: "data", Key: "obj", Version: ent.manifestUUID, ETag: ent.etag}})
	must(os.WriteFile(bind, bindings, 0600))
	run := func(args ...string) ([]byte, error) {
		c := exec.Command(os.Args[0], append([]string{"-test.run=^TestBacklogDatasetViewCLIHelper2814$", "--"}, args...)...)
		c.Env = append(os.Environ(), "ZERO_VIEW_CLI_2814=1")
		var stderr bytes.Buffer
		c.Stderr = &stderr
		out, e := c.Output()
		if e != nil {
			return out, fmt.Errorf("%w: %s", e, stderr.String())
		}
		return out, nil
	}
	out, e := run("view-create", "-store", root, "-bindings", bind, cat)
	must(e)
	var rec struct {
		Tree       string
		Generation uint64
		Commitment string
		Keys       []string
		Sources    []DatasetViewSource
		Verified   bool
	}
	must(json.Unmarshal(out, &rec))
	if rec.Generation != 1 || rec.Tree == "" || len(rec.Commitment) != 64 {
		t.Fatal("create receipt", string(out))
	}
	args := []string{"-store", root, "-tree", rec.Tree, "-gen", "1", "-commitment", rec.Commitment}
	out, e = run(append([]string{"view-list"}, args...)...)
	must(e)
	must(json.Unmarshal(out, &rec))
	if len(rec.Keys) != 3 || len(rec.Sources) != 1 || rec.Sources[0].Resolved.Version != ent.manifestUUID {
		t.Fatal("list receipt", string(out))
	}
	out, e = run(append(append([]string{"view-cat"}, args...), "a")...)
	must(e)
	if !bytes.Equal(out, b[3:70003]) {
		t.Fatal("CLI exact binary")
	}
	out, e = run(append(append([]string{"view-cat"}, args...), "empty")...)
	must(e)
	if len(out) != 0 {
		t.Fatal("CLI empty")
	}
	out, e = run(append([]string{"view-verify"}, args...)...)
	must(e)
	must(json.Unmarshal(out, &rec))
	if !rec.Verified {
		t.Fatal("verify receipt")
	}
	out, e = run(append(append([]string{"view-cat"}, args...), "missing")...)
	if e == nil || len(out) != 0 {
		t.Fatal("unknown CLI key", e)
	}
	t.Logf("actual separate stopped-store CLI creates, reopens, lists, streams70000 exact bytes and empty range, verifies and refuses unknown key")
	out, e = run("view-create", "-store", root, "-bindings", bind, "-projected", cat)
	must(e)
	must(json.Unmarshal(out, &rec))
	pargs := []string{"-store", root, "-tree", rec.Tree, "-gen", "1", "-commitment", rec.Commitment}
	out, e = run(append([]string{"view-list"}, pargs...)...)
	must(e)
	must(json.Unmarshal(out, &rec))
	if len(rec.Sources) != 1 || !rec.Sources[0].Projected || len(rec.Sources[0].Projection) != 1 || rec.Sources[0].Projection[0].Length != 70000 {
		t.Fatal("CLI projected receipt", string(out))
	}
	out, e = run(append(append([]string{"view-cat"}, pargs...), "a")...)
	must(e)
	if !bytes.Equal(out, b[3:70003]) {
		t.Fatal("CLI projected exact")
	}
	out, e = run(append([]string{"view-verify"}, pargs...)...)
	must(e)
	must(json.Unmarshal(out, &rec))
	if !rec.Verified {
		t.Fatal("CLI projected verify")
	}

}

func TestBacklogDatasetViewCatalogEncoding2818(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	root := t.TempDir()
	s, e := OpenStore(root)
	must(e)
	defer s.Close()
	// Old plain version1 descriptor and original catalog bytes from previous API.
	old := []byte(`{"old":"exact"}`)
	d := datasetViewDescriptor{Version: 1, CatalogSHA256: fmt.Sprintf("%x", sha256.Sum256(old))}
	desc, e := json.Marshal(d)
	must(e)
	mk := func(path string, body, meta []byte) *FileTreeRoot {
		id := newUUIDv7()
		res, e := s.FileTreeApply(id, FileTreeApplyOptions{Create: true}, func(fn func(int, *FileTreeOp) error) error {
			if e := fn(1, &FileTreeOp{Op: "put", Path: path, Data: body}); e != nil {
				return e
			}
			return fn(2, &FileTreeOp{Op: "put", Path: "/view.json", Data: meta})
		})
		must(e)
		return res.Root
	}
	r := mk("/catalog.json", old, desc)
	v, e := s.DatasetViewOpen(r.Tree, r.Gen, r.Commitment())
	must(e)
	must(v.ReadMany(t.Context(), []string{"old"}, func(_ string, rd io.Reader, n int64) error {
		b, e := io.ReadAll(rd)
		if string(b) != "exact" || n != 5 {
			t.Fatal("legacy catalog")
		}
		return e
	}))
	must(v.Close())
	// Small plain, typical compressible native metadata and spill-size exact catalog.
	for _, sz := range []int{3, 128 << 10, 9 << 20} {
		val := strings.Repeat("a", sz)
		raw, e := json.Marshal(map[string]string{"k": val})
		must(e)
		r, e := s.DatasetViewCreate(t.Context(), newUUIDv7(), raw, nil)
		must(e)
		tree, e := s.FileTreeOpenReader(r.Tree, r.Gen)
		must(e)
		f, e := tree.Open("/view.json")
		must(e)
		meta, e := io.ReadAll(io.NewSectionReader(f, 0, f.Info.Size))
		must(e)
		var got datasetViewDescriptor
		must(json.Unmarshal(meta, &got))
		want := "gzip"
		path := "/catalog.json.gz"
		if sz < 16<<10 {
			want = ""
			path = "/catalog.json"
		}
		if got.CatalogEncoding != want || got.CatalogSHA256 != fmt.Sprintf("%x", sha256.Sum256(raw)) {
			t.Fatal("selection/identity", sz, got)
		}
		f, e = tree.Open(path)
		must(e)
		body, e := io.ReadAll(io.NewSectionReader(f, 0, f.Info.Size))
		must(e)
		if want != "" {
			body, e = datasetViewUngzip(body)
			must(e)
		}
		if !bytes.Equal(body, raw) {
			t.Fatal("exact original catalog", sz)
		}
		must(tree.Close())
		v, e := s.DatasetViewOpen(r.Tree, r.Gen, r.Commitment())
		must(e)
		must(v.ReadMany(t.Context(), []string{"k"}, func(_ string, rd io.Reader, n int64) error {
			b, e := io.ReadAll(rd)
			if n != int64(sz) || string(b) != val {
				t.Fatal("exact inline")
			}
			return e
		}))
		must(v.Close())
		t.Logf("automatic catalog representation original=%d encoding=%q stored=%d exact original digest", len(raw), want, f.Info.Size)
	}
	// Saved exact JSON with gzip encoding, a single complete member is required.
	var z bytes.Buffer
	w := gzip.NewWriter(&z)
	_, e = w.Write(old)
	must(e)
	must(w.Close())
	d.CatalogEncoding = "gzip"
	desc, e = json.Marshal(d)
	must(e)
	for _, b := range [][]byte{append(bytes.Clone(z.Bytes()), 0), append(bytes.Clone(z.Bytes()), z.Bytes()...), z.Bytes()[:z.Len()-2]} {
		r := mk("/catalog.json.gz", b, desc)
		if _, e = s.DatasetViewOpen(r.Tree, r.Gen, r.Commitment()); e == nil {
			t.Fatal("invalid complete gzip accepted")
		}
	}
	// Temporary compression spill is never retained after successful creation.
	entries, e := os.ReadDir(filepath.Join(root, "tmp"))
	must(e)
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), "dataset-catalog-") {
			t.Fatal("temporary catalog left behind")
		}
	}
}

func TestBacklogSparseDatasetView2823(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	dir := "/tmp/zs-resume/studies/2806/fixtures"
	raw, e := os.ReadFile(filepath.Join(dir, "catalog.json"))
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != "40a3fab20640d08c795a459d3d6025be7aa3b0a779c01b9f00feb14690a3295d" {
		t.Fatal("real source catalog")
	}
	refs, e := datasetCatalog(raw)
	must(e)
	root := t.TempDir()
	s, e := openStoreWith(root, true, nsCheckpointDefault(), true)
	must(e)
	must(s.CreateBucket("fixture"))
	must(s.KeepVersions("fixture"))
	hashes := []string{"678cd145fa3f38d7a72b3d9ff116bcc7cb617ea167329681420a3e94c10e6e2f", "7af05616cf462a3daa2ff43232ee8cc14ac80b4560ed35c04853cea4aa532fdb", "715d74634c72f1cf7d344bbc6ef16f546afe24fb661a635ab4fff649e7da6c93", "5ee4bb8ad13998a9d66b9e3500229c7978a09a52a3dc0c2f7974868515f035a5"}
	data := map[string][]byte{}
	bindings := map[string]ComposeSource{}
	for i, h := range hashes {
		label := fmt.Sprintf("aligned-%d.h5", i)
		b, e := os.ReadFile(filepath.Join(dir, label))
		must(e)
		if fmt.Sprintf("%x", sha256.Sum256(b)) != h {
			t.Fatal("real source hash")
		}
		data[label] = b
		ent, e := s.PutObject("fixture", label, b, "", nil)
		must(e)
		bindings[label] = ComposeSource{Bucket: "fixture", Key: label, Version: ent.manifestUUID, ETag: ent.etag}
	}
	rng := rand.New(rand.NewPCG(2820, 11))
	cat := map[string]any{}
	expected := map[string][]byte{}
	coverage := map[string][][2]int64{}
	for _, r := range refs {
		if r.url == "" {
			cat[r.key] = string(r.data)
			expected[r.key] = r.data
			continue
		}
		if rng.IntN(100) != 0 {
			continue
		}
		cat[r.key] = []any{r.url, r.off, r.n}
		expected[r.key] = data[r.url][r.off : r.off+r.n]
		coverage[r.url] = append(coverage[r.url], [2]int64{r.off, r.off + r.n})
	}
	catalog, e := json.Marshal(cat)
	must(e)
	disk := func() int64 {
		var n int64
		must(filepath.WalkDir(root, func(p string, d fs.DirEntry, e error) error {
			if e != nil {
				return e
			}
			if !d.IsDir() {
				n += allocatedBytes(p)
			}
			return nil
		}))
		return n
	}
	initial := disk()
	id := newUUIDv7()
	r, e := s.DatasetViewCreateProjected(t.Context(), id, catalog, bindings)
	must(e)
	additional := disk() - initial
	for label := range data {
		must(s.DeleteObject("fixture", label))
	}
	keep := 0
	p, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "fixture", KeepLast: &keep})
	must(e)
	must(s.ApplyHistoryPrune(&p))
	gc, e := s.maintainOnline(t.Context(), MaintOptions{GC: true, Repack: true, Wait: time.Second, MaxSourcePacks: 64, MaxDeletes: 100000, TargetBytes: 1 << 20, MaxLivePercent: 90})
	must(e)
	if !gc.LiveSetOK {
		t.Fatal("live proof")
	}
	st, e := s.computeStats(statsScope{})
	must(e)
	physical := disk()
	must(s.Close())
	s, e = OpenStore(root)
	must(e)
	defer s.Close()
	v, e := s.DatasetViewOpen(id, r.Gen, r.Commitment())
	must(e)
	defer v.Close()
	must(v.VerifyAll(t.Context()))
	keys := v.Keys()
	i := 0
	must(v.ReadMany(t.Context(), keys, func(key string, r io.Reader, n int64) error {
		b, e := io.ReadAll(r)
		if e != nil {
			return e
		}
		if key != keys[i] || n != int64(len(expected[key])) || !bytes.Equal(b, expected[key]) {
			t.Fatal("selected actual view", key)
		}
		i++
		return nil
	}))
	for i, src := range v.Sources() {
		if !src.Projected || src.SHA256 != hashes[i] || src.Resolved.Version != bindings[src.Label].Version {
			t.Fatal("source provenance", src)
		}
		f, e := v.tree.Open(datasetViewSourcePath(i))
		must(e)
		b, e := io.ReadAll(io.NewSectionReader(f, 0, f.Info.Size))
		must(e)
		want := make([]byte, len(data[src.Label]))
		for _, p := range coverage[src.Label] {
			copy(want[p[0]:p[1]], data[src.Label][p[0]:p[1]])
		}
		if !bytes.Equal(b, want) {
			t.Fatal("whole sparse projection exact", src.Label)
		}
	}
	// A caller cannot modify the held reader's digest receipts through Sources.
	exposed := v.Sources()
	exposed[0].Projection[0].SHA256 = "not a digest"
	must(v.VerifyAll(t.Context()))
	checked, e := s.Verify(true)
	must(e)
	if !checked.OK() {
		t.Fatal(checked.Issues)
	}
	t.Logf("actual native projected view selected=%d including metadata, original source lineage and exact ranges, extra allocated=%d post-retirement reachable=%d actual allocated=%d", len(keys), additional, st.UniqueReachableChunkBytes, physical)
}

func TestBacklogHugeProjectedDatasetView2823(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	const size = int64(1) << 40
	vol, e := s.VolumeCreate(size, VolumeGeometry{Block: 4096, Fanout: 64})
	must(e)
	w, e := s.VolumeOpenWriter(vol.Volume, vol.Gen)
	must(e)
	a := bytes.Repeat([]byte{17}, 4096)
	b := bytes.Repeat([]byte{29}, 4096)
	_, e = w.WriteAt(a, 8192)
	must(e)
	_, e = w.WriteAt(b, size-4096)
	must(e)
	vol, e = w.Commit()
	must(e)
	must(w.Close())
	src := ComposeSource{Volume: vol.Volume, Generation: vol.Gen, Commitment: fmt.Sprintf("%x", vol.commit)}
	catalog := []byte(fmt.Sprintf(`{"zero":["volume",%d,0],"first":["volume",8192,4096],"last":["volume",%d,4096],"overlap":["volume",8200,16]}`, size, size-4096))
	id := newUUIDv7()
	start := time.Now()
	root, e := s.DatasetViewCreateProjected(t.Context(), id, catalog, map[string]ComposeSource{"volume": src})
	must(e)
	v, e := s.DatasetViewOpen(id, root.Gen, root.Commitment())
	must(e)
	defer v.Close()
	must(v.VerifyAll(t.Context()))
	receipt := v.Sources()[0]
	if !receipt.Projected || receipt.SHA256 != "" || receipt.Resolved.Size != size || receipt.Resolved.Commitment != src.Commitment || len(receipt.Projection) != 2 {
		t.Fatal("huge typed source receipt", receipt)
	}
	f, e := v.tree.Open(datasetViewSourcePath(0))
	must(e)
	if f.Info.Size != size {
		t.Fatal("logical size")
	}
	want := map[string][]byte{"first": a, "last": b, "overlap": a[8:24], "zero": {}}
	must(v.ReadMany(t.Context(), []string{"first", "zero", "last", "overlap"}, func(k string, r io.Reader, n int64) error {
		got, e := io.ReadAll(r)
		if e != nil {
			return e
		}
		if !bytes.Equal(got, want[k]) || n != int64(len(want[k])) {
			t.Fatal("large sparse read", k)
		}
		return nil
	}))
	// Alter a disposable later descriptor's coverage, not the original immutable generation.
	file, e := v.tree.Open("/view.json")
	must(e)
	raw, e := io.ReadAll(io.NewSectionReader(file, 0, file.Info.Size))
	must(e)
	var d datasetViewDescriptor
	must(json.Unmarshal(raw, &d))
	d.Sources[0].Projection[0].Length--
	bad, e := json.Marshal(d)
	must(e)
	changed, e := s.FileTreeApply(id, FileTreeApplyOptions{Expect: root.Gen}, func(fn func(int, *FileTreeOp) error) error {
		return fn(1, &FileTreeOp{Op: "put", Path: "/view.json", Data: bad})
	})
	must(e)
	if _, e = s.DatasetViewOpen(id, changed.Root.Gen, changed.Root.Commitment()); e == nil {
		t.Fatal("unmatched selected coverage accepted")
	}
	must(v.VerifyAll(t.Context()))
	t.Logf("native1TiB sparse typed source, two4096B selected extents only, source commitment pinned, completed without whole logical hash in %s", time.Since(start))
}

func TestBacklogNativeDatasetBatch2827(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	dir := "/tmp/zs-resume/studies/2806/fixtures"
	catalog, e := os.ReadFile(filepath.Join(dir, "catalog.json"))
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(catalog)) != "40a3fab20640d08c795a459d3d6025be7aa3b0a779c01b9f00feb14690a3295d" {
		t.Fatal("catalog identity")
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	must(s.CreateBucket("fixture"))
	bindings := map[string]ComposeSource{}
	for i, h := range []string{"678cd145fa3f38d7a72b3d9ff116bcc7cb617ea167329681420a3e94c10e6e2f", "7af05616cf462a3daa2ff43232ee8cc14ac80b4560ed35c04853cea4aa532fdb", "715d74634c72f1cf7d344bbc6ef16f546afe24fb661a635ab4fff649e7da6c93", "5ee4bb8ad13998a9d66b9e3500229c7978a09a52a3dc0c2f7974868515f035a5"} {
		label := fmt.Sprintf("aligned-%d.h5", i)
		b, e := os.ReadFile(filepath.Join(dir, label))
		must(e)
		if fmt.Sprintf("%x", sha256.Sum256(b)) != h {
			t.Fatal("actual source identity")
		}
		ent, e := s.PutObject("fixture", label, b, "", nil)
		must(e)
		bindings[label] = ComposeSource{Bucket: "fixture", Key: label, Version: ent.manifestUUID, ETag: ent.etag}
	}
	root, e := s.DatasetViewCreate(t.Context(), newUUIDv7(), catalog, bindings)
	must(e)
	v, e := s.DatasetViewOpen(root.Tree, root.Gen, root.Commitment())
	must(e)
	defer v.Close()
	keys := v.Keys()
	path := "/tmp/zs-resume/studies/2827/fixtures/batch.bin"
	f, e := os.Create(path)
	must(e)
	buf := bufio.NewWriterSize(f, 256<<10)
	all := sha256.New()
	w := io.MultiWriter(buf, all)
	start := time.Now()
	must(v.WriteBatch(t.Context(), keys, w))
	must(buf.Flush())
	must(f.Close())
	elapsed := time.Since(start)
	var payload int64
	for _, r := range mustDatasetRefs2827(t, catalog) {
		if r.url == "" {
			payload += int64(len(r.data))
		} else {
			payload += r.n
		}
	}
	count := len(keys)
	commit := root.Commitment()
	info, e := os.Stat(path)
	must(e)
	t.Logf("native exact full virtual batch keys=%d payload=%d wire=%d overhead=%d wall=%s wireSHA=%x commitment=%x", count, payload, info.Size(), info.Size()-payload, elapsed, all.Sum(nil), commit)
	// Native callback order includes exact repeated keys; unknown before any output.
	var seen [][]byte
	must(v.ReadMany(t.Context(), []string{keys[2], keys[0], keys[2]}, func(_ string, r io.Reader, _ int64) error { b, e := io.ReadAll(r); seen = append(seen, b); return e }))
	if len(seen) != 3 || !bytes.Equal(seen[0], seen[2]) {
		t.Fatal("duplicates")
	}
}
func mustDatasetRefs2827(t *testing.T, b []byte) []datasetRef {
	r, e := datasetCatalog(b)
	if e != nil {
		t.Fatal(e)
	}
	return r
}

func TestBacklogDatasetBatchCLI2827(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	root := t.TempDir()
	s, e := OpenStore(root)
	must(e)
	cat := []byte(`{"a":"abc","b":"base64:AAEC","zero":""}`)
	tree, e := s.DatasetViewCreate(t.Context(), newUUIDv7(), cat, nil)
	must(e)
	must(s.Close())
	run := func(keys string) ([]byte, error) {
		argv := []string{"-test.run=^TestBacklogDatasetViewCLIHelper2814$", "--", "view-batch", "-store", root, "-tree", tree.Tree, "-gen", "1", "-commitment", fmt.Sprintf("%x", tree.Commitment()), "-"}
		c := exec.Command(os.Args[0], argv...)
		c.Env = append(os.Environ(), "ZERO_VIEW_CLI_2814=1")
		c.Stdin = strings.NewReader(keys)
		var errbuf bytes.Buffer
		c.Stderr = &errbuf
		out, e := c.Output()
		if e != nil {
			return out, fmt.Errorf("%w: %s", e, errbuf.String())
		}
		return out, nil
	}
	out, e := run(`["b","zero","a","b"]`)
	must(e)
	r := bytes.NewReader(out)
	header := make([]byte, 36)
	_, e = io.ReadFull(r, header)
	must(e)
	if string(header[:4]) != "ZDV1" || [32]byte(header[4:]) != tree.Commitment() {
		t.Fatal("root wire identity")
	}
	n, e := binary.ReadUvarint(r)
	must(e)
	if n != 4 {
		t.Fatal("record count", n)
	}
	for i, key := range []string{"b", "zero", "a", "b"} {
		n, e := binary.ReadUvarint(r)
		must(e)
		k := make([]byte, n)
		_, e = io.ReadFull(r, k)
		must(e)
		n, e = binary.ReadUvarint(r)
		must(e)
		b := make([]byte, n)
		_, e = io.ReadFull(r, b)
		must(e)
		var sum [32]byte
		_, e = io.ReadFull(r, sum[:])
		must(e)
		want := map[string][]byte{"b": {0, 1, 2}, "zero": {}, "a": []byte("abc")}
		if string(k) != key || !bytes.Equal(b, want[key]) || sum != sha256.Sum256(b) {
			t.Fatal("frame", i)
		}
	}
	if r.Len() != 0 {
		t.Fatal("trailing bytes")
	}
	for _, keys := range []string{`["a","unknown"]`, `null`, `["a"] trailing`, `{"a":1}`} {
		out, e := run(keys)
		if e == nil || len(out) != 0 {
			t.Fatal("bad batch emitted", keys, e)
		}
	}
	out, e = run(`[]`)
	must(e)
	if len(out) != 37 || out[36] != 0 {
		t.Fatal("empty exact batch")
	}
	t.Logf("actual separate-process local ZDV1 CLI, duplicate/empty/binary ordering and SHA exact, malformed/unknown zero-output refusal")
}

func TestBacklogCaptureDatasetBinding2833(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	dir := "/tmp/zs-resume/studies/2806/fixtures"
	catalog, e := os.ReadFile(filepath.Join(dir, "catalog.json"))
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(catalog)) != "40a3fab20640d08c795a459d3d6025be7aa3b0a779c01b9f00feb14690a3295d" {
		t.Fatal("exact source catalog")
	}
	hashes := []string{"678cd145fa3f38d7a72b3d9ff116bcc7cb617ea167329681420a3e94c10e6e2f", "7af05616cf462a3daa2ff43232ee8cc14ac80b4560ed35c04853cea4aa532fdb", "715d74634c72f1cf7d344bbc6ef16f546afe24fb661a635ab4fff649e7da6c93", "5ee4bb8ad13998a9d66b9e3500229c7978a09a52a3dc0c2f7974868515f035a5"}
	data := map[string][]byte{}
	for i, h := range hashes {
		label := fmt.Sprintf("aligned-%d.h5", i)
		b, e := os.ReadFile(filepath.Join(dir, label))
		must(e)
		if fmt.Sprintf("%x", sha256.Sum256(b)) != h {
			t.Fatal("actual source pin")
		}
		data[label] = b
	}
	home := t.TempDir()
	s, e := openStoreWith(home, true, nsCheckpointDefault(), true)
	must(e)
	must(s.CreateBucket("fixture"))
	must(s.KeepVersions("fixture"))
	_, e = s.PutObject("fixture", "aligned-0.h5", data["aligned-0.h5"], "", nil)
	must(e)
	tid := newUUIDv7()
	tree, e := s.FileTreeApply(tid, FileTreeApplyOptions{Create: true}, func(fn func(int, *FileTreeOp) error) error {
		if e := fn(1, &FileTreeOp{Op: "put", Path: "/aligned-1.h5", Data: data["aligned-1.h5"]}); e != nil {
			return e
		}
		return fn(2, &FileTreeOp{Op: "put", Path: "/aligned-3.h5", Data: data["aligned-3.h5"]})
	})
	must(e)
	source := data["aligned-2.h5"]
	size := int64((len(source) + 4095) &^ 4095)
	vol, e := s.VolumeCreate(size, VolumeGeometry{Block: 4096, Fanout: 64})
	must(e)
	vw, e := s.VolumeOpenWriter(vol.Volume, vol.Gen)
	must(e)
	n, e := vw.WriteAt(source, 0)
	must(e)
	if n != len(source) {
		t.Fatal("source volume")
	}
	vol, e = vw.Commit()
	must(e)
	must(vw.Close())
	req := CaptureRequest{Version: captureVersion, Series: newUUIDv7(), New: true, Operation: newUUIDv7(), Name: "scientific-source-cut", Members: []CaptureMember{{Name: "object", Kind: "snapshot", Bucket: "fixture"}, {Name: "files", Kind: "tree", ID: tid}, {Name: "volume", Kind: "volume", ID: vol.Volume}}}
	cap, e := s.CaptureTake(req, nil)
	must(e)
	record, e := s.FileTreeOpenReader(cap.Series, cap.Generation)
	must(e)
	cr, e := captureRecordOf(record)
	must(e)
	if fmt.Sprintf("%x", record.Root().Commitment()) != cap.Commitment {
		t.Fatal("capture root commitment")
	}
	members := map[string]CaptureMember{}
	for _, m := range cr.Members {
		members[m.Name] = m
	}
	f, e := record.Open(captureFile)
	must(e)
	originalRecord, e := io.ReadAll(io.NewSectionReader(f, 0, f.Info.Size))
	must(e)
	must(record.Close())
	expected, e := decodeHexSHA256(cap.Commitment)
	must(e)
	// Changes to all live source abstractions after capture must not leak.
	_, e = s.PutObject("fixture", "aligned-0.h5", []byte("later object"), "", nil)
	must(e)
	_, e = s.FileTreeApply(tid, FileTreeApplyOptions{Expect: tree.Root.Gen}, func(fn func(int, *FileTreeOp) error) error {
		if e := fn(1, &FileTreeOp{Op: "put", Path: "/aligned-1.h5", Data: []byte("later tree A")}); e != nil {
			return e
		}
		return fn(2, &FileTreeOp{Op: "put", Path: "/aligned-3.h5", Data: []byte("later tree B")})
	})
	must(e)
	vw, e = s.VolumeOpenWriter(vol.Volume, vol.Gen)
	must(e)
	_, e = vw.WriteAt(bytes.Repeat([]byte{99}, 4096), 0)
	must(e)
	_, e = vw.Commit()
	must(e)
	must(vw.Close())
	bindings := map[string]DatasetViewCaptureBinding{
		"aligned-0.h5": {Member: "object", Key: "aligned-0.h5"},
		"aligned-1.h5": {Member: "files", Path: "/aligned-1.h5"},
		"aligned-2.h5": {Member: "volume"},
		"aligned-3.h5": {Member: "files", Path: "/aligned-3.h5"},
	}
	badID := newUUIDv7()
	var wrong [32]byte
	wrong[0] = 1
	if _, e = s.DatasetViewCreateFromCapture(t.Context(), badID, cap.Series, cap.Generation, wrong, catalog, bindings, true); e == nil {
		t.Fatal("wrong capture commitment")
	}
	if _, e = s.FileTreeRootAt(badID, 0); !errors.Is(e, errNoSuchFileTree) {
		t.Fatal("partial wrong commitment")
	}
	badID = newUUIDv7()
	if _, e = s.DatasetViewCreateFromCapture(t.Context(), badID, cap.Series, cap.Generation, expected, []byte(`{"x":["source",0,1]}`), map[string]DatasetViewCaptureBinding{"source": {Member: "missing"}}, true); e == nil {
		t.Fatal("missing member accepted")
	}
	if _, e = s.FileTreeRootAt(badID, 0); !errors.Is(e, errNoSuchFileTree) {
		t.Fatal("partial bad member")
	}
	badID = newUUIDv7()
	if _, e = s.DatasetViewCreateFromCapture(t.Context(), badID, cap.Series, cap.Generation, expected, []byte(`{"x":["source",0,1]}`), map[string]DatasetViewCaptureBinding{"source": {Member: "volume", Path: "wrong"}}, true); e == nil {
		t.Fatal("invalid volume binding")
	}
	if _, e = s.FileTreeRootAt(badID, 0); !errors.Is(e, errNoSuchFileTree) {
		t.Fatal("partial bad binding")
	}
	// Explicit subset capture binding does not need to select all members.
	subset, e := s.DatasetViewCreateFromCapture(t.Context(), newUUIDv7(), cap.Series, cap.Generation, expected, []byte(`{"x":["source",0,17]}`), map[string]DatasetViewCaptureBinding{"source": {Member: "files", Path: "/aligned-1.h5"}}, true)
	must(e)
	sub, e := s.DatasetViewOpen(subset.Tree, subset.Gen, subset.Commitment())
	must(e)
	must(sub.ReadMany(t.Context(), []string{"x"}, func(_ string, r io.Reader, n int64) error {
		b, e := io.ReadAll(r)
		if n != 17 || !bytes.Equal(b, data["aligned-1.h5"][:17]) {
			t.Fatal("exact selected subset")
		}
		return e
	}))
	must(sub.Close())
	start := time.Now()
	viewRoot, e := s.DatasetViewCreateFromCapture(t.Context(), newUUIDv7(), cap.Series, cap.Generation, expected, catalog, bindings, true)
	must(e)
	build := time.Since(start)
	// Drop only our original private capture and old source generations.
	_, e = s.CaptureDelete(cap.Series)
	must(e)
	if _, e = s.CaptureAt(cap.Series, cap.Generation, true); e == nil {
		t.Fatal("capture still retained")
	}
	if _, e = s.FileTreeRetain(tid, 1); e != nil {
		t.Fatal(e)
	}
	if _, e = s.VolumeRetain(vol.Volume, 1); e != nil {
		t.Fatal(e)
	}
	if _, e = s.FileTreeRootAt(tid, members["files"].Generation); e == nil {
		t.Fatal("old tree still retained")
	}
	if _, e = s.VolumeRootAt(vol.Volume, members["volume"].Generation); e == nil {
		t.Fatal("old volume still retained")
	}
	if _, e = s.readSnapshot(members["object"].ID); e == nil {
		must(s.dropSnapshot(members["object"].ID))
	}
	must(s.DeleteObject("fixture", "aligned-0.h5"))
	keep := 0
	p, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "fixture", KeepLast: &keep})
	must(e)
	must(s.ApplyHistoryPrune(&p))
	gc, e := s.maintainOnline(t.Context(), MaintOptions{GC: true, Repack: true, Wait: time.Second, MaxSourcePacks: 64, MaxDeletes: 100000, TargetBytes: 1 << 20, MaxLivePercent: 90})
	must(e)
	if !gc.LiveSetOK {
		t.Fatal("actual GC")
	}
	must(s.Close())
	s, e = OpenStore(home)
	must(e)
	defer s.Close()
	v, e := s.DatasetViewOpen(viewRoot.Tree, viewRoot.Gen, viewRoot.Commitment())
	must(e)
	defer v.Close()
	must(v.VerifyAll(t.Context()))
	provenance := v.Capture()
	if provenance == nil || provenance.Series != cap.Series || provenance.Generation != cap.Generation || provenance.Commitment != cap.Commitment ||
		provenance.RecordSHA256 != fmt.Sprintf("%x", sha256.Sum256(originalRecord)) || !reflect.DeepEqual(provenance.Bindings, bindings) {
		t.Fatal("exact retained capture provenance")
	}
	original, e := v.tree.Open(datasetViewCaptureFile)
	must(e)
	b, e := io.ReadAll(io.NewSectionReader(original, 0, original.Info.Size))
	must(e)
	if !bytes.Equal(b, originalRecord) {
		t.Fatal("exact original capture record bytes")
	}
	provenance.Bindings["aligned-0.h5"] = DatasetViewCaptureBinding{Member: "invalid"}
	if v.Capture().Bindings["aligned-0.h5"].Member != "object" {
		t.Fatal("mutable capture binding alias")
	}

	refs, e := datasetCatalog(catalog)
	must(e)
	want := map[string][]byte{}
	for _, r := range refs {
		if r.url == "" {
			want[r.key] = r.data
		} else {
			want[r.key] = data[r.url][r.off : r.off+r.n]
		}
	}
	keys := v.Keys()
	nkeys := 0
	var nbytes int64
	start = time.Now()
	must(v.ReadMany(t.Context(), keys, func(k string, r io.Reader, n int64) error {
		b, e := io.ReadAll(r)
		if e != nil {
			return e
		}
		if !bytes.Equal(b, want[k]) || n != int64(len(want[k])) {
			t.Fatal("exact original source cut", k)
		}
		nkeys++
		nbytes += n
		return nil
	}))
	deep, e := s.Verify(true)
	must(e)
	if !deep.OK() {
		t.Fatal(deep.Issues)
	}
	t.Logf("native actual cross-root capture=%s@%d %s, old tree/volume generations and snapshot retired; exact projected virtual dataset %d keys/%d bytes after GC/reopen, create=%s read=%s", cap.Series, cap.Generation, cap.Commitment, nkeys, nbytes, build, time.Since(start))
}

func TestBacklogCaptureDatasetCLI2833(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	root := t.TempDir()
	s, e := OpenStore(root)
	must(e)
	id := newUUIDv7()
	tree, e := s.FileTreeApply(id, FileTreeApplyOptions{Create: true}, func(fn func(int, *FileTreeOp) error) error {
		return fn(1, &FileTreeOp{Op: "put", Path: "/file", Data: []byte("before-capture")})
	})
	must(e)
	cap, e := s.CaptureTake(CaptureRequest{Version: captureVersion, Series: newUUIDv7(), New: true, Operation: newUUIDv7(), Name: "cli-cap", Members: []CaptureMember{{Name: "files", Kind: "tree", ID: tree.Root.Tree}}}, nil)
	must(e)
	_, e = s.FileTreeApply(id, FileTreeApplyOptions{Expect: tree.Root.Gen}, func(fn func(int, *FileTreeOp) error) error {
		return fn(1, &FileTreeOp{Op: "put", Path: "/file", Data: []byte("after-capture")})
	})
	must(e)
	must(s.Close())
	dir := t.TempDir()
	cat := filepath.Join(dir, "catalog.json")
	bind := filepath.Join(dir, "bindings.json")
	must(os.WriteFile(cat, []byte(`{"k":["source",0,6]}`), 0600))
	must(os.WriteFile(bind, []byte(`{"source":{"member":"files","path":"/file"}}`), 0600))
	run := func(args ...string) ([]byte, error) {
		c := exec.Command(os.Args[0], append([]string{"-test.run=^TestBacklogDatasetViewCLIHelper2814$", "--"}, args...)...)
		c.Env = append(os.Environ(), "ZERO_VIEW_CLI_2814=1")
		var stderr bytes.Buffer
		c.Stderr = &stderr
		out, e := c.Output()
		if e != nil {
			return out, fmt.Errorf("%w: %s", e, stderr.String())
		}
		return out, nil
	}
	capArg := fmt.Sprintf("%s@%d", cap.Series, cap.Generation)
	out, e := run("view-create", "-store", root, "-capture", capArg, "-capture-commitment", cap.Commitment, "-bindings", bind, "-projected", cat)
	must(e)
	var receipt struct {
		Tree       string
		Generation uint64
		Commitment string
		Capture    *DatasetViewCapture
		Sources    []DatasetViewSource
	}
	must(json.Unmarshal(out, &receipt))
	args := []string{"-store", root, "-tree", receipt.Tree, "-gen", "1", "-commitment", receipt.Commitment}
	out, e = run(append([]string{"view-list"}, args...)...)
	must(e)
	must(json.Unmarshal(out, &receipt))
	if receipt.Capture == nil || receipt.Capture.Commitment != cap.Commitment || len(receipt.Sources) != 1 || !receipt.Sources[0].Projected {
		t.Fatal("exact capture CLI receipt", string(out))
	}
	out, e = run(append(append([]string{"view-cat"}, args...), "k")...)
	must(e)
	if string(out) != "before" {
		t.Fatal("historical capture source", string(out))
	}
	bad := newUUIDv7()
	out, e = run("view-create", "-store", root, "-tree", bad, "-capture", capArg, "-capture-commitment", strings.Repeat("1", 64), "-bindings", bind, cat)
	if e == nil || len(out) != 0 {
		t.Fatal("wrong capture CLI commitment")
	}
}
