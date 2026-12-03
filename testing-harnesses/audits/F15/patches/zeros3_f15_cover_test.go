package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"slices"
	"testing"
)

// TestF15CoverPackDict: COVER selection is deterministic, within budget, nil on
// too little input, and keeps a segment every record shares.
func TestF15CoverPackDict(t *testing.T) {
	if coverPackDict(nil, packDictMaxBytes) != nil || coverPackDict([][]byte{make([]byte, 500)}, packDictMaxBytes) != nil {
		t.Fatal("dictionary from too little input")
	}
	shared := b5Text(91, 2048)
	var recs [][]byte
	for i := range 40 {
		recs = append(recs, append(append(b5Text(uint64(100+i), 3000), shared...), b5Text(uint64(200+i), 3000)...))
	}
	a, b := coverPackDict(recs, packDictMaxBytes), coverPackDict(recs, packDictMaxBytes)
	if len(a) == 0 || len(a) > packDictMaxBytes || !bytes.Equal(a, b) {
		t.Fatalf("dictionary of %d bytes, deterministic %v", len(a), bytes.Equal(a, b))
	}
	kept := 0
	for o := 0; o+64 <= len(shared); o += 64 {
		if bytes.Contains(a, shared[o:o+64]) {
			kept++
		}
	}
	if kept < len(shared)/64*3/4 {
		t.Fatalf("only %d of %d pieces of the segment every record shares were kept", kept, len(shared)/64)
	}
	if d := coverPackDict(recs, 4096); len(d) > 4096 {
		t.Fatalf("budget 4096, got %d", len(d))
	}
}

// f15SmallObjects is a collection of small objects sharing structure, the case a
// cold pack dictionary exists for.
func f15SmallObjects(n int) map[string][]byte {
	objs := map[string][]byte{}
	tmpl := b5Text(92, 1500)
	for i := range n {
		objs[fmt.Sprintf("o%03d", i)] = fmt.Appendf(nil, "{\"id\": %d, \"body\": %q, \"tail\": %q}", i, tmpl[i%7*100:i%7*100+900], b5Text(uint64(300+i), 600+i%5*300))
	}
	return objs
}

// TestF15ColdDictSmallObjects: a cold pack of small objects (every record under
// one block) gets a dictionary; reads and verify -deep are exact.
func TestF15ColdDictSmallObjects(t *testing.T) {
	objs := f15SmallObjects(300)
	dir := df23Native(t, objs)
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if c := df23Codecs(s); c[packCodecNativeDict] < 2 || c[packCodecNative] == 0 {
		t.Fatalf("cold packs hold codecs %v, want LZRC records and both dictionary copies", c)
	}
	b5CheckAll(t, s, objs)
	if vr, err := s.Verify(true); err != nil || len(vr.Issues) != 0 {
		t.Fatalf("verify -deep: %v %v", err, vr.Issues)
	}
}

// f15Dict builds a cold pack dictionary from data as stageNativeDict does.
func f15Dict(t *testing.T, data []byte) *packDict {
	stream, ok := newLZRCEncoder().encodeBlock(nil, data, len(data)-1)
	if !ok {
		t.Fatal("dictionary does not shrink")
	}
	sha := sha256.Sum256(data)
	r, err := decodeNativeDict(stream, uint32(len(data)), sha)
	if err != nil {
		t.Fatal(err)
	}
	return &packDict{sha: sha, data: data, stream: stream, model: r.value.model}
}

// TestF15NativeDictPays: a dictionary is admitted only when the trial's saving,
// scaled to the batch's blocks, exceeds its two stored copies. A batch that is
// one record, its dictionary most of that record, never pays; 300 small objects
// sharing structure do.
func TestF15NativeDictPays(t *testing.T) {
	batchOf := func(objs [][]byte) ([]compactCandidate, func([32]byte) ([]byte, error)) {
		m := map[[32]byte][]byte{}
		var b []compactCandidate
		for _, o := range objs {
			h := sha256.Sum256(o)
			m[h] = o
			b = append(b, compactCandidate{sum: h, size: int64(len(o))})
		}
		return b, func(h [32]byte) ([]byte, error) { return m[h], nil }
	}
	one := b5Text(94, 40<<10)
	b, read := batchOf([][]byte{one})
	if d := coverPackDict([][]byte{one}, packDictMaxBytes); nativeDictPays(b, read, f15Dict(t, d)) {
		t.Fatal("a one-record batch paid for a dictionary cut from itself")
	}
	var small [][]byte
	for _, o := range f15SmallObjects(300) {
		small = append(small, o)
	}
	slices.SortFunc(small, bytes.Compare)
	b, read = batchOf(small)
	if d := coverPackDict(small, packDictMaxBytes); !nativeDictPays(b, read, f15Dict(t, d)) {
		t.Fatal("300 small objects sharing structure did not pay for a dictionary")
	}
}
