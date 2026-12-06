from pathlib import Path
import sys
src,dst=sys.argv[1:]
s=Path(src).read_text()
a=s.index('func (s *repIXRefSpool) Append(');z=s.index('\n// Port source',a)
f=s[a:z];old='\n\ts.count++\n\treturn nil';assert f.count(old)==1
f=f.replace(old,'\n\ts.count++\n\tif lr62Observe!=nil {lr62Observe(pos,stream,class,b)}\n\treturn nil')
Path(dst).write_text(s[:a]+f+s[z:]+'\nvar lr62Observe func(int64,uint8,uint8,[]byte) // capture only, never integrated\n')
