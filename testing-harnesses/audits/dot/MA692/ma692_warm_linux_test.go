package main

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

func TestMA692AuthenticWarmPlans(t *testing.T) {
	manifest := os.Getenv("MA692_MANIFEST")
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
	mode := os.Getenv("MA692_MODE")
	read, exists, counts, probes, closePack, packBytes, looseBytes := newTestPlanPack692(t, seed.pc.dir, mode)
	defer closePack()
	if mode != "base" {
		testPlanEntry682 = read
	}
	if mode == "presence" || mode == "presence-live" {
		testPlanExist692 = exists
		testPlanTouch692 = mode == "presence-live"
	}
	defer func() { testPlanEntry682 = nil; testPlanExist692 = nil; testPlanTouch692 = false }()
	first := df24Graph(t, l.s, p0)
	if df24Sig(first) != want || first.pc.st.OptionMisses != 0 || first.pc.st.OptionHits == 0 {
		t.Fatalf("not a warm exact graph %+v", first.pc.st)
	}
	for i := range counts {
		counts[i].Store(0)
		probes[i].Store(0)
	}
	const rounds = 8
	var alloc, nalloc uint64
	var ns int64
	var stats []PlanReuse
	used := make([]int, 0, rounds)
	for range rounds {
		var m0, m1 runtime.MemStats
		runtime.ReadMemStats(&m0)
		start := time.Now()
		g := df24Graph(t, l.s, p0)
		ns += time.Since(start).Nanoseconds()
		stats = append(stats, g.pc.st)
		used = append(used, len(g.pc.used))
		runtime.ReadMemStats(&m1)
		alloc += m1.TotalAlloc - m0.TotalAlloc
		nalloc += m1.Mallocs - m0.Mallocs
		if df24Sig(g) != want || g.pc.st.OptionMisses != 0 || g.pc.st.Written != 0 || g.pc.st.OptionHits != first.pc.st.OptionHits {
			t.Fatalf("warm exact cache parity failed %+v", g.pc.st)
		}
	}
	var hits int64
	byKind := map[string]int64{}
	for i := range counts {
		if n := counts[i].Load(); n != 0 {
			byKind[string(byte(i))] = n
			hits += n
		}
	}
	reuse, e := json.Marshal(stats)
	mustOK(t, e)
	kindStats, e := json.Marshal(byKind)
	mustOK(t, e)
	byProbe := map[string]int64{}
	for i := range probes {
		if n := probes[i].Load(); n != 0 {
			byProbe[string(byte(i))] = n
		}
	}
	probeStats, e := json.Marshal(byProbe)
	mustOK(t, e)
	t.Logf("reuse=%s reads_by_kind=%s probes=%s live=%v", reuse, kindStats, probeStats, used)
	t.Logf("MA692 mode=%s keys=%d versions=%d passes=%d opts_each=%d cache_seed_bytes=%d alloc=%d objects=%d ns=%d packed_reads=%d loose_bytes=%d packed_bytes=%d exact=true", os.Getenv("MA692_MODE"), len(last), inputVersions, rounds, first.pc.st.OptionHits, seed.pc.st.WrittenBytes, alloc, nalloc, ns, hits, looseBytes, packBytes)
}

func newTestPlanPack692(t *testing.T, src string, mode string) (func(string) ([]byte, error), func(string) bool, *[256]atomic.Int64, *[256]atomic.Int64, func(), int64, int64) {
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
	var index bytes.Buffer
	names := make([]string, 0, len(spans))
	for n := range spans {
		names = append(names, n)
	}
	slices.Sort(names)
	var loose int64
	for _, n := range names {
		raw, e := hex.DecodeString(n[1:])
		mustOK(t, e)
		index.WriteByte(n[0])
		index.Write(raw)
		l := spans[n]
		mustOK(t, binary.Write(&index, binary.LittleEndian, uint32(l.part)))
		mustOK(t, binary.Write(&index, binary.LittleEndian, uint64(l.off)))
		mustOK(t, binary.Write(&index, binary.LittleEndian, uint32(l.n)))
		switch mode {
		case "migrated", "presence", "presence-live":
			mustOK(t, os.Remove(filepath.Join(src, n)))
		case "stub":
			mustOK(t, os.Truncate(filepath.Join(src, n), 0))
		case "base", "duplicate":
		default:
			t.Fatal("unrecognized mode")
		}
	}
	mustOK(t, os.WriteFile(filepath.Join(root, "index"), index.Bytes(), 0600))
	check, e := os.ReadFile(filepath.Join(root, "index"))
	mustOK(t, e)
	indexMap := map[string]location{}
	const stride = 49
	if len(check)%stride != 0 {
		t.Fatal("wrong packed index width")
	}
	for i := 0; i < len(check); i += stride {
		item := check[i : i+stride]
		n := string(item[:1]) + hex.EncodeToString(item[1:33])
		j := int(binary.LittleEndian.Uint32(item[33:]))
		off := int64(binary.LittleEndian.Uint64(item[37:]))
		size := int(binary.LittleEndian.Uint32(item[45:]))
		if j < 0 || j >= len(fds) || size <= 0 || off < 0 {
			t.Fatal("packed span geometry")
		}
		st, e := fds[j].Stat()
		mustOK(t, e)
		if off > st.Size() || int64(size) > st.Size()-off {
			t.Fatal("packed span out of bounds")
		}
		if l := (location{j, off, size}); l != spans[n] {
			t.Fatal("serialized index mismatch")
		}
		indexMap[n] = location{j, off, size}
	}
	collect := func(dir string) int64 {
		paths, e := os.ReadDir(dir)
		mustOK(t, e)
		var blocks int64
		for _, n := range paths {
			info, e := n.Info()
			mustOK(t, e)
			blocks += info.Sys().(*syscall.Stat_t).Blocks * 512
		}
		return blocks
	}
	loose = collect(src)
	packBytes := collect(root)
	var hits [256]atomic.Int64
	f := func(path string) ([]byte, error) {
		name := filepath.Base(path)
		l, ok := indexMap[name]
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
		hits[name[0]].Add(1)
		return b, nil
	}
	var tested [256]atomic.Int64
	found := func(path string) bool {
		name := filepath.Base(path)
		tested[name[0]].Add(1)
		_, ok := indexMap[name]
		return ok
	}
	return f, found, &hits, &tested, func() {
		for _, f := range fds {
			mustOK(t, f.Close())
		}
	}, packBytes, loose
}
