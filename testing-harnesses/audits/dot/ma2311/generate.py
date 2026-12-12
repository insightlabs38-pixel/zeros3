from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func verifyPackFileSeed(');b=s.index('\n// verifyPackExact',a);q=s[a:b]
before='\tpayload := make([]byte, maxPackedChunkBytes)'
assert q.count(before)==1
q=q.replace(before,'''payloadRoom, decodedRoom:=maxPackedChunkBytes,maxPackedChunkBytes
 mode:=ma2311RoomMode.Load()
 if mode==1{
  payloadRoom,decodedRoom=0,0
  // statPackFile has already parsed and validated every declared length.
  for _,e:=range entries{
   payloadRoom=max(payloadRoom,int(e.stored))
   if e.codec!=packCodecRaw{decodedRoom=max(decodedRoom,int(e.logical))}
  }
 }
 if mode==2{payloadRoom,decodedRoom=0,0}
 payload:=make([]byte,payloadRoom)''').replace('buf := payload[:e.stored]', '''if mode==2&&int(e.stored)>len(payload){
   payload=make([]byte,1<<bits.Len(uint(e.stored-1)))
  }
  buf := payload[:e.stored]''').replace('if e.codec != packCodecRaw && decoded == nil {','if e.codec != packCodecRaw && (decoded == nil || mode==2&&int(e.logical)>len(decoded)) {').replace('decoded = make([]byte, maxPackedChunkBytes)','''if mode==2{decodedRoom=1<<bits.Len(uint(e.logical-1))}
   decoded = make([]byte, decodedRoom)''')
p.write_text(s[:a]+'var ma2311RoomMode atomic.Int32\n'+q+s[b:])
