from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('// consolidateSmallPacks adds')
s=s[:a]+'''type ma1795Rank struct{ ordinal int; score int64 }
type ma1795WorstHeap []ma1795Rank

func (h ma1795WorstHeap)Len()int{return len(h)}
func (h ma1795WorstHeap)Less(i,j int)bool{
 a,b:=h[i],h[j]
 return a.score<b.score||a.score==b.score&&a.ordinal>b.ordinal
}
func (h ma1795WorstHeap)Swap(i,j int){h[i],h[j]=h[j],h[i]}
func (h *ma1795WorstHeap)Push(x any){*h=append(*h,x.(ma1795Rank))}
func (h *ma1795WorstHeap)Pop()any{x:=(*h)[len(*h)-1];*h=(*h)[:len(*h)-1];return x}

// Bounded replacement for stable sorting when only a small prefix is used.
// Preserve encounter order for all equal scores, including ties at the cutoff.
func ma1795Top(us []packUsage,k int)[]packUsage{
 if len(us)<128||k>len(us)/8{
  slices.SortStableFunc(us,func(a,b packUsage)int{return cmp.Compare(b.benefit(),a.benefit())})
  return us[:k]
 }
 h:=make(ma1795WorstHeap,k)
 for i:=range h{h[i]=ma1795Rank{i,us[i].benefit()}}
 heap.Init(&h)
 for i:=k;i<len(us);i++{
  score:=us[i].benefit()
  if score<=h[0].score{continue}
  h[0]=ma1795Rank{i,score}
  heap.Fix(&h,0)
 }
 slices.SortFunc(h,func(a,b ma1795Rank)int{
  if v:=cmp.Compare(b.score,a.score);v!=0{return v}
  return cmp.Compare(a.ordinal,b.ordinal)
 })
 out:=make([]packUsage,k)
 for i,v:=range h{out[i]=us[v.ordinal]}
 return out
}

'''+s[a:]
a=s.index('func (s *Store) repack(rr')
o='''slices.SortStableFunc(sel, func(a, b packUsage) int {
			return cmp.Compare(b.benefit(), a.benefit())
		})
		res.PacksDeferred = len(sel) - opt.MaxSourcePacks
		sel = sel[:opt.MaxSourcePacks]'''
assert s[a:].count(o)==1
s=s[:a]+s[a:].replace(o,'''	res.PacksDeferred = len(sel) - opt.MaxSourcePacks
        if ma1795Use {sel=ma1795Top(sel,opt.MaxSourcePacks)} else{
          slices.SortStableFunc(sel,func(a,b packUsage)int{return cmp.Compare(b.benefit(),a.benefit())})
          sel=sel[:opt.MaxSourcePacks]
        }''',1)
s+='\nvar ma1795Use bool\n'
p.write_text(s)
