package main

import (
	"bytes"
	"io"
	"time"
)

func (s *Store) openSpans420(c *winCache, sm *servedManifest, rng byteRange, open func(byteRange) objectReader) objectReader {
	b0, b1 := rng.start/spanSize, rng.end/spanSize
	var parts [][]byte
	again := false
	for b := b0; b <= b1; b++ {
		data, seen := c.span(spanKey(sm.sha, b))
		again = again || seen
		if data != nil && int64(len(parts)) == b-b0 {
			lo := b * spanSize
			parts = append(parts, data[max(rng.start-lo, 0):min(rng.end+1-lo, int64(len(data)))])
		}
	}
	if int64(len(parts)) == b1-b0+1 {
		c.st.spanHits.Add(1)
		return &spanReader{parts: parts}
	}
	c.st.spanMisses.Add(1)
	wide, least := rng, spanFirstCost
	if again {
		wide, least = byteRange{b0 * spanSize, min((b1+1)*spanSize, sm.man.TotalLength) - 1}, spanMinCost
	} else if rng.end-rng.start >= spanFirstMax || b0 > 0 && c.touched(spanKey(sm.sha, b0-1)) {
		return open(rng) // long, or probably the next step of a sequential reader
	} else {
		first := b0 * spanSize
		if first < rng.start {
			first += spanSize
		}
		if first > rng.end || min(first+spanSize, sm.man.TotalLength) > rng.end+1 {
			// No complete cache block is present in this first-touch
			// request. Its door entries and miss count already exist.
			return open(rng)
		}
	}
	t0 := time.Now()
	buf := make([]byte, 0, wide.end-wide.start+1)
	rd := open(wide)
	defer rd.close()
	for {
		data, err := rd.next()
		if err == io.EOF {
			break
		}
		if err != nil {
			if wide != rng { // what failed may be a neighbour of the request
				return open(rng)
			}
			if len(buf) == 0 {
				return &spanReader{err: err} // before the first byte, so still an S3 error
			}
			return &spanReader{parts: [][]byte{buf}, err: err}
		}
		buf = append(buf, data...)
	}
	if len(buf) != cap(buf) {
		return open(rng) // not the reader this was written for
	}
	if cost := time.Since(t0); cost >= least*time.Duration(b1-b0+1) && !s.retired.has(sm.sha) {
		for b := b0; b <= b1; b++ {
			if lo, hi := b*spanSize, min((b+1)*spanSize, sm.man.TotalLength); lo >= wide.start && hi <= wide.end+1 {
				c.keepSpan(spanKey(sm.sha, b), bytes.Clone(buf[lo-wide.start:hi-wide.start]), !again)
			}
		}
	}
	return &spanReader{parts: [][]byte{buf[rng.start-wide.start : rng.end+1-wide.start]}}
}
