from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a='func (x *sqlExec) group(r *sqlRel) (*sqlFlow, error) {\n\tf, err := x.flow(r.in[0])'
b='func (x *sqlExec) group(r *sqlRel) (*sqlFlow, error) {\n if f,e:=x.filteredFactGroup(r);f!=nil||e!=nil{return f,e}\n\tf, err := x.flow(r.in[0])'
assert s.count(a)==1;s=s.replace(a,b)
s+='''
// filteredFactGroup is an exact fast path for global integer range aggregates.
// Only the compared field may be aggregated; nulls cannot satisfy the range.
// A locally learned closed fact can establish all-present inclusion/exclusion.
// Unknown or overlapping leaves must be ordinarily decoded under a small cost
// and memory allowance; otherwise the ordinary relational plan runs unchanged.
func (x *sqlExec) filteredFactGroup(r *sqlRel)(*sqlFlow,error){
 if len(r.exprs)!=0||len(r.aggs)==0||len(r.in)!=1||len(r.out)!=len(r.aggs){return nil,nil}
 scan:=r.in[0];if scan.op!="scan"||len(scan.conj)==0||scan.src==nil{return nil,nil}
 rel,ok:=scan.src.handle.(*Relation);if !ok||rel.rd==nil||rel.typed==nil{return nil,nil}
 if err:=x.ctx.Err();err!=nil{return nil,err}
 field:=-1;low,high:=int64(math.MinInt64),int64(math.MaxInt64);impossible:=false
 for _,e:=range scan.conj{
  if len(e.kids)!=2||e.risky{return nil,nil}
  a,b,op:=e.kids[0],e.kids[1],e.op
  if a.op!="col"{a,b=b,a;switch op{case "<":op=">";case ">":op="<";case "<=":op=">=";case ">=":op="<="}}
  if a.op!="col"||a.typ.Kind!=TypedInt64||b.op!="lit"||b.typ.Kind!=TypedInt64||b.val.State!=TypedPresent{return nil,nil}
  if field<0{field=a.col}else if field!=a.col{return nil,nil}
  v:=b.val.Int()
  switch op{
  case "=":low=max(low,v);high=min(high,v)
  case ">=":low=max(low,v)
  case "<=":high=min(high,v)
  case ">":if v==math.MaxInt64{impossible=true}else{low=max(low,v+1)}
  case "<":if v==math.MinInt64{impossible=true}else{high=min(high,v-1)}
  default:return nil,nil
  }
 }
 impossible=impossible||low>high
 for i,a:=range r.aggs{
  if a.distinct||(a.op!="count"&&a.op!="min"&&a.op!="max")||x.b.cols[r.out[i]].typ.Kind!=TypedInt64{return nil,nil}
  if a.arg==nil{if a.op!="count"{return nil,nil}}else if a.arg.op!="col"||a.arg.col!=field||a.arg.typ.Kind!=TypedInt64{return nil,nil}
 }
 j:=slices.Index(scan.out,field);if j<0||j>=len(scan.fields){return nil,nil}
 k:=scan.fields[j];if k<0||k>=len(scan.src.fields){return nil,nil}
 src,e:=x.s.tqSourceOf(rel.rd,&RecordsQuery{});if e!=nil{return nil,nil}
 fs:=src.fields();v:=slices.IndexFunc(fs,func(f tqField)bool{return f.Name==scan.src.fields[k].name&&f.Type.Kind==TypedInt64});if v<0{return nil,nil}
 ids,all,e:=qpIDs(src);if e!=nil{return nil,nil}
 part:=src.whole();l:=&qpLeaves{s:x.s,tree:rel.rd.root.tree,ids:ids,part:part.lo}
 var count,minimum,maximum,rows,total,unseen,charged int64
 var missing []volRef
 seen:=false;miss:=errors.New("exact range facts unavailable")
 defer func(){if charged!=0{x.m.charge(-charged)}}();defer x.s.beginRead()()
 add:=func(n,lo,hi int64){if n==0{return};if count==0||lo<minimum{minimum=lo};if count==0||hi>maximum{maximum=hi};count+=n}
 e=l.walk(part,func(g *qpGroupAt,from,to int)error{
  if e:=x.ctx.Err();e!=nil{return e};if !g.facts{return miss}
  f:=x.s.qpGroupOf(qpFactKey{g.sum,ids[v]},len(g.node.kids))
  for j:=from;j<to;j++{
   ref:=g.node.kids[j];if total>math.MaxInt64-int64(ref.n){return miss};total+=int64(ref.n)
   if f!=nil{
    z:=&f.leaves[j]
    if !z.open{
     n:=int64(z.n[0])+int64(z.n[1])+int64(z.n[2]);present:=int64(z.n[TypedPresent])
     if present==0||impossible{seen=true;rows+=n;continue}
     lo,tail,ok:=typedReadOrder([]byte(z.lo),fs[v].Type)
     hi,rest,ok2:=typedReadOrder([]byte(z.hi),fs[v].Type)
     if ok&&ok2&&len(tail)==0&&len(rest)==0&&lo.State==TypedPresent&&hi.State==TypedPresent&&lo.Int()<=hi.Int(){
      if hi.Int()<low||lo.Int()>high{seen=true;rows+=n;continue}
      if lo.Int()>=low&&hi.Int()<=high{seen=true;rows+=n;add(present,lo.Int(),hi.Int());continue}
     }
    }
   }
   unseen+=int64(ref.n)
   if len(missing)==cap(missing){
    n:=max(16,cap(missing)*2)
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
  charge:=int64(ref.n)+int64(len(fs))*128+int64(z-a)*64+4096
  if charge<0||charge>x.m.limit/4||!x.m.take(charge){return nil,nil}
  ok,err:=func()(bool,error){
   defer x.m.charge(-charge)
   sample:=&qpSample{ids:all,large:map[int][2]int64{}}
   sample.b=tqBatch{keys:node.keys[a:z],rows:node.vals[a:z],cols:make([]tqCol,len(fs)),have:make([]bool,len(fs))}
   if e:=sample.decode(src,[]int{v});e!=nil{return false,e}
   for i:=0;i<z-a;i++{st:=sample.b.cols[v].state[i];if st==TypedUnread{return false,nil};if st!=TypedPresent{continue};w:=int64(sample.b.cols[v].n[i].lo);if !impossible&&w>=low&&w<=high{add(1,w,w)}}
   return true,nil
  }()
  if err!=nil{return nil,err};if !ok{return nil,nil};rows+=int64(z-a)
 }
 if rows!=rel.rd.root.Rows||count<0||count>rows{return nil,nil}
 vals:=make([]TypedValue,len(r.aggs));fields:=make([]RelField,len(r.aggs));at:=make(map[int]int,len(r.aggs))
 for i,a:=range r.aggs{
  id:=r.out[i];at[id]=i;fields[i]=RelField{Name:x.b.cols[id].name,Type:x.b.cols[id].typ}
  switch a.op{case "count":vals[i]=TypedInt(count);case "min","max":if count==0{vals[i]=TypedValue{State:TypedNull}}else if a.op=="min"{vals[i]=TypedInt(minimum)}else{vals[i]=TypedInt(maximum)}}
 }
 return &sqlFlow{rel:RelRows(fields,[][]TypedValue{vals},1),at:at,st:&BagStats{Op:"group",How:"range-facts",Rows:1}},nil
}
'''
p.write_text(s)
