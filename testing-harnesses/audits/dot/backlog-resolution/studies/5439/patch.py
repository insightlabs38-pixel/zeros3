from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a='''func (x *sqlExec) join(r *sqlRel) (*sqlFlow, error) {
	l, err := x.flow(r.in[0])
	if err != nil {
		return nil, err
	}
	z, err := x.flow(r.in[1])'''
b='''func (x *sqlExec) join(r *sqlRel) (*sqlFlow, error) {
 deferred,probeSide:=x.joinProbe(r)
 input:=func(i int)(*sqlFlow,error){
  if deferred!=nil&&i==probeSide{return &sqlFlow{bag:deferred,at:deferred.at,st:&deferred.st},nil}
  return x.flow(r.in[i])
 }
 l,err:=input(0)
 if err!=nil{return nil,err}
 z,err:=input(1)'''
assert s.count(a)==1;s=s.replace(a,b)
a='''	} else {
		op, err = sqlOpOf(bagHashJoin(x.m, lb, rb, spec))
	}
	if err != nil {'''
b=''' } else {
  if deferred!=nil&&spec.build==1-probeSide&&x.m.take(1024){
   if spec.build==0{lb=&sqlHeldKeyTap{bagOp:lb,probe:deferred,key:spec.left[0],charge:1024}}else{rb=&sqlHeldKeyTap{bagOp:rb,probe:deferred,key:spec.right[0],charge:1024}}
  }
  op,err=sqlOpOf(bagHashJoin(x.m,lb,rb,spec))
 }
 if err!=nil{'''
