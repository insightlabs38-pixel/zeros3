from pathlib import Path
p=Path(__file__).resolve().parent
r=p.parent
s=(r/'ma1112/src/zeros3.go').read_text()
lab=(r/'ma1114/compact_test.go').read_text()
def span(txt,start):
 a=txt.index(start);b=txt.index('\n}',a)+2
 return a,b
a=s.index('type repSSRecipe struct {')
s=s[:a]+s[a:].replace('type repSSRecipe struct {','''type repSSRecipe struct {
 rangeRows []repSSRangeBlock
 rangeExtras []repSSRangeExtra
 rangeIndex *repSSRangeIndex''',1)
forms=lab[lab.index('type ma1114Block'):lab.index('type ma1114Compact')]
forms+=lab[lab.index('func (r *repSSRecipe) ma1114Count'):]
forms+=r'''
// A serving recipe is private until publication. A narrow recipe is
// already small; keep it as-is and avoid storing a sparse vector.
func repSSTPrepareServing(r *repSSRecipe) {
 if len(r.Blocks)<64 {return}
 rows:=make([]repSSRangeBlock,len(r.Blocks))
 var extras []repSSRangeExtra
 for i:=range r.Blocks{
  v:=&r.Blocks[i]
  if v.CSize>uint64(^uint32(0))||v.Decoded>uint64(^uint32(0)){return}
  b:=&rows[i]
  b.csize,b.entries,b.decoded=uint32(v.CSize),v.Entries,uint32(v.Decoded)
  b.trailer,b.pred=v.Trailer,v.Pred
  if v.Zstd!=nil||v.LZ4!=nil||v.Cmds!=nil||v.Explicit!=nil{
    extras=append(extras,repSSRangeExtra{v.Zstd,v.LZ4,v.Cmds,v.Explicit})
    b.side=uint32(len(extras))
  }
 }
 r.rangeIndex=repSSNewRangeIndex(r,32)
 r.rangeRows,r.rangeExtras=rows,extras
 r.Blocks=nil
}
'''
for old,new in [('ma1114Block','repSSRangeBlock'),('ma1114Extra','repSSRangeExtra'),('ma1114Rows','rangeRows'),('ma1114Extras','rangeExtras'),('ma1114Count','rangeBlockCount'),('ma1114At','rangeBlockAt'),('lr416Point','repSSRangePoint'),('lr416Index','repSSRangeIndex'),('lr416New','repSSNewRangeIndex')]:forms=forms.replace(old,new)
a=s.index('type repSSRecipe struct')
s=s[:a]+forms+'\n'+s[a:]
q=(r/'ma1114/src/zeros3.go').read_text()
x,y=span(q,'func lr416SparseRange(')
fn=q[x:y]
fn=fn.replace('func lr416SparseRange(', 'func repSSdecodeParsedRange(').replace(', starts, entries []int64, idx *lr416Index','')
fn=fn.replace('dataEnd := rec.Size - rec.TailLen','dataEnd := rec.Size - rec.TailLen\n idx:=rec.rangeIndex',1)
x=fn.index('if len(starts)')
y=fn.index('first = sort.Search',x)
fn=fn[:x]+'''starts := make([]int64, len(rec.Blocks)+1)
  for i:=range rec.Blocks{starts[i+1]=starts[i]+int64(rec.Blocks[i].CSize)+repSStrailerLen}
  '''+fn[y:]
fn=fn.replace('} else if len(entries) == rec.ma1114Count()+1 {\n\t\t\tr0 = entries[first]\n\t\t} else {','} else {',1)
assert 'len(entries)' not in fn and 'lr416' not in fn
fn=fn.replace('ma1114Count','rangeBlockCount').replace('ma1114At','rangeBlockAt')
a,b=span(s,'func repSSdecodeParsedRange(')
s=s[:a]+fn+s[b:]
a,b=span(s,'func repSSTRetainedCharge(')
s=s[:a]+r'''var repSSRangeChargeSizes=struct{block,extra,index,point int64}{
 int64(reflect.TypeOf(repSSRangeBlock{}).Size()),int64(reflect.TypeOf(repSSRangeExtra{}).Size()),
 int64(reflect.TypeOf(repSSRangeIndex{}).Size()),int64(reflect.TypeOf(repSSRangePoint{}).Size()),
}
func repSSTRetainedCharge(r *repSSRecipe,raw []byte)int64{
 s,t:=repSSTChargeSizes,repSSRangeChargeSizes
 n:=s.recipe+int64(cap(r.Blocks))*s.block+int64(cap(r.rangeRows))*t.block+int64(cap(r.rangeExtras))*t.extra+
   4*int64(cap(r.Groups))+8*int64(cap(r.Trailers))+32*int64(cap(r.Digests))
 if i:=r.rangeIndex;i!=nil{n+=t.index+int64(cap(i.rows))*t.point}
 retainsRaw:=false
 for i:=range r.rangeExtras{
  x:=&r.rangeExtras[i]
  retainsRaw=retainsRaw||x.zstd!=nil||x.lz4!=nil||x.cmds!=nil
  if e:=x.explicit;e!=nil{n+=s.explicit+4*int64(cap(e.Restarts)+cap(e.Shared))}
 }
 for i:=range r.Blocks{
  x:=&r.Blocks[i]
  retainsRaw=retainsRaw||x.Zstd!=nil||x.LZ4!=nil||x.Cmds!=nil
  if e:=x.Explicit;e!=nil{n+=s.explicit+4*int64(cap(e.Restarts)+cap(e.Shared))}
 }
 if retainsRaw{n+=int64(cap(raw))}
 return n+4096
}
'''+s[b:]
old='cache.putDerived(c.ID, r, repSSTRetainedCharge(r, raw))'
assert s.count(old)==1
s=s.replace(old,'repSSTPrepareServing(r)\n\t\t'+old)
assert 'ma1114' not in s and 'lr416' not in s
(p/'src/zeros3.go').write_text(s)
