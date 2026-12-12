from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('type remoteReadIndex struct {');b=s.index('// rawGrid returns',a)
typ=s[a:b];oldtyp=typ.replace('type remoteReadIndex struct','type ma1732OldIndex struct',1)
o='entries []remoteReadEntry'
assert typ.count(o)==1
typ=typ.replace(o,'raw []byte\n\tstarts []int // starts plus an ending sentinel')
s=s[:a]+oldtyp+typ+s[b:]
a=s.index('func (ri *remoteReadIndex) find');b=s.index('// isBlockedCodec reports',a)
old=s[a:b].replace('*remoteReadIndex','*ma1732OldIndex')
s=s[:a]+old+'''func (ri *remoteReadIndex) find(off uint64)(remoteReadEntry,bool){
	n:=len(ri.starts)-1
 if n<=0{return remoteReadEntry{},false}
	i:=sort.Search(n,func(i int)bool{
		raw:=ri.raw[remoteReadIndexHeader+i*remoteReadIndexEntry:]
		return binary.LittleEndian.Uint64(raw)>=off
	})
	if i==n{return remoteReadEntry{},false}
	raw:=ri.raw[remoteReadIndexHeader+i*remoteReadIndexEntry:]
	if binary.LittleEndian.Uint64(raw)!=off{return remoteReadEntry{},false}
	lo,hi:=ri.starts[i],ri.starts[i+1]
	return remoteReadEntry{off:off,kind:raw[8],data:ri.raw[lo:hi:hi]},true
}

'''+s[b:]
a=s.index('func parseRemoteReadIndex(');b=s.index('// remoteReadIndexes caches',a)
q=s[a:b]
old=q.replace('parseRemoteReadIndex','ma1732OldParse',1).replace('remoteReadIndex, error','ma1732OldIndex, error').replace('&remoteReadIndex{','&ma1732OldIndex{')
q=q.replace('ri.entries = make([]remoteReadEntry, count)\n\tfor i := range ri.entries {','''ri.raw=b
	ri.starts=make([]int,int(count)+1)
	ri.bytes=int64(cap(b))+int64(cap(ri.starts))*(strconv.IntSize/8)
	var prev uint64
	for i:=range int(count){''')
q=q.replace('off <= ri.entries[i-1].off','off <= prev')
q=q.replace('ri.entries[i] = remoteReadEntry{off: off, kind: kind, data: b[at : at+n : at+n]}','ri.starts[i],prev=at,off')
q=q.replace('if at != len(b) {','ri.starts[len(ri.starts)-1]=at\n\tif at != len(b) {')
assert 'ri.entries' not in q
p.write_text(s[:a]+old+q+s[b:])
