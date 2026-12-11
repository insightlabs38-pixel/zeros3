package main
import("bytes";"fmt";"io";"net/http/httptest";"os";"testing";"time";"unsafe")
func TestMA1224SignedReadIndexes(t *testing.T){
 g1CDCSpecific(t,"layout")
 old:=smallObjectSegments;smallObjectSegments=false;t.Cleanup(func(){smallObjectSegments=old})
 oldCap:=remoteReadIndexCacheBytes;t.Cleanup(func(){remoteReadIndexCacheBytes=oldCap})
 backend:=newDF22Remote(t)
 type fixture struct{root string;store *Store;server *httptest.Server;want []byte}
 var fs []fixture
 for j,lane:=range []string{"raw","blocked","native"}{
  var root string
  body:=b5Text(uint64(121800+j),5<<20)
  if lane=="raw"{data,e:=os.ReadFile("../../lr430/inputs/curl-8.14.1.tar.gz");mustOK(t,e);body=data}
  corpus:=map[string][]byte{"topic":body}
  if lane=="native"{root=df23Native(t,corpus)}else{
   root=t.TempDir();s,e:=OpenStore(root);mustOK(t,e);b5PutAll(t,s,corpus);mustOK(t,s.Close())
   if lane=="blocked"{b5Repack(t,root,repackOptions{TargetBytes:4<<20,BlockLog:14})}
   _,e=tierMove(root,tierMoveOptions{From:tierHot,To:tierCold,All:true,Apply:true});mustOK(t,e)
  }
  s:=df23Offload(t,root,backend,"")
  measured:=int64(0)
  for _,p:=range s.packSnap().packs{if b:=remoteBodyAt(p.path);b!=nil{measured+=b.side.ReadIndexBytes}}
  if measured==0{t.Fatal("fixture has no remote index",lane)}
  t.Logf("fixture=%s wire_index=%d",lane,measured)
  mustOK(t,s.Close());closeRemoteStore(root)
  fs=append(fs,fixture{root:root,want:body})
 }
 reset:=func(){c:=&remoteReadIndexes;c.Lock();clear(c.m);c.order=nil;c.used=0;c.Unlock()}
 for _,lim:=range []int64{64<<10,128<<10,512<<10}{for _,shape:=range []string{"pair","mixed"}{
  for rep:=0;rep<2;rep++{
   t.Run(fmt.Sprintf("%d/%s/%d",lim,shape,rep),func(t *testing.T){
    remoteReadIndexCacheBytes=lim;reset()
    sgn:=make([]testSigner,len(fs))
    sts:=make([]*remoteStore,len(fs)); before:=make([]RemoteStatsSnapshot,len(fs))
    for i:=range fs{
     f:= &fs[i];s,e:=OpenStore(f.root);mustOK(t,e);f.store=s
     h,signer:=newTestServerAndSignerFor(t,s);f.server=httptest.NewServer(h);sgn[i]=signer
     rs,e:=remoteStoreFor(f.root);mustOK(t,e);sts[i],before[i]=rs,rs.snapshot()
    }
    defer func(){for i:=range fs{f:=&fs[i];f.server.Close();mustOK(t,f.store.Close());closeRemoteStore(f.root)}}()
    for i:=0;i<32;i++{
     j:=i%3;if shape=="pair"{j=i%2}
     f:=&fs[j];lo:=len(f.want)/3+(i*277723)%(len(f.want)/2)
     res:=doSignedRequest(t,f.server.Client(),f.server.URL,sgn[j],"GET","/b/topic",nil,map[string]string{"Range":fmt.Sprintf("bytes=%d-%d",lo,lo+4095)})
     got,e:=io.ReadAll(res.Body);res.Body.Close();mustOK(t,e)
     if res.StatusCode!=206||!bytes.Equal(got,f.want[lo:lo+4096]){t.Fatal("signed read changed",shape,i)}
    }
    deadline:=time.Now().Add(6*time.Second)
    for _,rs:=range sts{
     for rs.ahead.Load()!=0&&time.Now().Before(deadline){time.Sleep(time.Millisecond)}
     if rs.ahead.Load()!=0{t.Fatal("prefetch unsettled")}
    }
    var wire,gets int64
    for i,rs:=range sts{st:=rs.snapshot();wire+=st.GetBytes-before[i].GetBytes;gets+=st.Gets-before[i].Gets}
    c:=&remoteReadIndexes;c.Lock()
    var retained int64
    for _,ri:=range c.m{
     retained+=ri.bytes+int64(cap(ri.starts))*int64(unsafe.Sizeof(int(0)))
     if ri.bytes!=int64(len(ri.wire)){t.Fatal("wire charge changed")}
    }
    charged,residents:=c.used,len(c.m);c.Unlock()
    t.Logf("budget=%d shape=%s repeat=%d gets=%d wire=%d retained=%d charged=%d residents=%d",lim,shape,rep,gets,wire,retained,charged,residents)
   })
  }
 }}
 reset()
}
