package main

import (
	"bytes"
	"maps"
	"os"
	"regexp"
	"slices"
	"testing"
	"time"
)

func ma395Source(t *testing.T, env string) []byte {
	t.Helper()
	p := os.Getenv(env)
	if p == "" {
		t.Skip("set source checkpoints for this qualification")
	}
	b, e := os.ReadFile(p)
	if e != nil {
		t.Fatal(e)
	}
	return b
}
func TestMA395SplitProducerClosures(t *testing.T) {
	prior := ma395Source(t, "MA395_PRIOR_SOURCE")
	cache := ma395Source(t, "MA395_CACHE_ONLY")
	status := ma395Source(t, "MA395_STATUS_ONLY")
	current, e := os.ReadFile("zeros3.go")
	if e != nil {
		t.Fatal(e)
	}
	read := func(s []byte) map[byte]string {
		m, _, e := df45ProducerSums(s)
		if e != nil {
			t.Fatal(e)
		}
		return m
	}
	a, b, c, d := read(prior), read(cache), read(status), read(current)
	for _, k := range slices.Sorted(maps.Keys(a)) {
		t.Logf("MA395 %c cache_changed=%t report_changed=%t combined_changed=%t generated_matches=%t",
			k, a[k] != b[k], a[k] != c[k], a[k] != d[k], d[k] == rgProducerSums[k])
	}
	if !maps.Equal(d, rgProducerSums) {
		t.Fatal("combined source still has incorrect generated fingerprints")
	}
}
func TestMA395ProducerInvalidationCost(t *testing.T) {
	src := ma395Source(t, "MA395_PRIOR_SOURCE")
	start := bytes.Index(src, []byte("// BEGIN rgProducerSums"))
	end := bytes.Index(src, []byte("// END rgProducerSums"))
	if start < 0 || end <= start {
		t.Fatal("missing baseline producer table")
	}
	fields := regexp.MustCompile(`'([A-Z])': "([a-f0-9]*)"`)
	old := map[byte]string{}
	for _, m := range fields.FindAllSubmatch(src[start:end], -1) {
		old[m[1][0]] = string(m[2])
	}
	if len(old) != len(rgProducerSums) {
		t.Fatal("incomplete baseline fingerprint sample")
	}
	current := rgProducerSums
	defer func() { rgProducerSums = current }()
	for run := 0; run < 3; run++ {
		lab := df24Lab(t)
		var want [32]byte
		for i, phase := range []string{"old_fill", "old_warm", "new_first", "new_warm"} {
			rgProducerSums = current
			if i <= 1 {
				rgProducerSums = old
			}
			start := time.Now()
			g := df24Graph(t, lab.s, OptimizePolicy{})
			spent := time.Since(start).Microseconds()
			sig := df24Sig(g)
			if i == 0 {
				want = sig
			}
			if sig != want {
				t.Fatal("producer migration changed the actual graph", phase)
			}
			stat := g.pc.st
			if i == 1 || i == 3 {
				if stat.OptionHits == 0 || g.encs != 0 {
					t.Fatal("warm control", phase, stat, g.encs)
				}
			}
			t.Logf("MA395 run %d phase %s elapsed_us %d encodes %d feature_H_M %d %d option_H_M %d %d estimate_H_M %d %d files_written %d bytes_written %d",
				run, phase, spent, g.encs, stat.FeatureHits, stat.FeatureMisses, stat.OptionHits, stat.OptionMisses, stat.EstimateHits, stat.EstimateMisses, stat.Written, stat.WrittenBytes)
		}
	}
}
