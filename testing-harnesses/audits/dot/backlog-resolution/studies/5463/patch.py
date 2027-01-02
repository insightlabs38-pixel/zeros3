from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a='''func (x *sqlExec) group(r *sqlRel) (*sqlFlow, error) {
\tf, err := x.flow(r.in[0])'''
b='''func (x *sqlExec) group(r *sqlRel) (*sqlFlow, error) {
 if f,e:=x.sumFactGroup(r);f!=nil||e!=nil{return f,e}
\tf, err := x.flow(r.in[0])'''
assert s.count(a)==1;s=s.replace(a,b)
a='''type qpKnown struct {
\tmu      sync.Mutex
\tgroups  [2]map[qpFactKey]*qpGroup'''
b='''type qpKnown struct {
 mu sync.Mutex
 sumLeaves [2]map[qpSumKey]qpSumCarry
 sumRequested map[qpID]bool
 sumDemand atomic.Bool
 groups [2]map[qpFactKey]*qpGroup'''
assert s.count(a)==1;s=s.replace(a,b)
a='''\t\tk.counted = [2]map[[32]byte]float64{nil, k.counted[0]}
\t\tk.sketch, k.last, k.bytes = nil, nil, 0'''
b='''  k.counted=[2]map[[32]byte]float64{nil,k.counted[0]}
  k.sumLeaves=[2]map[qpSumKey]qpSumCarry{nil,k.sumLeaves[0]}
  k.sketch,k.last,k.bytes=nil,nil,0'''
assert s.count(a)==1;s=s.replace(a,b)
a='''type qpLearn struct {
\ts      *Store'''
b='''type qpLearn struct {
 sumChecked bool
 sumWanted []bool
 s *Store'''
assert s.count(a)==1;s=s.replace(a,b)
a='''func (l *qpLearn) add(b *tqBatch, runs []qpRun, fields []int) {
\tfor _, r := range runs {'''
b='''func (l *qpLearn) add(b *tqBatch, runs []qpRun, fields []int) {
 if !l.sumChecked{
  l.sumChecked=true
  k:=&l.s.vols.plans
  if k.sumDemand.Load(){
   k.mu.Lock()
   for f,id:=range l.ids{if l.fields[f].Type.Kind==TypedInt64&&k.sumRequested[id]{
    if l.sumWanted==nil{l.sumWanted=make([]bool,len(l.ids))};l.sumWanted[f]=true
   }}
   k.mu.Unlock()
  }
 }
 for _, r := range runs {'''
assert s.count(a)==1;s=s.replace(a,b)
a='''\t\tfor _, f := range fields {
\t\t\tif !l.all && !slices.Contains(r.group.lacks, f) {'''
b='''  for _,f:=range fields{
   if l.sumWanted!=nil&&l.sumWanted[f]{
    key:=qpSumKey{r.group.node.kids[r.leaf].sum,l.ids[f],l.part.lo,l.part.hi}
    if _,ok:=l.s.qpSumGet(key);!ok{
     if v,yes:=qpSumOf(&b.cols[f],l.fields[f].class,r.from,r.to);yes{l.s.qpSumPut(key,v)}
    }
   }
   if !l.all&&!slices.Contains(r.group.lacks,f){'''
