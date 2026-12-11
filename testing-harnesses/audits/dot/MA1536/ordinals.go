package planner

import ("cmp";"slices")

func compareMA1536(a,b *offloadMember) int {
 if v:=cmp.Compare(a.cohort,b.cohort);v!=0{return v}
 if v:=a.mod.Compare(b.mod);v!=0{return v}
 return cmp.Compare(a.info.id,b.info.id)
}

func planOrdinal(cands []offloadMember,opt RemoteOffloadOptions)[][]offloadMember{
 if len(cands)<128{return planSlab(cands,opt)}
 order:=make([]int,len(cands))
 for i:=range order{order[i]=i}
 slices.SortFunc(order,func(a,b int)int{return compareMA1536(&cands[a],&cands[b])})
 for i:=1;i<len(order);i++{
  if compareMA1536(&cands[order[i-1]],&cands[order[i]])==0{
   // Never depend on sort implementation tie order across different row types.
   return planSlab(cands,opt)
  }
 }
 for i:=range order{
  if order[i]==i{continue}
  next:=i
  saved:=cands[i]
  for {
   j:=order[next]
   order[next]=next
   if j==i{cands[next]=saved;break}
   cands[next]=cands[j];next=j
  }
 }
 return planSlabSorted(cands,opt)
}
