from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1375/src/zeros3.go').read_text()
a='func (srv *Server) handleListObjectsV2('
i=s.index(a)
s=s[:i]+'''var ma1376XMLMode atomic.Int32
var ma1376XMLSlots = make(chan []byte,2)
const ma1376XMLCeiling=256<<10

func ma1376XMLBuffer(n int)([]byte,*[]byte) {
 switch ma1376XMLMode.Load() {
 case 1: // existing general recycle pool
   b:=getClassBuf(n)
   return (*b)[:0],b
 case 2: // strictly bounded per process, and never put larger buffers back
   select {
   case b:=<-ma1376XMLSlots:
      if cap(b)>=n{return b[:0],nil}
      select {case ma1376XMLSlots<-b:default:}
   default:
   }
   _,capN:=bufClass(n)
   return make([]byte,0,capN),nil
 }
 return make([]byte,0,n),nil
}

'''+s[i:]
i=s.index(a)
b='b := append(make([]byte, 0, size), xml.Header+"<ListBucketResult>"...)'
assert s[i:].count(b)==1
s=s[:i]+s[i:].replace(b,'''var b []byte
   if mode:=ma1376XMLMode.Load();mode>0&&size>=64<<10&&size<=ma1376XMLCeiling {
      var bp *[]byte
      b,bp=ma1376XMLBuffer(size)
      if bp!=nil{
         defer putClassBuf(bp)
      }else if mode==2{
         borrowed:=b
         defer func(){select{case ma1376XMLSlots<-borrowed:default:}}()
      }
   }else{b=make([]byte,0,size)}
   b=append(b,xml.Header+"<ListBucketResult>"...)''',1)
(p/'src/zeros3.go').write_text(s)
