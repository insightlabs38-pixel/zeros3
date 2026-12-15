from pathlib import Path
import sys
a,b,c=map(Path,sys.argv[1:])
s=a.read_text()
i=s.index('func selectMaintRewriteBytes(')
j=s.index('// maintRelayout',i)
q=s[i:j]
x='\tselected := packs[:0]\n\tfor _, p := range packs {'
assert q.count(x)==1
q=q.replace(x,'''    if ma3942Mode != 0 {
      if mask,win:=ma3942Mask(packs,budget-rep.RewriteSourceBytes);win {
         kept:=packs[:0]
         partial:=0
         for _,p:=range packs {
           if p.fullyDead() {
             rep.DeadSourceBytes+=p.Size
           }else {
             use:=mask&(uint16(1)<<partial)!=0
             partial++
             if !use {
                rep.PacksDeferred++
                rep.DeferredSourceBytes+=p.Size
                continue
             }
             rep.RewriteSourceBytes+=p.Size
           }
           kept=append(kept,p)
         }
         return kept
      }
    }
'''+x)
b.write_text(s[:i]+c.read_text()+q+s[j:])
