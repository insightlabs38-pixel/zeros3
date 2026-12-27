package main

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"fmt"
	"maps"
	"os"
	"runtime"
	"slices"
	"testing"
	"time"
)

func TestBacklogActualRetirementOrder2303(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base227/zeros3.go")
	must(e)
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	must(s.CreateBucket("revert"))
	must(s.KeepVersions("revert"))
	put := func(k string, p []byte) manifestV1 {
		o, e := s.PutObject("revert", k, p, "application/octet-stream", nil)
		must(e)
		m, e := s.readVerifiedManifest(o.manifestUUID, o.manifestSHA256)
		must(e)
		return m
	}
	// Actual source-derived mixed families, stable base changes.
	for i := 0; i < 6; i++ {
		at := i * 117903
		body := bytes.Clone(raw[at : at+(512<<10)])
		k := fmt.Sprintf("history/%d", i)
		put(k, body)
		for v := 0; v < 2; v++ {
			body = bytes.Clone(body)
			for j := v * 257; j < len(body); j += 4096 {
				body[j] ^= byte(v + 1)
			}
			put(k, body)
		}
	}
	report, e := s.AuthorityMigrate(AuthPolicy{Bucket: "revert", Prefix: "history/", Apply: true, AllowDelta: true, MinSaving: .001, MinObject: 32768, MaxDepth: 2, MaxBases: 1, Candidates: 4, Workers: 2, Order: "oldest"})
	must(e)
	for i := 0; i < 1024; i++ {
		at := i * 7937 % (len(raw) - 4096)
		p := append(bytes.Clone(raw[at:at+4096]), []byte(fmt.Sprintf("pin/%d", i))...)
		m := put(fmt.Sprintf("pin/%d", i), p)
		must(s.authEnsurePin(&authObj{sha: sha256.Sum256(p), man: m}))
	}
	files, e := s.authFiles()
	must(e)
	depth := map[[32]byte]byte{}
	var ds []byte
	var live [][32]byte
	var counts [authHardDepth + 1]int
	for i, id := range files {
		if i > 0 && bytes.Compare(files[i-1][:], id[:]) >= 0 {
			t.Fatal("native sorted unique invariant")
		}
		r, e := s.authLoad(id)
		must(e)
		if r == nil {
			continue
		}
		if r.Depth > authHardDepth {
			t.Fatal("depth limit")
		}
		depth[id] = r.Depth
		live = append(live, id)
		ds = append(ds, r.Depth)
		counts[r.Depth]++
	}
	if len(depth) < 1000 || counts[0] == len(depth) {
		t.Fatalf("no actual mixed persisted authority graph: counts=%v report=%+v", counts, report)
	}
	exact := slices.Collect(maps.Keys(depth))
	slices.SortFunc(exact, func(a, b [32]byte) int { return cmp.Or(cmp.Compare(depth[b], depth[a]), bytes.Compare(a[:], b[:])) })
	t.Logf("actual native records=%d depths=%v", len(depth), counts)
	for rep := 0; rep < 3; rep++ {
		for j := 0; j < 3; j++ {
			arm := (rep + j) % 3
			runtime.GC()
			var before, after runtime.MemStats
			runtime.ReadMemStats(&before)
			start := time.Now()
			// All arms consume exactly ordered IDs into the same comparison sink;
			// depth array scan can stream without an order slice on real retirement.
			for k := 0; k < 48; k++ {
				pos := 0
				emit := func(id [32]byte) {
					if pos >= len(exact) || exact[pos] != id {
						t.Fatal("exact first-retirement prefix", pos)
					}
					pos++
				}
				switch arm {
				case 0:
					order := slices.Collect(maps.Keys(depth))
					slices.SortFunc(order, func(a, b [32]byte) int { return cmp.Or(cmp.Compare(depth[b], depth[a]), bytes.Compare(a[:], b[:])) })
					for _, id := range order {
						emit(id)
					}
				case 1:
					var buckets [authHardDepth + 1][][32]byte
					for i, id := range live {
						buckets[ds[i]] = append(buckets[ds[i]], id)
					}
					for d := authHardDepth; d >= 0; d-- {
						for _, id := range buckets[d] {
							emit(id)
						}
					}
				case 2:
					for d := authHardDepth; d >= 0; d-- {
						for i, id := range live {
							if ds[i] == byte(d) {
								emit(id)
							}
						}
					}
				}
				if pos != len(exact) {
					t.Fatal("incomplete order")
				}
			}
			wall := time.Since(start)
			runtime.ReadMemStats(&after)
			t.Logf("arm=%d rep=%d runs=48 rows=%d depth_array=%d alloc=%d wall=%s", arm, rep, len(exact), len(ds), after.TotalAlloc-before.TotalAlloc, wall)
		}
	}
	before, e := s.Verify(true)
	must(e)
	if !before.OK() {
		t.Fatal(before.Issues)
	}
	start := time.Now()
	res, e := s.AuthorityRevertAll()
	must(e)
	if res.Records != len(exact) || res.Retired != len(exact) {
		t.Fatal("actual complete ordinary revert", res)
	}
	final, e := s.Verify(true)
	must(e)
	if !final.OK() {
		t.Fatal(final.Issues)
	}
	remain, e := s.authFiles()
	must(e)
	if len(remain) != 0 {
		t.Fatal("actual remaining authority records")
	}
	t.Logf("actual full native stock materialization/retirement elapsed=%s report=%+v", time.Since(start), res)
}
