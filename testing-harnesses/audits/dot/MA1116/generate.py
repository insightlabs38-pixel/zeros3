from pathlib import Path
import re
p=Path(__file__).resolve().parent
r=p.parent
s=(r/'ma1115/src/zeros3.go').read_text()
lab=(r/'ma1115/projected_test.go').read_text()
row=lab[lab.index('type ma1115Seg struct'):lab.index('type ma1115Compact struct')]
pack=lab[lab.index('func ma1115PackProjected('):]
pack=pack.replace('fmt.Errorf("index outside projection")','errRepPQCompactProjection').replace('fmt.Errorf("invalid bit width")','errRepPQCompactProjection').replace('fmt.Errorf("page type outside projection")','errRepPQCompactProjection')
# Replace the complete earlier compact implementation: the stable candidate
# needs only a full recipe and the lower-footprint projection.
i=s.index('type repPQCompactSeg struct')
j=s.index('type repPQRecipe struct',i)
block=row+pack+'''
func (r *repPQRecipe) segmentCount() int {
 if r.projectedRows!=nil{return len(r.projectedRows)}
 return len(r.Segs)
}
func (r *repPQRecipe) segmentOff(i int) int64{
 if r.projectedRows!=nil{return r.projectedRows[i].off}
 return r.Segs[i].Off
}
func (r *repPQRecipe) segmentEnd(i int) int64{
 if r.projectedRows!=nil{s:=&r.projectedRows[i];return s.off+s.total}
 s:=&r.Segs[i];return s.Off+s.Total
}
func (r *repPQRecipe) segmentAt(i int)*repPQSeg{
 if r.projectedRows==nil{return &r.Segs[i]}
 x:=&r.projectedRows[i]
 s:=&repPQSeg{Off:x.off,Total:x.total,VPos:x.vp,LPos:x.lp,
    Member:int(x.member),CompMember:int(x.compMember),Col:int(x.column),
    Present:int(x.present),DictSeg:int(x.dict),Kind:x.kind,Comp:x.comp}
 if x.count>0{
    b:=r.projectedRaw[x.start:x.start+x.count]
    if x.kind==repPQSegFrame{s.Frame=b}else{s.Hdr=b}
 }
 if x.kind==repPQSegFrameComp{s.Len=s.Total}
 s.DictExplicit=x.flags&1!=0;s.Stream=x.flags&2!=0
 if x.layout!=nil{s.Lay=*x.layout}else{
   s.Lay=repPQlayout{LvlExpl:x.flags&4!=0,ValExpl:x.flags&8!=0,ValWidth:x.flags&16!=0,ValBW:int(x.width)}
 }
 if x.flags&32!=0{
  s.Page=&repPQPage{NumValues:x.values,Comp:x.compressed,Type:int32(x.pageType),Enc:int32(x.encoding)}
 }
 return s
}
var repPQProjectedSizes=struct{base,col,member,node,seg,side int64}{
 int64(reflect.TypeOf(repPQRecipe{}).Size()),int64(reflect.TypeOf(repPQColRec{}).Size()),
 int64(reflect.TypeOf(repPQnodeMember{}).Size()),int64(reflect.TypeOf(repPQnodeRef{}).Size()),
 int64(reflect.TypeOf(repPQProjectedSeg{}).Size()),int64(reflect.TypeOf(repPQlayout{}).Size()),
}
func repPQProjectedCharge(r *repPQRecipe) int64{
 s:=repPQProjectedSizes
 n:=s.base+int64(cap(r.projectedRaw))+int64(cap(r.Cols))*s.col+
  32*int64(cap(r.Digests))+int64(cap(r.projectedRows))*s.seg
 for i:=range r.Cols{
  c:=&r.Cols[i]
  n+=int64(cap(c.Vm)+cap(c.Lm))*s.member+int64(cap(c.V.nodes)+cap(c.L.nodes))*s.node
 }
 for i:=range r.projectedRows{
  if l:=r.projectedRows[i].layout;l!=nil{
   n+=s.side+8*int64(cap(l.LvlHdrs)+cap(l.ValHdrs))+4*int64(cap(l.LvlPad)+cap(l.ValPad))
  }
 }
 return n+4096
}
var errRepPQCompactProjection=errors.New("parquet compact metadata projection limit")
func repSCParquetRangePlan(c *repCall)(*repPQRecipe,error){
 if cache:=c.env.Cache;cache!=nil&&!c.env.noVerify{
  if hit,ok:=cache.getDerived(c.ID).(*repPQRecipe);ok&&hit.projectedRows!=nil{return hit,nil}
  _,r,e:=repSCparseParquetLayout(c,true)
  if e==nil{cache.putDerived(c.ID,r,repPQProjectedCharge(r));return r,nil}
  if !errors.Is(e,errRepPQCompactProjection){return nil,e}
 }
 _,r,e:=repSCparseParquetRecipe(c)
 return r,e
}
'''
s=s[:i]+block+'\n'+s[j:]
s=re.sub(r'(?m)^\s*compactSegs\s+\[\]repPQCompactSeg\n','\n',s,count=1)
for f,n in [('ma1115Seg','repPQProjectedSeg'),('ma1115PackProjected','repPQProjectReplaySegment'),('ma1115Rows','projectedRows'),('ma1115Raw','projectedRaw')]:
 s=s.replace(f,n)
a=s.index('func repPQParseRecipeLayout(')
k=s.index('\n\tlim = lim.norm()',a)
b=s.index('// Port source: zeros3-z3/parquetz3/rle.go',k)
q='func repPQParseRecipeLayout(b []byte,lim repPQLimits,projected bool)(*repPQRecipe,error){'+s[k:b]
# Remove the unused intermediate 96-byte compact variant.
o='''	} else if compact {
		out.compactSegs = make([]repPQCompactSeg, 0, min(nsegs, 1<<16))
	} else {'''
assert q.count(o)==1
q=q.replace(o,'\t} else {',1)
o='''		} else if compact {
			slim, err := repPQProjectSegment(s)
			if err != nil {
				return nil, err
			}
			out.compactSegs = append(out.compactSegs, slim)
		} else {'''
assert q.count(o)==1
q=q.replace(o,'\t\t} else {',1)
o='''		} else if compact {
			s := &out.compactSegs[i]
			kind, comp, member, compMember, explicit = s.kind, s.comp, int(s.member), int(s.compMember), s.flags&1 != 0
		} else {'''
assert q.count(o)==1
q=q.replace(o,'\t\t} else {',1)
s=s[:a]+q+s[b:]
a=s.index('func repSCparseParquetLayout(')
k=s.index('\n\tif len(c.Rep.Members)',a)
b=s.index('// Port source: zeros3-z3/repz3/kinds/parquet.go',k)
q='func repSCparseParquetLayout(c *repCall, projected bool)([]byte,*repPQRecipe,error){'+s[k:b]
assert q.count('ma1115ParseMode(rec, repStructuredParquetLimits(), mode)')==1
q=q.replace('ma1115ParseMode(rec, repStructuredParquetLimits(), mode)','repPQParseRecipeLayout(rec,repStructuredParquetLimits(),projected)',1)
s=s[:a]+q+s[b:]
assert not any(k in s for k in ('ma1115','repPQCompactSeg','out.compactSegs','func repPQProjectSegment'))
(p/'src'/'zeros3.go').write_text(s)
