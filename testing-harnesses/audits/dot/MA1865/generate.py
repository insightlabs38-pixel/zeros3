"""Test compact visit keys, falling back to original order for wide offsets."""
from pathlib import Path
import sys
p=Path(sys.argv[1])
s=p.read_text()
a=s.index("func (s *Store) checkChunksProven(")
z=s.index("\nfunc ",a+1)
v=s[a:z]
old="if deep && n > 1 {"
assert v.count(old)==1
v=v.replace(old,"if deep && n > 1 && !ma1865Order(s.packSnap(),tbl,order) {")
needle="var mu sync.Mutex"
assert v.count(needle)==1
v=v.replace("if deep && n > 1 && !ma1865Order", "orderStart:=time.Now()\n if deep && n > 1 && !ma1865Order")
v=v.replace(needle,"if deep{ma1865OrderNanos.Add(time.Since(orderStart).Nanoseconds())}\n "+needle)

helper='''var ma1865Mode int
func ma1865Order(st *packState, tbl *digestTable, order []uint32)bool{
 if ma1865Mode==0{return false}
 keys:=make([]uint64,len(order))
 for i:=range keys{
  if loc,ok:=st.lookup(tbl.keys[i]);ok{
   if loc.off>uint64(^uint32(0)){return false}
   keys[i]=uint64(uint32(loc.pack)+1)<<32|loc.off
  }
 }
 if ma1865Mode==1{
  slices.SortFunc(order,func(a,b uint32)int{return cmp.Or(cmp.Compare(keys[a],keys[b]),cmp.Compare(a,b))})
  return true
 }
 var spread uint64
 for _,key:=range keys[1:]{spread|=key^keys[0]}
 if spread==0{return true}
 scratch:=make([]uint32,len(order))
 original:=order
 for shift:=uint(0);spread>>shift!=0;shift+=8{
  if byte(spread>>shift)==0{continue}
  var count [256]int
  for _,idx:=range order{count[byte(keys[idx]>>shift)]++}
  var total int
  for i,n:=range count{count[i],total=total,total+n}
  for _,idx:=range order{v:=byte(keys[idx]>>shift);scratch[count[v]]=idx;count[v]++}
  order,scratch=scratch,order
 }
 if &order[0]!=&original[0]{copy(original,order)}
 return true
}

'''
p.write_text(s[:a]+helper+v+s[z:])
