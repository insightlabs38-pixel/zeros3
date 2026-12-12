//go:build linux

package main

import(
 "bytes"
 "crypto/sha256"
 "encoding/hex"
 "encoding/binary"
 "os"
 "runtime"
 "testing"
 "time"
)

type ma2230ReaderAt struct{f *os.File; calls, n int64}
func (x *ma2230ReaderAt) ReadAt(p []byte, at int64)(int,error){
 n,e:=x.f.ReadAt(p,at);x.calls++;x.n+=int64(n);return n,e
}

func TestMA2230LocalReadIndexBuildExact(t *testing.T){
 g1CDCSpecific(t,"layout")
 for _,lane:=range []string{"raw","blocked","native"}{
  t.Run(lane,func(t *testing.T){
   var dir string
   switch lane{
   case "raw":dir,_=df22Store(t,12,1_100_000)
   case "blocked":
    dir=t.TempDir()
    st,e:=OpenStore(dir);mustOK(t,e)
    old:=smallObjectSegments;smallObjectSegments=false;defer func(){smallObjectSegments=old}()
    b5PutAll(t,st,map[string][]byte{"a":b5Text(31,3<<20),"b":b5Text(32,2<<20)})
    mustOK(t,st.Close())
    b5Repack(t,dir,repackOptions{BlockLog:14})
    _,e=tierMove(dir,tierMoveOptions{From:tierHot,To:tierCold,All:true,Apply:true});mustOK(t,e)
   case "native":
    dir,_=df23History(t)
    _,e:=tierRebalance(dir,rebalanceOptions{Apply:true,Compress:true,TargetBytes:defaultPackTargetBytes});mustOK(t,e)
   }
   st,e:=OpenStore(dir);mustOK(t,e);defer st.Close()
   type sample struct{f *os.File;size int64;id string;want [3][]byte}
   var all []sample
   var records,tables,dicts int
   offsets:=[3]int64{0,113,33481}
   for _,p:=range st.packSnap().packs{
    if p.open||p.tier!=tierCold{continue}
    f,e:=os.Open(p.path);mustOK(t,e);defer f.Close()
    x:=sample{f:f,size:p.size,id:p.id}
    for i,off:=range offsets{
     x.want[i],e=buildRemoteReadIndex(f,p.size,p.id,off);mustOK(t,e)
    }
    if len(x.want[0])==0{continue}
    idx,e:=parseRemoteReadIndex(x.want[0]);mustOK(t,e)
    for _,p:=range idx.entries{
     switch p.kind{case remoteReadRaw:records++
     case remoteReadTable:tables++
     case remoteReadRecord:dicts++}
    }
    all=append(all,x)
   }
   if len(all)==0||lane=="raw"&&records==0||lane!="raw"&&tables==0{t.Fatal("nontrivial actual indexed codecs",lane,len(all),records,tables,dicts)}
   t.Logf("MA2230 lane=%s packs=%d raw=%d blocked=%d dict=%d",lane,len(all),records,tables,dicts)
   for rep:=range 3{
     runtime.GC()
     var a,b runtime.MemStats;runtime.ReadMemStats(&a)
     now:=time.Now();var calls,n int64
     for _,p:=range all{
      for i,off:=range offsets{
       r:=&ma2230ReaderAt{f:p.f}
       got,e:=buildRemoteReadIndex(r,p.size,p.id,off);mustOK(t,e)
       if !bytes.Equal(got,p.want[i]){t.Fatal("exact index bytes changed",lane,i)}
       calls+=r.calls;n+=r.n
      }
     }
     wall:=time.Since(now);runtime.ReadMemStats(&b)
     t.Logf("MA2230 row lane=%s rep=%d compared=%d reads=%d bytes=%d alloc=%d wall=%d",lane,rep,len(all)*3,calls,n,b.TotalAlloc-a.TotalAlloc,wall.Nanoseconds())
   }
  })
 }
 t.Run("dictionary-free",func(t *testing.T){
  dir:=t.TempDir()
  s,e:=OpenStore(dir);mustOK(t,e);defer s.Close()
  comp:=newPackCompressor()
  comp.blockLog=14
  b,e:=s.newPackBuilder(tierCold,comp,8);mustOK(t,e)
  for i:=range 8{
   data:=b5Text(uint64(2230+i),160<<10)
   b.Add(sha256.Sum256(data),data)
  }
  path,records,e:=b.Finish();mustOK(t,e)
  f,e:=os.Open(path);mustOK(t,e);defer f.Close()
  st,e:=f.Stat();mustOK(t,e)
  for _,off:=range []int64{0,113,33481}{
   blob,e:=buildRemoteReadIndex(f,st.Size(),hex.EncodeToString(b.sum[:]),off);mustOK(t,e)
   ix,e:=parseRemoteReadIndex(blob);mustOK(t,e)
   if len(records)!=8||len(ix.entries)!=len(records){t.Fatal("expected dictionary-free blocked entries",len(records),len(ix.entries))}
   for i,r:=range records {
    if r.codec!=packCodecBlocked{t.Fatal("not a dictionary-free blocked record",r.codec)}
    var hdr [packBlockHeader]byte
    _,e=f.ReadAt(hdr[:],int64(r.off));mustOK(t,e)
    if [32]byte(hdr[4:36])!=([32]byte{}){t.Fatal("dictionary use was not disabled by the fixture")}
    n:=int(binary.LittleEndian.Uint16(hdr[2:4]))
    fromPack:=make([]byte,packBlockHeader+n*packBlockEntry)
    _,e=f.ReadAt(fromPack,int64(r.off));mustOK(t,e)
    e0:=ix.entries[i]
    if e0.kind!=remoteReadTable||e0.off!=r.off||!bytes.Equal(e0.data,fromPack){t.Fatal("exact dictionary-free table changed",i)}
   }
  }
  t.Log("MA2230 dictionary_free records=8 alignments=3 exact_table_checks=24")
 })
}
