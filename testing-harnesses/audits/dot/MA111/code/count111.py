from pathlib import Path
import sys
base,dst=sys.argv[1:]
s=Path(base).read_text()
a=s.index('func repCLcompactBodySlotCount('); z=s.index('\n// Port source:',a)
p=s[a:z]
lo=p.index('\tseen :='); hi=p.index('\n\t\tn := len(bi.Body.Toks)',lo)
p=p[:lo]+''' // Only allocate an identity set after a backward offset. Equal offsets
 // inside the monotonic prefix are adjacent and use the same first-owner rule.
 var seen map[int64]bool
 var last int64
 first:=true
 unique:=0
 count:=0
 for i,bi:=range bodies {
  if bi.Opaque{continue}
  off:=bi.Body.Off
  if seen==nil {
   if first||off>last{first=false;last=off;unique++
   }else if off==last{continue
   }else{
     seen=make(map[int64]bool,unique+1)
     for _,prior:=range bodies[:i]{if !prior.Opaque{seen[prior.Body.Off]=true}}
     if seen[off]{continue}
     seen[off]=true
   }
  }else{
   if seen[off]{continue}
   seen[off]=true
  }''' +p[hi:]
Path(dst).write_text(s[:a]+p+s[z:])
