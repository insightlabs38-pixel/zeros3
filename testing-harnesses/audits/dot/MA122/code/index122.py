#!/usr/bin/env python3
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
mode=sys.argv[3]
if mode=='slab':
    impl='''// writeIndex serializes bounded slabs and computes the CRC of exactly
// the bytes handed to the ordinary pack writer.
func (w *packWriter) writeIndex(rows []packEntry) uint32 {
	var scratch [256 * packIndexEntrySize]byte
	var crc uint32
	for len(rows) != 0 {
		n := min(len(rows), len(scratch)/packIndexEntrySize)
		for i, e := range rows[:n] {
			putPackIndexEntry(scratch[i*packIndexEntrySize:], e)
		}
		b := scratch[:n*packIndexEntrySize]
		crc = crc32.Update(crc, packCRC, b)
		w.Write(b)
		rows = rows[n:]
	}
	return crc
}
'''
elif mode=='direct':
    impl='''// writeIndex serializes complete rows into the current unpublished
// write buffer. At most one entry per buffer needs the ordinary split-copy path.
func (w *packWriter) writeIndex(rows []packEntry) uint32 {
	var row [packIndexEntrySize]byte
	var crc uint32
	for len(rows) > 0 {
		cur := w.cur
		n := min(len(rows), (len(cur.b)-cur.n)/packIndexEntrySize)
		if n == 0 {
			putPackIndexEntry(row[:], rows[0])
			crc = crc32.Update(crc, packCRC, row[:])
			w.Write(row[:])
			rows = rows[1:]
			continue
		}
		slab := cur.b[cur.n : cur.n+n*packIndexEntrySize]
		for i, e := range rows[:n] {
			putPackIndexEntry(slab[i*packIndexEntrySize:], e)
		}
		crc = crc32.Update(crc, packCRC, slab)
		cur.n += len(slab)
		if cur.n == len(cur.b) {
			w.submit()
		}
		rows = rows[n:]
	}
	return crc
}
'''
else:raise ValueError(mode)
a='// Flush returns once every byte written so far is in the file and the hash.'
assert s.count(a)==1
s=s.replace(a,impl+'\n'+a)
a='''index := make([]byte, len(b.entries)*packIndexEntrySize)
	for i, e := range b.entries {
		putPackIndexEntry(index[i*packIndexEntrySize:], e)
	}
	b.w.Write(index)'''
assert s.count(a)==1
s=s.replace(a,'indexCRC := b.w.writeIndex(b.entries)')
a='bodySHA, crc32.Checksum(index, packCRC))'
start=s.index("func (b *packBuilder) Finish(")
end=s.index("// Abort closes",start)
q=s[start:end]
assert q.count(a)==1
s=s[:start]+q.replace(a,"bodySHA, indexCRC)")+s[end:]
Path(sys.argv[2]).write_text(s)
