from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
i=s.index("func (b *repBuilder) modelBase(")
j=s.index("func (b *repBuilder) encodeModel(",i)
p=s[i:j]
def put(a,b):
    global p
    assert p.count(a)==1,a
    p=p.replace(a,b)
put("bestHops := -1","bestHops,eligible := -1,0")
put("if e != nil || h >= 3 || h <= bestHops {",
    """if e!=nil||h>=3||ma4148Policy==2&&h>=2||
      ma4148Policy==0&&h<=bestHops||
      (ma4148Policy==1||ma4148Policy==2)&&best!=nil&&h>=bestHops {""")
put("best, bestSHA, bestHops = c, sum, h",
    """eligible++
      if ma4148Policy==3&&best!=nil&&h>=bestHops{continue}
      best, bestSHA, bestHops = c, sum, h""")
put("return best, bestSHA, best != nil",
    """if ma4148Policy==3&&eligible==1&&bestHops>=2{
             ma4148Suppressed.Add(1)
             return nil,zero,false
        }
        return best, bestSHA, best != nil""")
b.write_text(s[:i]+p+s[j:])
