import pathlib,sys
p=pathlib.Path(sys.argv[1]);s=p.read_text()
a='''type sqlFactorDegrees struct {
	typ   TypedType
	ints  map[int64]*uint64
	texts map[string]*uint64
}'''
assert s.count(a)==1
b='''type sqlFactorIntSlot struct { key int64; n uint64 }
type sqlFactorIntTable struct {
 slots []sqlFactorIntSlot
 seed maphash.Seed
 size int
 hint float64
}

func (t *sqlFactorIntTable) find(k int64) (int,bool) {
 if len(t.slots)==0{return 0,false}
 mask:=len(t.slots)-1
 i:=int(maphash.Comparable(t.seed,k)&uint64(mask))
 for probe:=0;probe<128&&probe<len(t.slots);probe++{
  p:=t.slots[i]
  if p.n==0||p.key==k{return i,true}
  i=(i+1)&mask
 }
 return 0,false
}
func (t *sqlFactorIntTable) get(k int64)*uint64{
 i,ok:=t.find(k);if !ok||t.slots[i].n==0{return nil}
 return &t.slots[i].n
}
func (t *sqlFactorIntTable) add(k int64,x *sqlExec,held *int64) error {
 if len(t.slots)==0 {
  // Bound the estimated initial reserve. Estimates affect cost only.
  available:=x.m.limit/4-*held-64
  maxSlots:=min(int64(128<<10)/16,available/16)
  if maxSlots<8{return errSQLFactorDeclined}
  target:=max(float64(8),math.Ceil(t.hint*4/3))
  n:=int64(8)
  for float64(n)<target&&n<=maxSlots/2{n*=2}
  for ;n>=8;n/=2{
   cost:=64+n*16
   if *held<=x.m.limit/4-cost&&x.m.take(cost){
    *held+=cost;t.seed=maphash.MakeSeed();t.slots=make([]sqlFactorIntSlot,int(n));break
   }
  }
  if len(t.slots)==0{return errSQLFactorDeclined}
 }
 i,ok:=t.find(k);if !ok{return errSQLFactorDeclined}
 if t.slots[i].n!=0{
  if t.slots[i].n==math.MaxUint64{return errSQLFactorDeclined}
  t.slots[i].n++;return nil
 }
 if t.size+1>len(t.slots)*3/4{
  old:=t.slots
  if len(old)>int(^uint(0)>>1)/2||int64(len(old))>math.MaxInt64/32{return errSQLFactorDeclined}
  cost:=int64(len(old))*32
  if *held>x.m.limit/4-cost||!x.m.take(cost){return errSQLFactorDeclined}
  *held+=cost
  next:=sqlFactorIntTable{slots:make([]sqlFactorIntSlot,2*len(old)),seed:maphash.MakeSeed(),hint:t.hint}
  fail:=func()error{*held-=cost;x.m.charge(-cost);return errSQLFactorDeclined}
  for _,s:=range old{
   if s.n==0{continue}
   j,ok:=next.find(s.key);if !ok||next.slots[j].n!=0{return fail()}
   next.slots[j]=s;next.size++
  }
  j,ok:=next.find(k);if !ok||next.slots[j].n!=0{return fail()}
  next.slots[j]=sqlFactorIntSlot{k,1};next.size++
  *t=next
  oldCost:=int64(len(old))*16
  *held-=oldCost;x.m.charge(-oldCost)
  return nil
 }
 t.slots[i]=sqlFactorIntSlot{k,1};t.size++;return nil
}

type sqlFactorDegrees struct {
 typ TypedType
 ints sqlFactorIntTable
 texts map[string]*uint64
}'''
s=s.replace(a,b,1)
a='return d.ints[v.Int()]';assert s.count(a)==1;s=s.replace(a,'return d.ints.get(v.Int())')
a='''	if d.typ.Kind == TypedText && v.Size > int64(len(v.B)) {
		return errSQLFactorDeclined
	}
	if n := d.get(v); n != nil {'''
assert s.count(a)==1
s=s.replace(a,''' if d.typ.Kind==TypedInt64{return d.ints.add(v.Int(),x,held)}
	if d.typ.Kind == TypedText && v.Size > int64(len(v.B)) {
		return errSQLFactorDeclined
	}
	if n := d.get(v); n != nil {''',1)
a='''	if d.typ.Kind == TypedInt64 {
		d.ints[v.Int()] = n
	} else {
		d.texts[string(v.B)] = n
	}'''
assert s.count(a)==1;s=s.replace(a,'d.texts[string(v.B)]=n',1)
a='func (d *sqlFactorDegrees) len() int { return len(d.ints) + len(d.texts) }';assert s.count(a)==1;s=s.replace(a,'func (d *sqlFactorDegrees) len() int { return d.ints.size + len(d.texts) }',1)
a='ds[i].ints = map[int64]*uint64{}';assert s.count(a)==1;s=s.replace(a,'ds[i].ints.hint = d.r.est',1)
p.write_text(s)
