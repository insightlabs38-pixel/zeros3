from pathlib import Path
s=Path("ma878/src/ma878_test.go").read_text().replace("ma878","ma882").replace("MA878","MA882")
s=s.replace("TestMA882CurrentAndRecompressedStorage","TestMA882BoundedRepackPayback")
s=s.replace("[]int{4096}","[]int{16384}").replace('[]string{"cdc", "future-price", "current-price"}','[]string{"cdc", "future-price"}')
a='''report("full")'''
assert s.count(a)==1
b=a+'''
     l.offline(func(){
      var totalWritten int64
      for pass:=1;pass<=6;pass++ {
       rr,e:=repackStore(l.dir,repackOptions{TargetBytes:defaultPackTargetBytes,MaxLivePercent:100,MaxSourcePacks:1,Compress:true,Recompress:true,KeepUnchanged:true,MinBenefit:.01})
       mustOK(t,e)
       if !rr.LiveSetOK || rr.PacksSelected>1 {t.Fatalf("bounded repack selected %d packs, live set %v",rr.PacksSelected,rr.LiveSetOK)}
       totalWritten+=rr.BytesWritten
       z:=ma882TotalFiles(t,l.dir)
       t.Logf("MA882 budget family=%s mode=%s pass=%d selected=%d rewritten=%d kept=%d wrote=%d deleted=%d cumulative_write=%d ext4=%d",fam,mode,pass,rr.PacksSelected,rr.PacksRewritten,rr.PacksKeptUnchanged,rr.BytesWritten,rr.BytesDeleted,totalWritten,z.blocks)
       if rr.PacksRewritten==0 {break}
      }
     })
     l.exact("bounded endpoint")
     l.verifyOK("bounded endpoint")
     report("bounded")'''
s=s.replace(a,b,1)
Path("ma882/src/ma882_test.go").write_text(s)
