from pathlib import Path
p=Path(__file__).resolve().parent
s=(p/'src/zeros3.go').read_text()
needle='data := coverPackDict(sample(train, smallContextSample), smallContextBytes)'
assert s.count(needle)==1
s=s.replace(needle,'''limit:=int(lr440Cap.Load())
 if limit<0{return nil}
 if limit==0{limit=smallContextBytes}
 data:=coverPackDict(sample(train,smallContextSample),limit)''')
(p/'src/zeros3.go').write_text(s)
