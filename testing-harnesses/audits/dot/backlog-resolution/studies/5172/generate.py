from pathlib import Path
import hashlib,sys
p=Path(sys.argv[1]);b=p.read_bytes();assert hashlib.sha256(b).hexdigest()=='e19df115388ced36161803b50d2adf70b03bb9933c6b726d06f4868729ccd26f'
s=b.decode().replace('5157','5172').replace('TestRetiredRecordPackHints5172','TestRetiredRecordGraphUsage5172')
s=s.replace('"crypto/sha256"','"crypto/sha256"\n"context"')
s=s.replace('OpenStore(t.TempDir())','openStoreWith(t.TempDir(),true,nsCheckpointDefault(),true)')
needle='s.sealSegments()\n\tfor stage := 0; stage < 2; stage++ {'
assert s.count(needle)==1
s=s.replace(needle,'''s.sealSegments()
    graphPass:=func(label string)([]packUsage,bool){
      full0,delta0:=graphUsageFull.Load(),graphUsageDeltas.Load();var m0,m1 runtime.MemStats
      runtime.ReadMemStats(&m0);start:=time.Now()
      rep,e:=s.maintainOnline(context.Background(),MaintOptions{TargetBytes:1<<20,Wait:time.Second,reuse:true})
      must(e);elapsed:=time.Since(start);runtime.ReadMemStats(&m1)
      if !rep.LiveSetOK||rep.Error!=""||rep.Deferred!=""||rep.PacksWritten!=0||rep.BytesReclaimed!=0{t.Fatal("unexpected mark-only result",rep.GraphMark,rep.Deferred,rep.Error,rep.PacksWritten,rep.BytesReclaimed)}
      has:=s.usage!=nil&&s.graph!=nil
      t.Logf("graph_pass=%s graph_mark=%s graph_usage=%v full=%d delta=%d wall_ms=%.3f alloc=%d",label,rep.GraphMark,has,graphUsageFull.Load()-full0,graphUsageDeltas.Load()-delta0,float64(elapsed.Microseconds())/1000,m1.TotalAlloc-m0.TotalAlloc)
      if !has{return nil,false}
      return usagesFromCounts(s.usage.st,s.usage.counts),true
    }
    graphPrev,graphOK:=graphPass("initial")
    for stage:=0;stage<2;stage++{''')
needle='_, e = s.CaptureDelete(cap.Series)\n\t\t\tmust(e)'
assert s.count(needle)==1
s=s.replace(needle,needle+'\n graphPrev,graphOK=graphPass("capture-release")')
needle='gens, e := s.RecordsGenerations(target.ID)';assert s.count(needle)==1
s=s.replace(needle,'''if graphOK{
        if len(graphPrev)!=len(preUses){t.Fatal("old graph usage pack count")}
        for _,u:=range graphPrev{if prior,ok:=old[[2]string{u.Tier,u.ID}];!ok||prior!=u.DeadBytes{t.Fatal("old graph usage differs",u.ID,u.DeadBytes,prior)}}
      }
      '''+needle)
needle='postTime := time.Since(t0)';assert s.count(needle)==1
s=s.replace(needle,'''postTime := time.Since(t0)
      currentGraph,okGraph:=graphPass(fmt.Sprintf("retirement-%d",stage))
      if okGraph{
        if len(currentGraph)!=len(postUses){t.Fatal("current graph usage count")}
        postMap:=map[[2]string]packUsage{};for _,u:=range postUses{postMap[[2]string{u.Tier,u.ID}]=u}
        for _,u:=range currentGraph{v,ok:=postMap[[2]string{u.Tier,u.ID}];if !ok||u.LiveBytes!=v.LiveBytes||u.DeadBytes!=v.DeadBytes||u.LiveRecords!=v.LiveRecords||u.LiveLogicalBytes!=v.LiveLogicalBytes{t.Fatal("current graph usage differs",u.ID,u.LiveBytes,v.LiveBytes,u.DeadBytes,v.DeadBytes)}}
      }
      graphPrev,graphOK=currentGraph,okGraph
''')
Path(sys.argv[2]).write_text(s)
