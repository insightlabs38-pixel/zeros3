from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func agReadSeal(')
b=s.index('\n}\n',a)+3
v=s[a:b]
x='''	p = p[k:]
	prev := int64(agHeaderLen)'''
y='''	p = p[k:]
	if ma2759Presize && cnt != 0 {
		// This remains a bounded capacity hint; field decoding and
		// the existing fallbacks decide whether the index is usable.
		ents = make([]agEnt, 0, min(int(cnt), 8192))
	}
	prev := int64(agHeaderLen)'''
assert v.count(x)==1
v=v.replace(x,y)
i=s.rindex('// agReadSeal returns',0,a)
Path(sys.argv[2]).write_text(s[:i]+'''var ma2759Presize = os.Getenv("MA2759_MODE")=="presize"

'''+s[i:a]+v+s[b:])
