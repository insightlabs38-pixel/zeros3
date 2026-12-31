package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"net/url"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// df240Lender is a lender of four cores and the given memory, sampled every time.
func df240Lender(t *testing.T, mem int64) *coreLender {
	t.Helper()
	sample, quiet := lendSample, lendQuiet
	t.Cleanup(func() { lendSample, lendQuiet = sample, quiet })
	lendSample, lendQuiet = 0, 0
	l := &coreLender{}
	l.init()
	l.cpus, l.fixed, l.mem, l.from = 4, true, mem, "test"
	return l
}

// TestDF240Lender: loans up to all cores but one, none while S3 requests are served or soon after one began, none beyond half of the memory,
// none while the scheduler is busy; a loan given back twice counts once, and the counts say why loans were not made.
func TestDF240Lender(t *testing.T) {
	l := df240Lender(t, 0)
	var gives []func()
	for range 3 {
		g, ok := l.borrow(archGzip)
		if !ok {
			t.Fatalf("a loan of three was refused: %+v", l.budget())
		}
		gives = append(gives, g)
	}
	if _, ok := l.borrow(archGzip); ok || l.budget().Lent != 3 || l.budget().Lendable != 3 {
		t.Fatalf("a fourth loan on four cores: %+v", l.budget())
	}
	gives[0]()
	gives[0]()
	if b := l.budget(); b.Lent != 2 {
		t.Fatalf("given back twice: %+v", b)
	}
	if _, ok := l.borrow(archGzip); !ok {
		t.Fatal("no loan after one came back")
	}
	for _, g := range gives[1:] {
		g()
	}

	// S3 requests: none while one is served, and none until lendQuiet after the last began.
	done := l.s3()
	before := l.budget()
	if _, ok := l.borrow(archGzip); ok {
		t.Fatal("lent while an S3 request is served")
	}
	done()
	lendQuiet = time.Hour
	if _, ok := l.borrow(archGzip); ok {
		t.Fatal("lent right after an S3 request")
	}
	if b := l.budget(); b.Busy != before.Busy+2 || b.Granted != before.Granted {
		t.Fatalf("%+v, then %+v", before, b)
	}
	lendQuiet = 0

	// Memory: the heap and the loans stay below half of the budget.
	m := df240Lender(t, 2*lendCost(archLZMA)-1)
	if _, ok := m.borrow(archLZMA); ok || m.budget().Short != 1 {
		t.Fatalf("an LZMA loan beyond half of the memory: %+v", m.budget())
	}
	small := df240Lender(t, 1<<40)
	small.live = 0
	g, ok := small.borrow(archLZMA)
	if !ok {
		t.Fatal("no loan with memory to spare")
	}
	g()
	if small.held != 0 {
		t.Fatalf("held %d after the loan came back", small.held)
	}

	// The scheduler: with every wait counted as late, a sample with goroutines that became runnable is not calm.
	share, late := lendBusyShare, lendLatency
	t.Cleanup(func() { lendBusyShare, lendLatency = share, late })
	lendBusyShare, lendLatency = 0, 0
	b := df240Lender(t, 0)
	b.sample(time.Now())
	var wg sync.WaitGroup
	for range 64 {
		wg.Go(func() {
			for range 100 {
				time.Sleep(time.Microsecond)
			}
		})
	}
	wg.Wait()
	if _, ok := b.borrow(archGzip); ok || b.budget().Declined == 0 {
		t.Fatalf("lent while every goroutine waited: %+v", b.budget())
	}
}