assert s.count(a)==1;s=s.replace(a,b)
s+='''
// A direct typed-record probe may wait for a small inner hash join's fully
// consumed build side. No row or key is removed from the native join itself.
// The ordinary probe remains available if the exact set or native plan fails
// the admission checks. This wrapper never applies to outer/anti/null-aware
// joins, computed keys, residual predicates, or primary-key ordered probes.
type sqlDeferredJoinProbe struct{
 x *sqlExec
 r *sqlRel
 t *Relation
 at, sourceAt map[int]int
 fs []tqField
 col int
 keys []int64
 charge int64
 in bagOp
 st BagStats
 on bool
}
func(x *sqlExec)joinProbe(r *sqlRel)(*sqlDeferredJoinProbe,int){
 if r.kind!="inner"||len(r.eq)!=1||len(r.conj)!=0||len(r.in)!=2{return nil,0}
 for _,e:=range r.eq[0]{if e.op!="col"||e.typ.Kind!=TypedInt64{return nil,0}}
 a,_:=sqlRows(r.in[0]);b,_:=sqlRows(r.in[1]);build:=1;if a<b/2{build=0};if r.build!=0{build=r.build-1};probe:=1-build
 size,other:=a,b;if build==1{size,other=b,a}
 if size>128||other<max(1024,size*8){return nil,0}
 scan:=r.in[probe];if scan.op!="scan"||scan.src==nil||len(scan.conj)!=0{return nil,0}
 t,ok:=scan.src.handle.(*Relation);if !ok||t.rd==nil||t.typed==nil{return nil,0}
 col:=r.eq[0][probe].col
 sourceAt:=map[int]int{}
 for i,id:=range scan.out{if i>=len(scan.fields)||scan.fields[i]<0||scan.fields[i]>=len(t.fields){return nil,0};sourceAt[id]=scan.fields[i]}
 k,ok:=sourceAt[col];if !ok||t.fields[k].Type.Kind!=TypedInt64||t.fields[k].Key!=0{return nil,0}
 d:=&sqlDeferredJoinProbe{x:x,r:scan,t:t,col:col,sourceAt:sourceAt,at:map[int]int{},st:BagStats{Op:"scan",How:scan.src.name}}
 for _,id:=range scan.want{
  j,ok:=sourceAt[id];if !ok{return nil,0};f:=t.fields[j]
  n:=slices.IndexFunc(d.fs,func(y tqField)bool{return y.Name==f.Name})
  if n<0{n=len(d.fs);q:=tqField{Name:f.Name,Type:f.Type,Key:f.Key};q.seal();d.fs=append(d.fs,q)}
  d.at[id]=n
 }
 if _,ok=d.at[col];!ok{return nil,0}
 return d,probe
}
func(d *sqlDeferredJoinProbe)fields()[]tqField{return d.fs}
func(d *sqlDeferredJoinProbe)ordered() (out []tqOrdered){
 for k:=1;;k++{i:=slices.IndexFunc(d.fs,func(f tqField)bool{return f.Key==k});if i<0{return out};out=append(out,tqOrdered{field:i});if d.fs[i].class==tqClassFloat{return out}}
}
func(d *sqlDeferredJoinProbe)stats()*BagStats{return &d.st}
func(d *sqlDeferredJoinProbe)accept(keys []int64){
 if d.in!=nil||len(keys)==0||len(keys)>64||!d.x.m.take(16<<10){return}
 d.charge=16<<10;d.keys=slices.Clone(keys);slices.Sort(d.keys)
}
func(d *sqlDeferredJoinProbe)start()error{
 if d.in!=nil{return nil}
 var f *sqlFlow
 if len(d.keys)>0{
  c:=*d.r;args:=[]*sqlExpr{d.x.b.ref(d.col)}
  for _,v:=range d.keys{args=append(args,sqlLit(args[0].typ,TypedInt(v)))}
  c.conj=[]*sqlExpr{sqlNew("in",sqlBool,args...)}
  // Use only the existing exact generation-aware index/facts admission.
  n,m:=len(d.x.scans),len(d.x.leaves)
  got,err:=d.x.byIndex(&c,d.t,d.sourceAt)
  if err==nil&&got!=nil{
   op:=d.x.toBag(got)
   if maps.Equal(got.at,d.at)&&len(op.fields())==len(d.fs){
    same:=true;for i,v:=range op.fields(){if v.Name!=d.fs[i].Name||v.Type!=d.fs[i].Type{same=false;break}}
    if same{f=got;d.on=true}
   }
   if f==nil{op.close();d.x.scans=d.x.scans[:n];d.x.leaves=d.x.leaves[:m]}
  }
 }
 if f==nil&&d.charge!=0{d.x.m.charge(-d.charge);d.charge=0};d.keys=nil
 if f==nil{
  var e error;f,e=d.x.scan(d.r);if e!=nil{return e}
 }
 d.in=d.x.toBag(f)
 d.syncStats()
 return nil
}
func(d *sqlDeferredJoinProbe)syncStats(){
 if d.in!=nil{d.st=*d.in.stats();if d.on{d.st.How="held-keys "+d.st.How}}
}
func(d *sqlDeferredJoinProbe)next()(*bagBatch,error){
 if e:=d.start();e!=nil{return nil,e};b,e:=d.in.next();d.syncStats();return b,e
}
func(d *sqlDeferredJoinProbe)close(){
 if d.in!=nil{d.in.close();d.syncStats();d.in=nil}
 if d.charge!=0{d.x.m.charge(-d.charge);d.charge=0};d.keys=nil
}
// Tap observes the same native batches that are consumed by hash construction;
// multiplicities, row order, nulls and the actual join table are untouched.
type sqlHeldKeyTap struct{
 bagOp
 probe *sqlDeferredJoinProbe
 key,n int
 keys [64]int64
 charge int64
 many,finished bool
}
func(t *sqlHeldKeyTap)leave(){if t.charge!=0{t.probe.x.m.charge(-t.charge);t.charge=0}}
func(t *sqlHeldKeyTap)next()(*bagBatch,error){
 b,e:=t.bagOp.next();if e!=nil{t.leave();return b,e}
 if b==nil{
  if !t.finished&&!t.many{t.probe.accept(t.keys[:t.n])};t.finished=true;t.leave();return nil,nil
 }
 if !t.many{c:=&b.cols[t.key];for i:=range b.rows(){r:=b.at(i);if c.state[r]!=TypedPresent{continue};v:=int64(c.n[r].lo);if slices.Contains(t.keys[:t.n],v){continue};if t.n==len(t.keys){t.many=true;break};t.keys[t.n]=v;t.n++}}
 return b,nil
}
func(t *sqlHeldKeyTap)close(){t.leave();t.bagOp.close()}
'''
p.write_text(s)
