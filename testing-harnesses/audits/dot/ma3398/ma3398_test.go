package main

import (
 "bytes"
 "crypto/sha256"
 "testing"
)

func TestMA3398SegmentOwnership(t *testing.T){
 useProductionLayout(t);df56Writer(t,true)
 dir:=t.TempDir()
 s,e:=OpenStore(dir);mustOK(t,e)
 keep:=s.newSegSink()
 external:=[]byte("external immutable copy")
 want:=bytes.Clone(external)
 sum:=sha256.Sum256(external)
 mustOK(t,keep.Put(sum,external))
 external[0]^=0xff
 mustOK(t,keep.Flush())
 contents,e:=s.casRead(sum);mustOK(t,e)
 if !bytes.Equal(contents,want){t.Fatal("ordinary sink borrowed caller bytes")}
 sink:=s.newComponentSink()
 if sink.seg==nil{t.Fatal("fixture requires native segments")}
 n:=1+segSinkMaxBytes/maxPackedChunkBytes
 all:=make([][32]byte,n)
 for i:=range all{
    data:=genRandomBytes(int64(339800+i),maxPackedChunkBytes)
    all[i]=sha256.Sum256(data)
    mustOK(t,sink.add(all[i],data))
    if i%4==0 {mustOK(t,sink.add(all[i],data))}
 }
 mustOK(t,sink.Flush())
 sink.Abort()
 mustOK(t,s.Close())
 r,e:=OpenStore(dir);mustOK(t,e);defer r.Close()
 for i,h:=range all {
    got,e:=r.casRead(h);mustOK(t,e)
    if !bytes.Equal(got,genRandomBytes(int64(339800+i),maxPackedChunkBytes)){t.Fatalf("owned component %d differs after restart",i)}
 }
 t.Log("MA3398 exact: ordinary sink copies caller input, verified owned components cross flush and restart")
}
