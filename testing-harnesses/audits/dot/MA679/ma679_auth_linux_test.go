package main

import (
	"bytes"
	"maps"
	"os"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestMA679AuthenticWarmPlans(t *testing.T) {
	manifest := os.Getenv("MA679_MANIFEST")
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
	native := rgProducerSums
	stock, e := os.ReadFile(os.Getenv("MA679_STOCK"))
	mustOK(t, e)
	legacy, _, e := df45ProducerSums(stock)
	mustOK(t, e)
	if !rgSourceVerified() {
		t.Fatal("unmodified native guard required")
	}
	defer func() { rgProducerSums = native }()
	rgProducerSums = maps.Clone(legacy)
	df45SetExe(t, 0)
	seed := df24Graph(t, l.s, p0)
	if seed.pc == nil || seed.pc.st.Written == 0 {
		t.Fatal("cache work needed")
	}
	prior := df24Graph(t, l.s, p0)
	if prior.pc.st.Written != 0 || prior.pc.st.OptionHits == 0 || df24Sig(prior) != want {
		t.Fatal("existing exact plan cache did not warm")
	}
	rgProducerSums = native
	df45SetExe(t, 1)
	var m0, m1 runtime.MemStats
	runtime.ReadMemStats(&m0)
	start := time.Now()
	upgrade := df24Graph(t, l.s, p0)
	upgradeNs := time.Since(start).Nanoseconds()
	runtime.ReadMemStats(&m1)
	if upgrade.pc.st.OptionMisses == 0 || upgrade.pc.st.Written == 0 || df24Sig(upgrade) != want {
		t.Fatal("invalid native upgrade receipt")
	}
	t.Logf("MA679 migrate old_h=%d misses=%d rebuilt=%d bytes=%d alloc=%d ns=%d exact=true", prior.pc.st.OptionHits, upgrade.pc.st.OptionMisses, upgrade.pc.st.Written, upgrade.pc.st.WrittenBytes, m1.TotalAlloc-m0.TotalAlloc, upgradeNs)
	first := df24Graph(t, l.s, p0)
	if df24Sig(first) != want || first.pc.st.OptionMisses != 0 || first.pc.st.OptionHits == 0 {
		t.Fatalf("not a warm exact graph %+v", first.pc.st)
	}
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
	t.Logf("MA679 mode=%s keys=%d versions=%d passes=%d opts_each=%d cache_seed_bytes=%d alloc=%d objects=%d ns=%d exact=true", os.Getenv("MA679_MODE"), len(last), inputVersions, rounds, first.pc.st.OptionHits, seed.pc.st.WrittenBytes, alloc, nalloc, ns)
}
