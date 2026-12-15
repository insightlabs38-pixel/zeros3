from pathlib import Path
import sys
a,b,c=map(Path,sys.argv[1:])
s=a.read_text()
x=s.index('func selectMaintRewriteBytes(');z=s.index('// maintRelayout',x)
q=s[x:z]
a='''	selected := packs[:0]
	for _, p := range packs {'''
assert q.count(a)==1
q=q.replace(a,'''    if ma3908Mode!=0 {
      if mask,ok:=ma3908Mask(packs,budget-rep.RewriteSourceBytes);ok {
         kept:=packs[:0]
         for i,p:=range packs {
           if p.fullyDead(){rep.DeadSourceBytes+=p.Size} else if mask&(uint16(1)<<i)!=0{rep.RewriteSourceBytes+=p.Size}else{
             rep.PacksDeferred++;rep.DeferredSourceBytes+=p.Size;continue
           }
           kept=append(kept,p)
         }
         return kept
      }
    }
'''+a)
b.write_text(s[:x]+c.read_text()+q+s[z:])
