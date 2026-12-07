package ma374

import (
	"fmt"
	"math/rand"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

type snapshotDescriptorV1 struct{ Entries []snapshotEntryV1 }
type snapshotEntryV1 struct{ ManifestUUID, ManifestSHA256 string }
type bundleManifestRef struct {
	uuid string
	sha  [32]byte
}

func bundleErr(msg string, args ...any) error { return fmt.Errorf(msg, args...) }

func ordinalInventory(es []snapshotEntryV1, mode int) ([]bundleManifestRef, error) {
	if mode == 0 {
		return bundleManifestRefs(snapshotDescriptorV1{es})
	}
	// Only monotone UUID batches can avoid both the map and sorting scratch.
	monotone := slices.IsSortedFunc(es, func(a, b snapshotEntryV1) int { return strings.Compare(a.ManifestUUID, b.ManifestUUID) })
	if !monotone && mode == 2 {
		return bundleManifestRefs(snapshotDescriptorV1{es})
	}
	var order []uint32
	if !monotone {
		order = make([]uint32, len(es))
		for i := range order {
			order[i] = uint32(i)
		}
		slices.SortFunc(order, func(a, b uint32) int { return strings.Compare(es[a].ManifestUUID, es[b].ManifestUUID) })
	}
	at := func(i int) snapshotEntryV1 {
		if order != nil {
			i = int(order[i])
		}
		return es[i]
	}
	groups := 0
	for i := 0; i < len(es); {
		lead := at(i)
		i++
		groups++
		for i < len(es) {
			next := at(i)
			if next.ManifestUUID != lead.ManifestUUID {
				break
			}
			if next.ManifestSHA256 != lead.ManifestSHA256 {
				return nil, bundleErr("snapshot references manifest %s with two different hashes", lead.ManifestUUID)
			}
			i++
		}
	}
	refs := make([]bundleManifestRef, 0, groups)
	for i := 0; i < len(es); {
		x := at(i)
		sum, e := decodeHexSHA256(x.ManifestSHA256)
		if e != nil {
			return nil, bundleErr("manifest %s: %v", x.ManifestUUID, e)
		}
		refs = append(refs, bundleManifestRef{uuid: x.ManifestUUID, sha: sum})
		i++
		for i < len(es) && at(i).ManifestUUID == x.ManifestUUID {
			i++
		}
	}
	return refs, nil
}

func TestMA375Ordinal(t *testing.T) {
	rng := rand.New(rand.NewSource(375))
	for _, n := range []int{32768, 262144} {
		for _, shape := range []string{"ascending", "near-ascending", "random", "reverse", "reused-64", "reused-4096", "aliased"} {
			entries := make([]snapshotEntryV1, n)
			for i := range entries {
				id := i
				switch shape {
				case "reused-64":
					id = i % 64
				case "reused-4096":
					id = i % 4096
				case "aliased":
					id = 0
				}
				entries[i] = snapshotEntryV1{fmt.Sprintf("00000000-0000-7000-8000-%012x", id), fmt.Sprintf("%064x", id)}
			}
			if shape == "random" || shape == "reused-4096" {
				rng.Shuffle(n, func(i, j int) { entries[i], entries[j] = entries[j], entries[i] })
			}
			if shape == "reverse" {
				slices.Reverse(entries)
			}
			if shape == "near-ascending" {
				i, j := n*3/4, n*3/4+1
				entries[i], entries[j] = entries[j], entries[i]
			}
			want, e := ordinalInventory(entries, 0)
			if e != nil {
				t.Fatal(e)
			}
			for i, mode := range []int{0, 1, 2, 2, 1, 0, 1, 2, 0} {
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				now := time.Now()
				got, e := ordinalInventory(entries, mode)
				us := time.Since(now).Microseconds()
				runtime.ReadMemStats(&b)
				if e != nil || !slices.Equal(want, got) {
					t.Fatal(n, shape, mode, e)
				}
				t.Logf("MA375 %d %s mode %d round %d unique %d elapsed_us %d allocated_B %d", n, shape, mode, i, len(got), us, b.TotalAlloc-a.TotalAlloc)
			}
		}
	}
	bad := []snapshotEntryV1{{"id", strings.Repeat("a", 64)}, {"id", strings.Repeat("b", 64)}}
	for i := range 3 {
		if _, e := ordinalInventory(bad, i); e == nil {
			t.Fatal("mismatch accepted", i)
		}
	}
}
