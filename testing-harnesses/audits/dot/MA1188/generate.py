from pathlib import Path
p=Path(__file__).resolve().parent
s=(p/'src/zeros3.go').read_text()
a=s.index('func verifyPackFileSeed(');b=s.index('\n}',a)+2
f=s[a:b]
x='payload := make([]byte, maxPackedChunkBytes)\n\tvar decoded []byte'
assert f.count(x)==1
f=f.replace(x,'''mode:=ma1188Mode.Load()
 var payload,decoded []byte
 if mode==1{
  var storedMax,decodedMax uint32
  for _,ent:=range entries{
   storedMax=max(storedMax,ent.stored)
   if ent.codec!=packCodecRaw{decodedMax=max(decodedMax,ent.logical)}
  }
  payload=make([]byte,storedMax)
  if decodedMax>0{decoded=make([]byte,decodedMax)}
 }else if mode==0{
  payload=make([]byte,maxPackedChunkBytes)
 }''',1)
x='buf := payload[:e.stored]'
assert f.count(x)==1
f=f.replace(x,'''if mode==2&&cap(payload)<int(e.stored){
  payload=make([]byte,min(maxPackedChunkBytes,max(int(e.stored),max(4096,2*cap(payload)))))
 }
 buf:=payload[:e.stored]''',1)
x='''if e.codec != packCodecRaw && decoded == nil {
			decoded = make([]byte, maxPackedChunkBytes)
		}'''
assert f.count(x)==1
f=f.replace(x,'''if e.codec!=packCodecRaw{
  if mode==0&&decoded==nil{
   decoded=make([]byte,maxPackedChunkBytes)
  }else if mode==2&&cap(decoded)<int(e.logical){
   decoded=make([]byte,min(maxPackedChunkBytes,max(int(e.logical),max(4096,2*cap(decoded)))))
  }
 }''',1)
s=s[:a]+f+s[b:]
(p/'src/zeros3.go').write_text(s)
