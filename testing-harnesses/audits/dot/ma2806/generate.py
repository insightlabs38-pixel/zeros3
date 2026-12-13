from pathlib import Path
import sys
src,dst=sys.argv[1:]
s=Path(src).read_text()
p=s.index('func (b *packBuilder) Finish(')
q=s.index('\n}\n',p)+3
f=s[p:q]
a='''	index := make([]byte, len(b.entries)*packIndexEntrySize)
	for i, e := range b.entries {
		putPackIndexEntry(index[i*packIndexEntrySize:], e)
	}
	b.w.Write(index)'''
b='''	var index []byte
	var indexCRC uint32
	if ma2806Capped && len(b.entries)>ma2806RowsPerSlab{
		indexCRC=b.writeFixedIndexSlabs()
	}else{
		index=make([]byte,len(b.entries)*packIndexEntrySize)
		for i,e:=range b.entries{putPackIndexEntry(index[i*packIndexEntrySize:],e)}
		b.w.Write(index)
	}'''
c='''	putPackFooterV(ft[:], uint64(len(b.entries)), b.off, bodySHA, crc32.Checksum(index, packCRC), b.v2)'''
d='''	if index!=nil {indexCRC=crc32.Checksum(index,packCRC)}
	putPackFooterV(ft[:],uint64(len(b.entries)),b.off,bodySHA,indexCRC,b.v2)'''
assert f.count(a)==1 and f.count(c)==1
f=f.replace(a,b).replace(c,d)
f+="""

const ma2806RowsPerSlab=1024
var ma2806Capped=os.Getenv("MA2806_FINISH")=="slab"

func (b *packBuilder) writeFixedIndexSlabs()uint32{
	var crc uint32
	var slab [ma2806RowsPerSlab*packIndexEntrySize]byte
	for at:=0;at<len(b.entries);at+=ma2806RowsPerSlab{
		n:=min(ma2806RowsPerSlab,len(b.entries)-at)
		chunk:=slab[:n*packIndexEntrySize]
		for i,e:=range b.entries[at:at+n]{putPackIndexEntry(chunk[i*packIndexEntrySize:],e)}
		b.w.Write(chunk)
		crc=crc32.Update(crc,packCRC,chunk)
	}
	return crc
}
"""
Path(dst).write_text(s[:p]+f+s[q:])
