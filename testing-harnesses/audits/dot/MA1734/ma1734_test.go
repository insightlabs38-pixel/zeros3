package main

import (
 "bytes"
 "crypto/sha256"
 "encoding/binary"
 "os"
 "path/filepath"
 "encoding/hex"
 "runtime"
 "reflect"
 "testing"
 "time"
)
var ma1734Sink uint64
func TestMA1734CompactRawReadIndexLookup(t *testing.T){
 old:=remoteRawBlockLog
 remoteRawBlockLog=14
 defer func(){remoteRawBlockLog=old}()
 for _,fixture:=range []string{"archive","dense"}{
  t.Run(fixture,func(t *testing.T){
   dir:=t.TempDir();s,e:=OpenStore(dir);mustOK(t,e);defer s.Close()
   count,sz:=512,17<<10
   var archive []byte
   if fixture=="archive"{
    archive,e=os.ReadFile("../tmp/rev0.zip");mustOK(t,e)
    sz=64<<10;count=(len(archive)+sz-1)/sz
   }
   p,e:=s.newPackBuilder(tierHot,nil,count);mustOK(t,e)
   data:=make([]byte,sz)
   for i:=range count{
    body:=data
    if archive!=nil{body=archive[i*sz:min(len(archive),(i+1)*sz)]}else{binary.LittleEndian.PutUint64(data,uint64(i+1))}
    p.Add(sha256.Sum256(body),body)
   }
   stage,entries,e:=p.Finish();mustOK(t,e)
   info,e:=s.publishPack(tierHot,stage,entries);mustOK(t,e)
   f,e:=openPack(info.path);mustOK(t,e)
   encoded,e:=buildRemoteReadIndex(f,info.size,info.id,0);mustOK(t,e);mustOK(t,f.Close())
   exact:=make([]byte,len(encoded));copy(exact,encoded);encoded=exact
   old,e:=ma1732OldParse(encoded);mustOK(t,e)
   fast,e:=parseRemoteReadIndex(encoded);mustOK(t,e)
   if len(old.entries)==0||len(fast.starts)!=len(old.entries)+1{t.Fatal("missing normal raw index entries")}
   actual:=int64(cap(encoded))+int64(len(old.entries))*int64(reflect.TypeOf(remoteReadEntry{}).Size())
   for _,entry:=range old.entries{
    same,ok:=fast.find(entry.off)
    if !ok||same.kind!=entry.kind||cap(same.data)!=len(same.data)||!bytes.Equal(same.data,entry.data){t.Fatal("encoded payload view differs")}
    if _,ok:=fast.find(entry.off+1);ok{t.Fatal("nonentry became a hit")}
   }
   if fixture=="archive"{
    c:=&remoteReadIndexes
    c.Lock()
    savedM,savedO,savedU:=c.m,c.order,c.used
    c.m,c.order,c.used=map[remoteReadIndexKey]*remoteReadIndex{},nil,0
    c.Unlock()
    defer func(){c.Lock();c.m,c.order,c.used=savedM,savedO,savedU;c.Unlock()}()
    limit:=remoteReadIndexCacheBytes
    remoteReadIndexCacheBytes=2*int64(len(encoded))
    defer func(){remoteReadIndexCacheBytes=limit}()
    digest:=sha256.Sum256(encoded)
    side:=remoteSidecar{ReadIndexBytes:int64(len(encoded)),ReadIndexSHA256:hex.EncodeToString(digest[:])}
    b:=&remoteBody{side:side}
    for i:=range 2{
     // This reads only the local encoded-index field; there is no network use.
     path:=filepath.Join(t.TempDir(),string(rune('a'+i))+".stub")
     stub:=append(make([]byte,packHeaderSize),encoded...)
     mustOK(t,os.WriteFile(path,stub,0600))
     got:=b.readIndex(path)
     if got==nil||got.bytes<=int64(len(encoded)){t.Fatal("missing complete retained accounting")}
     if i==1{
      c.Lock();n,charged:=len(c.m),c.used;c.Unlock()
      if n!=1||charged!=got.bytes{t.Fatalf("retained cache has %d entries and %d charged bytes",n,charged)}
     }
    }
   }
   t.Logf("MA1734 layout fixture=%s entries=%d encoded=%d old_estimated_live=%d compact_charged=%d",fixture,len(old.entries),len(encoded),actual,fast.bytes)
   for pair:=range 7{
    for step:=range 2{
     arm:=(pair+step)%2
     find:=old.find
     if arm==1{find=fast.find}
     var m0,m1 runtime.MemStats
     runtime.ReadMemStats(&m0)
     t0:=time.Now()
     for range 32{
      if arm==0{v,e:=ma1732OldParse(encoded);mustOK(t,e);ma1734Sink+=uint64(len(v.entries))}
      if arm==1{v,e:=parseRemoteReadIndex(encoded);mustOK(t,e);ma1734Sink+=uint64(len(v.starts)-1)}
     }
     parse:=time.Since(t0).Nanoseconds()
     runtime.ReadMemStats(&m1)
     t0=time.Now()
     for i:=range 65536{
      row:=old.entries[(i*3059)%len(old.entries)]
      at:=row.off+uint64(i%2)
      got,ok:=find(at)
      if ok{ma1734Sink+=uint64(got.data[0])}
     }
     findns:=time.Since(t0).Nanoseconds()
     t.Logf("MA1734 row fixture=%s pair=%d arm=%d parse_ns=%d parse_alloc=%d find_ns=%d",fixture,pair,arm,parse,m1.TotalAlloc-m0.TotalAlloc,findns)
    }
   }
  })
 }
}
