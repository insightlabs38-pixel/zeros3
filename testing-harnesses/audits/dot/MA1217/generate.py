from pathlib import Path
p=Path(__file__).resolve().parent/'src/zeros3.go'
s=p.read_text()
a=s.index('func buildRemoteReadIndex(')
b=s.index('\n// parseRemoteReadIndex',a)
f=s[a:b]
def one(a,b):
 global f
 assert f.count(a)==1,a
 f=f.replace(a,b,1)
one('cited := map[[32]byte]bool{}\n\tfor _, e := range entries {','''cited := map[[32]byte]bool{}
 mode:=ma1217Mode.Load()
 var maxRaw uint32
 var rawRows,rawPayload int64
 rawOnly:=true
 for _, e := range entries {
  if mode!=0&&e.codec==packCodecRaw&&e.logical>bs{
   maxRaw=max(maxRaw,e.logical)
   if mode&2!=0{
    _,n:=rawGrid(int64(e.off),int64(e.logical),align,rawLog)
    rawRows++
    rawPayload+=n*sha256.Size
   }
  }
  if isBlockedCodec(e.codec){rawOnly=false}''')
one('var data, buf []byte\n\tcount := 0','''var data,buf,planned []byte
 if mode&1!=0&&maxRaw>0&&maxRaw<=maxPackedChunkBytes{buf=make([]byte,0,int(maxRaw))}
 headEnd:=int64(remoteReadIndexHeader)+rawRows*remoteReadIndexEntry
 if mode&2!=0&&rawOnly&&rawRows>0&&headEnd+rawPayload<=1<<20{
  planned=make([]byte,headEnd+rawPayload)
  copy(planned,head)
  head=planned[:len(head):headEnd]
  data=planned[headEnd:headEnd]
 }
 count:=0''')
one('binary.LittleEndian.PutUint32(head[8:12], uint32(count))\n\treturn append(head, data...), nil','''binary.LittleEndian.PutUint32(head[8:12],uint32(count))
 if planned!=nil&&int64(len(head))==headEnd&&len(head)+len(data)==len(planned){return planned,nil}
 return append(head,data...),nil''')
p.write_text(s[:a]+f+s[b:])
