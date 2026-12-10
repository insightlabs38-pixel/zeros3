from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma907/source/zeros3.go').read_text()
if '\n\t"unsafe"\n' not in s:s=s.replace('\nimport (','\nimport (\n "unsafe"',1)
a=s.index('func (rep *carRep) indexBytesOrRebuilt()')
b=s.index('func (rep *carRep) buildDerivedIndex()',a)
f=s[a:b]
f=f.replace('indexBytesOrRebuilt()', 'indexBytesOrRebuilt(c *repCall)',1)
old='rep.idxOnce.Do(func() { rep.idxMemo = rep.buildDerivedIndex() })'
assert f.count(old)==1
f=f.replace(old,'''rep.idxOnce.Do(func() {
 rep.idxMemo=rep.buildDerivedIndex()
 if ma918Mode.Load()&2!=0 && c!=nil && c.env.Cache!=nil && cap(rep.idxMemo)>0 {
  c.env.Cache.ma918ChargeIndex(c.ID,rep,int64(cap(rep.idxMemo)))
 }
})''')
s=s[:a]+f+s[b:]
assert s.count('rep.indexBytesOrRebuilt()')==2
s=s.replace('rep.indexBytesOrRebuilt()','rep.indexBytesOrRebuilt(c)')
a=s.index('func carOf(c *repCall)')
b=s.index('func carOfParse',a)
f=s[a:b]
old='cache.putDerived(c.ID, rep, int64(len(rep.refs))*96+int64(len(rep.header))+int64(len(rep.indexBytes))+1024)'
assert f.count(old)==1
f=f.replace(old,'''cost := int64(len(rep.refs))*96+int64(len(rep.header))+int64(len(rep.indexBytes))+1024
 if ma918Mode.Load()&1!=0{cost=rep.ma918BaseCost()}
 cache.putDerived(c.ID,rep,cost)''')
s=s[:a]+f+s[b:]
a=s.index('// repFileSig identifies')
s=s[:a]+'''// Charge only if the immutable object that built this index is still resident.
func (c *repReadCache) ma918ChargeIndex(id [32]byte, owner *carRep, extra int64) {
 c.mu.Lock()
 defer c.mu.Unlock()
 e,ok:=c.derived[id]
 p,isCAR:=e.v.(*carRep)
 if !ok || !isCAR || p!=owner {return}
 e.cost+=extra
 c.derived[id]=e
 c.cost+=extra
 c.evictLocked()
}
func (rep *carRep) ma918BaseCost() int64 {
 n:=int64(unsafe.Sizeof(*rep))+int64(cap(rep.refs))*int64(unsafe.Sizeof(carRef{}))+int64(cap(rep.prefixes))*int64(unsafe.Sizeof([]byte(nil)))
 n+=int64(cap(rep.header)+cap(rep.hdrExact)+cap(rep.padBefore)+cap(rep.padAfter)+cap(rep.indexBytes))
 for _,p:=range rep.prefixes{n+=int64(cap(p))}
 for i:=range rep.refs{n+=int64(cap(rep.refs[i].cid))}
 return n
}
\n'''+s[a:]
(p/'src/zeros3.go').write_text(s)
