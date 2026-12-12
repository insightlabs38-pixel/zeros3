package main

import (
 "crypto/sha256"
 "encoding/binary"
 "fmt"
 "runtime"
 "testing"
)

type ma2431Rich struct { sha [32]byte; rec *authRecord; base [32]byte }
type ma2431Compact struct {sha [32]byte;size int64;base [32]byte}

func ma2431Metadata(t *testing.T,n,p int,delta bool)[][]byte {
 raw:=make([][]byte,n)
 var buf [16]byte
 for i:=range n {
  binary.LittleEndian.PutUint64(buf[:8],uint64(i))
  binary.LittleEndian.PutUint64(buf[8:],^uint64(i))
  auth:=&authRecord{SHA:sha256.Sum256(buf[:]),Size:int64(p)<<15,Form:authFormPin,Gen:uint64(i)+1,Sketch:[]uint64{1,2,3,4},Pieces:make([]authPiece,p)}
  for j:=range p {
   binary.LittleEndian.PutUint64(buf[8:],uint64(j))
   auth.Pieces[j]=authPiece{SHA:sha256.Sum256(buf[:]),Len:1<<15}
  }
  if delta{
    auth.Form=authFormDelta;auth.Depth=1
    binary.LittleEndian.PutUint64(buf[:8],uint64(i/12))
    auth.Bases=[]xdBaseRef{{SHA:sha256.Sum256(buf[:]),Size:auth.Size}}
  }
  x,e:=auth.marshal();mustOK(t,e)
  raw[i]=x
 }
 return raw
}

func ma2431Heap() int64 {
 runtime.GC()
 var m runtime.MemStats
 runtime.ReadMemStats(&m)
 return int64(m.HeapAlloc)
}

func ma2431Schedule(t *testing.T,raw [][]byte,compact bool)(fields [32]byte, live int64){
 baseline:=ma2431Heap()
 var c []ma2431Compact
 var s []ma2431Rich
 if compact{c=make([]ma2431Compact,len(raw))}else{s=make([]ma2431Rich,len(raw))}
 for i,b:=range raw{
  r,e:=unmarshalAuthRecord(b);mustOK(t,e)
  var a [32]byte
  if len(r.Bases)>0{a=r.Bases[0].SHA}
  if compact{c[i]=ma2431Compact{r.SHA,r.Size,a}}else{s[i]=ma2431Rich{r.SHA,r,a}}
 }
 h:=sha256.New()
 var b [8]byte
 add:=func(x [32]byte,n int64, first [32]byte) {
  h.Write(x[:]);binary.LittleEndian.PutUint64(b[:],uint64(n));h.Write(b[:]);h.Write(first[:])
 }
 for _,row:=range c{add(row.sha,row.size,row.base)}
 for _,row:=range s{add(row.sha,row.rec.Size,row.base)}
 copy(fields[:],h.Sum(nil))
 live=ma2431Heap()-baseline
 runtime.KeepAlive(raw);runtime.KeepAlive(c);runtime.KeepAlive(s)
 return
}

func TestMA2431VerificationMetadataLifetime(t *testing.T){
 for _,lane:=range []struct{name string;n,p int;delta bool}{{"pins-short",8192,1,false},{"pins-wide",8192,128,false},{"deltas-wide",8192,128,true}}{
  t.Run(lane.name,func(t *testing.T){
   raw:=ma2431Metadata(t,lane.n,lane.p,lane.delta)
   for rep:=range 5{
    var h [2][32]byte;var retained [2]int64
    for j:=range 2{
     x:=(j+rep)%2
     h[x],retained[x]=ma2431Schedule(t,raw,x==1)
    }
    if h[0]!=h[1]{t.Fatal("scheduler fields differ",fmt.Sprintf("%x %x",h[0],h[1]))}
    t.Logf("MA2431 row lane=%s rep=%d n=%d parts=%d rich=%d compact=%d sha=%x",lane.name,rep,lane.n,lane.p,retained[0],retained[1],h[0])
   }
  })
 }
}
