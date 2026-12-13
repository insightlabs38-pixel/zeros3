from pathlib import Path
import sys
src,dst=sys.argv[1:]
s=Path(src).read_text()
a=s.index('func (m *segMgr) sealOnce(')
b=s.index('\n}\n',a)+3
f=s[a:b]
p=f.index('\tindex := make([]byte, len(seg.entries)*packIndexEntrySize)')
q=f.index('\n\tfireTestHook(hookSegSealWritten)',p)
s1=f[p:q]
s2='''	indexBytes := len(seg.entries)*packIndexEntrySize
	tailBytes := indexBytes+packFooterSize
	var bodySHA [32]byte
	var ft [packFooterSize]byte
	if ma2811Tail=="slab" && len(seg.entries)>=8192 {
		var crc uint32
		var slab [1024*packIndexEntrySize]byte
		for base:=0;base<len(seg.entries);base+=1024 {
			n:=min(1024,len(seg.entries)-base)
			chunk:=slab[:n*packIndexEntrySize]
			for i,e:=range seg.entries[base:base+n]{putPackIndexEntry(chunk[i*packIndexEntrySize:],e)}
			h.Write(chunk)
			crc=crc32.Update(crc,packCRC,chunk)
			if _,err:=segWriteAt(seg.f,chunk,seg.size+int64(base*packIndexEntrySize));err!=nil{return err}
		}
		h.Sum(bodySHA[:0])
		putPackFooterV(ft[:],uint64(len(seg.entries)),uint64(seg.size),bodySHA,crc,seg.v2)
		if _,err:=segWriteAt(seg.f,ft[:],seg.size+int64(indexBytes));err!=nil{return err}
	}else{
		capacity:=indexBytes
		if ma2811Tail=="reserve"{capacity=tailBytes}
		index:=make([]byte,indexBytes,capacity)
		for i,e:=range seg.entries{putPackIndexEntry(index[i*packIndexEntrySize:],e)}
		h.Write(index)
		h.Sum(bodySHA[:0])
		putPackFooterV(ft[:],uint64(len(seg.entries)),uint64(seg.size),bodySHA,crc32.Checksum(index,packCRC),seg.v2)
		tail:=append(index,ft[:]...)
		if _,err:=segWriteAt(seg.f,tail,seg.size);err!=nil{return err}
	}'''
assert 'crc32.Checksum(index, packCRC)' in s1
f=f[:p]+s2+f[q:]
assert f.count('seg.size+int64(len(tail))')==1
f=f.replace('seg.size+int64(len(tail))','seg.size+int64(tailBytes)')
f+='\n\nvar ma2811Tail=os.Getenv("MA2811_TAIL")\n'
Path(dst).write_text(s[:a]+f+s[b:])
