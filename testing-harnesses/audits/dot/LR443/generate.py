from pathlib import Path
p=Path(__file__).resolve().parent
s=(p/'src/zeros3.go').read_text()
needle='data := coverPackDict(sample(train, smallContextSample), smallContextBytes)'
assert s.count(needle)==1
s=s.replace(needle,'''limit:=int(lr443Cap.Load())<<10
 policy:=lr443Policy.Load()
 if policy!=0&&lr443Live!=nil{
  subset:=make([]compactCandidate,0,len(train))
  for _,c:=range train{
   isMeta:=lr443Live.hasManifest(c.sum)
   if policy==1&&isMeta||policy==2&&!isMeta{subset=append(subset,c)}
  }
  if len(subset)>=16{train=subset}
 }
 lr443TrainerRows.Add(int64(len(train)))
 data:=coverPackDict(sample(train,smallContextSample),limit)''')
(p/'src/zeros3.go').write_text(s)
