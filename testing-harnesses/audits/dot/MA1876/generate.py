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
v=v.replace(old,"if deep && n > 1 && !ma1876Order(s.packSnap(),tbl,order) {")
needle="var mu sync.Mutex"
assert v.count(needle)==1
v=v.replace("if deep && n > 1 && !ma1876Order", "orderStart:=time.Now()\n if deep && n > 1 && !ma1876Order")
v=v.replace(needle,"if deep{ma1876OrderNanos.Add(time.Since(orderStart).Nanoseconds())}\n "+needle)

helper='''var ma1876Mode int
func ma1876Order(st *packState, tbl *digestTable, order []uint32)bool{
 if ma1876Mode==0{return false}
 keys:=make([]uint64,len(order))
 for i:=range keys{
  if loc,ok:=st.lookup(tbl.keys[i]);ok{
   if loc.off>uint64(^uint32(0)){return false}
   keys[i]=uint64(uint32(loc.pack)+1)<<32|loc.off
  }
 }
 var spread uint64
 desc,switches:=0,0
 for i,k:=range keys[1:]{
  spread|=k^keys[0]
  if k<keys[i]{desc++}
  if k>>32!=keys[i]>>32{switches++}
 }
 ma1876Descending.Add(int64(desc))
 ma1876Switches.Add(int64(switches))
 if spread==0||ma1876Mode==3&&desc==0{return true}
 if ma1876Mode==1||ma1876Mode==3&&(len(keys)<32768||desc*8<len(keys)&&switches*8<len(keys)){
  slices.SortFunc(order,func(a,b uint32)int{return cmp.Or(cmp.Compare(keys[a],keys[b]),cmp.Compare(a,b))})
  return true
 }
 ma1876Radix.Add(1)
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
