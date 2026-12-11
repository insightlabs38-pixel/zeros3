from pathlib import Path
p=Path(__file__).resolve().parent/'src/zeros3.go'
s=p.read_text()
def one(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b,1)
one('entries []remoteReadEntry\n\tbytes   int64','entries []remoteReadEntry\n wire []byte\n starts []int\n\tbytes int64')
a='func (ri *remoteReadIndex) find(off uint64) (remoteReadEntry, bool) {'
one(a,a+'''
 if ri.wire!=nil{
  n:=len(ri.starts)-1
  i:=sort.Search(n,func(i int)bool{
   return binary.LittleEndian.Uint64(ri.wire[remoteReadIndexHeader+i*remoteReadIndexEntry:])>=off
  })
  if i>=n{return remoteReadEntry{},false}
  e:=ri.ma1212Entry(i)
  if e.off!=off{return remoteReadEntry{},false};return e,true
 }''')
a='// isBlockedCodec reports a restartable record layout'
one(a,'''func(ri *remoteReadIndex) ma1212Entry(i int)remoteReadEntry{
 if ri.wire==nil{return ri.entries[i]}
 head:=ri.wire[remoteReadIndexHeader+i*remoteReadIndexEntry:]
 a,b:=ri.starts[i],ri.starts[i+1]
 return remoteReadEntry{off:binary.LittleEndian.Uint64(head),kind:head[8],data:ri.wire[a:b:b]}
}
func(ri *remoteReadIndex) ma1212Len()int{
 if ri.wire==nil{return len(ri.entries)}
 return len(ri.starts)-1
}

'''+a)
one('ri.entries = make([]remoteReadEntry, count)\n\tfor i := range ri.entries {','''compact:=ma1212Mode.Load()
 if compact {ri.wire=b;ri.starts=make([]int,int(count)+1)}else{ri.entries=make([]remoteReadEntry,count)}
 var previous uint64
 for i:=0;i<int(count);i++{''')
one('off <= ri.entries[i-1].off','off <= previous')
one('ri.entries[i] = remoteReadEntry{off: off, kind: kind, data: b[at : at+n : at+n]}\n\t\tat += n','''if compact{ri.starts[i]=at}else{ri.entries[i]=remoteReadEntry{off:off,kind:kind,data:b[at:at+n:at+n]}}
  previous=off;at+=n''')
one('return bad("entries do not tile the index")\n\t}\n\treturn ri, nil','''return bad("entries do not tile the index")
 }
 if compact{ri.starts[int(count)]=at}
 return ri,nil''')
p.write_text(s)