// TestDF240HostMemory: the least limit of GOMEMLIMIT, a cgroup v2 group and its parents, a v1 memory group, and the host's memory.
func TestDF240HostMemory(t *testing.T) {
	dir := t.TempDir()
	write := func(name, s string) {
		mustOK(t, os.MkdirAll(filepath.Dir(name), 0o755))
		mustOK(t, os.WriteFile(name, []byte(s), 0o644))
	}
	sys := filepath.Join(dir, "sys")
	write(filepath.Join(dir, "v2"), "0::/a/b\n")
	write(filepath.Join(sys, "a", "b", "memory.max"), "max\n")
	write(filepath.Join(sys, "a", "memory.max"), "1073741824\n")
	write(filepath.Join(sys, "memory.max"), "max\n")
	write(filepath.Join(dir, "v1"), "9:name=systemd:/\n4:memory:/x/y\n1:cpu:/\n")
	write(filepath.Join(sys, "memory", "x", "y", "memory.limit_in_bytes"), "536870912\n")
	write(filepath.Join(sys, "memory", "memory.limit_in_bytes"), "9223372036854771712\n")
	write(filepath.Join(dir, "none"), "garbage\n0::not-a-path\n")
	for name, want := range map[string]int64{"v2": 1 << 30, "v1": 512 << 20, "none": 0, "missing": 0} {
		if got := cgroupMemory(filepath.Join(dir, name), sys); got != want {
			t.Errorf("%s: %d, want %d", name, got, want)
		}
	}
	old := debug.SetMemoryLimit(200 << 20)
	defer debug.SetMemoryLimit(old)
	if n, from := hostMemory(); n != 200<<20 || from != "gomemlimit" {
		t.Errorf("with GOMEMLIMIT: %d %s", n, from)
	}
}

// TestDF240ArchiveLent: results come out in their order whoever made them, every loan comes back, no more than were lent work at
// once, the first worker finishes alone when nothing is lent, and an error stops the rest without waiting for loans.
func TestDF240ArchiveLent(t *testing.T) {
	retry := lendRetry
	t.Cleanup(func() { lendRetry = retry })
	lendRetry = time.Millisecond
	for _, c := range []struct {
		name string
		lend func(*atomic.Int64) func() (func(), bool)
	}{
		{"never", func(*atomic.Int64) func() (func(), bool) { return func() (func(), bool) { return nil, false } }},
		{"always", nil},
		{"sometimes", nil},
	} {
		var out, taken atomic.Int64
		var ins, most atomic.Int64
		rng := rand.New(rand.NewPCG(240, uint64(len(c.name))))
		var mu sync.Mutex
		lend := func() (func(), bool) {
			mu.Lock()
			yes := c.name == "always" || c.name == "sometimes" && rng.IntN(3) == 0
			mu.Unlock()
			if !yes {
				return nil, false
			}
			taken.Add(1)
			out.Add(1)
			return func() { out.Add(-1) }, true
		}
		if c.lend != nil {
			lend = c.lend(&out)
		}
		var got []int
		var byLent atomic.Int64
		err := archiveLent(200, 4, 8, lend, func(w, i int) (int, error) {
			if n := ins.Add(1); n > most.Load() {
				most.Store(n)
			}
			defer ins.Add(-1)
			if w > 0 {
				byLent.Add(1)
			}
			time.Sleep(time.Duration(i%3) * 100 * time.Microsecond)
			return i * i, nil
		}, func(i, v int) error {
			if v != i*i || i != len(got) {
				return fmt.Errorf("%d: %d after %d results", i, v, len(got))
			}
			got = append(got, v)
			return nil
		})
		if err != nil || len(got) != 200 || out.Load() != 0 || most.Load() > 4 {
			t.Fatalf("%s: %v, %d results, %d loans out, %d at once", c.name, err, len(got), out.Load(), most.Load())
		}
		if (c.name == "never") != (byLent.Load() == 0) {
			t.Fatalf("%s: %d jobs on lent workers, %d loans", c.name, byLent.Load(), taken.Load())
		}
	}
	// A loan is not kept while there is nothing to do: a slow reader of the results holds the jobs back, the workers that have no job
	// give their loans back and ask again.
	var asked, held atomic.Int64
	err := archiveLent(4, 4, 1, func() (func(), bool) {
		asked.Add(1)
		held.Add(1)
		return func() { held.Add(-1) }, true
	}, func(int, int) (int, error) { return 0, nil }, func(int, int) error { time.Sleep(30 * time.Millisecond); return nil })
	if err != nil || held.Load() != 0 || asked.Load() < 10 {
		t.Fatalf("%v: %d loans asked for, %d held at the end", err, asked.Load(), held.Load())
	}
	boom := errors.New("boom")
	start := time.Now()
	var loans atomic.Int64
	err = archiveLent(1000, 4, 8, func() (func(), bool) { loans.Add(1); return func() { loans.Add(-1) }, true }, func(w, i int) (int, error) {
		if i == 50 {
			return 0, boom
		}
		return i, nil
	}, func(int, int) error { return nil })
	if !errors.Is(err, boom) || loans.Load() != 0 || time.Since(start) > 10*time.Second {
		t.Fatalf("%v, %d loans out", err, loans.Load())
	}
}

