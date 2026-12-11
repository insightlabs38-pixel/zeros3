from pathlib import Path
p=Path(__file__).resolve().parent
legacy=(p.parent/'ma1184/src/zeros3.go').read_text()
a=legacy.index('func (s *Store) remoteOffload(');b=legacy.index('\n}',a)+2
ref=legacy[a:b]
s=(p.parent/'ma1185/src/zeros3.go').read_text()
a=s.index('func (s *Store) remoteOffload(');b=s.index('\n}',a)+2;f=s[a:b]
begin=f.index('var rr reachabilityResult')
elsepart=f.index('}else{\n rr,err=s.reachabilityScanOpts',begin)
after=f.index('\n\tif err != nil {\n\t\treturn rep, err\n\t}\n\tif !rr.OK()',elsepart)
new=f[elsepart+len('}else{\n '):after]
assert new.endswith('\n }')
new=new[:-len('\n }')].replace('rr,err=s.reachabilityScanOpts','rr,err:=s.reachabilityScanOpts',1)
s=s[:a]+f[:begin]+new+f[after:]+s[b:]
s=s.replace('type ma1185RootView','''// rootDigestView is synchronous. m and refs are borrowed only for the callback.
type rootDigestView''').replace('ma1185RootView','rootDigestView').replace('ma1185Obs','digestObs')
assert 'ma1185On' not in s
(p/'src/zeros3.go').write_text(s)
test=p/'src/ma1191_test.go'
test.write_text(test.read_text()+'\n'+ref.replace('func (s *Store) remoteOffload(','func (s *Store) ma1191HexOffload(',1)+'\n')
