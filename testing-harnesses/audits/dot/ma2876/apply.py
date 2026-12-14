from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func (rs *locRunSet) runAt(')
b=s.index('// identity checks',a)
x=s[a:b]
k='\tr, err := openLocRun(rs.dir, name, &rs.stats)'
assert x.count(k)==1
x=x.replace(k,'''	var r *locRun
	var err error
	arm:=int(ma2876Decoder.Load())
	if arm==0{
		r,err=openLocRun(rs.dir,name,&rs.stats)
	}else{
		r,err=ma2874OpenLocRun(rs.dir,name,&rs.stats,arm)
	}
''',1)
Path(sys.argv[2]).write_text(s[:a]+'var ma2876Decoder atomic.Uint32\n\n'+x+s[b:])