// TestDF240OnlineExports: a workspace's changes and an archive of a tree and a volume, exported by a running server with the cores it
// lends, are the same files, byte for byte, as with one worker and as offline; every loan has come back; discovery says the budget.
func TestDF240OnlineExports(t *testing.T) {
	quiet, share := lendQuiet, lendBusyShare
	t.Cleanup(func() { lendQuiet, lendBusyShare = quiet, share })
	lendQuiet, lendBusyShare = 0, 2 // the scheduler's signal is TestDF240Lender's; here workers are lent whenever cores are free
	s := df163Open(t, t.TempDir())
	cfg := df145Serve(t, s)
	a := newDF211App(t, s, 240)
	w := df211Fork(t, s, a.series)
	text := func(n int) []byte { // compresses, so that the blocks are coded
		var b bytes.Buffer
		for b.Len() < n {
			fmt.Fprintf(&b, "%s %d\n", df211Keys[a.rng.IntN(len(df211Keys))], a.rng.IntN(1000))
		}
		return b.Bytes()[:n]
	}
	tr := df150New(t, s)
	for i := range 6 {
		df150Put(t, tr, fmt.Sprintf("t%d", i), text(2<<20))
	}
	tree := df150Commit(t, tr)
	mustOK(t, tr.Close())
	vol := df179Volume(t, s, 16<<20)
	vw := must2(s.VolumeOpenWriter(vol, 0))
	must2(vw.WriteAt(text(9<<20), 0))
	must2(vw.Commit())
	mustOK(t, vw.Close())
	a.edit(s, w.Series, "docs", "new", text(5<<20))
	c := must2(captureSaved(cfg, w.Series, "saved"))

	get := func(q url.Values) []byte {
		t.Helper()
		body := must2(openExport(cfg, q))
		defer body.Close()
		return must2(io.ReadAll(body))
	}
	for _, codec := range []string{"gzip", "lzma"} {
		q := url.Values{"format": {"changes"}, "changes": {w.Series}, "generation": {fmt.Sprint(c.Generation)}, "compression": {codec}}
		lent := get(q)
		q.Set("workers", "1")
		one := get(q)
		var off bytes.Buffer
		must2(s.ExportChanges(w.Series, c.Generation, 0, false, archiveCodecs[codec], 3, &off, nil))
		if !bytes.Equal(lent, one) || !bytes.Equal(lent, off.Bytes()) {
			t.Fatalf("%s changes: lent %d bytes, one worker %d, offline %d", codec, len(lent), len(one), off.Len())
		}
	}
	roots := []archiveRoot{{Kind: "tree", ID: tree.Tree, Generation: tree.Gen}, {Kind: "volume", ID: vol, Generation: 1}}
	lent := get(url.Values{"format": {"archive"}, "tree": {fmt.Sprintf("%s@%d", tree.Tree, tree.Gen)}, "volume": {vol + "@1"}, "compression": {"gzip"}})
	var off bytes.Buffer
	must2(writeArchive(s, nil, roots, &off, archiveOptions{codec: archGzip, workers: 3}))
	if !bytes.Equal(lent, off.Bytes()) {
		t.Fatalf("archive: lent %d bytes, offline %d", len(lent), off.Len())
	}
	b := s.lender.budget()
	if b.Lent != 0 || b.CPUs < 1 || b.Lendable != max(0, b.CPUs-1) || b.Memory <= 0 || b.CPUs > 1 && b.Granted == 0 {
		t.Fatalf("budget after the exports: %+v", b)
	}
	d := must2(discoverZeroS3(cfg))
	if d.Host == nil || d.Host.CPUs != b.CPUs || d.PatchMax != patchMaxBytes {
		t.Fatalf("discovery: %+v %d", d.Host, d.PatchMax)
	}
}

