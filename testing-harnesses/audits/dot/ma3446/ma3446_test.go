package main

import (
	"archive/tar"
	"compress/gzip"
	"crypto/sha256"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

func ma3446Read(t *testing.T, p string) map[string][]byte {
	t.Helper()
	f, e := os.Open(p)
	mustOK(t, e)
	defer f.Close()
	gz, e := gzip.NewReader(f)
	mustOK(t, e)
	defer gz.Close()
	tr := tar.NewReader(gz)
	m := map[string][]byte{}
	for {
		h, e := tr.Next()
		if e == io.EOF {
			break
		}
		mustOK(t, e)
		_, n, ok := strings.Cut(h.Name, "/")
		if !ok || h.Typeflag != tar.TypeReg || h.Size < 512 || h.Size > 196<<10 {
			continue
		}
		if !strings.HasPrefix(n, "Source/") ||
			!(strings.HasSuffix(n, ".c") || strings.HasSuffix(n, ".h") || strings.HasSuffix(n, ".cxx") || strings.HasSuffix(n, ".hxx")) {
			continue
		}
		v, e := io.ReadAll(io.LimitReader(tr, h.Size+1))
		mustOK(t, e)
		if int64(len(v)) != h.Size {
			t.Fatal("partial source member")
		}
		m[n] = v
	}
	return m
}
func TestMA3446CMakeBackfill(t *testing.T) {
	defer ma3440ScoreReserve.Store(0)
	var corpus []map[string][]byte
	for _, ver := range []string{"4.2.3", "4.3.5", "4.3.6"} {
		corpus = append(corpus, ma3446Read(t, filepath.Join(os.Getenv("MA3446_CORPUS"), "cmake-"+ver+".tar.gz")))
	}
	var common []string
	for n := range corpus[0] {
		ok := true
		for _, base := range corpus {
			if base[n] == nil {
				ok = false
				break
			}
		}
		if ok {
			common = append(common, n)
		}
	}
	slices.Sort(common)
	if len(common) != 1048 {
		t.Fatalf("common source roster differs: %d", len(common))
	}
	// Spread deterministic samples across the lexical roster.
	stride := max(1, len(common)/190)
	var names []string
	for i := 0; i < len(common); i += stride {
		names = append(names, common[i])
	}
	if len(names) > 224 {
		names = names[:224]
	}
	rounds, reps := 7, 12
	if os.Getenv("MA3446_RACE") == "1" {
		rounds, reps = 3, 4
	}
	for _, rev := range []bool{false, true} {
		m := &authMigrator{pol: AuthPolicy{Candidates: 4, MaxDepth: 3},
			index: map[uint64][]int{}, sketch: map[int][]uint64{}, byKey: map[string][]int{}}
		add := func(name string, body []byte) int {
			o := &authObj{bucket: "releases", key: name}
			o.man.TotalLength = int64(len(body))
			i := len(m.order)
			m.order = append(m.order, o)
			m.sketch[i] = authFeatures(body, 16)
			return i
		}
		seen := map[[32]byte]bool{}
		saturated, postings := 0, 0
		baseNames := slices.Clone(names)
		if rev {
			slices.Reverse(baseNames)
		}
		for at := 1; at < len(corpus); at++ {
			for _, n := range baseNames {
				body := corpus[at][n]
				digest := sha256.Sum256(body)
				if !seen[digest] {
					seen[digest] = true
					i := add(n, body)
					for _, feature := range m.sketch[i] {
						postings++
						if len(m.index[feature]) == 64 {
							saturated++
						}
					}
					m.addBase(i)
				}
			}
		}
		if len(names) != 210 || len(m.done) != 210 {
			t.Fatalf("independent corpus census differs: sampled %d, bases %d", len(names), len(m.done))
		}
		var workload []int
		var want [][]int
		widths := 0
		wide := 0
		ma3440ScoreReserve.Store(0)
		for _, name := range names {
			body := corpus[0][name]
			digest := sha256.Sum256(body)
			if seen[digest] {
				continue
			}
			seen[digest] = true
			i := add(name, body)
			targets := map[int]bool{}
			for _, feature := range m.sketch[i] {
				for _, j := range m.index[feature] {
					targets[j] = true
				}
			}
			for _, j := range m.byKey["releases\x00"+name] {
				targets[j] = true
			}
			widths += len(targets)
			if len(targets) >= 16 {
				wide++
			}
			workload = append(workload, i)
			want = append(want, m.candidates(i, m.sketch[i], false))
		}
		if len(workload) != 61 {
			t.Fatalf("independent census expects 61 distinct backfill targets, got %d", len(workload))
		}
		t.Logf("MA3446 coverage reverse=%t names=%d new=%d guarded=%d totalScores=%d postings=%d saturatedBeforeInsert=%d", rev, len(names), len(workload), wide, widths, postings, saturated)
		for r := 0; r < rounds; r++ {
			for _, n := range []int{r % 2, 1 - r%2} {
				arm := n * 2
				ma3440ScoreReserve.Store(int32(arm))
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				st := time.Now()
				for j := 0; j < reps; j++ {
					for k, i := range workload {
						if got := m.candidates(i, m.sketch[i], false); !slices.Equal(got, want[k]) {
							t.Fatal("release shortlist changed at exact ranked output")
						}
					}
				}
				ns := time.Since(st).Nanoseconds()
				runtime.ReadMemStats(&b)
				t.Logf("MA3446 price reverse=%t round=%d mode=%d queries=%d ns=%d bytes=%d allocs=%d", rev, r, arm, reps*len(workload), ns, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
			}
		}
	}
	t.Log("MA3446 exact: held-out official release candidate identities, both base-member orders")
}

func TestMA3446SmallScore(t *testing.T) {
	defer ma3440ScoreReserve.Store(0)
	for _, n := range []int{8, 32, 64} {
		m := &authMigrator{pol: AuthPolicy{Candidates: 4, MaxDepth: 3}, index: map[uint64][]int{}, byKey: map[string][]int{}, order: make([]*authObj, n+1)}
		for i := range m.order {
			m.order[i] = &authObj{bucket: "b", key: "p"}
			m.order[i].man.TotalLength = 4096
			if i < n {
				m.index[1] = append(m.index[1], i)
			}
		}
		sk := []uint64{1, 7, 11, 13}
		ma3440ScoreReserve.Store(0)
		want := m.candidates(n, sk, false)
		for r := 0; r < 7; r++ {
			for _, a := range []int{r % 2, 1 - r%2} {
				arm := 2 * a
				ma3440ScoreReserve.Store(int32(arm))
				runtime.GC()
				var before, after runtime.MemStats
				runtime.ReadMemStats(&before)
				st := time.Now()
				const queries = 800
				for j := 0; j < queries; j++ {
					if !slices.Equal(m.candidates(n, sk, false), want) {
						t.Fatal("small-score order changed")
					}
				}
				ns := time.Since(st).Nanoseconds()
				runtime.ReadMemStats(&after)
				t.Logf("MA3446 small scores=%d round=%d mode=%d queries=%d ns=%d bytes=%d", n, r, arm, queries, ns, after.TotalAlloc-before.TotalAlloc)
			}
		}
	}
	t.Log("MA3446 exact: small-score ties and bounded reserve")
}
