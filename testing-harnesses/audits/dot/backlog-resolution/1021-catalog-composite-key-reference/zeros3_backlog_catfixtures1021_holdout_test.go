package main

import (
	"bytes"
	"slices"
	"sort"
)

func actualMerkle1021Holdout(raw []byte, keys []uint64, version map[uint64]int) []byte {
	mb := &repMerkleBuilder{ids: map[string][]byte{}, hash: merkleHashes[2].sum}
	val := func(k uint64) []byte {
		n := 64 + int(k%65)
		off := int((k >> 4) % uint64(len(raw)-n))
		off = (off + version[k]*7919) % (len(raw) - n)
		return raw[off : off+n]
	}
	ks := slices.Clone(keys)
	sort.Slice(ks, func(i, j int) bool { return ks[i] < ks[j] })
	root := mb.build(ks, 64, val)
	var out bytes.Buffer
	if e := merkleSnapshot(repTestMStore{mb}, root, &out); e != nil {
		panic(e)
	}
	return out.Bytes()
}
