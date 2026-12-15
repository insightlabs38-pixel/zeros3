from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
i=s.index('func (b *repBuilder) modelBase(')
j=s.index('func (b *repBuilder) encodeModel(',i)
p=s[i:j]
old='''if e != nil || h >= 3 || h <= bestHops {
			continue
		}'''
assert p.count(old)==1
p=p.replace(old,'''if ma4090OneHop {
        // One residual from a plain/plane base, keeping the
        // existing exhaustive candidate validation and SHA order.
        if e!=nil||h>=2||best!=nil&&h>=bestHops{continue}
    }else if e != nil || h >= 3 || h <= bestHops {
        continue
    }''')
b.write_text(s[:i]+p+s[j:])
