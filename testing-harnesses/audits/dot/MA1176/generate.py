from pathlib import Path
p=Path(__file__).resolve().parent
s=(p/'src/zeros3.go').read_text()
a=s.index("func (s *Store) planTierMove(")
b=s.index("\n}",a)+2
f=s[a:b]
tag='\tfind := func(t tier, id string) *packInfo {'
assert f.count(tag)==1
f=f.replace(tag,''' mode:=ma1176Mode.Load()
 var positions map[string]int
 var found [][2]*packInfo
 if mode!=0&&len(ids)>=64&&len(st.packs)>=128{
  found=make([][2]*packInfo,len(ids))
  if mode==1{
   positions=make(map[string]int,len(ids))
   for i,id:=range ids{positions[id]=i}
  }
  for i:=range st.packs{
   p:=&st.packs[i];side:=0
   if p.tier!=opt.From{
    if p.tier!=opt.To{continue}
    side=1
   }
   var k int;var ok bool
   if positions!=nil{k,ok=positions[p.id]}else{k,ok=slices.BinarySearch(ids,p.id)}
   if ok&&found[k][side]==nil{found[k][side]=p}
  }
 }
 find := func(t tier,id string)*packInfo{
  if found!=nil{
   i:=0;var ok bool
   if positions!=nil{i,ok=positions[id]}else{i,ok=slices.BinarySearch(ids,id)}
   if !ok{return nil}
   if t==opt.From{return found[i][0]}
   return found[i][1]
  }''')
s=s[:a]+f+s[b:]
(p/'src/zeros3.go').write_text(s)
