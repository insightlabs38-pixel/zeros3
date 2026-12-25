package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func cpu702() time.Duration {
	var r syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}

type weight702 struct {
	name                                 string
	read, whole, readBudget, wholeBudget float64
}

var weights702 = []weight702{{"archive", 0, 0, 0, 0}, {"one-read", 0, 1, 0, 0}, {"mixed", 20, 4, 0, 0}, {"hot", 400, 20, 2.5, 2}}

func TestBacklogNativeCanonicalWeights702(t *testing.T) {
	w := os.Getenv("ZEROS3_BACKLOG_702_ROOT")
	ts := os.Getenv("ZEROS3_BACKLOG_702_TS")
	get := func(p string) []byte {
		b, e := os.ReadFile(p)
		if e != nil {
			t.Fatal(e)
		}
		t.Logf("weight702 original %s %d %x", filepath.Base(p), len(b), sha256.Sum256(b))
		return b
	}
	for _, family := range []struct {
		name string
		data [][]byte
	}{{"typescript", [][]byte{get(filepath.Join(ts, "2.0.9.tgz")), get(filepath.Join(ts, "2.0.10.tgz"))}}, {"scientific", [][]byte{get(filepath.Join(w, "canon126/fixtures/ersst-dev.npy.gz")), get(filepath.Join(w, "canon126/fixtures/ersst-hold.npy.gz"))}}} {
		for _, mode := range []string{"ordinary", "mixed", "hot"} {
			t.Run(family.name+"/"+mode, func(t *testing.T) {
				dir := t.TempDir()
				s, e := OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				defer func() { s.Close() }()
				if e = s.CreateBucket("b"); e != nil {
					t.Fatal(e)
				}
				s.writeBinaryManifests = true
				if e = s.ensureFeature(agFeature); e != nil {
					t.Fatal(e)
				}
				for i, b := range family.data {
					done := s.beginOp()
					in, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b)), overlapFlush: true})
					if e == nil {
						_, e = s.commitIngested("b", fmt.Sprintf("v/%d", i), in, "application/octet-stream", nil, putCondition{})
					}
					done()
					if e != nil {
						t.Fatal(e)
					}
				}
				base := OptimizePolicy{AuthPolicy: AuthPolicy{AllowDelta: true, AllowRep: true, Order: "oldest", MaxBases: 3, Candidates: 4, Workers: 2, MaxDepth: 3}, Profile: "archive", Locality: []int{0, 32}, FastReencode: true, Canonical: mode != "ordinary"}
				policy := func(w weight702, apply bool) OptimizePolicy {
					p := base
					p.Apply = apply
					p.ReadWeight, p.WholeWeight, p.ReadBudget, p.WholeBudget = w.read, w.whole, w.readBudget, w.wholeBudget
					return p
				}
				if mode == "mixed" {
					for _, x := range weights702 {
						start, cpu := time.Now(), cpu702()
						r, e := s.AuthorityOptimize(t.Context(), policy(x, false))
						if e != nil || r.Failed != 0 {
							t.Fatal(e, r.Failed)
						}
						t.Logf("weight702 frontier family=%s weight=%s read_weight=%g whole_weight=%g planned=%d cold4k_model=%.3f whole_model=%.3f reps=%d deltas=%d changes=%+v optimizer_cpu=%s wall=%s reuse=%+v", family.name, x.name, x.read, x.whole, r.Planned.Bytes, r.Planned.Cold4KUS, r.Planned.WholeUS, r.Planned.Reps, r.Planned.Deltas, r.Changes, cpu702()-cpu, time.Since(start), r.Reuse)
					}
				}
				x := weights702[0]
				if mode == "mixed" {
					x = weights702[2]
				} else if mode == "hot" {
					x = weights702[3]
				}
				start, cpu := time.Now(), cpu702()
				r, e := s.AuthorityOptimize(t.Context(), policy(x, true))
				elapsed, used := time.Since(start), cpu702()-cpu
				if e != nil || r.Failed != 0 {
					t.Fatal("native actual apply", e, r.Failed)
				}
				if _, e = s.placeAuthorityArchive(t.Context(), 0, false, 0, 0, 0); e != nil {
					t.Fatal(e)
				}
				if e = s.Close(); e != nil {
					t.Fatal(e)
				}
				s, e = OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				logical, physical := o447Bytes(t, dir)
				t.Logf("weight702 actual family=%s mode=%s planned=%d model_cold4k=%.3f model_whole=%.3f actual_logical=%d actual_allocated=%d reps=%d applied=%d optimizer_cpu=%s wall=%s changes=%+v", family.name, mode, r.Planned.Bytes, r.Planned.Cold4KUS, r.Planned.WholeUS, logical, physical, r.Planned.Reps, r.Applied, used, elapsed, r.Changes)
				var cold, warm, whole time.Duration
				purge := func() {
					s.purgeReadCaches()
					if rc := s.rep.rc.Load(); rc != nil {
						rc.purge()
					}
					runtime.GC()
				}
				for i, b := range family.data {
					key := fmt.Sprintf("v/%d", i)
					for j := 0; j < 8; j++ {
						off := int64((j*911237 + 79) % (len(b) - 4096))
						purge()
						at := cpu702()
						_, m, e := s.headServed("b", key)
						if e != nil {
							t.Fatal(e)
						}
						got, e := s.readServedRange(m, off, off+4096)
						cold += cpu702() - at
						if e != nil || !bytes.Equal(got, b[off:off+4096]) {
							t.Fatal("exact cold range", e)
						}
						at = cpu702()
						got, e = s.readServedRange(m, off, off+4096)
						warm += cpu702() - at
						if e != nil || !bytes.Equal(got, b[off:off+4096]) {
							t.Fatal("exact warm range", e)
						}
					}
					purge()
					at := cpu702()
					ent, m, e := s.headServed("b", key)
					if e != nil {
						t.Fatal(e)
					}
					got, e := s.readServedRange(m, 0, ent.size)
					whole += cpu702() - at
					if e != nil || !bytes.Equal(got, b) {
						t.Fatal("exact whole source", e)
					}
				}
				t.Logf("weight702 read family=%s mode=%s cold4k_mean_cpu_us=%.3f warm4k_mean_cpu_us=%.3f whole_mean_cpu_us=%.3f", family.name, mode, float64(cold.Microseconds())/float64(8*len(family.data)), float64(warm.Microseconds())/float64(8*len(family.data)), float64(whole.Microseconds())/float64(len(family.data)))
				o447Deep(t, s)
			})
		}
	}
}
