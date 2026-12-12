from pathlib import Path
import sys
d=Path(sys.argv[1])
p=d/'zeros3.go'; s=p.read_text()
a=s.index('type remoteReadIndex struct {');z=s.index('// remoteReadIndexes caches parsed read indexes',a)
q=s[a:z]
def repl(a,b):
 global q
 assert q.count(a)==1,(a,q.count(a))
 q=q.replace(a,b)
repl('\tentries []remoteReadEntry','''	raw []byte
	offsets, starts []uint64 // dense wire offsets and prefix boundaries in one allocation''')
a1=q.index('func (ri *remoteReadIndex) find(')
z1=q.index('\n}',a1)+2
q=q[:a1]+'''func (ri *remoteReadIndex) entryAt(i int) remoteReadEntry {
 start,end:=ri.starts[i],ri.starts[i+1]
 kind:=ri.raw[remoteReadIndexHeader+i*remoteReadIndexEntry+8]
 return remoteReadEntry{off:ri.offsets[i],kind:kind,data:ri.raw[start:end:end]}
}

func (ri *remoteReadIndex) find(off uint64) (remoteReadEntry, bool) {
 i,ok:=slices.BinarySearch(ri.offsets,off)
 if !ok { return remoteReadEntry{},false }
 return ri.entryAt(i),true
}'''+q[z1:]
repl('ri := &remoteReadIndex{rawLog:', 'ri := &remoteReadIndex{raw:b,rawLog:')
repl('ri.entries = make([]remoteReadEntry, count)\n\tfor i := range ri.entries {','''nrows:=int(count)
 directory:=make([]uint64,2*nrows+1)
 ri.offsets,ri.starts=directory[:nrows:nrows],directory[nrows:]
 for i:=range ri.offsets{''')
repl('off <= ri.entries[i-1].off','off <= ri.offsets[i-1]')
repl('ri.entries[i] = remoteReadEntry{off: off, kind: kind, data: b[at : at+n : at+n]}','ri.offsets[i],ri.starts[i]=off,uint64(at)')
repl('\treturn ri, nil\n}', ''' ri.starts[nrows]=uint64(at)
 return ri, nil
}''')
p.write_text(s[:a]+q+s[z:])

p=d/'zeros3_df23_test.go';s=p.read_text()
assert s.count('len(ri.entries)')==2
assert s.count('ri.entries[0].data')==1
assert s.count('for i, e := range ri.entries {')==1
s=s.replace('len(ri.entries)','len(ri.offsets)').replace('ri.entries[0].data','ri.entryAt(0).data')
s=s.replace('for i, e := range ri.entries {','for i := range ri.offsets {\n e:=ri.entryAt(i)')
s=s.replace('ri.entries[i-1].off','ri.offsets[i-1]')
p.write_text(s)
