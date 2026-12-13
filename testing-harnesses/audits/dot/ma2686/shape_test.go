package main

import (
	"archive/tar"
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
	f, e := os.Open(os.Getenv("MA2686_CMAKE"))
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

type stored struct {
	digest bundleChunkDesc
	used   bool
}

func plannedRecent(rows []bundleChunkDesc) ([]bundleChunkDesc, error) {
	var slots [4096]stored
	var out []bundleChunkDesc
	for _, d := range rows {
		i := binary.BigEndian.Uint16(d.sha[:2]) & 4095
		if slots[i].used && slots[i].digest == d {
			continue
		}
		slots[i] = stored{d, true}
		out = append(out, d)
	}
	return planBundleChunks(out)
}
func plannedSample(rows []bundleChunkDesc) ([]bundleChunkDesc, error) {
	var sample [128]stored
	var reused int
	for _, d := range rows[:min(len(rows), 256)] {
		i := binary.BigEndian.Uint16(d.sha[:2]) & 127
		if sample[i].used && sample[i].digest == d {
			reused++
			continue
		}
		sample[i] = stored{d, true}
	}
	if reused < 20 {
		return plannedStock(rows)
	}
	return plannedRecent(rows)
}
func plannedGlobal(rows []bundleChunkDesc) ([]bundleChunkDesc, error) {
	seen := map[bundleChunkDesc]struct{}{}
	var out []bundleChunkDesc
	for _, x := range rows {
		if _, ok := seen[x]; ok {
			continue
		}
		seen[x] = struct{}{}
		out = append(out, x)
	}
	return planBundleChunks(out)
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
func arms() []struct {
	name string
	fn   func([]bundleChunkDesc) ([]bundleChunkDesc, error)
} {
	return []struct {
		name string
		fn   func([]bundleChunkDesc) ([]bundleChunkDesc, error)
	}{
		{"stock", plannedStock}, {"recent", plannedRecent}, {"sample", plannedSample}, {"global", plannedGlobal}}
}
func TestDescriptorModesExact(t *testing.T) {
	for name, rows := range shapes(t) {
		want, e := plannedStock(rows)
		if e != nil {
			t.Fatal(e)
		}
		for _, v := range arms() {
			out, e := v.fn(rows)
			if e != nil || !slices.Equal(out, want) {
				t.Fatalf("%s/%s differs", name, v.name)
			}
		}
		t.Logf("MA2686 %s occurrences=%d unique=%d", name, len(rows), len(want))
	}
	a := bundleChunkDesc{sha: sha256.Sum256([]byte("one")), length: 12}
	b := a
	b.length = 13
	for _, v := range arms() {
		if _, e := v.fn([]bundleChunkDesc{a, a, b, a}); e == nil {
			t.Fatalf("%s hid contradictory lengths", v.name)
		}
	}
}
func BenchmarkDescriptorModes(b *testing.B) {
	data := shapes(b)
	for _, name := range []string{"real-small", "uniform-unique", "clustered-repeat", "spread-repeat", "repeat-then-unique", "unique-then-repeat"} {
		rows := data[name]
		for _, v := range arms() {
			b.Run(fmt.Sprintf("%s/%s", name, v.name), func(b *testing.B) {
				b.ReportAllocs()
				for i := 0; i < b.N; i++ {
					out, e := v.fn(rows)
					if e != nil {
						b.Fatal(e)
					}
					ma2686Sink = out
				}
			})
		}
	}
}
