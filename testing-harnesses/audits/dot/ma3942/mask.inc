func ma3942Mask(packs []packUsage,budget int64) (uint16,bool) {
 if budget<=0{return 0,false}
 var eligible [12]int
 var n int
 var stock uint16
 var source,stage,benefit int64
 var tierOf tier
 stageOf:=func(p packUsage)int64 {
   return p.LiveBytes+p.overhead+int64(p.LiveRecords)*packRecordBytes+packFixedBytes
 }
 for i,p:=range packs {
   if p.optional{return 0,false}
   if p.fullyDead(){continue}
   if n==0{tierOf=p.tier}else if p.tier!=tierOf{return 0,false}
   if p.Size<=0 || stageOf(p)<=0 {return 0,false}
   if n==len(eligible){return 0,false}
   slot:=n;eligible[n]=i;n++
   if p.Size<=budget-source{
     source+=p.Size;stage+=stageOf(p);benefit+=p.benefit();stock|=uint16(1)<<slot
   }
 }
 best,mask:=benefit,stock
 var find func(j int,selected uint16,s,h,g int64)
 find=func(j int,selected uint16,s,h,g int64){
    if j==n{
       if g>best{best,mask=g,selected}
       return
    }
    find(j+1,selected,s,h,g)
    i:=eligible[j];p:=packs[i];w:=stageOf(p)
    if p.Size<=budget-s && w<=stage-h{ find(j+1,selected|uint16(1)<<j,s+p.Size,h+w,g+p.benefit()) }
 }
 if n>=2 {find(0,0,0,0,0)}
 return mask,best>benefit
}

