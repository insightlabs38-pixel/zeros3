from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
def rep(old,new):
 global s
 assert s.count(old)==1,old
 s=s.replace(old,new)
rep('type repackLimitRank struct{ ordinal int; score int64 }','type repackLimitRank struct{ ordinal int; score int64; dead bool }')
rep('return a.score<b.score||a.score==b.score&&a.ordinal>b.ordinal','if a.dead!=b.dead{return !a.dead};return a.score<b.score||a.score==b.score&&a.ordinal>b.ordinal')
rep('func limitRepackCandidates(us []packUsage,k int)[]packUsage{','func limitRepackCandidates(us []packUsage,k int, deadFirst bool)[]packUsage{')
rep('slices.SortStableFunc(us,func(a,b packUsage)int{return cmp.Compare(b.benefit(),a.benefit())})','''slices.SortStableFunc(us,func(a,b packUsage)int{
  if deadFirst{if n:=cmp.Compare(btoi(b.fullyDead()),btoi(a.fullyDead()));n!=0{return n}}
  return cmp.Compare(b.benefit(),a.benefit())
 })''')
rep('h[i]=repackLimitRank{i,us[i].benefit()}','h[i]=repackLimitRank{i,us[i].benefit(),deadFirst&&us[i].fullyDead()}')
rep('''score:=us[i].benefit()
  if score<=h[0].score{continue}
  h[0]=repackLimitRank{i,score}''','''score,dead:=us[i].benefit(),deadFirst&&us[i].fullyDead()
  worst:=h[0]
  if !dead&&worst.dead||dead==worst.dead&&score<=worst.score{continue}
  h[0]=repackLimitRank{i,score,dead}''')
rep('if v:=cmp.Compare(b.score,a.score);v!=0{return v}','if a.dead!=b.dead{if a.dead{return -1};return 1}; if v:=cmp.Compare(b.score,a.score);v!=0{return v}')
rep('sel=limitRepackCandidates(sel,opt.MaxSourcePacks)','sel=limitRepackCandidates(sel,opt.MaxSourcePacks,false)')
a=s.index('func (s *Store) maintSelectPacks(');b=s.index('// maintFitSpace',a)
x=s[a:b]
a1=x.index('\t\tslices.SortStableFunc(sel')
b1=x.index('\n\t}',a1)
old=x[a1:b1]
x=x[:a1]+'''  if !ma1799Mode{
'''+old+'''
  }else{
   source:=int64(0)
   for _,u:=range sel{source+=u.Size}
   rep.PacksDeferred+=len(sel)-opt.MaxSourcePacks
   sel=limitRepackCandidates(sel,opt.MaxSourcePacks,true)
   for _,u:=range sel{source-=u.Size}
   rep.DeferredSourceBytes+=source
  }'''+x[b1:]
s=s[:a]+x+s[b:]
s+='\nvar ma1799Mode bool\n'
p.write_text(s)
