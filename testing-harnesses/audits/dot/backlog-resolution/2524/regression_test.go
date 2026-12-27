package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestBacklogRepairGeometry2524(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != "f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69" {
		t.Fatal("source pin")
	}
	sift, e := os.ReadFile("/tmp/zs-resume/studies/2337/fixtures/base.bin")
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(sift)) != "14a29b145a50cd62bf2b184d88dc7180604dadbb0208fb183ea0e2bf7654ad72" {
		t.Fatal("genuine input pin")
	}
	for _, caseData := range []struct {
		name string
		b    []byte
	}{{"go-source", raw[:4<<20]}, {"sift-data", sift[:4<<20]}} {
		t.Run(caseData.name, func(t *testing.T) {
			dir := t.TempDir()
			s, e := OpenStore(filepath.Join(dir, "store"))
			must(e)
			defer s.Close()
			must(s.CreateBucket("actual"))
			for i := 0; i < len(caseData.b); i += 65536 {
				_, e = s.PutObject("actual", fmt.Sprint(i), caseData.b[i:min(i+65536, len(caseData.b))], "", nil)
				must(e)
			}
			s.sealSegments()
			rr, e := s.reachabilityScan(false, nil)
			must(e)
			if !rr.OK() {
				t.Fatal(rr.Issues)
			}
			_, e = s.repack(&rr, repackOptions{TargetBytes: 8 << 20, MaxLivePercent: 100, Compress: false, Layout: layoutLocality})
			must(e)
			var pk packInfo
			st := s.packSnap()
			for i, p := range st.packs {
				if !p.open && !st.isGone(uint32(i)) && p.size > pk.size {
					pk = p
				}
			}
			if pk.size < 2<<20 {
				t.Fatal("actual large pack", pk.size)
			}
			want, e := os.ReadFile(pk.path)
			must(e)
			p := &protPlaces{}
			for i := 0; i <= 8; i++ {
				d := filepath.Join(dir, fmt.Sprint("p-", i))
				must(os.MkdirAll(filepath.Join(d, "tmp"), 0755))
				group := fmt.Sprint((i - 1) / 2)
				p.all = append(p.all, protPlace{dir: d, group: group, local: i == 0})
			}
			type geo struct {
				g                protGeom
				set              *protSet
				bytes, allocated int64
				tolerance        int
			}
			var shapes []geo
			for _, k := range []int{2, 4, 6} {
				g := protGeom{k: k, m: 2, slice: protDefaultSlice, size: pk.size}
				var stats protEncodeStats
				must(protEncodePack(pk.path, pk.id, g, false, p, nil, nil, &stats, map[int]bool{}))
				sets, e := scanProtSets(p)
				must(e)
				var ss *protSet
				for _, x := range sets[pk.id] {
					if x.is(g) {
						ss = x
						break
					}
				}
				if ss == nil || !ss.complete(g, p, false) {
					t.Fatal("actual complete shape")
				}
				var allocated int64
				for _, x := range ss.files {
					allocated += allocatedBytes(filepath.Join(p.all[x.place].dir, x.name))
				}
				tol := ss.spread(ss.columns(g, p), p)
				if tol < 1 {
					t.Fatal("unsafe actual geometry")
				}
				shapes = append(shapes, geo{g, ss, stats.Written, allocated, tol})
			}
			rng := rand.New(rand.NewSource(2524))
			type q struct {
				off int64
				n   int
			}
			var queries []q
			for _, n := range []int{4096, 65536, 256 << 10} {
				for i := 0; i < 48; i++ {
					off := rng.Int63n(int64(len(want) - n + 1))
					queries = append(queries, q{off, n})
				}
			}
			for rep := 0; rep < 3; rep++ {
				for shift := range shapes {
					shape := shapes[(rep+shift)%len(shapes)]
					for _, failed := range []string{"none", "0", "1", "2", "3"} {
						ss := *shape.set
						ss.files = nil
						for _, x := range shape.set.files {
							if failed == "none" || p.all[x.place].group != failed {
								ss.files = append(ss.files, x)
							}
						}
						rd, e := openProtSet(&ss, p, "")
						must(e)
						var req, helper int64
						var wall time.Duration
						for _, q := range queries {
							clear(rd.cache)
							before := rd.read
							t0 := time.Now()
							b := make([]byte, q.n)
							_, e = rd.ReadAt(b, q.off)
							must(e)
							wall += time.Since(t0)
							if !bytes.Equal(b, want[q.off:q.off+int64(q.n)]) {
								t.Fatal("exact selected native bytes")
							}
							req += int64(q.n)
							helper += rd.read - before
						}
						clear(rd.cache)
						t0 := time.Now()
						before := rd.read
						out := make([]byte, len(want))
						_, e = rd.ReadAt(out, 0)
						must(e)
						if !bytes.Equal(out, want) {
							t.Fatal("exact full native bytes")
						}
						elapsed := time.Since(t0)
						fullHelper := rd.read - before
						rd.close()
						t.Logf("source=%s pack=%d k=%d m=2 groupTolerance=%d failed=%s rep=%d wireBytes=%d allocated=%d points=%d requested=%d helper=%d wall=%s fullHelper=%d fullWall=%s", caseData.name, pk.size, shape.g.k, shape.tolerance, failed, rep, shape.bytes, shape.allocated, len(queries), req, helper, wall, fullHelper, elapsed)
					}
				}
			}
			v, e := s.Verify(true)
			must(e)
			if !v.OK() {
				t.Fatal(v.Issues)
			}
		})
	}
}
