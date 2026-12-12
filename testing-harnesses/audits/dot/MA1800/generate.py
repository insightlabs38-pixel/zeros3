from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
o='''if opt.MaxRewriteBytes > 0 {
		return s.maintFitSpace(selectMaintRewriteBytes(sel, opt.MaxRewriteBytes, rep), rep)
	}'''
new='''if opt.MaxRewriteBytes > 0 {
        if ma1800StagePlan && opt.MaxStageBytes>0 && !opt.Compress && !opt.Placement && opt.Layout!=layoutRecon{
         return s.maintFitSpace(ma1800RawStageFit(sel,opt.MaxRewriteBytes,opt.MaxStageBytes,rep),rep)
        }
		return s.maintFitSpace(selectMaintRewriteBytes(sel, opt.MaxRewriteBytes, rep), rep)
	}'''
assert s.count(o)==1
s=s.replace(o,new)
a=s.index('// maintRelayout adds')
s=s[:a]+'''var ma1800StagePlan bool

// Test-only, raw local maintenance. Preserve source ranking and selection
// rules, while skipping a candidate whose estimated staged raw replacement
// does not fit. The existing hard stage guard is still authoritative.
func ma1800RawStageFit(packs []packUsage, source, stage int64, rep *MaintReport)[]packUsage{
 slices.SortStableFunc(packs,func(a,b packUsage)int{
  if n:=cmp.Compare(btoi(b.fullyDead()),btoi(a.fullyDead()));n!=0{return n}
  ax:=float64(a.benefit())/float64(max(1,a.Size))
  bx:=float64(b.benefit())/float64(max(1,b.Size))
  if n:=cmp.Compare(bx,ax);n!=0{return n}
  return cmp.Compare(b.benefit(),a.benefit())
 })
 selected:=packs[:0]
 for _,p:=range packs{
  if p.fullyDead(){rep.DeadSourceBytes+=p.Size}else{
   cost:=p.LiveLogicalBytes+int64(p.LiveRecords)*packRecordBytes+packFixedBytes
   if p.Size>source-rep.RewriteSourceBytes||cost>stage{
    rep.PacksDeferred++
    rep.DeferredSourceBytes+=p.Size
    continue
   }
   rep.RewriteSourceBytes+=p.Size
   stage-=cost
  }
  selected=append(selected,p)
 }
 return selected
}

'''+s[a:]
p.write_text(s)
