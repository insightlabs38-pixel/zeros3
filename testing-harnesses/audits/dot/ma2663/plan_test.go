package main

import (
	"fmt"
	"os"
	"reflect"
	"testing"
)

func ma2663Stock(chunks []syncLocalChunk, total int64) syncPlan {
	plan := syncPlan{ordered: chunks, offsetBySHA: make(map[string]int64, len(chunks)), logicalBytes: total}
	seen := make(map[string]bool, len(chunks))
	for _, c := range chunks {
		if seen[c.SHA256] {
			continue
		}
		seen[c.SHA256] = true
		plan.unique = append(plan.unique, syncChunkDescriptor{SHA256: c.SHA256, Length: c.Length})
		plan.offsetBySHA[c.SHA256] = c.Offset
	}
	return plan
}

func ma2663Capped(chunks []syncLocalChunk, total int64) syncPlan {
	var diverged bool
	var sample [16]string
	for i := 0; i < min(len(chunks), len(sample)); i++ {
		v := chunks[i].SHA256
		for j := 0; j < i; j++ {
			if sample[j] == v {
				diverged = true
				break
			}
		}
		if diverged {
			break
		}
		sample[i] = v
	}
	hint := len(chunks)
	if diverged {
		hint = min(hint, 64)
	}
	p := syncPlan{ordered: chunks, offsetBySHA: make(map[string]int64, hint), logicalBytes: total}
	for _, c := range chunks {
		if _, present := p.offsetBySHA[c.SHA256]; present {
			continue
		}
		p.unique = append(p.unique, syncChunkDescriptor{SHA256: c.SHA256, Length: c.Length})
		p.offsetBySHA[c.SHA256] = c.Offset
	}
	return p
}

func TestMA2663ExactPlans(t *testing.T) {
	for _, xs := range [][]syncLocalChunk{nil, {}, {{SHA256: "a", Length: 7, Offset: 0}}, {{SHA256: "a", Length: 7, Offset: 0}, {SHA256: "a", Length: 7, Offset: 7}, {SHA256: "b", Length: 11, Offset: 14}, {SHA256: "a", Length: 7, Offset: 25}}} {
		want := ma2663Stock(xs, 77)
		for _, variant := range []func([]syncLocalChunk, int64) syncPlan{buildSyncPlan, ma2663Capped} {
			got := variant(xs, 77)
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("changed ordered entries, first offsets or unique order: got %+v want %+v", got, want)
			}
		}
	}
}

var ma2663Sink syncPlan

func BenchmarkMA2663Plan(b *testing.B) {
	for _, name := range []string{"curl", "cmake", "nginx"} {
		pin := os.Getenv("MA2663_" + name)
		if pin == "" {
			b.Fatalf("missing fixture %s", name)
		}
		digests, n, err := scanLocalFileForSync(pin)
		if err != nil {
			b.Fatal(err)
		}
		if len(digests) < 18 {
			b.Fatalf("narrow corpus: %s chunk count %d", name, len(digests))
		}
		lanes := []struct {
			name   string
			n      int
			chunks []syncLocalChunk
			total  int64
		}{{"authentic", len(digests), digests, n}}
		if name == "cmake" {
			for _, mix := range []struct {
				name   string
				repeat func(int) int
			}{
				{"repeat1", func(i int) int { return 0 }},
				{"repeat8", func(i int) int { return i % 8 }},
				{"lateRepeat", func(i int) int {
					if i < 32 {
						return i
					}
					return i % 8
				}},
			} {
				xs := make([]syncLocalChunk, 48000)
				var off int64
				for i := range xs {
					v := digests[mix.repeat(i)]
					v.Offset = off
					xs[i] = v
					off += v.Length
				}
				lanes = append(lanes, struct {
					name   string
					n      int
					chunks []syncLocalChunk
					total  int64
				}{mix.name, len(xs), xs, off})
			}
			for _, shape := range []string{"allUnique", "firstDupThenUnique"} {
				xs := make([]syncLocalChunk, 48000)
				for i := range xs {
					id := i
					if shape == "firstDupThenUnique" && i == 1 {
						id = 0
					}
					xs[i] = syncLocalChunk{SHA256: fmt.Sprintf("%064x", id), Length: 65536, Offset: int64(i) << 16}
				}
				lanes = append(lanes, struct {
					name   string
					n      int
					chunks []syncLocalChunk
					total  int64
				}{shape, len(xs), xs, int64(len(xs)) << 16})
			}
		}
		for _, lane := range lanes {
			want := ma2663Stock(lane.chunks, lane.total)
			for _, v := range []struct {
				name string
				fn   func([]syncLocalChunk, int64) syncPlan
			}{{"stock", ma2663Stock}, {"single", buildSyncPlan}, {"sampled", ma2663Capped}} {
				if got := v.fn(lane.chunks, lane.total); !reflect.DeepEqual(got, want) {
					b.Fatalf("%s/%s/%s plan mismatch", name, lane.name, v.name)
				}
				b.Run(fmt.Sprintf("%s/%s/%d/%s", name, lane.name, lane.n, v.name), func(b *testing.B) {
					b.ReportAllocs()
					for i := 0; i < b.N; i++ {
						ma2663Sink = v.fn(lane.chunks, lane.total)
					}
				})
			}
		}
	}
}
