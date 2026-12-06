#!/usr/bin/env python3
"""Generate wire-preserving projections from the MA149-selected source."""
import pathlib
import sys

src, dst, stride = pathlib.Path(sys.argv[1]), pathlib.Path(sys.argv[2]), int(sys.argv[3])
assert stride in (1, 8, 32)
s = src.read_text()
old = '''type remoteReadIndex struct {
	rawLog  uint8
	align   int64
	entries []remoteReadEntry
	bytes   int64
}'''
assert s.count(old) == 1
s = s.replace(old, '''type remoteReadIndex struct {
	rawLog uint8
	align  int64
	bytes  int64

	// The validated wire buffer is immutable for the lifetime of this index.
	wire []byte
	starts []uint32
	count int

	// Retain the original representation when offsets do not fit in uint32.
	entries []remoteReadEntry
}

const remoteIndexProjectionStride90 = STRIDE
'''.replace('STRIDE', str(stride)))
start = s.index('func (ri *remoteReadIndex) find(')
end = s.index('// isBlockedCodec', start)
s = s[:start] + '''func (ri *remoteReadIndex) len90() int { return ri.count }

func (ri *remoteReadIndex) dir90(i int) []byte {
	at := remoteReadIndexHeader + i*remoteReadIndexEntry
	return ri.wire[at : at+remoteReadIndexEntry]
}

func (ri *remoteReadIndex) at90(i int) remoteReadEntry {
	if ri.wire == nil {
		return ri.entries[i]
	}
	j := i / remoteIndexProjectionStride90
	at := int(ri.starts[j])
	for k := j * remoteIndexProjectionStride90; k < i; k++ {
		at += int(binary.LittleEndian.Uint32(ri.dir90(k)[12:]))
	}
	d := ri.dir90(i)
	end := at + int(binary.LittleEndian.Uint32(d[12:]))
	return remoteReadEntry{binary.LittleEndian.Uint64(d), d[8], ri.wire[at:end:end]}
}

func (ri *remoteReadIndex) find(off uint64) (remoteReadEntry, bool) {
	if ri.wire == nil {
		i, ok := slices.BinarySearchFunc(ri.entries, off, func(e remoteReadEntry, off uint64) int { return cmp.Compare(e.off, off) })
		if !ok {
			return remoteReadEntry{}, false
		}
		return ri.entries[i], true
	}
	lo, hi := 0, ri.count
	for lo < hi {
		mid := lo + (hi-lo)/2
		key := binary.LittleEndian.Uint64(ri.dir90(mid))
		if key < off {
			lo = mid + 1
		} else if key > off {
			hi = mid
		} else {
			return ri.at90(mid), true
		}
	}
	return remoteReadEntry{}, false
}

''' + s[end:]
old = '''	ri.entries = make([]remoteReadEntry, count)
	for i := range ri.entries {
		e := b[remoteReadIndexHeader+i*remoteReadIndexEntry:]
		off, kind, n := binary.LittleEndian.Uint64(e), e[8], int(binary.LittleEndian.Uint32(e[12:16]))
		if kind > remoteReadRecord || e[9]|e[10]|e[11] != 0 || i > 0 && off <= ri.entries[i-1].off || n > len(b)-at {
			return bad(fmt.Sprintf("bad entry %d", i))
		}
		ri.entries[i] = remoteReadEntry{off: off, kind: kind, data: b[at : at+n : at+n]}
		at += n
	}'''
assert s.count(old) == 1
s = s.replace(old, '''	ri.count = int(count)
	if uint64(len(b)) <= uint64(^uint32(0)) {
		ri.wire = b
		ri.starts = make([]uint32, 1+(ri.count-1)/remoteIndexProjectionStride90)
	} else {
		ri.entries = make([]remoteReadEntry, ri.count)
	}
	var prev uint64
	for i := 0; i < ri.count; i++ {
		e := b[remoteReadIndexHeader+i*remoteReadIndexEntry:]
		off, kind, n := binary.LittleEndian.Uint64(e), e[8], int(binary.LittleEndian.Uint32(e[12:16]))
		if kind > remoteReadRecord || e[9]|e[10]|e[11] != 0 || i > 0 && off <= prev || n > len(b)-at {
			return bad(fmt.Sprintf("bad entry %d", i))
		}
		if ri.wire == nil {
			ri.entries[i] = remoteReadEntry{off: off, kind: kind, data: b[at : at+n : at+n]}
		} else if i%remoteIndexProjectionStride90 == 0 {
			ri.starts[i/remoteIndexProjectionStride90] = uint32(at)
		}
		prev = off
		at += n
	}''')
dst.write_text(s)
