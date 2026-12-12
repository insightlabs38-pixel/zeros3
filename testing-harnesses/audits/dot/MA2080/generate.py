from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func xdDecodeFrameCharged(');b=s.index('// xdLZRCDecode',a)
r=s[a:b]
q='if charge!=nil{'
assert r.count(q)==1
r=r.replace(q,'if charge!=nil&&ma2080Mode.Load(){',1)
s=s[:a]+'var ma2080Mode atomic.Bool\nvar ma2080Admissions atomic.Int64\n'+r+s[b:]
a=s.index('func (d *authDeltaBody) retainFrame(');b=s.index('// prefetchFrames',a)
r=s[a:b];q='n := charge';assert r.count(q)==1
r=r.replace(q,q+'''
 if !ma2080Mode.Load(){n=xdFrameBytes(d.hdr.frames[i],ops)}
 ma2080Admissions.Add(1)
''').replace('xdLocalFrame{ops,charge}','xdLocalFrame{ops,n}')
p.write_text(s[:a]+r+s[b:])
