from pathlib import Path
s=Path("ma869/src/ma869_test.go").read_text().replace("ma869","ma878").replace("MA869","MA878")
s=s.replace('"crypto/sha256"\n','')
s=s.replace('[]int{4096, 16384}','[]int{4096}').replace('[]string{"cdc", "policy", "forced"}','[]string{"cdc", "future-price", "current-price"}')
s=s.replace('mode == "policy"','mode != "cdc"')
s=s.replace("MinSaving: .01}","MinSaving: .01, PriceCurrentStorage: mode==\"current-price\"}")
s=s.replace('MA878 policy family=%s block=%d admitted=%d candidates=%d cdc=%d added=%d','MA878 policy family=%s block=%d mode=%s model=%s admitted=%d candidates=%d cdc=%d added=%d').replace('fam, sz, p.Admitted','fam, sz, mode, p.StorageCostModel, p.Admitted')
s=s.replace("authority=%d\",","authority=%d raw=%d compressed=%d packed_live=%d packed_dead=%d\",")
s=s.replace("s.ChunkStoreFileBytes, a.Records)","s.ChunkStoreFileBytes, a.Records,s.PackedRawRecords,s.PackedCompressedRecs,s.PackedLiveBytes,s.PackedDeadBytes)")
i=s.index('if mode == "forced"'); j=s.index('l.reclaim()',i)
s=s[:i]+s[j:]
i=s.index('for _, key := range tags[:2]')
j=s.index('\n\t\t\t\t})',i)
s=s[:i]+'''l.offline(func(){
      rr,e:=repackStore(l.dir,repackOptions{TargetBytes:defaultPackTargetBytes,MaxLivePercent:100,Compress:true,Recompress:true,KeepUnchanged:true})
      mustOK(t,e)
      t.Logf("MA878 recompress family=%s mode=%s selected=%d rewritten=%d kept=%d",fam,mode,rr.PacksSelected,rr.PacksRewritten,rr.PacksKeptUnchanged)
      if _,e=gcCollect(l.dir,true);e!=nil{t.Fatal(e)}
     })
     l.exact("all retained after cold recompress")
     l.verifyOK("after explicit cold recompress")
     report("cold")
     for _,key:=range tags[:2] {
      mustOK(t,l.s.DeleteObject("b",key))
      payload-=int64(len(l.want[key]))
      delete(l.want,key)
     }
     keep:=0
     hp,e:=l.s.PlanHistoryPrune(historyPruneOptions{Bucket:"b",KeepLast:&keep});mustOK(t,e)
     if hp.HistoricalSelected!=2 {t.Fatalf("expected two old roots, planned %d",hp.HistoricalSelected)}
     mustOK(t,l.s.ApplyHistoryPrune(&hp))
     if hp.VersionsPruned!=2 {t.Fatalf("expected two actual history removals, got %d",hp.VersionsPruned)}
     l.reclaim()
     l.offline(func(){
      _,e:=repackStore(l.dir,repackOptions{TargetBytes:defaultPackTargetBytes,MaxLivePercent:100,Compress:true,Recompress:true,KeepUnchanged:true}); mustOK(t,e)
      if _,e=gcCollect(l.dir,true);e!=nil{t.Fatal(e)}
     })
     l.exact("after cold retained root expiration")
     l.verifyOK("retained after cold reclamation")
     report("latest-cold")'''+s[j:]
s=s[:s.index("func repSCsstRecipeAuditMA878(")]
s=s.replace("TestMA878VersionedSSTStorage","TestMA878CurrentAndRecompressedStorage")
assert 'PriceCurrentStorage:' in s and 'PackedRawRecords' in s and 'repSCsstRecipeAudit' not in s
Path("ma878/src/ma878_test.go").write_text(s)
