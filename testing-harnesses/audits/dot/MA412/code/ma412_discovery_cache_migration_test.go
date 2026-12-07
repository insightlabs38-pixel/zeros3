package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"regexp"
	"testing"
	"time"
)

func TestMA412DiscoveryMigration(t *testing.T) {
	prior := os.Getenv("MA412_PRIOR_SOURCE")
	if prior == "" {
		t.Skip("set prior source path")
	}
	a, e := os.ReadFile(prior)
	if e != nil {
		t.Fatal(e)
	}
	start, end := bytes.Index(a, []byte("// BEGIN rgProducerSums")), bytes.Index(a, []byte("// END rgProducerSums"))
	if start < 0 || end <= start {
		t.Fatal("prior table unavailable")
	}
	old := map[byte]string{}
	for _, m := range regexp.MustCompile(`'([A-Z])': "([a-f0-9]*)"`).FindAllSubmatch(a[start:end], -1) {
		old[m[1][0]] = string(m[2])
	}
	cur := rgProducerSums
	if len(old) != len(cur) {
		t.Fatal("incomplete table")
	}
	for k, s := range cur {
		if s != old[k] {
			t.Logf("MA412 table changed %c", k)
		}
	}
	if _, trusted := rgBuildIdent(); !trusted {
		t.Fatal("incremental producer identity is not active")
	}
	exec := rgExecSum
	t.Cleanup(func() { rgExecSum = exec; rgProducerSums = cur })
	for _, exeChange := range []bool{false, true} {
		for run := range 3 {
			l := df24Lab(t)
			var sig [32]byte
			for i, name := range []string{"fill", "old-warm", "first-new", "new-warm"} {
				ver := 0
				if i >= 2 && exeChange {
					ver = 1
				}
				version := sha256.Sum256([]byte(fmt.Sprintf("MA412 upload-%d", ver)))
				rgExecSum = func() ([32]byte, error) { return version, nil }
				rgProducerSums = cur
				if i < 2 {
					rgProducerSums = old
				}
				start := time.Now()
				g := df24Graph(t, l.s, OptimizePolicy{})
				elapsed := time.Since(start)
				here := df24Sig(g)
				if i == 0 {
					sig = here
				} else if sig != here {
					t.Fatal("native graph differs")
				}
				r := g.pc.st
				if (i == 1 || i == 3) && (g.encs > 0 || r.OptionHits == 0) {
					t.Fatal("not warm", name, r)
				}
				t.Logf("MA412 run %d exe_change %t phase %s duration_us %d f_hit %d f_miss %d d_hit %d d_miss %d e_hit %d e_miss %d p_hit %d p_miss %d encodes %d writes %d new_wire_B %d",
					run, exeChange, name, elapsed.Microseconds(), r.FeatureHits, r.FeatureMisses, r.ShortlistHits, r.ShortlistMisses, r.EstimateHits, r.EstimateMisses, r.OptionHits, r.OptionMisses, g.encs, r.Written, r.WrittenBytes)
				g.close()
			}
		}
	}
}
