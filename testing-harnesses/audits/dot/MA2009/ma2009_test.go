package main

import (
 "bytes"
 "os"
 "testing"
)

func TestMA2009RemoteIndexProjectionExact(t *testing.T){
 r:=newDF22Remote(t)
 dir,_:=df38Setup(t,r,"read-index-projection",8,0)
 s,e:=OpenStore(dir);if e!=nil{t.Fatal(e)}
 defer s.Close()
 var n int
 for _,p:=range s.packSnap().packs{
  orig:=remoteBodyAt(p.path)
  if orig==nil||orig.side.ReadIndexBytes==0{continue}
  f,e:=os.Open(p.path);if e!=nil{t.Fatal(e)}
  data:=make([]byte,orig.side.ReadIndexBytes)
  _,e=f.ReadAt(data,packHeaderSize);f.Close();if e!=nil{t.Fatal(e)}
  old,e:=ma2009LegacyParse(data);if e!=nil{t.Fatal(e)}
  got,e:=parseRemoteReadIndex(data);if e!=nil{t.Fatal(e)}
  if len(got.starts)!=len(old.entries)||got.rawLog!=old.rawLog||got.align!=old.align||got.bytes!=old.bytes{
   t.Fatal("metadata or cache budget differs")
  }
  for i,v:=range old.entries{
   entry,ok:=got.find(v.off)
   if !ok||entry.off!=v.off||entry.kind!=v.kind||cap(entry.data)!=cap(v.data)||!bytes.Equal(entry.data,v.data){
    t.Fatalf("exact projected entry %d changed",i)
   }
   if i==len(old.entries)-1||v.off+1<old.entries[i+1].off{
    if _,ok=got.find(v.off+1);ok{t.Fatal("absent record was returned")}
   }
  }
  n++
 }
 if n<2{t.Fatal("need two valid ordinary cold indexes",n)}
}
