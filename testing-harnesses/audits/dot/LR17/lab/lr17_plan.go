package main

import (
	"bytes"
	"encoding/binary"
	"math/bits"
	"slices"
)

func lr17Less(a, b bundleChunkDesc) int {
	return bytes.Compare(a.sha[:], b.sha[:])
}
func lr17UintLess(a, b bundleChunkDesc) int {
	// Common random-digest case reads only eight bytes; compare the full
	// suffix when that word is the same. No digest width is reduced.
	x, y := binary.BigEndian.Uint64(a.sha[:8]), binary.BigEndian.Uint64(b.sha[:8])
	if x < y {
		return -1
	}
	if x > y {
		return 1
	}
	return bytes.Compare(a.sha[8:], b.sha[8:])
}
func lr17Compact(ds []bundleChunkDesc) ([]bundleChunkDesc, error) {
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

// The first reorder is an in-place cycle scatter. off is part of the
// literal full digest. A range can recurse, or divert to the existing sort.
func lr17Radix(ds []bundleChunkDesc, off int, recursive bool) {
	if len(ds) < 256 || off >= len(ds[0].sha) {
		slices.SortFunc(ds, lr17UintLess)
		return
	}
	var count [256]int
	for i := range ds {
		count[ds[i].sha[off]]++
	}
	for _, v := range count {
		if v != len(ds) {
			continue
		}
		if !recursive {
			slices.SortFunc(ds, lr17UintLess)
			return
		}
		// For repeated-prefix or all-equal ranges, compare against the first
		// key to skip complete bytes using the earliest observed divergence.
		earliest := 32
		base := ds[0].sha
		for i := 1; i < len(ds); i++ {
			for j := off &^ 7; j < earliest; j += 8 {
				x := binary.BigEndian.Uint64(ds[i].sha[j:j+8]) ^ binary.BigEndian.Uint64(base[j:j+8])
				if x != 0 {
					earliest = min(earliest, j+bits.LeadingZeros64(x)/8)
					break
				}
			}
			if earliest == off+1 {
				break
			}
		}
		if earliest == 32 {
			return
		}
		lr17Radix(ds, earliest, true)
		return
	}
	var begin, end [256]int
	var n int
	for k, v := range count {
		begin[k] = n
		n += v
		end[k] = n
	}
	next := begin
	for k := range 256 {
		for next[k] < end[k] {
			i := next[k]
			v := ds[i]
			q := int(v.sha[off])
			for q != k {
				j := next[q]
				ds[j], v = v, ds[j]
				next[q]++
				q = int(v.sha[off])
			}
			ds[i] = v
			next[k]++
		}
	}
	for i := range 256 {
		x := ds[begin[i]:end[i]]
		if len(x) < 2 {
			continue
		}
		if recursive && len(x) > 4096 && off < 31 {
			lr17Radix(x, off+1, true)
		} else {
			slices.SortFunc(x, lr17UintLess)
		}
	}
}
func lr17Indirect(ds []bundleChunkDesc) {
	index := make([]uint32, len(ds))
	for i := range index {
		index[i] = uint32(i)
	}
	slices.SortFunc(index, func(a, b uint32) int { return lr17UintLess(ds[a], ds[b]) })
	for i := range index {
		if index[i] == uint32(i) {
			continue
		}
		cur, x := i, ds[i]
		for index[cur] != uint32(i) {
			j := int(index[cur])
			ds[cur] = ds[j]
			index[cur] = uint32(cur)
			cur = j
		}
		ds[cur] = x
		index[cur] = uint32(cur)
	}
}
func lr17Plan(ds []bundleChunkDesc, arm string) ([]bundleChunkDesc, error) {
	switch arm {
	case "stock":
		return planBundleChunks(ds)
	case "word":
		slices.SortFunc(ds, lr17UintLess)
	case "radix":
		lr17Radix(ds, 0, false)
	case "adaptive":
		lr17Radix(ds, 0, true)
	case "index":
		lr17Indirect(ds)
	}
	return lr17Compact(ds)
}

// Window compaction bounds the uncompacted run, carries full digests/lengths,
// and preserves exact duplicate counts outside the data structure.
func lr17Runs(ds []bundleChunkDesc, window int) ([]bundleChunkDesc, error) {
	in := make([]bundleChunkDesc, window)
	var out []bundleChunkDesc
	for i := 0; i < len(ds); i += window {
		n := copy(in, ds[i:min(len(ds), i+window)])
		batch, e := lr17Plan(in[:n], "adaptive")
		if e != nil {
			return nil, e
		}
		out = append(out, batch...)
	}
	return lr17Plan(out, "adaptive")
}
