from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1471/src/zeros3.go').read_text().replace('ma1471','ma1473')
s=s.replace('if f.err==nil{return f.value,nil}','if f.err==nil&&len(f.value.data)!=0{return f.value,nil}')
s=s.replace('var ma1473Load func()','var ma1473Load func(string)').replace('if ma1473Load!=nil{ma1473Load()}','if ma1473Load!=nil{ma1473Load(path)}')
(p/'src/zeros3.go').write_text(s)
