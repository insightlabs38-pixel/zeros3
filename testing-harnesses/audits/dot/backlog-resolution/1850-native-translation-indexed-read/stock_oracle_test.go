package main

import (
	"context"
	"crypto/sha256"
	"sort"
)

func (p *deflateTranslatePlan) referenceIndexedRead1850(ctx context.Context, start, length, wireSize int, fetch func([32]byte) ([]byte, error)) ([]byte, int64, error) {
	m, baseOffset := &p.index, p.baseOffset
	if start < 0 || length < 0 || start > m.Size || length > m.Size-start {
		return nil, 0, errDeflateTranslate
	}
	out := make([]byte, length)
	offsetBytes := func(pos int, bs []byte, combine bool) {
		lo, hi := max(pos, start), min(pos+len(bs), start+length)
		if lo >= hi {
			return
		}
		if combine {
			for i := lo; i < hi; i++ {
				out[i-start] |= bs[i-pos]
			}
		} else {
			copy(out[lo-start:hi-start], bs[lo-pos:hi-pos])
		}
	}
	offsetBytes(0, m.Header, false)
	offsetBytes(m.HeaderLen+m.DeflateLen, m.Trailer, false)
	cache := map[int][]byte{}
	work := int64(wireSize)
	load := func(off, n int) ([]byte, error) {
		if off < 0 || n < 1 || off > m.BaseSize-baseOffset-8 || n > m.BaseSize-baseOffset-8-off {
			return nil, errDeflateTranslate
		}
		open := func(k int) ([]byte, error) {
			if p := cache[k]; p != nil {
				return p, nil
			}
			p, err := fetch(m.Sources[k])
			if err != nil {
				return nil, err
			}
			if len(p) != m.SourceSizes[k] {
				return nil, errDeflateTranslate
			}
			work += int64(len(p))
			cache[k] = p
			return p, nil
		}
		at := off + baseOffset
		first := sort.SearchInts(m.sourceEnds, at+1)
		last := sort.SearchInts(m.sourceEnds, at+n)
		if first == last {
			p, err := open(first)
			if err != nil {
				return nil, err
			}
			x := at - (m.sourceEnds[first] - m.SourceSizes[first])
			return p[x : x+n], nil
		}
		result := make([]byte, 0, n)
		for k := first; k <= last; k++ {
			p, err := open(k)
			if err != nil {
				return nil, err
			}
			origin := m.sourceEnds[k] - m.SourceSizes[k]
			x, y := max(0, at-origin), min(len(p), at+n-origin)
			result = append(result, p[x:y]...)
		}
		return result, nil
	}
	// For this reference the only caller holds a native parsed immutable
	// plan. Both frames sharing any requested boundary byte are included.
	prior := m.Frames[len(m.Frames)-1].End
	first := sort.Search(len(m.Frames), func(i int) bool {
		return m.HeaderLen+(m.Frames[i].End+7)/8 > start
	})
	for _, f := range m.Frames[first:] {
		from := m.HeaderLen + f.Start/8
		if from >= start+length {
			break
		}
		if ctx != nil && ctx.Err() != nil {
			return nil, work, ctx.Err()
		}
		program, err := fetch(f.Program)
		if err != nil {
			return nil, work, err
		}
		work += int64(len(program))
		output, err := translateReplayFrameMode(program, f, m.SourceTables, load, p.mode)
		if err != nil {
			return nil, work, err
		}
		if sha256.Sum256(output) != f.Sum {
			return nil, work, errDeflateTranslate
		}
		offsetBytes(from, output, true)
	}
	if prior+int(m.Pad) != m.DeflateLen*8 {
		return nil, work, errDeflateTranslate
	}
	if m.Pad > 0 {
		offsetBytes(m.HeaderLen+m.DeflateLen-1, []byte{m.Tail << uint(prior%8)}, true)
	}
	if start == 0 && length == m.Size && sha256.Sum256(out) != m.Root {
		return nil, work, errDeflateTranslate
	}
	return out, work, nil
}
