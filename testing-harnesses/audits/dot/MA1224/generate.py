from pathlib import Path
q=Path(__file__).resolve().parent/'src'
p=q/'zeros3.go';s=p.read_text()
def one(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b,1)
one('entries []remoteReadEntry\n\tbytes   int64','wire   []byte\n starts []int\n bytes  int64')
a=s.index('func (ri *remoteReadIndex) find(')
b=s.index('\n// isBlockedCodec',a)
s=s[:a]+'''// Retain the verified index and payload bounds without a pointer-bearing
// row per record. The serialized rows are already sorted by pack offset.
func (ri *remoteReadIndex) count() int { return max(0, len(ri.starts)-1) }

func (ri *remoteReadIndex) entry(i int) remoteReadEntry {
 row := ri.wire[remoteReadIndexHeader+i*remoteReadIndexEntry:]
 a,b := ri.starts[i],ri.starts[i+1]
 return remoteReadEntry{off:binary.LittleEndian.Uint64(row),kind:row[8],data:ri.wire[a:b:b]}
}

func (ri *remoteReadIndex) find(off uint64) (remoteReadEntry, bool) {
 i:=sort.Search(ri.count(),func(i int)bool{
  return binary.LittleEndian.Uint64(ri.wire[remoteReadIndexHeader+i*remoteReadIndexEntry:])>=off
 })
 if i>=ri.count(){return remoteReadEntry{},false}
 e:=ri.entry(i)
 if e.off!=off{return remoteReadEntry{},false}
 return e,true
}
'''+s[b:]
one('ri.entries = make([]remoteReadEntry, count)\n\tfor i := range ri.entries {','''ri.wire=b
 ri.starts=make([]int,int(count)+1)
 var previous uint64
 for i:=0;i<int(count);i++{''')
one('off <= ri.entries[i-1].off','off <= previous')
one('ri.entries[i] = remoteReadEntry{off: off, kind: kind, data: b[at : at+n : at+n]}\n\t\tat += n','ri.starts[i]=at;previous=off;at+=n')
one('return bad("entries do not tile the index")\n\t}\n\treturn ri, nil','return bad("entries do not tile the index")\n }\n ri.starts[int(count)]=at\n return ri,nil')
p.write_text(s)
p=q/'zeros3_df23_test.go';s=p.read_text()
assert s.count('ri.entries')==5
s=s.replace('len(ri.entries)','ri.count()').replace('ri.entries[0].data','ri.entry(0).data').replace('for i, e := range ri.entries {','for i:=0;i<ri.count();i++{e:=ri.entry(i)').replace('ri.entries[i-1].off','ri.entry(i-1).off')
p.write_text(s)
