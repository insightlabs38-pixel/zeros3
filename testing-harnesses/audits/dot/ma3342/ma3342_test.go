package main

import (
 "fmt"
 "os"
 "path/filepath"
 "syscall"
 "testing"
 "time"
)

func TestMA3342BothQuietDeadlines(t *testing.T){
 g1CDCSpecific(t,"effect of two simultaneous native maintenance deadlines")
 for _,lead:=range []time.Duration{2*time.Minute,30*time.Minute}{
  t.Run(lead.String(),func(t *testing.T){
   s:=b4OpenMaint(t,t.TempDir())
   defer s.Close()
   mustOK(t,s.CreateBucket("b"))
   want:=map[string][]byte{}
   df85Put(t,s,want,"seed",df72Text(1,2<<10));s.sealSegments()
   opts:=df72TestOpts()
   opts.RecompressRaw=false
   var paths [9]string
   var oldAlloc int64
   func(){
    orig:=smallObjectSegments;smallObjectSegments=false
    defer func(){smallObjectSegments=orig}()
    for i:=range paths{
     body:=make([]byte,1024)
     for j:=range body{body[j]=byte(131*i+9*j)}
     df85Put(t,s,want,fmt.Sprintf("k%02d",i),body)
     paths[i]=s.chunkPath(sha256Sum(body))
     f,e:=os.Lstat(paths[i]);mustOK(t,e)
     if i<8{oldAlloc+=f.Sys().(*syscall.Stat_t).Blocks*512}
    }
   }()
   rec:=packRecHdr(s.packFormatV2())+packIndexEntrySize
   packed:=8*(1024+rec)
   gain:=oldAlloc-packed-segPackCost*(1+packed/max(opts.TargetBytes,1<<20))
   if gain<=0||float64(gain)<archiveMinBenefit*float64(oldAlloc){t.Fatal("fixture cannot pay",gain)}
   rent:=archiveMinBenefit*float64(segMinSealBytes)*segRotateRentHours
   need:=time.Duration(min(rent/float64(gain),24*365*100)*float64(time.Hour))
   now:=time.Now().Truncate(time.Second)
   older:=now.Add(-need+lead)
   for i,p:=range paths{
    when:=older
    if i==8{when=now.Add(-time.Hour)}
    mustOK(t,os.Chtimes(p,when,when))
   }
   st,e:=os.Lstat(paths[0]);mustOK(t,e)
   looseAt:=st.ModTime().Add(need)
   tmpDir:=s.tmpDirs()[0]
   mustOK(t,os.MkdirAll(tmpDir,0o755))
   tmp:=filepath.Join(tmpDir,"cas-ma3342.tmp")
   mustOK(t,os.WriteFile(tmp,[]byte("young standby bytes"),0o644))
   st,e=os.Lstat(tmp);mustOK(t,e)
   tmpAt:=st.ModTime().Add(10*time.Minute+time.Second)
   prior:=maintNow;maintNow=func()time.Time{return now}
   defer func(){maintNow=prior}()
   rep:=df85Pass(t,s,opts)
   idle:=s.maintIdleAt.Load()
   expected:=looseAt
   if tmpAt.Before(expected){expected=tmpAt}
   if rep.LooseDue==nil||!rep.LooseDue.Equal(looseAt)||idle==nil||!idle.due.Equal(expected)||rep.TmpFilesDeleted!=0||rep.LoosePacked!=0{
    var got time.Time
    if idle!=nil{got=idle.due}
    t.Fatalf("bad dual deadline: loose %v want %v, idle %v want %v, packed=%d temp_deleted=%d",rep.LooseDue,looseAt,got,expected,rep.LoosePacked,rep.TmpFilesDeleted)
   }
   contents,e:=os.ReadFile(tmp);mustOK(t,e)
   if string(contents)!="young standby bytes"{t.Fatal("staging content unexpectedly changed")}
   b4Check(t,s,want)
   t.Logf("MA3342 exact temporary_first=%v both_reported_and_saved",tmpAt.Before(looseAt))
  })
 }
}
