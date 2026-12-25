package main
import("bytes";"math/rand/v2";"slices";"testing")
func TestBacklogDeadBlockers1517(t *testing.T) {
 for _,seed:=range []uint64{46,17}{
  dir:=t.TempDir();s,e:=OpenStore(dir);if e!=nil{t.Fatal(e)}
  if e=s.CreateBucket("b");e!=nil{t.Fatal(e)}
  want:=df152Pool(80,120);keys:=make([]string,0,len(want));for k:=range want{keys=append(keys,k)};slices.Sort(keys)
  for _,k:=range keys{if _,e=s.PutObject("b",k,want[k],"",nil);e!=nil{t.Fatal(e)}}
  pol:=defaultServeOptimizePolicy();pol.Profile="archive"
  opt:=func() OptimizeReport{r,e:=s.AuthorityOptimize(t.Context(),pol);if e!=nil||r.Failed!=0{t.Fatal("native optimize",e,r.Failed)};return r}
  opt();s.sealSegments();if e=s.Close();e!=nil{t.Fatal(e)}
  if _,e=gcCollect(dir,true);e!=nil{t.Fatal(e)}
  c:=defaultCompactOptions();c.MinBytes=1;if _,e=compactStore(dir,c);e!=nil{t.Fatal(e)}
  if _,e=repackStore(dir,repackOptions{TargetBytes:defaultPackTargetBytes,MaxLivePercent:100,Compress:true,Recompress:true});e!=nil{t.Fatal(e)}
  s,e=OpenStore(dir);if e!=nil{t.Fatal(e)};opt()
  r:=rand.New(rand.NewPCG(seed,152));for _,k:=range keys{if r.IntN(2)==0{if e=s.DeleteObject("b",k);e!=nil{t.Fatal(e)};delete(want,k)}}
  s.maintPruneHistory(0)
  calls,visits,unique,waiting:=0,0,0,0
  probeDeadBlockers1517=func(v,u,w int){calls++;visits+=v;unique+=u;waiting+=w}
  res:=opt();probeDeadBlockers1517=nil
  t.Logf("block1517 seed=%d calls=%d visits=%d unique=%d blocker_records=%d waiting=%d changes=%d",seed,calls,visits,unique,waiting,res.Waiting,len(res.Changes))
  exact:=func(){for k,w:=range want{_,b,e:=s.GetObject("b",k);if e!=nil||!bytes.Equal(b,w){t.Fatal("exact",k,e)}};v,e:=s.Verify(true);if e!=nil||!v.OK(){t.Fatal("deep",e,v.Issues)}}
  exact();if e=s.Close();e!=nil{t.Fatal(e)}
  if _,e=gcCollect(dir,true);e!=nil{t.Fatal(e)}
  if _,e=repackStore(dir,repackOptions{TargetBytes:defaultPackTargetBytes,MaxLivePercent:100,Compress:true});e!=nil{t.Fatal(e)}
  if _,e=compactStore(dir,c);e!=nil{t.Fatal(e)};if _,e=gcCollect(dir,true);e!=nil{t.Fatal(e)}
  s,e=OpenStore(dir);if e!=nil{t.Fatal(e)};after:=opt()
  if after.Waiting!=0{t.Logf("still waiting after collection seed=%d %d",seed,after.Waiting)}
  exact();s.Close()
 }
}
