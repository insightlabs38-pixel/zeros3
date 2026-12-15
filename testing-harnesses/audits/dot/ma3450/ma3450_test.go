package main

import (
	"archive/tar"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

func ma3450CurlRead(t *testing.T, p string) map[string][]byte {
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
		if !ok || h.Typeflag != tar.TypeReg || h.Size < 1024 || h.Size > 196<<10 {
			continue
		}
		if !(strings.HasPrefix(n, "lib/") || strings.HasPrefix(n, "src/")) ||
			!(strings.HasSuffix(n, ".c") || strings.HasSuffix(n, ".h")) {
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
func TestMA3450CurlReleaseShortlist(t *testing.T) {
	defer ma3450CachePostings.Store(false)
	var corpus []map[string][]byte
	for i := 19; i <= 24; i++ {
		corpus = append(corpus, ma3450CurlRead(t, filepath.Join(os.Getenv("MA3450_CURL"), fmt.Sprintf("curl-8.%d.0.tar.gz", i))))
	}
	var common []string
	for n := range corpus[len(corpus)-1] {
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
	if len(common) != 402 {
		t.Fatalf("common source roster differs: %d", len(common))
	}
	// Spread deterministic samples across the lexical roster.
	stride := max(1, len(common)/160)
	var names []string
	for i := 0; i < len(common); i += stride {
		names = append(names, common[i])
	}
	if len(names) > 192 {
		names = names[:192]
	}
	rounds, reps := 7, 12
	if os.Getenv("MA3450_RACE") == "1" {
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
		for step := 0; step < len(corpus)-1; step++ {
			at := step
			if rev {
				at = len(corpus) - 2 - step
			}
			for _, n := range names {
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
		if len(names) != 192 || len(m.done) != 559 {
			t.Fatalf("independent corpus census differs: sampled %d, bases %d", len(names), len(m.done))
		}
		var workload []int
		var want [][]int
		widths := 0
		wide := 0
		ma3450CachePostings.Store(false)
		for _, name := range names {
			body := corpus[len(corpus)-1][name]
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
		if len(workload) != 93 {
			t.Fatalf("independent census expects 93 distinct new targets, got %d", len(workload))
		}
		t.Logf("MA3450 Curl coverage reverse=%t names=%d new=%d guarded=%d totalScores=%d postings=%d saturatedBeforeInsert=%d", rev, len(names), len(workload), wide, widths, postings, saturated)
		for r := 0; r < rounds; r++ {
			for offset := 0; offset < 2; offset++ {
				arm := (r + offset) % 2
				ma3450CachePostings.Store(arm != 0)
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
				t.Logf("MA3450 Curl price reverse=%t round=%d mode=%d queries=%d ns=%d bytes=%d allocs=%d", rev, r, arm, reps*len(workload), ns, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
			}
		}
	}
	t.Log("MA3450 exact: Curl, held-out official release candidate identities, both base orders")
}

func ma3450CMakeRead(t *testing.T, p string) map[string][]byte {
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
func TestMA3450CMakeBackfill(t *testing.T) {
	defer ma3450CachePostings.Store(false)
	var corpus []map[string][]byte
	for _, ver := range []string{"4.2.3", "4.3.5", "4.3.6"} {
		corpus = append(corpus, ma3450CMakeRead(t, filepath.Join(os.Getenv("MA3450_CMAKE"), "cmake-"+ver+".tar.gz")))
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
	if os.Getenv("MA3450_RACE") == "1" {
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
		ma3450CachePostings.Store(false)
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
		t.Logf("MA3450 CMake coverage reverse=%t names=%d new=%d guarded=%d totalScores=%d postings=%d saturatedBeforeInsert=%d", rev, len(names), len(workload), wide, widths, postings, saturated)
		for r := 0; r < rounds; r++ {
			for _, n := range []int{r % 2, 1 - r%2} {
				arm := n * 2
				ma3450CachePostings.Store(arm != 0)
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
				t.Logf("MA3450 CMake price reverse=%t round=%d mode=%d queries=%d ns=%d bytes=%d allocs=%d", rev, r, arm, reps*len(workload), ns, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
			}
		}
	}
	t.Log("MA3450 exact: CMake, held-out official release candidate identities, both base-member orders")
}
