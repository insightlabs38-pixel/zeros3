from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1178/src/zeros3.go').read_text()
a=''' var copyBuffer []byte
 var borrowed *[]byte
 if ma1178Enabled.Load(){borrowed=&copyBuffer}
 for _,it:=range items{'''
assert s.count(a)==1
s=s.replace(a,''' // The serial batch owns this buffer. Adoption and no-op retries never
 // allocate it, because only an actual copy obtains the scratch.
 var copyBuffer []byte
 for _,it:=range items{''',1).replace('s.movePackWithCopy(it.ID,opt.From,opt.To,borrowed)','s.movePackWithCopy(it.ID,opt.From,opt.To,&copyBuffer)',1)
a='''	var buf []byte
 if borrowed==nil{buf=make([]byte,1<<20)}else{
  if *borrowed==nil{*borrowed=make([]byte,1<<20)}
  buf=*borrowed
 }'''
assert s.count(a)==1
s=s.replace(a,''' const copyLen=1<<20
 var buf []byte
 if borrowed==nil{buf=make([]byte,copyLen)}else{
  if cap(*borrowed)<copyLen{*borrowed=make([]byte,copyLen)}else{*borrowed=(*borrowed)[:copyLen]}
  buf=*borrowed
 }''',1)
assert 'ma1178Enabled' not in s
(p/'src/zeros3.go').write_text(s)
