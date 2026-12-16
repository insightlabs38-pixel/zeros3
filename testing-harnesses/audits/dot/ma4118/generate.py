from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
i=s.index('func (b *repBuilder) modelBase(')
j=s.index('func (b *repBuilder) encodeModel(',i)
p=s[i:j]
old='if e != nil || h >= 3 || h <= bestHops {'
assert p.count(old)==1
p=p.replace(old,'''if ma4118Policy>0 {
        if e!=nil||h>=3||ma4118Policy==2&&h>=2||best!=nil&&h>=bestHops{continue}
    }else if e != nil || h >= 3 || h <= bestHops {''')
b.write_text(s[:i]+p+s[j:])
