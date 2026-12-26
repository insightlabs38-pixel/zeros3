package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"syscall"
	"testing"
	"time"
)

func TestBacklogReferenceHistoryEligibility1916(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	dir := "/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/resume0216/ma3434/fixture"
	raw, e := os.ReadFile(filepath.Join(dir, "curl-8.24.0.tar.gz"))
	ok(e)
	for _, depthLimit := range []int{1, 2} {
		t.Run(fmt.Sprint(depthLimit), func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			ok(e)
			defer s.Close()
			ok(s.CreateBucket("versions"))
			ok(s.KeepVersions("versions"))
			p := (AuthPolicy{MaxDepth: depthLimit, MinSaving: .001, MinObject: 4096, MaxBases: 1, AllowDelta: true, Workers: 2}).norm()
			m := &authMigrator{ctx: t.Context(), s: s, pol: p, refs: map[[32]byte]int{}, phys: map[[32]byte]int64{}, depth: map[int]int{}, byKey: map[string][]int{}, index: map[uint64][]int{}, sketch: map[int][]uint64{}, repC: map[int]*authRepCand{}, groups: map[int]*AuthGroup{}, idx: &authIdxCache{budget: authIdxCacheBytes, m: map[[32]byte]*authIdxEnt{}}, wc: newAuthWinCache(authPlanWinCacheBytes)}
			var bodies [][]byte
			for i := 0; i < 384; i++ {
				key := fmt.Sprint(i % 2)
				off := 65536 * (i%2 + 1)
				b := bytes.Clone(raw[off : off+16384])
				if i%8 == 0 && i > 0 {
					copy(b[8192:12288], raw[131072+i*4096:131072+i*4096+4096])
				}
				binary.LittleEndian.PutUint64(b[2000:2008], uint64(i))
				o, e := s.PutObject("versions", key, b, "application/octet-stream", nil)
				ok(e)
				man, e := s.readVerifiedManifest(o.manifestUUID, o.manifestSHA256)
				ok(e)
				sha, e := decodeHexSHA256(man.ObjectSHA256)
				ok(e)
				m.order = append(m.order, &authObj{sha: sha, man: man, bucket: "versions", key: key})
				m.countChunks(man.Chunks)
				bodies = append(bodies, b)
			}
			filtered := func() map[string][]int {
				x := make(map[string][]int, len(m.byKey))
				for k, js := range m.byKey {
					for _, j := range js {
						if m.depth[j] < m.pol.MaxDepth {
							x[k] = append(x[k], j)
						}
					}
				}
				return x
			}
			cpu := func() int64 {
				var u syscall.Rusage
				_ = syscall.Getrusage(syscall.RUSAGE_SELF, &u)
				return u.Utime.Nano() + u.Stime.Nano()
			}
			for i, o := range m.order {
				sk := authFeatures(bodies[i], 16)
				native := m.byKey
				eligible := filtered()
				for _, windowed := range []bool{false, true} {
					a := m.candidates(i, sk, windowed)
					m.byKey = eligible
					b := m.candidates(i, sk, windowed)
					m.byKey = native
					if !slices.Equal(a, b) {
						t.Fatal("candidate order mismatch", i, windowed, a, b)
					}
				}
				if i == 127 || i == 255 || i == 383 {
					before := len(native["versions\x00"+o.key])
					after := len(eligible["versions\x00"+o.key])
					for pair := 0; pair < 5; pair++ {
						for arm := 0; arm < 2; arm++ {
							old := (pair+arm)%2 == 0
							if old {
								m.byKey = native
							} else {
								m.byKey = eligible
							}
							runtime.GC()
							var a, z runtime.MemStats
							runtime.ReadMemStats(&a)
							c := cpu()
							st := time.Now()
							var sum int
							for k := 0; k < 128; k++ {
								x := m.candidates(i, sk, false)
								for _, j := range x {
									sum += j
								}
							}
							runtime.ReadMemStats(&z)
							t.Logf("depth=%d prefix=%d history=%d eligible=%d pair=%d old=%t exactRankSum=%d wall=%v cpu=%d alloc=%d", depthLimit, i, before, after, pair, old, sum, time.Since(st), cpu()-c, z.TotalAlloc-a.TotalAlloc)
						}
					}
					m.byKey = native
				}
				ok(m.process(i, o))
			}
			dep := map[int]int{}
			for _, v := range m.depth {
				dep[v]++
			}
			t.Logf("depth=%d originalBodies=%d plans=%d depthDistribution=%v", depthLimit, len(bodies), len(m.rep.Plans), dep)
			if len(m.rep.Plans) != len(bodies) {
				t.Fatal("native process count")
			}
			for i, o := range m.order {
				b, e := s.manifestBytes(o.man)
				ok(e)
				if !bytes.Equal(b, bodies[i]) {
					t.Fatal("body")
				}
			}
			v, e := s.Verify(true)
			ok(e)
			if !v.OK() {
				t.Fatal(v.Issues)
			}
		})
	}
}
