package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestBacklogNativeHistoryEligibility1922(t *testing.T) {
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
			stockHistory := map[string][]int{}
			for i, o := range m.order {
				sk := authFeatures(bodies[i], 16)
				native := m.byKey
				for key, js := range stockHistory {
					var allowed []int
					for _, j := range js {
						if m.depth[j] < m.pol.MaxDepth {
							allowed = append(allowed, j)
						}
					}
					if !slices.Equal(allowed, native[key]) {
						t.Fatal("known eligible source order", i, key)
					}
				}
				for _, win := range []bool{false, true} {
					m.byKey = stockHistory
					a := m.candidates(i, sk, win)
					m.byKey = native
					b := m.candidates(i, sk, win)
					if !slices.Equal(a, b) {
						t.Fatal("exact original ranked source roster", i, win, a, b)
					}
				}
				if i == 127 || i == 255 || i == 383 {
					key := o.bucket + "\x00" + o.key
					t.Logf("depth=%d prefix=%d originalHistory=%d eligibleHistory=%d", depthLimit, i, len(stockHistory[key]), len(native[key]))
				}
				ok(m.process(i, o))
				key := o.bucket + "\x00" + o.key
				stockHistory[key] = append(stockHistory[key], i)
			}
			if len(m.done) != len(m.order) {
				t.Fatal("all native processed identities must remain")
			}
			for i, j := range m.done {
				if i != j {
					t.Fatal("original done ordering")
				}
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
