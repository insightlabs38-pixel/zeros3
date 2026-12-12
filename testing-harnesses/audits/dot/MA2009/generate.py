from pathlib import Path
import sys
root=Path(sys.argv[1]);p=root/"zeros3.go";s=p.read_text()
a=s.index('func parseRemoteReadIndex(');b=s.index('// remoteReadIndexes',a)
v=s[a:b]
prefix='''package main

import ("encoding/binary"; "fmt")

type ma2009LegacyIndex struct {
 rawLog uint8
 align int64
 entries []remoteReadEntry
 bytes int64
}
'''
Path(sys.argv[2]).write_text(prefix+v.replace('parseRemoteReadIndex(','ma2009LegacyParse(',1).replace('(*remoteReadIndex, error)','(*ma2009LegacyIndex, error)').replace('&remoteReadIndex{','&ma2009LegacyIndex{'))
v=v.replace('ri.entries = make([]remoteReadEntry, count)\n\tfor i := range ri.entries {','''ri.blob = b
	ri.starts = make([]int, count)
	var previous uint64
	for i := range ri.starts {''',1)
v=v.replace('i > 0 && off <= ri.entries[i-1].off','i > 0 && off <= previous',1)
v=v.replace('		ri.entries[i] = remoteReadEntry{off: off, kind: kind, data: b[at : at+n : at+n]}','''		ri.starts[i], previous = at, off''',1)
assert 'ri.entries' not in v
s=s[:a]+v+s[b:]
a=s.index('type remoteReadIndex struct{') if 'type remoteReadIndex struct{' in s else s.index('type remoteReadIndex struct {')
b=s.index('\n}',a)+2
s=s[:a]+'''type remoteReadIndex struct {
	rawLog uint8
	align int64
	blob []byte
	starts []int // validated payload starts; keep the original size domain
	bytes int64
}'''+s[b:]
a=s.index('func (ri *remoteReadIndex) find(');b=s.index('// isBlockedCodec',a)
s=s[:a]+'''func (ri *remoteReadIndex) offset(i int) uint64 {
	return binary.LittleEndian.Uint64(ri.blob[remoteReadIndexHeader+i*remoteReadIndexEntry:])
}

func (ri *remoteReadIndex) entry(i int) remoteReadEntry {
	e:=ri.blob[remoteReadIndexHeader+i*remoteReadIndexEntry:]
	at:=ri.starts[i]
	end:=at+int(binary.LittleEndian.Uint32(e[12:16]))
	return remoteReadEntry{off:binary.LittleEndian.Uint64(e),kind:e[8],data:ri.blob[at:end:end]}
}

func (ri *remoteReadIndex) find(off uint64) (remoteReadEntry, bool) {
	i:=sort.Search(len(ri.starts),func(i int)bool{return ri.offset(i)>=off})
	if i==len(ri.starts)||ri.offset(i)!=off {
		return remoteReadEntry{},false
	}
	return ri.entry(i),true
}

'''+s[b:]
p.write_text(s)
p=root/"zeros3_df23_test.go";s=p.read_text()
s=s.replace('len(ri.entries)','len(ri.starts)').replace('ri.entries[0].data','ri.entry(0).data')
s=s.replace('for i, e := range ri.entries {','for i := range ri.starts {\n\t\t\te := ri.entry(i)').replace('e.off <= ri.entries[i-1].off','e.off <= ri.offset(i-1)')
assert 'ri.entries' not in s
p.write_text(s)
