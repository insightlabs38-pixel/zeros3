package main

import (
 "bytes"
 "os"
 "slices"
 "testing"
)

func TestMA2007BuildRemoteIndexOutputParity(t *testing.T){
 raw,_:=df38Store(t,4)
 old:=smallObjectSegments;smallObjectSegments=false
 defer func(){smallObjectSegments=old}()
 dir:=t.TempDir()
 s,e:=OpenStore(dir);if e!=nil{t.Fatal(e)}
 b5PutAll(t,s,map[string][]byte{"a":b5Text(531,3<<20),"b":b5Text(532,1<<20)})
 if e=s.Close();e!=nil{t.Fatal(e)}
 b5Repack(t,dir,repackOptions{BlockLog:14})
 for _,lane:=range []struct{name,dir string;blocked bool}{{"raw",raw,false},{"blocked",dir,true}}{
  t.Run(lane.name,func(t *testing.T){
   s,e:=OpenStore(lane.dir);if e!=nil{t.Fatal(e)}
   defer s.Close()
   var seen,dict int
   for _,p:=range s.packSnap().packs{
    if p.open||p.size<64<<10{continue}
    _,entries,e:=loadPackFile(p.path);if e!=nil{t.Fatal(e)}
    if slices.ContainsFunc(entries,func(e packEntry)bool{return isBlockedCodec(e.codec)})!=lane.blocked{continue}
    for _,e:=range entries{if e.codec==packCodecDict||e.codec==packCodecNativeDict{dict++}}
    f,e:=os.Open(p.path);if e!=nil{t.Fatal(e)}
    for _,off:=range []int64{0,53,remotePageBytes-311,8*remotePageBytes+171}{
     want,e:=ma2007BaselineReadIndex(f,p.size,p.id,off);if e!=nil{t.Fatal(e)}
     got,e:=buildRemoteReadIndex(f,p.size,p.id,off)
     if e!=nil||!bytes.Equal(got,want){t.Fatalf("derived index changed %v align=%d",e,off)}
     if len(got)>0{
      if _,e=parseRemoteReadIndex(got);e!=nil{t.Fatal(e)}
      seen++
     }
    }
    if e=f.Close();e!=nil{t.Fatal(e)}
   }
   if seen==0||lane.blocked&&dict==0{t.Fatalf("expected ordinary verified cases: seen=%d dictionaries=%d",seen,dict)}
  })
 }
}
