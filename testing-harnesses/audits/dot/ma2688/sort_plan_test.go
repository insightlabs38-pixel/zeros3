package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"slices"
	"testing"
)

var ma2686Sink []bundleChunkDesc

func realRows(t testing.TB) []bundleChunkDesc {
	t.Helper()
	f, e := os.Open(os.Getenv("MA2688_CMAKE"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	gz, e := gzip.NewReader(f)
	if e != nil {
		t.Fatal(e)
	}
	defer gz.Close()
	tar := tar.NewReader(gz)
	var rows []bundleChunkDesc
	for len(rows) < 8192 {
		h, e := tar.Next()
		if e == io.EOF {
			break
		}
		if e != nil {
			t.Fatal(e)
		}
		if h.Typeflag != 0x30 || h.Size < 1 || h.Size >= 8192 {
			continue
		}
		b, e := io.ReadAll(tar)
		if e != nil {
			t.Fatal(e)
		}
		rows = append(rows, bundleChunkDesc{sha: sha256.Sum256(b), length: uint32(len(b))})
	}
	if len(rows) < 4096 {
		t.Fatal("not enough authentic small members", len(rows))
	}
	return rows
}
func plannedStock(rows []bundleChunkDesc) ([]bundleChunkDesc, error) {
	return planBundleChunks(slices.Clone(rows))
}
func shapes(t testing.TB) map[string][]bundleChunkDesc {
	raw := realRows(t)
	const n = 100000
	r := rand.New(rand.NewPCG(2686, 9))
	out := map[string][]bundleChunkDesc{"real-small": raw}
	for _, name := range []string{"uniform-unique", "clustered-repeat", "spread-repeat", "repeat-then-unique", "unique-then-repeat"} {
		d := make([]bundleChunkDesc, n)
		for i := range d {
			switch {
			case name == "clustered-repeat":
				d[i] = raw[(i/40)%512]
			case name == "spread-repeat":
				d[i] = raw[r.IntN(len(raw))]
			case name == "repeat-then-unique" && i < 512:
				d[i] = raw[i%4]
			case name == "unique-then-repeat" && i >= 512:
				d[i] = raw[i%4]
			default:
				d[i] = bundleChunkDesc{sha: sha256.Sum256(binary.AppendUvarint(nil, uint64(i))), length: 9042}
			}
		}
		out[name] = d
	}
	return out
}

func finishCandidate(ds []bundleChunkDesc) ([]bundleChunkDesc, error) {
	out := ds[:0]
	for _, d := range ds {
		if n := len(out); n > 0 && out[n-1].sha == d.sha {
			if out[n-1].length != d.length {
				return nil, bundleErr("chunk %x recorded with contradictory lengths %d and %d", d.sha, out[n-1].length, d.length)
			}
			continue
		}
		out = append(out, d)
	}
	return out, nil
}

func inlinePrefixCmp(a, b bundleChunkDesc) int {
	x, y := binary.BigEndian.Uint64(a.sha[:8]), binary.BigEndian.Uint64(b.sha[:8])
	if x < y {
		return -1
	}
	if x > y {
		return 1
	}
	return bytes.Compare(a.sha[8:], b.sha[8:])
}

func candidatePrefix(ds []bundleChunkDesc) ([]bundleChunkDesc, error) {
	slices.SortFunc(ds, inlinePrefixCmp)
	return finishCandidate(ds)
}

// After histogramming the first SHA byte, place entries directly into their
// final contiguous bucket (American flag sort). No separate descriptor array.
func candidateMSD(ds []bundleChunkDesc) ([]bundleChunkDesc, error) {
	if len(ds) < 1024 {
		return candidatePrefix(ds)
	}
	var end, next [256]int
	for _, d := range ds {
		end[d.sha[0]]++
	}
	var n int
	for i, c := range end {
		next[i] = n
		n += c
		end[i] = n
	}
	start := 0
	for k, stop := range end {
		for i := next[k]; i < stop; {
			dest := ds[i].sha[0]
			if int(dest) == k {
				i++
				next[k] = i
				continue
			}
			at := next[dest]
			ds[at], ds[i] = ds[i], ds[at]
			next[dest]++
		}
		slices.SortFunc(ds[start:stop], inlinePrefixCmp)
		start = stop
	}
	return finishCandidate(ds)
}

func sortModes() []struct {
	name string
	fn   func([]bundleChunkDesc) ([]bundleChunkDesc, error)
} {
	return []struct {
		name string
		fn   func([]bundleChunkDesc) ([]bundleChunkDesc, error)
	}{{"stock", planBundleChunks}, {"u64", candidatePrefix}, {"msd", candidateMSD}}
}

func ma2688Cases(t testing.TB) map[string][]bundleChunkDesc {
	d := shapes(t)
	const n = 100000
	p := make([]bundleChunkDesc, n)
	r := rand.New(rand.NewPCG(21, 8))
	for i := range p {
		p[i].length = 16384
		binary.BigEndian.PutUint64(p[i].sha[8:], r.Uint64())
		binary.BigEndian.PutUint64(p[i].sha[16:], uint64(i))
	}
	d["all-equal-prefix"] = p
	d["already-sorted"], _ = plannedStock(d["uniform-unique"])
	d["one-digest"] = make([]bundleChunkDesc, n)
	for i := range d["one-digest"] {
		d["one-digest"][i] = d["uniform-unique"][0]
	}
	return d
}

func TestMA2688PlannerOrderExact(t *testing.T) {
	for name, rows := range ma2688Cases(t) {
		want, e := plannedStock(rows)
		if e != nil {
			t.Fatal(name, e)
		}
		for _, v := range sortModes() {
			out, e := v.fn(slices.Clone(rows))
			if e != nil || !slices.Equal(out, want) {
				t.Fatal(name, v.name, e)
			}
		}
	}
	for _, v := range sortModes() {
		a, b := bundleChunkDesc{length: 4}, bundleChunkDesc{length: 5}
		ds := make([]bundleChunkDesc, 4096)
		for i := range ds {
			ds[i] = a
		}
		ds[len(ds)-1] = b
		if _, e := v.fn(ds); e == nil {
			t.Fatal(v.name, "missed conflicting lengths")
		}
	}
}
func BenchmarkMA2688PlannerSort(b *testing.B) {
	d := ma2688Cases(b)
	for _, name := range []string{"real-small", "uniform-unique", "clustered-repeat", "spread-repeat", "already-sorted", "one-digest", "all-equal-prefix"} {
		rows := d[name]
		for _, v := range sortModes() {
			b.Run(fmt.Sprintf("%s/%s", name, v.name), func(b *testing.B) {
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
