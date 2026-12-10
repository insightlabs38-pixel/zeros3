package main

import (
	"bytes"
	"maps"
	"os"
	"runtime"
	"slices"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

var ma1023Mode atomic.Int64

func ma1023CPU() int64 {
	var u syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &u); e != nil {
		panic(e)
	}
	return (u.Utime.Sec+u.Stime.Sec)*1e6 + u.Utime.Usec + u.Stime.Usec
}
func TestMA1023DetachedCohort(t *testing.T) {
	pairs := []struct {
		name  string
		files []string
	}{
		{"jq", []string{"jq-1.6.tar.gz", "jq-1.7.tar.gz", "jq-1.8.1.tar.gz"}},
		{"nginx", []string{"release-1.26.3.tar.gz", "release-1.28.0.tar.gz", "release-1.29.4.tar.gz"}},
		{"same-plain", nil},
	}
	for _, p := range pairs {
		t.Run(p.name, func(t *testing.T) {
			var bodies [][]byte
			for _, name := range p.files {
				b, e := os.ReadFile("../../ma849/archives/" + name)
				mustOK(t, e)
				bodies = append(bodies, b)
			}
			if len(bodies) == 0 {
				raw := gf2TarFixture(t, false)
				bodies = [][]byte{gf2GzipFixture(t, raw, 1, 65<<10, "first.tar"), gf2GzipFixture(t, raw, 5, 73<<10, "second.tar"), gf2GzipFixture(t, raw, 9, 83<<10, "third.tar")}
			}
			l := newAuthLab(t)
			var inputs []detachedDeflateInput
			for i, b := range bodies {
				key := "version" + string(rune('a'+i))
				l.put(key, b)
				inputs = append(inputs, detachedDeflateInput{manifest: l.man(key), wire: b})
			}
			var ref []*compiledAuthCandidate
			modes := []int64{0, 1, 2, 4, 7, 8}
			for round := range 4 {
				for j := range modes {
					arm := modes[(round+j)%len(modes)]
					ma1023Mode.Store(arm)
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					c, w := ma1023CPU(), time.Now()
					all, e := prepareDetachedDeflate(t.Context(), inputs)
					dur, cpu := time.Since(w), ma1023CPU()-c
					runtime.ReadMemStats(&b)
					mustOK(t, e)
					if round == 0 && arm == 0 {
						ref = all
					}
					if len(all) != len(ref) {
						t.Fatal("candidate count changed")
					}
					var recs, frames int
					for i, q := range all {
						r := ref[i]
						if q == nil || r == nil {
							if q != r {
								t.Fatal("candidate availability changed")
							}
							continue
						}
						if q.root.Rep != r.root.Rep || !maps.EqualFunc(q.records, r.records, bytes.Equal) || len(q.frames) != len(r.frames) {
							t.Fatal("detached exact archive product changed")
						}
						recs += len(q.records)
						frames += len(q.frames)
						for j, f := range q.frames {
							x := r.frames[j]
							if f.start != x.start || f.end != x.end || !slices.Equal(f.components, x.components) {
								t.Fatal("native frame dependency changed")
							}
						}
						rep, e := unmarshalRep(q.records[q.root.Rep], repProdLimits)
						mustOK(t, e)
						plan, e := parseDeflateTranslate(rep.Recipe)
						mustOK(t, e)
						load := func(h [32]byte) ([]byte, error) {
							if v, ok := q.records[h]; ok {
								return v, nil
							}
							return nil, errRepMissing
						}
						want := bodies[i]
						full, _, e := plan.read(0, len(want), len(rep.Recipe), load)
						mustOK(t, e)
						if !bytes.Equal(full, want) {
							t.Fatal("complete translated artifact changed")
						}
						off, n := len(want)/3, min(len(want)/3, 4096)
						part, _, e := plan.read(off, n, len(rep.Recipe), load)
						mustOK(t, e)
						if !bytes.Equal(part, want[off:off+n]) {
							t.Fatal("translated partial artifact changed")
						}
					}
					if recs == 0 || frames == 0 {
						t.Fatal("native detached compiler did not yield a selected candidate")
					}
					t.Logf("MA1023 cohort=%s round=%d arm=%d cpu=%d wall=%d B=%d N=%d records=%d frames=%d", p.name, round, arm, cpu, dur.Microseconds(), b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs, recs, frames)
				}
			}
		})
	}
	ma1023Mode.Store(0)
}
