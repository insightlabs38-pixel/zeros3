package main

import (
	"crypto/sha256"
	"fmt"
	"maps"
	"runtime"
	"testing"
	"time"
)

type rootRow4674 struct {
	scope       rootScope
	bucket, key string
	refs        []chunkRef
}
type cohortResult4674 struct {
	labels  map[int32]string
	tracked int
}

func cohort4674(rows []rootRow4674, loc map[[32]byte]int32, count, arm int, ignore bool) cohortResult4674 {
	// The compact arm uses a present nil map as an exact shared sentinel.
	owners := map[int32]map[string]struct{}{}
	for _, r := range rows {
		root := ""
		if arm == 0 {
			root = fmt.Sprint(r.scope) + "\x00" + r.bucket + "\x00" + r.key
		}
		for _, c := range r.refs {
			sum, e := decodeHexSHA256(c.SHA256)
			if e != nil {
				continue
			}
			pack, ok := loc[sum]
			if !ok {
				continue
			}
			set, seen := owners[pack]
			if arm == 2 && seen && set == nil {
				continue
			}
			if set == nil {
				set = make(map[string]struct{})
				owners[pack] = set
			}
			if len(set) <= remoteCohortKeys {
				if root == "" {
					root = fmt.Sprint(r.scope) + "\x00" + r.bucket + "\x00" + r.key
				}
				set[root] = struct{}{}
				if arm == 2 && len(set) > remoteCohortKeys {
					owners[pack] = nil
				}
			}
		}
	}
	result := cohortResult4674{labels: make(map[int32]string, count)}
	for i := 0; i < count; i++ {
		id := int32(i)
		set, seen := owners[id]
		result.tracked += len(set)
		if arm == 2 && seen && set == nil && !ignore {
			result.labels[id] = "shared"
		} else {
			result.labels[id] = remoteCohort(set, ignore)
		}
	}
	return result
}

func TestMA4674ExactColdCohorts(t *testing.T) {
	const roots = 65536
	const count = 1024
	cold := make([]chunkRef, count)
	loc := make(map[[32]byte]int32, count)
	for i := range cold {
		key := sha256.Sum256([]byte(fmt.Sprintf("cold-pack-%d", i)))
		cold[i] = chunkRef{SHA256: fmt.Sprintf("%x", key), Length: 32768}
		loc[key] = int32(i)
	}
	hot := chunkRef{SHA256: fmt.Sprintf("%x", sha256.Sum256([]byte("outside cold locator"))), Length: 32768}
	for _, shape := range []string{"all-hot", "sparse-cold", "duplicate-root", "shared", "fanned"} {
		rows := make([]rootRow4674, roots)
		for i := range rows {
			hit := cold[i%count]
			name := fmt.Sprintf("project/%08d", i)
			refs := []chunkRef{hot, hot}
			if shape == "fanned" {
				refs[1] = hit
			}
			if shape == "sparse-cold" && i%97 == 0 {
				refs[1] = hit
			}
			if shape == "shared" {
				refs[1] = cold[i%128]
			}
			if shape == "duplicate-root" {
				name = fmt.Sprintf("project/%08d", i%count)
				refs[1] = hit
			}
			rows[i] = rootRow4674{scope: rootScope(i % int(numScopes)), bucket: "test", key: name, refs: refs}
		}
		for _, ignore := range []bool{false, true} {
			stock := cohort4674(rows, loc, count, 0, ignore)
			for arm := 1; arm <= 2; arm++ {
				got := cohort4674(rows, loc, count, arm, ignore)
				if !maps.Equal(stock.labels, got.labels) {
					t.Fatal("different cohort ownership", shape, ignore, arm)
				}
				if arm == 1 && stock.tracked != got.tracked {
					t.Fatal("lazy map count changed", shape, ignore)
				}
			}
		}
		for round := 0; round < 3; round++ {
			for j := 0; j < 3; j++ {
				arm := (round + j) % 3
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				start := time.Now()
				got := cohort4674(rows, loc, count, arm, false)
				elapsed := time.Since(start)
				runtime.ReadMemStats(&b)
				if len(got.labels) != count {
					t.Fatal("incomplete packs")
				}
				t.Logf("MA4674 shape=%s arm=%d round=%d roots=%d labels=%d retained_entries=%d alloc=%d ns=%d",
					shape, arm, round, len(rows), len(got.labels), got.tracked, b.TotalAlloc-a.TotalAlloc, elapsed.Nanoseconds())
			}
		}
	}
}
