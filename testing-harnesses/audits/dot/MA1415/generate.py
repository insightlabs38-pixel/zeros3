from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'recovery-df7172/src/zeros3.go').read_text()
anchor='func (b *packBuilder) Finish() (string, []packEntry, error) {'
i=s.index(anchor)
old="""	index := make([]byte, len(b.entries)*packIndexEntrySize)
	for i, e := range b.entries {
		putPackIndexEntry(index[i*packIndexEntrySize:], e)
	}
	b.w.Write(index)
"""
assert s.count(old)==1 and s.index(old)>i
new="""	var indexCRC uint32
	var index []byte
	bounded := ma1415BoundedRows.Load()
	if bounded {
		const rowsPerWrite = 256
		var scratch [rowsPerWrite * packIndexEntrySize]byte
		for start := 0; start < len(b.entries); start += rowsPerWrite {
			batch := b.entries[start:min(start+rowsPerWrite, len(b.entries))]
			encoded := scratch[:len(batch)*packIndexEntrySize]
			for i, e := range batch {
				putPackIndexEntry(encoded[i*packIndexEntrySize:], e)
			}
			b.w.Write(encoded)
			indexCRC = crc32.Update(indexCRC, packCRC, encoded)
		}
	} else {
		index = make([]byte, len(b.entries)*packIndexEntrySize)
		for i, e := range b.entries {
			putPackIndexEntry(index[i*packIndexEntrySize:], e)
		}
		b.w.Write(index)
	}
"""
s=s[:i]+'var ma1415BoundedRows atomic.Bool\n\n'+s[i:].replace(old,new,1)
a='bodySHA, crc32.Checksum(index, packCRC), b.v2)'
assert s.count(a)==1
s=s.replace(a,'bodySHA, indexCRC, b.v2)')
a='b.sum = bodySHA\n\tvar ft [packFooterSize]byte'
assert s.count(a)==1
s=s.replace(a,'b.sum = bodySHA\n\tif !bounded { indexCRC = crc32.Checksum(index, packCRC) }\n\tvar ft [packFooterSize]byte')
(p/'src/zeros3.go').write_text(s)
