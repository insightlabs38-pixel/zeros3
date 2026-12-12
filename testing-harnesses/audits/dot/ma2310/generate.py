from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (m *segMgr) sealOnce(');b=s.index('\n// segBodyProof',a);q=s[a:b]
before='index := make([]byte, len(seg.entries)*packIndexEntrySize)'
assert q.count(before)==1
q=q.replace(before,'''indexBytes:=len(seg.entries)*packIndexEntrySize
 tail:=make([]byte,indexBytes+packFooterSize)
 index:=tail[:indexBytes]''')
needle='''var ft [packFooterSize]byte
	putPackFooterV(ft[:], uint64(len(seg.entries)), uint64(seg.size), bodySHA, crc32.Checksum(index, packCRC), seg.v2)
	tail := append(index, ft[:]...)'''
assert q.count(needle)==1
q=q.replace(needle,'''putPackFooterV(tail[indexBytes:],uint64(len(seg.entries)),uint64(seg.size),bodySHA,crc32.Checksum(index,packCRC),seg.v2)''')
p.write_text(s[:a]+q+s[b:])
