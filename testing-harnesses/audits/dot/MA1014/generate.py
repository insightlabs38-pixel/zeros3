from pathlib import Path
p=Path(__file__).resolve().parent
q=p.parent/'ma1009/src'
s=(q/'ma1009_test.go').read_text()
needle='func ma1009Index(base, target []byte, cfg gf2MatchConfig, mode int64) gf2Index {'
assert s.count(needle)==1
s=s.replace(needle,needle+'''
 if mode==18{
  if min(len(base),len(target))<128<<10{mode=16}else{mode=2}
 }
''')
(p/'src'/'ma1009_test.go').write_text(s)
(p/'src'/'zeros3.go').write_text((q/'zeros3.go').read_text())
