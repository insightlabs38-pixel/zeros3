package ma374

import (
	"fmt"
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

// Sample an evenly-spaced prefix of putative distinct identifiers only to
// size an exact map. Samples never suppress entries or conflict validation.
func MA374Hint(es []snapshotEntryV1, mode int) int {
	if len(es) < 8192 || mode == 0 {
		return len(es)
	}
	if mode == 1 {
		return min(len(es), 4096)
	}
	const samples = 128
	var sample [16]string
	n := 0
	for i := range samples {
		id := es[(i*(len(es)-1))/(samples-1)].ManifestUUID
		if slices.Contains(sample[:n], id) {
			continue
		}
		if n == len(sample) {
			return len(es)
		}
		sample[n] = id
		n++
	}
	// Conservative 4x sample extrapolation, with a floor for unseen tails.
	return min(len(es), max(512, (len(es)*n+samples-1)/samples*4))
}

func TestMA374Capacity(t *testing.T) {
	for _, n := range []int{32768, 250000} {
		for _, shape := range []string{"unique", "uniform-64", "uniform-4096", "repeated", "clustered-tail", "sample-aligned-tail"} {
			es := make([]snapshotEntryV1, n)
			for i := range es {
				id := i
				switch shape {
				case "uniform-64":
					id = i % 64
				case "uniform-4096":
					id = i % 4096
				case "repeated":
					id = 0
				case "clustered-tail":
					if i < n*15/16 {
						id = 0
					}
				}
				es[i] = snapshotEntryV1{ManifestUUID: fmt.Sprintf("00000000-0000-7000-8000-%012x", id), ManifestSHA256: fmt.Sprintf("%064x", id)}
			}
			if shape == "sample-aligned-tail" {
				for i := range 128 {
					es[i*(n-1)/127] = es[0]
				}
			}
			d := snapshotDescriptorV1{es}
			expected, e := bundleManifestRefs(d)
			if e != nil {
				t.Fatal(e)
			}
			for i, mode := range []int{0, 2, 1, 3, 3, 1, 0, 2, 2, 3, 1, 0} {
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				at := time.Now()
				got, err := bundleManifestRefsVariant(d, mode)
				dur := time.Since(at).Microseconds()
				runtime.ReadMemStats(&b)
				if err != nil || !slices.Equal(got, expected) {
					t.Fatal(n, shape, mode, err)
				}
				t.Logf("MA374 %d %s mode %d arm %d hint %d unique %d elapsed_us %d allocated_B %d", n, shape, mode, i, MA374Hint(es, mode), len(got), dur, b.TotalAlloc-a.TotalAlloc)
			}
		}
	}
	s := snapshotEntryV1{"id", strings.Repeat("a", 64)}
	d := snapshotDescriptorV1{[]snapshotEntryV1{s, {"id", strings.Repeat("b", 64)}}}
	for m := range 4 {
		if _, e := bundleManifestRefsVariant(d, m); e == nil {
			t.Fatal("duplicate digest conflict accepted", m)
		}
	}
}
