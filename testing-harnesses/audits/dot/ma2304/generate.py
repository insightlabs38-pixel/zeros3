from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (m *segMgr) sealOnce(');b=s.index('\n// segBodyProof',a);q=s[a:b]
q=q.replace('index := make([]byte, len(seg.entries)*packIndexEntrySize)','''indexBytes:=len(seg.entries)*packIndexEntrySize
 var index,tail []byte
 if ma2304OneTail.Load(){
  tail=make([]byte,indexBytes+packFooterSize)
  index=tail[:indexBytes]
 }else{index=make([]byte,indexBytes)}''')
needle='''var ft [packFooterSize]byte
	putPackFooterV(ft[:], uint64(len(seg.entries)), uint64(seg.size), bodySHA, crc32.Checksum(index, packCRC), seg.v2)
	tail := append(index, ft[:]...)'''
assert q.count(needle)==1
q=q.replace(needle,'''if tail!=nil{
  putPackFooterV(tail[indexBytes:],uint64(len(seg.entries)),uint64(seg.size),bodySHA,crc32.Checksum(index,packCRC),seg.v2)
 }else{
  var ft [packFooterSize]byte
  putPackFooterV(ft[:],uint64(len(seg.entries)),uint64(seg.size),bodySHA,crc32.Checksum(index,packCRC),seg.v2)
  tail=append(index,ft[:]...)
 }''')
p.write_text(s[:a]+'var ma2304OneTail atomic.Bool\n'+q+s[b:])
