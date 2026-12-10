from pathlib import Path
p=Path(__file__).resolve().parent;r=p.parent
s=(r/'recovery-df67/src/zeros3.go').read_text()
lab=(r/'ma1134/src/zeros3.go').read_text()
a=lab.index('func (src *storeRepSource) ReadAt(')
b=lab.index('\n}',a)+2
read=lab[a:b].replace('func (src *storeRepSource) ReadAt(','func (src *ma1138ServingSource) ReadAt(',1)
tag='i, pos := d.ma1134Seek(off)'
assert read.count(tag)==1
read=read.replace(tag,'''if !ma1138HasPoints(d){return src.storeRepSource.ReadAt(id,p,off)}
 i,pos:=ma1138Seek(d,off)''',1)
hook=s.index('// repOpenRootReader serves a range')
helper='''
// In this experiment the original producer source and descriptor type do
// not change. Only a root being loaded for Concat serving can store bands.
type ma1138ServingSource struct{*storeRepSource}
const ma1138Stride=32
func ma1138HasPoints(d *repDesc)bool{
 return d!=nil&&len(d.Refs)>=128&&len(d.offs)==(len(d.Refs)+ma1138Stride-1)/ma1138Stride
}
func ma1138Seek(d *repDesc,off int64)(int,int64){
 pts:=d.offs
 j:=sort.Search(len(pts),func(i int)bool{return pts[i]>off})-1
 i,pos:=j*ma1138Stride,pts[j]
 for i<len(d.Refs){
  end:=pos+int64(d.Refs[i].Len)
  if end>off{return i,pos}
  pos=end;i++
 }
 return i,pos
}
func ma1138Prepare(s *Store,r *repRoot){
 useful:=false
 for _,d:=range r.Descs{if len(d.Refs)>=128&&len(d.offs)==len(d.Refs)+1{useful=true;break}}
 if !useful{return}
 // Scope to Concat: codecs that rely on concrete *storeRepSource keep
 // their original source and its window-cache/trace behavior.
 probe:=s.newRepSource(r.Descs,nil);defer probe.close()
 env:=repEnv{Src:probe,Limits:repProdLimits}
 call,err:=env.open(r.Rep)
 if err!=nil||call.Rep.Kind!=repKindConcat||call.Rep.Size!=r.ObjSize{return}
 for _,m:=range call.Rep.Members{if m.Role!=repStored{return}}
 for _,d:=range r.Descs{
  if len(d.Refs)<128||len(d.offs)!=len(d.Refs)+1{continue}
  points:=make([]int64,0,(len(d.Refs)+ma1138Stride-1)/ma1138Stride)
  for i:=0;i<len(d.Refs);i+=ma1138Stride{points=append(points,d.offs[i])}
  d.offs=points
 }
}
'''
s=s[:hook]+helper+read+'\n\n'+s[hook:]
a=s.index('func (s *Store) repOpenReader(');b=s.index('\n}',a)+2
t=s[a:b]
old='cache.putRoot(root, fi.Size(), sig)'
assert t.count(old)==1
s=s[:a]+t.replace(old,'if root.ObjSize==man.TotalLength&&hex.EncodeToString(root.ObjSHA[:])==man.ObjectSHA256{ma1138Prepare(s,root)}\n\t\t'+old,1)+s[b:]
a=s.index('func (s *Store) repOpenRootReader(');b=s.index('\n}',a)+2
t=s[a:b]
old='return s.repOpenEnvReader(&repEnv{Src: src, Limits: repProdLimits, Cache: s.repCache()}, src, root, rng, nil)'
assert t.count(old)==1
s=s[:a]+t.replace(old,'''var source repSource=src
 for _,d:=range root.Descs{
  if ma1138HasPoints(d){source=&ma1138ServingSource{src};break}
 }
 return s.repOpenEnvReader(&repEnv{Src:source,Limits:repProdLimits,Cache:s.repCache()},src,root,rng,nil)''',1)+s[b:]
(p/'src/zeros3.go').write_text(s)
test=(r/'ma1136/receipt_test.go').read_text()
end=test.index('func TestMA1136OffsetBeyondFourGiB')
test=test[:end].replace(';"maps"','').replace('MA1136','MA1138').replace('ma1136','ma1138')
test=test.replace('len(d.rangeStarts)!=(x.n+31)/32||len(d.offs)!=0','len(d.offs)!=(x.n+31)/32')
test=test.replace('len(d.offs)!=x.n+1||len(d.rangeStarts)!=0','len(d.offs)!=x.n+1')
test=test.replace('8*(cap(d.offs)+cap(d.rangeStarts))','8*cap(d.offs)')
(p/'src/ma1138_test.go').write_text(test)
