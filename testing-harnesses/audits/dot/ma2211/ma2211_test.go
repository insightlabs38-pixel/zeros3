//go:build linux

package main

import(
 "bytes"
 "fmt"
 "io"
 "runtime"
 "testing"
 "time"
)

func TestMA2211ColdCodecShortDecodeTable(t *testing.T) {
 t.Setenv("ZEROS3_CHUNK_CACHE_MIB","0")
 g1CDCSpecific(t,"layout")
 defer ma2205Mode.Store(false)
 r:=newDF22Remote(t)
 dir,_:=df23History(t)
 mustOK(t,RemoteInit(dir,remoteConfig{Endpoint:r.url,Bucket:r.bucket,Region:"us-east-1"}))
 opt:=rebalanceOptions{TargetBytes:defaultPackTargetBytes,Compress:true,Offload:true,Apply:true}
 _,e:=tierRebalance(dir,opt);mustOK(t,e)
 st,e:=OpenStore(dir);mustOK(t,e)
 defer st.Close()
 if df23Codecs(st)[packCodecNative]==0{t.Fatal("not a native-codec control")}
 rs,e:=remoteStoreFor(st.root);mustOK(t,e)
 type caseOf struct{id string; plain []byte; ref *historyVersionEntry}
 var cases []caseOf
 for i:=range 3{
  key:=fmt.Sprintf("k%d",i)
  vs,_,e:=st.ListVersions("b",key);mustOK(t,e)
  if len(vs)!=1{t.Fatal("expected one history entry",key,len(vs))}
  cases=append(cases,caseOf{key,b5Text(uint64(80+i),1500<<10),vs[0]})
 }
 read:=func(c caseOf,lo,hi int){
  sm,e:=st.servedManifest(c.ref.manifestUUID,c.ref.manifestSHA256);mustOK(t,e)
  rd:=st.openServedReader(sm,byteRange{int64(lo),int64(hi-1)})
  defer rd.close()
  at:=lo
  for {
   b,e:=rd.next()
   if e==io.EOF{break};mustOK(t,e)
   end:=at+len(b)
   if end>hi||!bytes.Equal(b,c.plain[at:end]){t.Fatal("exact cold codec history range",c.id,lo,hi,at)}
   at=end
  }
  if at!=hi{t.Fatal("missing response bytes",at,hi)}
 }
 for _,c:=range cases{read(c,0,len(c.plain))}
 for _,lane:=range []string{"partial","wide","whole"}{
  for rep:=range 7{
   for arm:=range 2{
    mode:=(rep+arm)%2
    ma2205Mode.Store(mode!=0);ma2211Native.Store(0);ma2205Kept.Store(0);ma2205LogicalRows.Store(0)
    runtime.GC()
    var before,after runtime.MemStats
    runtime.ReadMemStats(&before)
    snap:=rs.snapshot()
    ts:=time.Now()
    for j:=range 6{
     c:=cases[j%len(cases)]
     lo:=23523+65443*j
     w:=4096
     if lane=="wide"{w=627155}
     if lane=="whole"{lo,w=0,len(c.plain)}
     read(c,lo,lo+w)
    }
    wall:=time.Since(ts)
    runtime.ReadMemStats(&after)
    net:=remoteStatsDelta(rs.snapshot(),snap)
    if net.GetBytes!=0{t.Fatal("expected warmed LZRC data pages",net.GetBytes)}
    if lane!="whole"&&ma2211Native.Load()==0{t.Fatal("range did not use the native decoder")}
    t.Logf("MA2211 row lane=%s rep=%d mode=%d exact=6 native=%d rows=%d kept=%d alloc=%d wall=%d",lane,rep,mode,ma2211Native.Load(),ma2205LogicalRows.Load(),ma2205Kept.Load(),after.TotalAlloc-before.TotalAlloc,wall.Nanoseconds())
   }
  }
 }
}
