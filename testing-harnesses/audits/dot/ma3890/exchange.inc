func ma3890Exchange(packs []packUsage,budget int64) (out,in int) {
 out,in=-1,-1
 if len(packs)>16 || budget<=0{return}
 var selected [16]bool
 var used int64
 for i,p:=range packs{
  if p.optional {return -1,-1}
  if !p.fullyDead() && p.Size<=budget-used{
    selected[i]=true
    used+=p.Size
  }
 }
 best:=int64(0)
 cost:=func(p packUsage)int64 {
   return p.LiveBytes+p.overhead+int64(p.LiveRecords)*packRecordBytes+packFixedBytes
 }
 for i,x:=range packs{
  if !selected[i]{continue}
  for j,y:=range packs{
   if selected[j]||y.fullyDead()||x.tier!=y.tier||y.Size>budget-(used-x.Size)||cost(y)>cost(x){continue}
   if gain:=y.benefit()-x.benefit();gain>best{best,out,in=gain,i,j}
  }
 }
 return
}

