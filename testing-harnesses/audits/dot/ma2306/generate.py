from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func verifyPackFileSeed(');b=s.index('\n// verifyPackExact',a);q=s[a:b]
before='\tpayload := make([]byte, maxPackedChunkBytes)'
assert q.count(before)==1
q=q.replace(before,'''payloadRoom, decodedRoom:=maxPackedChunkBytes,maxPackedChunkBytes
 if ma2306ExactRoom.Load(){
  payloadRoom,decodedRoom=0,0
  // statPackFile has already parsed and validated every declared length.
  for _,e:=range entries{
   payloadRoom=max(payloadRoom,int(e.stored))
   if e.codec!=packCodecRaw{decodedRoom=max(decodedRoom,int(e.logical))}
  }
 }
 payload:=make([]byte,payloadRoom)''').replace('decoded = make([]byte, maxPackedChunkBytes)','decoded = make([]byte, decodedRoom)')
p.write_text(s[:a]+'var ma2306ExactRoom atomic.Bool\n'+q+s[b:])
