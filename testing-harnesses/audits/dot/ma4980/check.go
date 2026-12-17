package main

import (
	"crypto/sha256"
	"fmt"
	"maps"
	"runtime"
	"slices"
	"syscall"
	"testing"
	"time"
)

func ma4980CPU(t *testing.T) int64 {
	var u syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &u); e != nil {
		t.Fatal(e)
	}
	return u.Utime.Nano() + u.Stime.Nano()
}
func TestMA4980OwnerNamesRealOffloadPlan(t *testing.T) {
	r := newDF22Remote(t)
	for _, tc := range []struct {
		name  string
		small bool
		hot   int
	}{{"many-hot", true, 768}, {"cold-multichunk", false, 128}} {
		t.Run(tc.name, func(t *testing.T) {
			var dir string
			var want map[string][]byte
			if tc.small {
				old := b4FixturePackBytes
				b4FixturePackBytes = 72 << 10
				dir, want = func() (string, map[string][]byte) {
					defer func() { b4FixturePackBytes = old }()
					return b4Fixture(t, 128, 9000)
				}()
				_, e := tierMove(dir, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true})
				mustOK(t, e)
			} else {
				dir, want = df22Store(t, 16, 1_200_000)
			}
			df22Init(t, dir, r, "ma4980/"+tc.name)
			s, e := OpenStore(dir)
			mustOK(t, e)
			defer s.Close()
			entries, e := s.captureSnapshotEntries("b", "")
			mustOK(t, e)
			mustOK(t, s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: "b", Entries: entries}))
			cold, same := 0, 0
			for i := range tc.hot {
				key := fmt.Sprintf("hot/%04d", i)
				body := b4Body(4300+i, 6500)
				_, e = s.PutObject("b", key, body, "application/octet-stream", nil)
				mustOK(t, e)
				want[key] = body
			}
			s.sealSegments()
			upload, e := s.CreateMultipartUpload("b", "hot/active", "", nil)
			mustOK(t, e)
			_, e = s.UploadPart("b", "hot/active", upload, 1, b4Body(1542, 72<<10))
			mustOK(t, e)
			s.sealSegments()
			observe := func(out *[32]byte) func(map[int32]map[string]struct{}, [][]offloadMember) {
				return func(owners map[int32]map[string]struct{}, groups [][]offloadMember) {
					h := sha256.New()
					for _, idx := range slices.Sorted(maps.Keys(owners)) {
						ss := slices.Sorted(maps.Keys(owners[idx]))
						_, _ = fmt.Fprintf(h, "p:%d owners:%d\n", idx, len(ss))
						for _, name := range ss {
							_, _ = fmt.Fprintf(h, "%d:%s", len(name), name)
						}
					}
					for i, group := range groups {
						_, _ = fmt.Fprintf(h, "group:%d size:%d\n", i, len(group))
						for _, p := range group {
							_, _ = fmt.Fprintf(h, "%s:%s:%d\n", p.info.id, p.cohort, p.info.size)
						}
					}
					h.Sum((*out)[:0])
				}
			}
			opt := DefaultRemoteOffloadOptions()
			opt.BundleBelow, opt.BundleTarget = 2<<20, 5<<20
			var before [32]byte
			var work ma4980Work
			b, e := s.ma4980Offload(opt, 0, &work, observe(&before))
			mustOK(t, e)
			cold = work.visits
			if b.Packs < 4 || work.lookup < tc.hot || cold < 4 {
				t.Fatalf("insufficient inventory: %+v %+v", b, work)
			}
			for r := 0; r < 5; r++ {
				for j := 0; j < 4; j++ {
					arm := (r + j) % 4
					mode := arm
					if mode == 3 {
						mode = 0
					}
					var after [32]byte
					var w ma4980Work
					tap := observe(&after)
					runtime.GC()
					var m, n runtime.MemStats
					runtime.ReadMemStats(&m)
					cpu := ma4980CPU(t)
					ts := time.Now()
					plan, e := s.ma4980Offload(opt, mode, &w, tap)
					ns := time.Since(ts).Nanoseconds()
					cpu = ma4980CPU(t) - cpu
					runtime.ReadMemStats(&n)
					mustOK(t, e)
					if before != after || plan != b || w.lookup != work.lookup || w.visits != cold || w.labels > work.labels || w.updates > work.updates {
						t.Fatalf("changed actual plan, mode %d: %+v/%+v %v/%v", mode, plan, b, w, work)
					}
					if mode == 0 && w != work || mode == 1 && w.updates != work.updates {
						t.Fatalf("unexpected stock/lazy comparison %v/%v", w, work)
					}
					if !tc.small && mode == 2 && w.updates < work.updates {
						same++
					}
					t.Logf("MA4980 shape=%s r=%d arm=%d labels=%d probes=%d cold=%d updates=%d packs=%d bundles=%d alloc=%d cpu_ns=%d ns=%d", tc.name, r, arm, w.labels, w.lookup, w.visits, w.updates, plan.Packs, plan.Bundles, n.TotalAlloc-m.TotalAlloc, cpu, ns)
				}
			}
			if !tc.small && same == 0 {
				t.Log("negative: real cold-root order exposed no repeated pack updates")
			}
			df22ReadAll(t, s, want)
			v, e := s.Verify(true)
			mustOK(t, e)
			if !v.OK() {
				t.Fatalf("deep readback: %+v", v.Issues)
			}
		})
	}
}