// TestDF240PatchStream: a patch longer than the spool's memory is sent from a file and applied exactly, the client reading it, not
// holding it; a server that says it takes less, or a server before DF240 that says nothing, refuses before anything is sent.
func TestDF240PatchStream(t *testing.T) {
	dir := t.TempDir()
	s := df163Open(t, filepath.Join(dir, "s"))
	cfg := df145Serve(t, s)
	mustOK(t, s.CreateBucket("b"))
	content := make([]byte, patchSpoolMem+3<<20)
	rng := rand.New(rand.NewPCG(240, 1))
	for i := range content {
		content[i] = byte(rng.Uint32())
	}
	src, name := filepath.Join(dir, "content"), filepath.Join(dir, "p.vcdiff")
	mustOK(t, os.WriteFile(src, content, 0o600))
	from, to := must2(os.Open(src)), must2(os.Create(name))
	head, _, err := patchCreateFiles(context.Background(), nil, from, PatchOptions{Raw: true}, to)
	mustOK(t, err)
	mustOK(t, from.Close())
	mustOK(t, to.Close())
	p := append(head, must2(os.ReadFile(name))...) // the header goes ahead of the windows, as patch create writes it
	mustOK(t, os.WriteFile(name, p, 0o600))
	f := must2(os.Open(name))
	defer f.Close()
	fi := must2(f.Stat())
	if fi.Size() <= patchSpoolMem {
		t.Fatalf("a patch of %d bytes stays in the spool's memory", fi.Size())
	}
	res, err := patchSendFrom(cfg, &ComposeRequest{Bucket: "b", Key: "k"}, io.NewSectionReader(f, 0, fi.Size()), nil)
	if err != nil || res.Size != int64(len(content)) || res.SHA256 != df210Sum(content) {
		t.Fatalf("%v %+v", err, res)
	}
	df163AsPut(t, s, "k", content)
	if d := must2(discoverZeroS3(cfg)); d.PatchMax != patchMaxBytes {
		t.Fatalf("discovery says %d", d.PatchMax)
	}
	for _, most := range []int64{fi.Size() - 1, 0} {
		d := must2(discoverZeroS3(cfg))
		d.PatchMax = most
		old := cfg
		old.found = &d
		big := io.NewSectionReader(f, 0, fi.Size())
		if most == 0 { // a server before DF240: 1 GiB
			sparse := must2(os.Create(filepath.Join(dir, "sparse")))
			mustOK(t, sparse.Truncate(1<<30+1))
			defer sparse.Close()
			big = io.NewSectionReader(sparse, 0, 1<<30+1)
		}
		if _, err := patchSendFrom(old, &ComposeRequest{Bucket: "b", Key: "other"}, big, nil); err == nil || !strings.Contains(err.Error(), "the server takes at most") {
			t.Fatalf("a server that takes %d: %v", most, err)
		}
	}
	if _, _, err := s.HeadObject("b", "other"); err == nil {
		t.Fatal("a refused patch made an object")
	}
}
