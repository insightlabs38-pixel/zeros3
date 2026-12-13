package main

import (
	"archive/tar"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"slices"
	"testing"
)

func guardedPlan(ds []bundleChunkDesc) ([]bundleChunkDesc, error) {
	if slices.IsSortedFunc(ds, inlinePrefixCmp) {
		return finishCandidate(ds)
	}
	return candidateMSD(ds)
}

// This check catches already-sorted or all-equal descriptors cheaply. Test
// both traversal directions: a long sorted suffix is a negative control.
func guardedForward(ds []bundleChunkDesc) ([]bundleChunkDesc, error) {
	for i := 1; i < len(ds); i++ {
		if inlinePrefixCmp(ds[i-1], ds[i]) > 0 {
			return candidateMSD(ds)
		}
	}
	return finishCandidate(ds)
}

// Samples only select an algorithm; the stock or radix sort still checks
// the entire inventory and writes the canonical digest sequence.
func guardedSample(ds []bundleChunkDesc) ([]bundleChunkDesc, error) {
	if len(ds) < 1024 {
		return planBundleChunks(ds)
	}
	prev := ds[0]
	descents := 0
	for i := 1; i <= 32; i++ {
		cur := ds[(len(ds)-1)*i/32]
		if inlinePrefixCmp(prev, cur) > 0 {
			descents++
			if descents == 4 {
				return candidateMSD(ds)
			}
		}
		prev = cur
	}
	return planBundleChunks(ds)
}

func guardArms() []struct {
	name string
	fn   func([]bundleChunkDesc) ([]bundleChunkDesc, error)
} {
	return []struct {
		name string
		fn   func([]bundleChunkDesc) ([]bundleChunkDesc, error)
	}{
		{"stock", planBundleChunks}, {"msd", candidateMSD}, {"guard-reverse", guardedPlan}, {"guard-forward", guardedForward}, {"guard-sample", guardedSample},
	}
}

func ma2694Archive(t testing.TB, env string, limit int) []bundleChunkDesc {
	t.Helper()
	f, e := os.Open(os.Getenv(env))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	g, e := gzip.NewReader(f)
	if e != nil {
		t.Fatal(e)
	}
	defer g.Close()
	z := tar.NewReader(g)
	var r []bundleChunkDesc
	for len(r) < limit {
		h, e := z.Next()
		if e == io.EOF {
			break
		}
		if e != nil {
			t.Fatal(e)
		}
		if h.Typeflag != tar.TypeReg || h.Size < 1 || h.Size >= 16384 {
			continue
		}
		raw, e := io.ReadAll(z)
		if e != nil {
			t.Fatal(e)
		}
		r = append(r, bundleChunkDesc{sha: sha256.Sum256(raw), length: uint32(len(raw))})
	}
	if len(r) < 1024 {
		t.Fatal(env, len(r))
	}
	return r
}

func evidence(t testing.TB) map[string][]bundleChunkDesc {
	d := ma2688Cases(t)
	d["curl-other"] = ma2694Archive(t, "MA2694_CURL", 4096)
	d["cmake-other"] = ma2694Archive(t, "MA2694_CMAKE", 4096)
	for _, size := range []int{64, 256, 768, 1024, 2048} {
		d[fmt.Sprintf("cmake-%d", size)] = d["real-small"][:size]
	}
	for _, p := range []int{1, len(d["already-sorted"]) - 2} {
		a := slices.Clone(d["already-sorted"])
		a[p], a[p+1] = a[p+1], a[p]
		d[fmt.Sprintf("one-swap-%d", p)] = a
	}
	return d
}
func TestMA2694GuardedSortExact(t *testing.T) {
	for name, r := range evidence(t) {
		want, e := plannedStock(r)
		if e != nil {
			t.Fatal(e)
		}
		for _, v := range guardArms() {
			out, e := v.fn(slices.Clone(r))
			if e != nil || !slices.Equal(out, want) {
				t.Fatal(name, v.name, e)
			}
		}
		t.Logf("MA2694 %s %d exact rows", name, len(want))
	}
}
func BenchmarkMA2694GuardedSort(b *testing.B) {
	d := evidence(b)
	for _, name := range []string{"real-small", "curl-other", "cmake-other", "cmake-64", "cmake-256", "cmake-768", "cmake-1024", "cmake-2048", "uniform-unique", "clustered-repeat", "spread-repeat", "already-sorted", "one-digest", "all-equal-prefix", "one-swap-1", "one-swap-99998"} {
		rows, ok := d[name]
		if !ok {
			b.Fatal(name)
		}
		for _, v := range guardArms() {
			b.Run(name+"/"+v.name, func(b *testing.B) {
				b.ReportAllocs()
				for i := 0; i < b.N; i++ {
					out, e := v.fn(slices.Clone(rows))
					if e != nil {
						b.Fatal(e)
					}
					ma2686Sink = out
				}
			})
		}
	}
}
