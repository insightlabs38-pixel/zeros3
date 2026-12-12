from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func verifyPackFileSeed(');b=s.index('\n// verifyPackExact',a);q=s[a:b]
old='''payload := make([]byte, maxPackedChunkBytes)
	var decoded []byte'''
assert q.count(old)==1
q=q.replace(old,'''// statPackFile has checked each index length against maxPackedChunkBytes.
 // Grow only on demand; the power-of-two cap is at most that same bound.
 var payload,decoded []byte''')
old='buf := payload[:e.stored]'
assert q.count(old)==1
q=q.replace(old,'''if int(e.stored)>len(payload){
   payload=make([]byte,1<<bits.Len(uint(e.stored-1)))
  }
  buf:=payload[:e.stored]''')
old='''if e.codec != packCodecRaw && decoded == nil {
			decoded = make([]byte, maxPackedChunkBytes)
		}'''
assert q.count(old)==1
q=q.replace(old,'''if e.codec!=packCodecRaw && int(e.logical)>len(decoded){
   decoded=make([]byte,1<<bits.Len(uint(e.logical-1)))
  }''')
p.write_text(s[:a]+q+s[b:])
