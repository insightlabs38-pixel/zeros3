from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text().replace("func TestMA3238ActualLooseExpiryReclaim(t *testing.T) {","func ma3245Reclaim(t *testing.T,target int64) {")
s=s.replace("\taged := now.Add(-time.Hour)\n","",1)
i=s.index("\tvar blocksBefore, strictDeadBytes")
j=s.index("\tif !r.LiveSetOK",i) if "\tif !r.LiveSetOK" in s[i:] else s.index("\tif r.ExpiredUploads",i)
s=s[:i]+'''  mustOK(t,s.Close())
  s=nil
  prep:=defaultCompactOptions()
  prep.TargetBytes,prep.MinBytes=target,1
  _,e=compactStore(dir,prep)
  mustOK(t,e)
  s=b4OpenMaint(t,dir)
  blocksBefore,packsBefore:=ma3245PackBlocks(t,s)
  for sha:=range group{
    loc,ok:=s.packLookup(sha)
    if !ok||s.packSnap().packs[loc.pack].open{t.Fatal("fixture not sealed",sha)}
  }
  opt:=b4Opts()
  opt.MaxSourcePacks=8
  opt.MultipartExpiry=&multipartExpiryRule{Bucket:"b",Prefix:"pending",Days:1}
  r,e:=s.maintainOnline(t.Context(),opt)
  mustOK(t,e)
'''+s[j:]
start=s.index("\tif r.ExpiredUploads")
end=s.index("\tmustOK(t, s.Close())",start)
s=s[:start]+'''  if r.ExpiredUploads!=16||!r.LiveSetOK||r.PacksRetired==0{
    t.Fatalf("packed maintenance witnesses: %+v",r)
  }
'''+s[end:]
i=s.index("\tvar remain int64");j=s.index("\tif p, e := s.ListPartsPage",i)
s=s[:i]+'''  remain,packsAfter:=ma3245PackBlocks(t,s)
  if remain>=blocksBefore{t.Fatal("did not reduce sealed pack blocks",blocksBefore,remain)}
  for sha,want:=range group{
    got,e:=s.casRead(sha)
    if _,life:=keep[sha];life{
      if e!=nil||!bytes.Equal(got,want){t.Fatal("shared chunk lost",e)}
    }else if e==nil{t.Fatal("expired exclusive digest still available")}
  }
'''+s[j:]
i=s.index('\tt.Logf("MA3238')
s=s[:i]+'''  t.Logf("MA3245 exact target=%d physical-before=%d physical-after=%d packs-before=%d packs-after=%d written=%d reclaimed=%d retired=%d",
      target,blocksBefore,remain,packsBefore,packsAfter,r.BytesWritten,r.BytesReclaimed,r.PacksRetired)
}

func ma3245PackBlocks(t *testing.T,s *Store)(int64,int){
    t.Helper()
    var physical int64
    n:=0
    ps:=s.packSnap()
    for i,p:=range ps.packs{
     if p.open||ps.isGone(uint32(i)){continue}
     f,e:=os.Stat(p.path);mustOK(t,e)
     physical+=512*f.Sys().(*syscall.Stat_t).Blocks
     n++
    }
    return physical,n
}

func TestMA3245PackedExpiryReclaim(t *testing.T){
    t.Run("mixed-single-pack",func(t *testing.T){ma3245Reclaim(t,8<<20)})
    t.Run("smaller-multi-pack",func(t *testing.T){ma3245Reclaim(t,256<<10)})
}
'''
b.write_text(s)
