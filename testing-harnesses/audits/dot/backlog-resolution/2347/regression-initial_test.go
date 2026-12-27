package main
import(
 "bytes"
 "crypto/sha256"
 "fmt"
 "net/http/httptest"
 "os"
 "path/filepath"
 "testing"
 "time"
)
func TestBacklogNativeSpeculativeLedger2347(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 origin,e:=OpenStore(t.TempDir());must(e);defer origin.Close();must(origin.CreateBucket("remote-packs"))
 cred:=Credentials{AccessKeyID:"LOCAL2347",SecretAccessKey:"ExactSpeculativeLedgerFixture"}
 srv:=httptest.NewServer(NewServer(origin,cred,"us-east-1"));defer srv.Close()
 t.Setenv("ZEROS3_REMOTE_ACCESS_KEY_ID",cred.AccessKeyID);t.Setenv("ZEROS3_REMOTE_SECRET_ACCESS_KEY",cred.SecretAccessKey)
 cfg:=remoteConfig{Endpoint:srv.URL,Bucket:"remote-packs",Prefix:"ledger2347",Region:"us-east-1"}
 root:=t.TempDir();s,e:=OpenStore(root);must(e)
 raw,e:=os.ReadFile("/tmp/zs-base231/zeros3.go");must(e)
 p,e:=s.newPackBuilder(tierCold,nil,64);must(e);var ids [][32]byte
 for i:=range 64{b:=raw[i*65536:(i+1)*65536];h:=sha256.Sum256(b);p.Add(h,b);ids=append(ids,h)}
 path,entries,e:=p.Finish();must(e);physical,e:=os.ReadFile(path);must(e);_,e=s.publishPack(tierCold,path,entries);must(e);must(s.Close())
 must(RemoteInit(root,cfg));cfg,e=readRemoteConfig(root);must(e);s,e=OpenStore(root);must(e)
 opt:=DefaultRemoteOffloadOptions();opt.Apply=true;opt.BundleBelow=0
 rep,e:=s.remoteOffload(opt);must(e);if rep.Packs!=1||!s.hasRemoteBodies(){t.Fatal("actual pack offload")}
 st:=s.packSnap();loc,ok:=st.lookup(ids[0]);if !ok{t.Fatal("actual native locator")}
 b:=remoteBodyAt(st.packs[loc.pack].path);if b==nil{t.Fatal("actual remote sidecar")};side:=b.side
 if side.Offset!=0||side.ObjectSize<int64(len(physical)){t.Fatal("single original pack geometry")}
 for i,h:=range ids{q,e:=s.casRead(h);must(e);if !bytes.Equal(q,raw[i*65536:(i+1)*65536]){t.Fatal("native authenticated source proof")}}
 must(s.Close())
 oldCache,oldAhead,oldHedge:=remoteCacheBytes,remoteReadahead,remoteHedge
 defer func(){remoteCacheBytes=oldCache;remoteReadahead=oldAhead;remoteHedge=oldHedge}()
 type occurrence struct{pg *remotePage;used bool}
 for _,mem:=range []int64{256<<10,1<<20}{remoteCacheBytes=mem
  for _,disk:=range []int64{0,2<<20}{
   for rep:=0;rep<2;rep++{for j:=0;j<4;j++{arm:=(rep+j)%4
    remoteReadahead=arm==3;remoteHedge=false
    r:=newRemoteStore(cfg)
    if disk>0{r.disk=openRemoteDiskCache(filepath.Join(t.TempDir(),"cache"),disk,&r.stats);if r.disk==nil{t.Fatal("actual disk cache")}}
    r.noteObject(side)
    var history []occurrence;var offered,admitted,skipped,firstUse,exactReads int
    lastRate:=1.0
    snapshot:=func()map[int64]*remotePage{r.mu.Lock();defer r.mu.Unlock();out:=map[int64]*remotePage{};for k,p:=range r.pages{if k.key==side.Key&&p.prev!=nil{out[k.idx]=p}};return out}
    start:=time.Now()
    for event:=0;event<24;event++{
     // Three predeclared phases: useful local windows, disjoint speculative
     // scans with hot demand, then return to useful windows.
     high:=event<8||event>=16
     base:=int64(16+(event*7)%200)
     offered+=8
     before:=snapshot();pressure:=int64(len(before))*remotePageBytes>=mem*3/4
     take:=arm==0||arm==1&&(!pressure||lastRate>=0.25||event%4==0)
     now:=len(history)
     if take{
      r.prefetch(side.Key,side.ObjectSize,[][2]int64{{base*remotePageBytes,(base+8)*remotePageBytes}})
      r.fills.settle();after:=snapshot()
      for i:=base;i<base+8;i++{if p:=after[i];p!=nil&&p!=before[i]{history=append(history,occurrence{pg:p});admitted++}}
     }else if arm<2{skipped+=8}
     for k:=0;k<6;k++{id:=base+int64(k)
      if !high{id=int64((k+event)%6)}
      before=snapshot();pg:=before[id]
      if pg!=nil{for i:=range history{if history[i].pg==pg&&!history[i].used{history[i].used=true;firstUse++}}}
      off:=id*remotePageBytes+1024;p:=make([]byte,4096);must(r.readAt(side.Key,side.ObjectSize,p,off,true));if !bytes.Equal(p,physical[off:off+4096]){t.Fatal("exact signed range")};exactReads++
     }
     if take&&len(history)>now{n:=0;for _,h:=range history[now:]{if h.used{n++}};lastRate=0.5*lastRate+0.5*float64(n)/float64(len(history)-now)}
    }
    r.fills.settle();elapsed:=time.Since(start);stats:=r.snapshot();current:=snapshot()
    var unusedResident,unusedEvicted int
    for _,h:=range history{if h.used{continue};if current[h.pg.k.idx]==h.pg{unusedResident++}else{unusedEvicted++}}
    if admitted!=firstUse+unusedResident+unusedEvicted||exactReads!=144{t.Fatal("exact explicit first-use ledger")}
    t.Logf("memory=%d disk=%d arm=%d rep=%d offered=%d admitted_ready=%d skipped_offer=%d first_demand_use=%d unused_resident=%d unused_evicted=%d exact_reads=%d native_prefetch_owned=%d gets=%d get_bytes=%d disk_hits=%d disk_writes=%d disk_evictions=%d disk_skips=%d disk_bytes=%d memory_evictions=%d wall=%s",mem,disk,arm,rep,offered,admitted,skipped,firstUse,unusedResident,unusedEvicted,exactReads,stats.PrefetchPages,stats.Gets,stats.GetBytes,stats.DiskHits,stats.DiskWrites,stats.DiskEvictions,stats.DiskSkips,stats.DiskBytes,stats.Evictions,elapsed)
    r.close()
   }}
  }
 }
}
