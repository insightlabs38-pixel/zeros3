from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a='func (x *sqlExec) group(r *sqlRel) (*sqlFlow, error) {\n\tf, err := x.flow(r.in[0])'
b='func (x *sqlExec) group(r *sqlRel) (*sqlFlow, error) {\n if f,e:=x.costedFactGroup(r);f!=nil||e!=nil{return f,e}\n\tf, err := x.flow(r.in[0])'
assert s.count(a)==1;s=s.replace(a,b)
s+='''\n// costedFactGroup uses only already-derived complete integer facts of the
// exact held typed-record generation. A small missing-leaf fraction can be
// decoded in place; otherwise the ordinary plan is unchanged. No imported facts.
func (x *sqlExec) costedFactGroup(r *sqlRel)(*sqlFlow,error){
 if len(r.exprs)!=0||len(r.aggs)==0||len(r.in)!=1||len(r.out)!=len(r.aggs){return nil,nil}
 scan:=r.in[0]
 if scan.op!="scan"||len(scan.conj)!=0||scan.src==nil{return nil,nil}
 rel,ok:=scan.src.handle.(*Relation)
 if !ok||rel.rd==nil||rel.typed==nil{return nil,nil}
 if e:=x.ctx.Err();e!=nil{return nil,e}
 src,e:=x.s.tqSourceOf(rel.rd,&RecordsQuery{})
 if e!=nil{return nil,nil}
 fs:=src.fields()
 indices:=make([]int,len(r.aggs));var want []int
 for i,a:=range r.aggs{
  if a.distinct||(a.op!="count"&&a.op!="min"&&a.op!="max"){return nil,nil}
  id:=r.out[i];if x.b.cols[id].typ.Kind!=TypedInt64{return nil,nil}
  indices[i]=-1
  if a.arg==nil{if a.op!="count"{return nil,nil};continue}
  if a.arg.op!="col"||a.arg.typ.Kind!=TypedInt64{return nil,nil}
  j:=slices.Index(scan.out,a.arg.col)
  if j<0||j>=len(scan.fields){return nil,nil}
  k:=scan.fields[j];if k<0||k>=len(scan.src.fields){return nil,nil}
  name:=scan.src.fields[k].name
  f:=slices.IndexFunc(fs,func(v tqField)bool{return v.Name==name})
  if f<0||fs[f].Type.Kind!=TypedInt64{return nil,nil}
  indices[i]=f;if !slices.Contains(want,f){want=append(want,f)}
 }
 if len(want)==0{
  f:=slices.IndexFunc(fs,func(v tqField)bool{return v.Type.Kind==TypedInt64})
  if f<0{return nil,nil};want=append(want,f)
 }
 ids,all,e:=qpIDs(src);if e!=nil{return nil,nil}
 type aggregate struct{rows,present int64;lo,hi int64}
 sums:=make(map[int]aggregate,len(want));part:=src.whole();l:=&qpLeaves{s:x.s,tree:rel.rd.root.tree,ids:ids,part:part.lo}
 miss:=errors.New("closed integer facts unavailable")
 seen:=false
 var missing []volRef
 var charged,total,unseen int64
 defer func(){if charged!=0{x.m.charge(-charged)}}()
 defer x.s.beginRead()()
 add:=func(f int,v *qpFact)bool{
  if v.open{return false}
  a:=sums[f]
  a.rows+=int64(v.n[0])+int64(v.n[1])+int64(v.n[2])
  if v.n[TypedPresent]!=0 {
   lo,rest,ok:=typedReadOrder([]byte(v.lo),fs[f].Type)
   hi,tail,ok2:=typedReadOrder([]byte(v.hi),fs[f].Type)
   if !ok||!ok2||len(rest)!=0||len(tail)!=0||lo.State!=TypedPresent||hi.State!=TypedPresent||lo.Int()>hi.Int(){return false}
   if a.present==0||lo.Int()<a.lo{a.lo=lo.Int()}
   if a.present==0||hi.Int()>a.hi{a.hi=hi.Int()}
   a.present+=int64(v.n[TypedPresent])
  }
  if a.rows<0||a.present<0||a.present>a.rows{return false}
  sums[f]=a
  return true
 }
 e=l.walk(part,func(g *qpGroupAt,from,to int)error{
  if e:=x.ctx.Err();e!=nil{return e};if !g.facts{return miss}
  groups:=make([]*qpGroup,len(want));known:=true
  for i,f:=range want{
   z:=x.s.qpGroupOf(qpFactKey{g.sum,ids[f]},len(g.node.kids));groups[i]=z
   if z==nil {known=false;break}
   for j:=from;j<to;j++{if z.leaves[j].open{known=false;break}}
   if !known{break}
  }
  for j:=from;j<to;j++{
   ref:=g.node.kids[j];if total>math.MaxInt64-int64(ref.n){return miss};total+=int64(ref.n)
   if known{seen=true;for i,f:=range want{if !add(f,&groups[i].leaves[j]){return miss}};continue}
   unseen+=int64(ref.n)
   if len(missing)==cap(missing){
    n:=max(16,cap(missing)*2)
    // This is a fast-path budget, not a data size limit; stock remains available.
    if n>4096||int64(n)*64>x.m.limit/8||!x.m.take(int64(n)*64){return miss}
    z:=make([]volRef,len(missing),n);copy(z,missing);missing=z
    if charged!=0{x.m.charge(-charged)};charged=int64(n)*64
   }
   missing=append(missing,ref)
  }
  return nil
 })
 if e==miss{return nil,nil};if e!=nil{return nil,e};if !seen||unseen>total/8{return nil,nil}
 for _,ref:=range missing{
  if e:=x.ctx.Err();e!=nil{return nil,e}
  node,e:=x.s.mapNode(recMap,ref);if e!=nil{return nil,e}
  a,_:=slices.BinarySearch(node.keys,part.lo);z:=len(node.keys);if part.hi!=""{z,_=slices.BinarySearch(node.keys,part.hi)}
  if a>z||!(a==0||node.keys[a-1]<l.part)||!(z==len(node.keys)||!strings.HasPrefix(node.keys[z],l.part)){return nil,nil}
  // Small, exact requested columns; account scratch conservatively before decoding.
  charge:=int64(ref.n)+int64(len(fs))*128+int64(z-a)*int64(len(want))*64+4096
  if charge<0||charge>x.m.limit/4||!x.m.take(charge){return nil,nil}
  ok,err:=func()(bool,error){
   defer x.m.charge(-charge)
   sample:=&qpSample{ids:all,large:map[int][2]int64{}}
   sample.b=tqBatch{keys:node.keys[a:z],rows:node.vals[a:z],cols:make([]tqCol,len(fs)),have:make([]bool,len(fs))}
   if e:=sample.decode(src,want);e!=nil{return false,e}
   for _,f:=range want{v:=qpFactOf(fs[f].Type,fs[f].class,&sample.b.cols[f],0,z-a);if !add(f,&v){return false,nil}}
   return true,nil
  }()
  if err!=nil{return nil,err};if !ok{return nil,nil}
 }
 for _,f:=range want{if sums[f].rows!=rel.rd.root.Rows{return nil,nil}}
 how:="facts";if len(missing)!=0{how="facts-partial"}
 vals:=make([]TypedValue,len(r.aggs));fields:=make([]RelField,len(r.aggs));at:=make(map[int]int,len(r.aggs))
 for i,a:=range r.aggs{
  id:=r.out[i];at[id]=i;fields[i]=RelField{Name:x.b.cols[id].name,Type:x.b.cols[id].typ}
  n:=indices[i];if n<0{vals[i]=TypedInt(sums[want[0]].rows);continue}
  v:=sums[n]
  switch a.op{case "count":vals[i]=TypedInt(v.present)
  case "min","max":
   if v.present==0{vals[i]=TypedValue{State:TypedNull}}else if a.op=="min"{vals[i]=TypedInt(v.lo)}else{vals[i]=TypedInt(v.hi)}
  }
 }
 return &sqlFlow{rel:RelRows(fields,[][]TypedValue{vals},1),at:at,st:&BagStats{Op:"group",How:how,Rows:1}},nil
}
'''
p.write_text(s)
