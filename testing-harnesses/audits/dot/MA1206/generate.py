from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1196/src/zeros3.go').read_text().replace('ma1196','ma1206')
def one(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b,1)
one('case 3,4:', 'case 3,4,7:')
one('if mode==3||mode==4{fmt.Printf','if mode==3||mode==4||mode==7{fmt.Printf')
one('if c.used+c.slot() <= c.limit {\n\t\treturn\n\t}', '''reserve:=c.slot()
 if mode:=ma1206Mode.Load();where=="after-write"&&(mode==6||mode==7){reserve=0}
 if c.used+reserve<=c.limit{return}''')
(p/'src/zeros3.go').write_text(s)
