from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func dwDcoreBuildIndexInto(');b=s.index('func (x *dwDcoreIndex) sampled',a)
v=s[a:b]
old='\treturn x, nil';assert v.count(old)==1
v=v.replace(old,'''	if trace:=ma2014BuildTrace.Load();trace!=nil{
	 (*trace)(x)
	}
'''+old,1)
p.write_text(s[:a]+'var ma2014BuildTrace atomic.Pointer[func(*dwDcoreIndex)]\n\n'+v+s[b:])
