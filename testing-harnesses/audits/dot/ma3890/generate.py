from pathlib import Path
import sys
a,b,c=map(Path,sys.argv[1:])
s=a.read_text()
x=s.index('func selectMaintRewriteBytes(');z=s.index('// maintRelayout',x)
q=s[x:z]
a='''	selected := packs[:0]
	for _, p := range packs {'''
assert q.count(a)==1
q=q.replace(a,'''    from,to:=-1,-1
    if ma3890Mode!=0 {from,to=ma3890Exchange(packs,budget-rep.RewriteSourceBytes)}
    if from>=0{
      // Apply exactly the budget-checked membership. Extra capacity after
      // exchanging a victim must not silently admit another staged set.
      used:=rep.RewriteSourceBytes
      var picked [16]bool
      for i,p:=range packs{
        if !p.fullyDead() && p.Size<=budget-used {picked[i]=true;used+=p.Size}
      }
      picked[from],picked[to]=false,true
      selected:=packs[:0]
      for i,p:=range packs {
        if p.fullyDead(){rep.DeadSourceBytes+=p.Size} else if picked[i]{rep.RewriteSourceBytes+=p.Size} else {
          rep.PacksDeferred++;rep.DeferredSourceBytes+=p.Size;continue
        }
        selected=append(selected,p)
      }
      return selected
    }
'''+a)
b.write_text(s[:x]+c.read_text()+q+s[z:])
