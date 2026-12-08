package main

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestMA682AuthenticWarmPlans(t *testing.T) {
	manifest := os.Getenv("MA682_MANIFEST")
	if manifest == "" {
		t.Skip("supply exact authentic data receipt")
	}
	p, e := os.ReadFile(manifest)
	mustOK(t, e)
	type keyver struct {
		key, path string
		version   int
	}
	var rows []keyver
	for _, line := range strings.Split(strings.TrimSpace(string(p)), "\n") {
		f := strings.Split(line, "\t")
		v, e := strconv.Atoi(f[1])
		mustOK(t, e)
		rows = append(rows, keyver{f[0], f[5], v})
	}
	slices.SortStableFunc(rows, func(a, b keyver) int { return a.version - b.version })
	l := newAuthLab(t)
	last := map[string][]byte{}
	inputVersions := 0
	for _, r := range rows {
		v, e := os.ReadFile(r.path)
		mustOK(t, e)
		if bytes.Equal(v, last[r.key]) {
			continue
		}
		l.put(r.key, v)
		last[r.key] = v
		inputVersions++
	}
	l.reclaim()
	p0 := OptimizePolicy{Profile: "archive", MaxDepth: 4}
	want := df24Sig(df24Graph(t, l.s, df24NoCache(p0)))
	seed := df24Graph(t, l.s, p0)
	if seed.pc == nil || seed.pc.st.Written == 0 {
		t.Fatal("cache work needed")
	}
	read, counts, closePack := newTestPlanPack682(t, seed.pc.dir)
	defer closePack()
	if os.Getenv("MA682_MODE") == "packed" {
		testPlanEntry682 = read
	}
	defer func() { testPlanEntry682 = nil }()
	first := df24Graph(t, l.s, p0)
	if df24Sig(first) != want || first.pc.st.OptionMisses != 0 || first.pc.st.OptionHits == 0 {
		t.Fatalf("not a warm exact graph %+v", first.pc.st)
	}
	counts.Store(0)
	const rounds = 8
	var alloc, nalloc uint64
	var ns int64
	for range rounds {
		var m0, m1 runtime.MemStats
		runtime.ReadMemStats(&m0)
		start := time.Now()
		g := df24Graph(t, l.s, p0)
		ns += time.Since(start).Nanoseconds()
		runtime.ReadMemStats(&m1)
		alloc += m1.TotalAlloc - m0.TotalAlloc
		nalloc += m1.Mallocs - m0.Mallocs
		if df24Sig(g) != want || g.pc.st.OptionMisses != 0 || g.pc.st.Written != 0 || g.pc.st.OptionHits != first.pc.st.OptionHits {
			t.Fatalf("warm exact cache parity failed %+v", g.pc.st)
		}
	}
	t.Logf("MA682 mode=%s keys=%d versions=%d passes=%d opts_each=%d cache_seed_bytes=%d alloc=%d objects=%d ns=%d packed_reads=%d exact=true", os.Getenv("MA682_MODE"), len(last), inputVersions, rounds, first.pc.st.OptionHits, seed.pc.st.WrittenBytes, alloc, nalloc, ns, counts.Load())
}

func newTestPlanPack682(t *testing.T, src string) (func(string) ([]byte, error), *atomic.Int64, func()) {
	t.Helper()
	root := t.TempDir()
	ents, e := os.ReadDir(src)
	mustOK(t, e)
	type location struct {
		part int
		off  int64
		n    int
	}
	var fds []*os.File
	var chunk bytes.Buffer
	spans := map[string]location{}
	push := func() {
		if chunk.Len() == 0 {
			return
		}
		path := filepath.Join(root, "temp-"+strconv.Itoa(len(fds)))
		mustOK(t, os.WriteFile(path, chunk.Bytes(), 0600))
		f, e := os.Open(path)
		mustOK(t, e)
		fds = append(fds, f)
		if len(fds) > 16 {
			t.Fatal("owned handle bound exceeded")
		}
		chunk.Reset()
	}
	for _, ent := range ents {
		n := ent.Name()
		if ent.IsDir() || len(n) != 65 {
			continue
		}
		v, e := os.ReadFile(filepath.Join(src, n))
		mustOK(t, e)
		if len(v) > rgPlanCacheEntry {
			t.Fatal("overlong fixture")
		}
		if chunk.Len() > 0 && chunk.Len()+len(v) > 128<<10 {
			push()
		}
		spans[n] = location{len(fds), int64(chunk.Len()), len(v)}
		chunk.Write(v)
	}
	push()
	var hits atomic.Int64
	f := func(path string) ([]byte, error) {
		l, ok := spans[filepath.Base(path)]
		if !ok {
			return nil, os.ErrNotExist
		}
		b := make([]byte, l.n)
		n, e := fds[l.part].ReadAt(b, l.off)
		if e != nil {
			return nil, e
		}
		if n != l.n {
			return nil, io.ErrUnexpectedEOF
		}
		hits.Add(1)
		return b, nil
	}
	return f, &hits, func() {
		for _, f := range fds {
			mustOK(t, f.Close())
		}
	}
}
