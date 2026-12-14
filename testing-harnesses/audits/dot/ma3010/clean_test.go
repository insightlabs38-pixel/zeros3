package main

import (
	"encoding/binary"
	"slices"
	"testing"
)

func TestMA3010MapHandoff(t *testing.T) {
	p := bundlePlanRows{index: make(map[[32]byte]uint32)}
	var all []bundleChunkDesc
	add := func(n uint32) {
		var d bundleChunkDesc
		binary.LittleEndian.PutUint32(d.sha[:4], n)
		d.length = 4096
		all = append(all, d)
		p.add(d)
	}
	for i := range 65538 {
		add(uint32(i))
		add(uint32(i))
		add(uint32(i / 16))
	}
	if p.index != nil {
		t.Fatal("bounded map not retired")
	}
	a, e := planBundleChunks(all)
	mustOK(t, e)
	b, e := planBundleChunks(p.rows)
	mustOK(t, e)
	if !slices.Equal(a, b) {
		t.Fatal("force handoff changed canonical rows")
	}
	bounded := bundlePlanRows{occurrences: maxBundleChunkOccurrences}
	if e := bounded.appendManifest(manifestV1{Chunks: []chunkRef{{Length: 1}}}); e == nil {
		t.Fatal("occurrence limit did not reject extra row")
	}
	t.Log("MA3010 map handoff exact=65538 and occurrence limit preserved")
}
