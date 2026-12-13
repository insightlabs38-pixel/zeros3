package main
import("bytes";"maps";"path/filepath";"slices";"testing")
func TestMA2585CompletedWindowPlanLifetime(t *testing.T){
 files:=df86Tree(116);root:=t.TempDir();writeDirSyncTree(t,root,files)
 keys:=slices.Sorted(maps.Keys(files))
 for _,width:=range []int{12,32,64}{
  var reference []syncStats
  for _,stock:=range []bool{true,false}{
   ma2585UseStock.Store(stock)
   peer:=newDF86Peer(t,"b");cfg:=peer.cfg()
   disc,e:=discoverZeroS3Sync(cfg);mustOK(t,e)
   disc.MaxBatchObjects=width
   jobs:=make([]dirSyncJob,len(keys))
   for j,key:=range keys{
    cfg2:=cfg;cfg2.LocalPath=filepath.Join(root,filepath.FromSlash(key));cfg2.Bucket="b";cfg2.Key=key
    jobs[j].cfg=cfg2
   }
   var finished []*dirSyncJob
   windows,peak:=0,0
   ma2585Observe=func(current []*dirSyncJob){
    windows++
    finished=append(finished,current...)
    retained:=0
    for _,j:=range finished{
     retained+=len(j.plan.ordered)+len(j.plan.unique)+len(j.plan.offsetBySHA)
     if !stock&&(j.plan.ordered!=nil||j.plan.unique!=nil||j.plan.offsetBySHA!=nil||j.before!=nil){t.Fatal("completed transfer still holds scan descriptors")}
    }
    peak=max(peak,retained)
   }
   syncDirectoryWindows(jobs,disc);ma2585Observe=nil
   if windows<2||len(finished)!=len(jobs)||stock!=(peak>0){t.Fatal("fixture did not calibrate retained state",width,windows,peak)}
   var results []syncStats
   for i,job:=range jobs {
    if !job.done||job.err!=nil{t.Fatalf("sync result for %s: %+v",keys[i],job.err)}
    results=append(results,job.stats)
    _,body,e:=peer.srv.store.GetObject("b",keys[i]);mustOK(t,e)
    if !bytes.Equal(body,files[keys[i]]){t.Fatal("native destination body changed")}
   }
   if stock{reference=results}else if !slices.Equal(results,reference){t.Fatal("plan cleanup changed per-file accounting")}
   peer.ts.Close()
   t.Logf("MA2585 width=%d stock=%v windows=%d completed=%d peak_retained_entries=%d",width,stock,windows,len(finished),peak)
  }
 }
}
