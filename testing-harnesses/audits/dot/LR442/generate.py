from pathlib import Path
p=Path(__file__).resolve().parent
s=(p/'src/zeros3.go').read_text()
needle='data := coverPackDict(sample(train, smallContextSample), smallContextBytes)'
assert s.count(needle)==1
s=s.replace(needle,'''mode:=lr442Cap.Load()
 limit:=smallContextBytes
 switch mode{
 case -1:return nil
 case -2:if len(small)<=512{limit=4<<10}
 case 4:limit=4<<10
 case 16:
 default:panic("unexpected test cap")
 }
 if limit==4<<10{lr442Small.Add(1)}else{lr442Stock.Add(1)}
 data:=coverPackDict(sample(train,smallContextSample),limit)''')
(p/'src/zeros3.go').write_text(s)
