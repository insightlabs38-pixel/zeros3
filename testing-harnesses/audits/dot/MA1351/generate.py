from pathlib import Path
p=Path(__file__).resolve().parent
q=p.parent
t=(q/'ma1348/src/ma1348_primary_price_linux_test.go').read_text()
t=t.replace('TestMA1348PrimaryCarryHoldout','TestMA1351CrossTierPrice')
a='pb, _ := fb07AddRawPack(t, s, b...)'
assert t.count(a)==1
t=t.replace(a,'''builder,e:=s.newPackBuilder(tierCold,nil,len(b));mustOK(t,e)
 for _,data:=range b{builder.Add(sha256.Sum256(data),data)}
 path,cols,e:=builder.Finish();mustOK(t,e)
 pb,e:=s.publishPackExact(tierCold,path,cols,&builder.sum);mustOK(t,e)''')
t=t.replace('opts := repackOptions{','opts := repackOptions{Tier:"cold",')
i=t.index('var effect RepackResult')
j=t.index('\n\t\t})',i)
t=t[:i]+'''mustOK(t,s.Close())
   for _,mode:=range []string{"normal-repack","explicit-cold-destination"}{
     copyDir:=t.TempDir();copyTreeT(t,root,copyDir)
     store,e:=OpenStore(copyDir);mustOK(t,e)
     lscan,e:=store.reachabilityScan(false,nil);mustOK(t,e)
     stageLive:=lscan.liveSet()
     var source packUsage
     for _,row:=range store.packUsagesLive(stageLive){if row.ID==pb.id{source=row;break}}
     if source.ID==""{t.Fatal("source missing")}
     originalPath:=store.packSnap().packs[source.idx].path
     var effect RepackResult
     if mode=="normal-repack"{
       mustOK(t,store.replacePacksLive([]packUsage{source},stageLive,4<<20,opts.encoding(),&effect))
       if effect.RecordsCopied!=80{t.Fatal("ordinary carry did not reuse verified hot copies",effect.RecordsCopied)}
     }else{
       mustOK(t,store.replacePacksToLive([]packUsage{source},stageLive,func([32]byte)tier{return tierCold},4<<20,opts.encoding(),&effect))
       if effect.RecordsCopied!=100{t.Fatal("explicit destination did not carry same-tier copies",effect.RecordsCopied)}
     }
     reclaimed:=effect.BytesDeleted-effect.BytesWritten
     samePack:=mode=="explicit-cold-destination"&&name=="incompressible"&&effect.PacksDeleted==0&&effect.BytesWritten==source.Size
     if samePack{
        _,e:=os.Stat(originalPath);mustOK(t,e)
        reclaimed=0 // byte-identical staged output kept the original pack
     }else{
        if effect.PacksDeleted!=1||effect.BytesDeleted!=source.Size{t.Fatal("retirement mismatch",effect)}
        if _,e:=os.Stat(originalPath);!os.IsNotExist(e){t.Fatal("old source path remains",e)}
     }
     mustOK(t,store.Close())
     after,e:=OpenStore(copyDir);mustOK(t,e)
     vv,e:=after.Verify(true);mustOK(t,e);if !vv.OK(){t.Fatal("fixture verification after")}
     for k,w:=range want{_,g,e:=after.GetObject("b",k);mustOK(t,e);if !bytes.Equal(w,g){t.Fatal("inexact "+k)}}
     mustOK(t,after.Close())
     t.Logf("MA1351 lane=%s mode=%s source_bytes=%d stock=%d native_pick=%t corrected=%d threshold=%.0f corrected_pick=%t copied=%d reclaimed=%d recreated=%d",
      name,mode,source.Size,source.gainOf(fa),picked,source.gainOf(fb),threshold,float64(source.gainOf(fb))>=threshold,effect.RecordsCopied,reclaimed,effect.BytesWritten)
   }
'''+t[j:]
(p/'src/ma1351_primary_price_linux_test.go').write_text(t)
