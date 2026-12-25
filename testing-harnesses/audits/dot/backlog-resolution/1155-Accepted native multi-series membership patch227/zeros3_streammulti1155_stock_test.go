package main

import "slices"

func (c *streamClient) pieces1155Stock(cat *streamCatalog, base int64, blocks []streamBlock, q *StreamQuery) (out []streamPiece) {
	var want []uint64
	for _, s := range q.Series {
		want = append(want, streamHash([]byte(s)))
	}
	for i, k := range blocks {
		if q.selects() && !(q.spans(k.spans) && (k.any || want == nil || slices.ContainsFunc(want, k.set.has))) {
			continue
		}
		if n := len(out) - 1; n >= 0 {
			// What lies between is read too when that costs less than a request; it is checked like the rest.
			last := &out[n]
			if c.ranges {
				if last.size+k.size <= streamFetchBytes && len(last.blocks) < maxObjectRanges {
					last.blocks, last.size = append(last.blocks, k), last.size+k.size
					continue
				}
			} else if gap := k.off - last.off - last.size; gap <= streamFetchGap && last.size+gap+k.size <= streamFetchBytes {
				first := i - 1
				for first >= 0 && blocks[first].off >= last.off+last.size {
					first--
				}
				last.blocks = append(last.blocks, blocks[first+1:i+1]...)
				last.size += gap + k.size
				continue
			}
		}
		out = append(out, streamPiece{cat: cat, base: base, off: k.off, size: k.size, blocks: []streamBlock{k}})
	}
	return out
}