assert s.count(a)==1;s=s.replace(a,b)
s+='''
// Locally verified requested integer leaf sum and count. Each entry is scoped
// to the full partition and exact field interpretation, not parent identity.
// With at most MaxInt64 INT64 rows, signed 128-bit summation cannot overflow.
type qpSumKey struct{node [32]byte;field qpID;lo,hi string}
type qpSumCarry struct{rows,present uint64;lo uint64;hi int64;charge int64}
func qpSumCharge(v qpSumCarry)int64{return v.charge}
func(v *qpSumCarry)add(w qpSumCarry)bool{
 if w.rows>math.MaxInt64-v.rows||w.present>w.rows{return false}
 a,c:=bits.Add64(v.lo,w.lo,0);b,_:=bits.Add64(uint64(v.hi),uint64(w.hi),c)
 v.lo,v.hi=a,int64(b);v.rows+=w.rows;v.present+=w.present;return true
}
func qpSumOf(c *tqCol,class uint8,a,b int)(v qpSumCarry,ok bool){
 v.rows=uint64(b-a)
 for i:=a;i<b;i++{
  st:=c.state[i]
  if st==TypedUnread{return qpSumCarry{},false}
  if st!=TypedPresent{continue}
  x:=c.get(class,i);n:=x.Int()
  lo,carry:=bits.Add64(v.lo,uint64(n),0);hi,_:=bits.Add64(uint64(v.hi),uint64(n>>63),carry)
  v.lo,v.hi=lo,int64(hi);v.present++
 }
 return v,true
}
func(s *Store)qpSumRequest(id qpID)bool{
 k:=&s.vols.plans;k.mu.Lock();defer k.mu.Unlock()
 if k.sumRequested[id]{return true}
 if len(k.sumRequested)>=256{return false}
 if k.sumRequested==nil{k.sumRequested=map[qpID]bool{}}
 k.sumRequested[id]=true;k.sumDemand.Store(true);return false
}
func(s *Store)qpSumGet(key qpSumKey)(qpSumCarry,bool){k:=&s.vols.plans;return qpKnownGet(k,&k.sumLeaves,key,qpSumCharge)}
func(s *Store)qpSumPut(key qpSumKey,v qpSumCarry){
 k:=&s.vols.plans;k.mu.Lock();defer k.mu.Unlock()
 if !k.sumRequested[key.field]||v.present>v.rows||v.rows>math.MaxInt64{return}
 if _,ok:=k.sumLeaves[0][key];ok{return};if _,ok:=k.sumLeaves[1][key];ok{return}
 v.charge=int64(64+len(key.lo)+len(key.hi));qpKnownAdd(k,&k.sumLeaves,key,v,qpSumCharge(v))
}
// sumFactGroup consumes complete locally-derived leaf sum state only; cold
// and expensive misses retain the ordinary path without a second row scan.
func(x *sqlExec)sumFactGroup(r *sqlRel)(*sqlFlow,error){
 if len(r.exprs)!=0||len(r.aggs)==0||len(r.in)!=1||len(r.out)!=len(r.aggs){return nil,nil}
 if !slices.ContainsFunc(r.aggs,func(a sqlAgg)bool{return a.op=="sum"||a.op=="avg"}){return nil,nil}
 scan:=r.in[0]
 if scan.op!="scan"||len(scan.conj)!=0||scan.src==nil{return nil,nil}
 rel,ok:=scan.src.handle.(*Relation);if !ok||rel.rd==nil||rel.typed==nil{return nil,nil}
 src,e:=x.s.tqSourceOf(rel.rd,&RecordsQuery{});if e!=nil{return nil,nil}
 fs:=src.fields();indices:=make([]int,len(r.aggs));var want []int;yes:=false
 for i,a:=range r.aggs{
  if a.distinct||a.op!="sum"&&a.op!="avg"&&a.op!="count"{return nil,nil}
  typ:=x.b.cols[r.out[i]].typ
  switch a.op{case "sum":if typ.Kind!=TypedDecimal||typ.Scale!=0||typ.Precision!=38{return nil,nil};yes=true
  case "avg":if typ.Kind!=TypedFloat64{return nil,nil};yes=true
  case "count":if typ.Kind!=TypedInt64{return nil,nil}}
  indices[i]=-1
  if a.arg==nil{if a.op!="count"{return nil,nil};continue}
  if a.arg.op!="col"||a.arg.typ.Kind!=TypedInt64{return nil,nil}
  j:=slices.Index(scan.out,a.arg.col);if j<0||j>=len(scan.fields){return nil,nil}
  k:=scan.fields[j];if k<0||k>=len(scan.src.fields){return nil,nil}
  f:=slices.IndexFunc(fs,func(v tqField)bool{return v.Name==scan.src.fields[k].name&&v.Type.Kind==TypedInt64})
  if f<0{return nil,nil}
  indices[i]=f;if !slices.Contains(want,f){want=append(want,f)}
 }
 if !yes||len(want)==0{return nil,nil}
 if e:=x.ctx.Err();e!=nil{return nil,e}
 ids,all,e:=qpIDs(src);if e!=nil{return nil,nil}
 ready:=true;for _,f:=range want{if !x.s.qpSumRequest(ids[f]){ready=false}}
 if !ready{return nil,nil}
 k:=&x.s.vols.plans;k.mu.Lock();none:=len(k.sumLeaves[0])+len(k.sumLeaves[1])==0;k.mu.Unlock()
 if none{return nil,nil}
 part:=src.whole();l:=&qpLeaves{s:x.s,tree:rel.rd.root.tree,ids:ids,part:part.lo}
 miss:=errors.New("no exact sum state")
 sums:=make([]qpSumCarry,len(want));var refs []volRef;var total,unknown,charged int64;seen:=false
 defer func(){if charged!=0{x.m.charge(-charged)}}()
 defer x.s.beginRead()()
 e=l.walk(part,func(g *qpGroupAt,from,to int)error{
  if e:=x.ctx.Err();e!=nil{return e};if !g.facts{return miss}
  tmp:=make([]qpSumCarry,len(want))
  for j:=from;j<to;j++{
   ref:=g.node.kids[j];if total>math.MaxInt64-int64(ref.n){return miss};total+=int64(ref.n)
   known:=true
   for i,f:=range want{v,ok:=x.s.qpSumGet(qpSumKey{ref.sum,ids[f],part.lo,part.hi});if !ok{known=false;break};tmp[i]=v}
   if known{seen=true;for i,v:=range tmp{if !sums[i].add(v){return miss}};continue}
   unknown+=int64(ref.n)
   if len(refs)==cap(refs){
    n:=max(16,cap(refs)*2);charge:=int64(n)*64
    if n>4096||charge>x.m.limit/8||!x.m.take(charge){return miss}
    z:=make([]volRef,len(refs),n);copy(z,refs);refs=z
    if charged!=0{x.m.charge(-charged)};charged=charge
   }
   refs=append(refs,ref)
  }
  return nil
 })
 if e==miss{return nil,nil};if e!=nil{return nil,e}
 if !seen||unknown>total/8{return nil,nil}
 for _,ref:=range refs{
  if e:=x.ctx.Err();e!=nil{return nil,e}
  n,e:=x.s.mapNode(recMap,ref);if e!=nil{return nil,e}
  a,_:=slices.BinarySearch(n.keys,part.lo);z:=len(n.keys);if part.hi!=""{z,_=slices.BinarySearch(n.keys,part.hi)}
  if a>z||!(a==0||n.keys[a-1]<l.part)||!(z==len(n.keys)||!strings.HasPrefix(n.keys[z],l.part)){return nil,nil}
  charge:=int64(ref.n)+int64(len(fs))*128+int64(z-a)*int64(len(want))*64+4096
  if charge<0||charge>x.m.limit/4||!x.m.take(charge){return nil,nil}
  ok,err:=func()(bool,error){
   defer x.m.charge(-charge)
   m:=&qpSample{ids:all,large:map[int][2]int64{}}
   m.b=tqBatch{keys:n.keys[a:z],rows:n.vals[a:z],cols:make([]tqCol,len(fs)),have:make([]bool,len(fs))}
   if e:=m.decode(src,want);e!=nil{return false,e}
   for i,f:=range want{
    v,ok:=qpSumOf(&m.b.cols[f],fs[f].class,0,z-a);if !ok||!sums[i].add(v){return false,nil}
    x.s.qpSumPut(qpSumKey{ref.sum,ids[f],part.lo,part.hi},v)
   }
   return true,nil
  }()
  if err!=nil{return nil,err};if !ok{return nil,nil}
 }
 for _,v:=range sums{if v.rows!=uint64(rel.rd.root.Rows){return nil,nil}}
 vals:=make([]TypedValue,len(r.aggs));fields:=make([]RelField,len(r.aggs));at:=make(map[int]int,len(r.aggs))
 for i,a:=range r.aggs{
  id:=r.out[i];at[id]=i;typ:=x.b.cols[id].typ;fields[i]=RelField{Name:x.b.cols[id].name,Type:typ}
  f:=indices[i];if f<0{vals[i]=TypedInt(int64(sums[0].rows));continue}
  v:=sums[slices.Index(want,f)]
  if a.op=="count"{vals[i]=TypedInt(int64(v.present));continue}
  if v.present==0{vals[i]=TypedValue{State:TypedNull};continue}
  z:=typedI128{v.hi,v.lo}
  if a.op=="sum"{out:=TypedValue{State:TypedPresent,Num:z};if typ.holds(&out)!=nil{return nil,errBagOverflow};vals[i]=out}else{vals[i]=TypedFloat(bagMean(tqBig(z),v.present,0))}
 }
 how:="sum-facts";if len(refs)!=0{how="sum-facts-partial"}
 return &sqlFlow{rel:RelRows(fields,[][]TypedValue{vals},1),at:at,st:&BagStats{Op:"group",How:how,Rows:1}},nil
}
'''
p.write_text(s)
