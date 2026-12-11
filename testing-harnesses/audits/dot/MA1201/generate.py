from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1198/src/zeros3.go').read_text().replace('ma1198','ma1201')
def one(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b,1)
one('if mode==4||mode==5{spare=', 'if mode==4||mode==5||mode==6{spare=')
one('slots:=spare/r.disk.slot()', 'slots:=spare/r.disk.slot();if mode==6{slots/=2}')
one('case 3,4,5:', 'case 3,4,5,6:')
one('prefetched&&admit!=nil&&ma1201Mode.Load()==5', 'prefetched&&admit!=nil&&ma1201Mode.Load()>=5')
(p/'src/zeros3.go').write_text(s)
