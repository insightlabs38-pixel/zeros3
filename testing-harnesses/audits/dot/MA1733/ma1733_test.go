package main
import(
 "bytes"
 "os"
 "testing"
)
func TestMA1733VerifiedRawIndexIsIdentical(t *testing.T){
 g1CDCSpecific(t,"layout")
 df56Writer(t,false)
 t.Setenv("ZEROS3_JOURNAL_FORMAT","j1")
 oldSeg,oldLog:=smallObjectSegments,remoteRawBlockLog
 smallObjectSegments=false
 defer func(){smallObjectSegments,remoteRawBlockLog=oldSeg,oldLog}()
 runs:=0
 for _,rev:=range []string{"rev0","rev2"}{
  data,e:=os.ReadFile("../tmp/"+rev+".zip");mustOK(t,e)
  s,e:=OpenStore(t.TempDir());mustOK(t,e)
  mustOK(t,s.CreateBucket("b"))
  _,e=s.PutObject("b","archive",data,"application/zip",nil);mustOK(t,e)
  rr,e:=s.reachabilityScan(false,nil);mustOK(t,e)
  _,e=s.compactLive(rr.liveSet(),compactOptions{Tier:tierHot,TargetBytes:1<<20,MinBytes:1,PackSmall:true});mustOK(t,e)
  for _,log:=range []uint8{12,14}{
   remoteRawBlockLog=log
   for _,offset:=range []int64{0,4093,16367}{
    nonempty:=0
    for _,p:=range s.packSnap().packs{
     if p.open{continue}
     f,e:=openPack(p.path);mustOK(t,e)
     entries,_,e:=readPackLayout(f,p.size);mustOK(t,e)
     if !allRawEntries(entries){t.Fatal("archive fixture does not cover raw specialization")}
     want,e:=ma1733Incumbent(f,p.size,p.id,offset);mustOK(t,e)
     got,e:=buildRemoteReadIndex(f,p.size,p.id,offset);mustOK(t,e)
     mustOK(t,f.Close())
     if !bytes.Equal(want,got){t.Fatal("raw read index bytes differ")}
     nonempty+=len(got)
    }
    if nonempty==0{t.Fatal("raw codec recognition did not exercise index builder")}
    runs++
   }
  }
  mustOK(t,s.Close())
 }
 t.Logf("MA1733 exact phase sets=%d",runs)
}
