package main

import (
	"bytes"
	"compress/gzip"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
	"time"
)

func TestBacklogNativeGroupReclaimableReuse1840(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	ok(e)
	defer s.Close()
	ok(s.CreateBucket("group"))
	ok(s.CreateBucket("external"))
	src, e := os.ReadFile("/tmp/zs-base211/zeros3.go")
	ok(e)
	var objs []*authObj
	var bodies [][]byte
	// Native valid gzip streams of overlapping real Go source, with body
	// differences and producer-level literal/header differences.
	for i := range 12 {
		var b bytes.Buffer
		z := gzip.NewWriter(&b)
		z.Name = fmt.Sprintf("source-%d.go", i)
		p := bytes.Clone(src[128<<10 : (128+768)<<10])
		for j := i * 211; j < len(p); j += 7919 {
			p[j] ^= byte(i + 1)
		}
		_, e = z.Write(p)
		ok(e)
		ok(z.Close())
		bodies = append(bodies, bytes.Clone(b.Bytes()))
	}
	corpus := os.Getenv("ZS_DOT_CORPUS1820")
	if corpus == "" {
		corpus = "/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/resume0216/ma3434/fixture"
	}
	for _, v := range []string{"8.23.0", "8.24.0"} {
		p, e := os.ReadFile(filepath.Join(corpus, "curl-"+v+".tar.gz"))
		ok(e)
		bodies = append(bodies, p)
	}
	// Legitimate ordinary object outside the representation family, explicitly
	// included in the internal seam for partial-construct path.
	bodies = append(bodies, bytes.Clone(src[4<<20:(4<<20)+(128<<10)]))
	for i, p := range bodies {
		o, e := s.PutObject("group", fmt.Sprintf("obj-%d", i), p, "application/octet-stream", nil)
		ok(e)
		m, e := s.readVerifiedManifest(o.manifestUUID, o.manifestSHA256)
		ok(e)
		sha, e := decodeHexSHA256(m.ObjectSHA256)
		ok(e)
		objs = append(objs, &authObj{sha: sha, man: m, bucket: "group", key: fmt.Sprint(i)})
	}
	// Real overlapping CDC ownership outside the group (ordinary source body
	// with a prefix of one complete gzip body, not a duplicated map count).
	_, e = s.PutObject("external", "shared", append(bytes.Clone(bodies[len(bodies)-2]), src[:64<<10]...), "application/octet-stream", nil)
	ok(e)
	refs := map[[32]byte]int{}
	all := &authMigrator{refs: refs}
	ok(s.eachLiveManifest(nil, func(x liveMan) error { all.countChunks(x.man.Chunks); return nil }))
	mak := func(current bool, cache *authPlanCache, phys map[[32]byte]int64) *authMigrator {
		pol := AuthPolicy{MinRepGroup: 2, MinSaving: 0.001, CodecReplay: true, AllowRep: true, PriceCurrentStorage: current, cache: cache}.norm()
		return &authMigrator{ctx: t.Context(), s: s, pol: pol, order: objs, refs: refs, phys: phys, repC: map[int]*authRepCand{}, groups: map[int]*AuthGroup{}, wc: newAuthWinCache(authPlanWinCacheBytes), dryRep: true}
	}
	type summary struct {
		Groups    map[int]*AuthGroup
		Marginals map[int]int64
		Accepted  map[int]bool
		Abort     map[repKind]bool
	}
	snap := func(m *authMigrator) summary {
		a := summary{m.groups, map[int]int64{}, map[int]bool{}, m.pol.cache.repAbort}
		for i, c := range m.repC {
			a.Marginals[i] = c.marginal
			a.Accepted[i] = c.accepted
		}
		return a
	}
	for _, current := range []bool{false, true} {
		for _, partial := range []bool{false, true} {
			count := len(objs) - 1
			if partial {
				count++
			}
			kinds := map[int]repKind{}
			for i := range count {
				kinds[i] = repKindGzip
			}
			counts := map[repKind]int{repKindGzip: count}
			// Build native candidate cache exactly once with the frozen original.
			baseC := newAuthPlanCache()
			stock := mak(current, baseC, map[[32]byte]int64{})
			ok(stock.stockPlanRepGroupsUnion1840(kinds, counts))
			if len(baseC.repC) < 2 {
				t.Fatal("insufficient native constructors", len(baseC.repC))
			}
			want := snap(stock)
			t.Logf("current=%t partial=%t constructed=%d decision=%+v", current, partial, len(baseC.repC), stock.groups[0])
			// Cold physical prices and constructor path are checked once independently,
			// then split cached constructor/price path into alternating repeated arms.
			cold := mak(current, newAuthPlanCache(), map[[32]byte]int64{})
			ok(cold.planRepGroupsUnion(kinds, counts))
			if !reflect.DeepEqual(snap(cold), want) {
				t.Fatalf("cold plan mismatch %#v %#v", snap(cold), want)
			}
			for trial := range 4 {
				for arm := range 2 {
					old := (trial+arm)%2 == 0
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					st := time.Now()
					for range 12 {
						c := newAuthPlanCache()
						for k, v := range baseC.repC {
							c.repC[k] = v
						}
						phys := make(map[[32]byte]int64, len(stock.phys))
						for k, v := range stock.phys {
							phys[k] = v
						}
						m := mak(current, c, phys)
						if old {
							ok(m.stockPlanRepGroupsUnion1840(kinds, counts))
						} else {
							ok(m.planRepGroupsUnion(kinds, counts))
						}
						if !reflect.DeepEqual(snap(m), want) {
							t.Fatal("cached group decision differs")
						}
					}
					elapsed := time.Since(st)
					runtime.ReadMemStats(&b)
					t.Logf("current=%t partial=%t stock=%t trial=%d ns/op=%d alloc/op=%d", current, partial, old, trial, elapsed.Nanoseconds()/12, (b.TotalAlloc-a.TotalAlloc)/12)
				}
			}
		}
	}
	v, e := s.Verify(true)
	ok(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
