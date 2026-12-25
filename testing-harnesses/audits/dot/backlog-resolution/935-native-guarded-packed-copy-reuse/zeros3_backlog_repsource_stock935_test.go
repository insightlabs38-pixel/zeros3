package main

import (
	"fmt"
	"io"
	"sort"
)

func (src *storeRepSource) chunkStock935(sum [32]byte, length int64) ([]byte, error) {
	if src.lastD != nil && src.last == sum {
		return repChunkLength(sum, src.lastD, length)
	}
	if d, ok := src.mem[sum]; ok {
		if length >= 0 && int64(len(d)) != length {
			return nil, fmt.Errorf("%w: chunk %x is %d bytes, expected %d", errRepMismatch, sum[:6], len(d), length)
		}
		return d, nil
	}
	if d, ok := src.pre[sum]; ok {
		return repChunkLength(sum, d, length)
	}
	var data []byte
	if st := src.snapshot(); len(st.packs) > 0 {
		if loc, ok := packPrimary(src.s, st, src.bad, sum, length); ok {
			out, errs := src.readerFor(loc.pack).read([][32]byte{sum}, []packLoc{loc})
			if errs[0] == nil {
				data = append([]byte(nil), out[0]...)
				src.note(sum, data, &loc)
			} else {
				if src.bad == nil {
					src.bad = map[int32]bool{}
				}
				src.bad[loc.pack] = true
			}
		}
	}
	if data == nil {
		var err error
		data, err = src.s.casRead(sum)
		if err != nil && src.missing != nil {
			data, err = src.missing(sum, length)
		}
		if err != nil {
			return nil, repClassifyCAS(sum, err)
		}
		src.note(sum, data, nil)
	}
	if length >= 0 && int64(len(data)) != length {
		return nil, fmt.Errorf("%w: chunk %x is %d bytes, expected %d", errRepMismatch, sum[:6], len(data), length)
	}
	src.last, src.lastD = sum, data
	return data, nil
}

func (src *storeRepSource) ReadAtStock935(id [32]byte, p []byte, off int64) (int, error) {
	src.mu.Lock()
	defer src.mu.Unlock()
	if len(p) == 0 {
		return 0, nil
	}
	if off < 0 {
		return 0, fmt.Errorf("representation: negative offset %d", off)
	}
	if id == repEmptySHA {
		return 0, io.EOF
	}
	d := src.desc(id)
	if d == nil {
		data, err := src.chunkStock935(id, -1)
		if err != nil {
			return 0, err
		}
		if off >= int64(len(data)) {
			return 0, io.EOF
		}
		n := copy(p, data[off:])
		if n < len(p) {
			return n, io.EOF
		}
		return n, nil
	}
	if off >= d.Size {
		return 0, io.EOF
	}
	offs := d.offsets()
	i := sort.Search(len(d.Refs), func(k int) bool { return offs[k+1] > off })
	// Read ahead as far as the sequential run so far reaches: a scan coalesces whole pack runs, a random read
	// fetches the chunks it covers.
	span := int64(len(p))
	if id == src.seqID && off == src.seqEnd {
		span = max(span, src.seqRun)
	} else {
		src.seqRun = 0
	}
	src.seqID, src.seqRun = id, src.seqRun+int64(len(p))
	n := 0
	defer func() { src.seqEnd = off + int64(n) }()
	for ; n < len(p) && i < len(d.Refs); i++ {
		ref := d.Refs[i]
		if _, cached := src.pre[ref.SHA]; !cached && !(src.lastD != nil && src.last == ref.SHA) {
			// Fetch ahead along the descriptor: one coalesced read for several chunks.
			var sums [][32]byte
			var lens []int64
			for k := i; k < len(d.Refs) && k < i+packRunMaxRecords && offs[k] < off+int64(n)+span; k++ {
				sums, lens = append(sums, d.Refs[k].SHA), append(lens, int64(d.Refs[k].Len))
			}
			src.prefetchSums(sums, lens)
		}
		data, err := src.chunkStock935(ref.SHA, int64(ref.Len))
		if err != nil {
			return n, err
		}
		from := int64(0)
		if off+int64(n) > offs[i] {
			from = off + int64(n) - offs[i]
		}
		n += copy(p[n:], data[from:])
	}
	if n < len(p) {
		return n, io.EOF
	}
	return n, nil
}
