package main
import("fmt";"os";"path/filepath";"slices";"testing")
func TestMA2588DirectoryProspectiveAdmission(t *testing.T){
 dir:=t.TempDir()
 const cap=1024
 sizes:=[]int{1023,1024,0,2048,512,-1,512,513,1023,0}
 jobs:=make([]dirSyncJob,len(sizes))
 for i,n:=range sizes{
  p:=filepath.Join(dir,fmt.Sprintf("f%02d",i))
  if n>=0{mustOK(t,os.WriteFile(p,make([]byte,n),0600))}
  jobs[i].cfg.LocalPath=p
 }
 for _,width:=range []int{2,32}{
  for i:=range jobs{
   jobs[i].done=false;jobs[i].solo=false;jobs[i].err=nil;jobs[i].before=nil
  }
  var counts []int
  var order []*dirSyncJob
  for j:=0;j<len(jobs);{
   w,next:=nextDirSyncWindow(jobs,j,width,cap)
   if next<=j||len(w.jobs)>width{t.Fatal("partition did not make bounded progress",j,next)}
   charged:=int64(0)
   for _,job:=range w.jobs{
    if job.done{continue}
    if job.before==nil{t.Fatal("missing preflight snapshot")}
    if job.solo{if len(w.jobs)!=1{t.Fatal("oversized source shares a window")};continue}
    charged+=job.before.Size()
   }
   if charged>cap{t.Fatal("ordinary file budget exceeded",charged)}
   order=append(order,w.jobs...)
   counts=append(counts,len(w.jobs));j=next
  }
  want:=make([]*dirSyncJob,len(jobs));for i:=range jobs{want[i]=&jobs[i]}
  if !slices.Equal(want,order)||!jobs[3].solo||jobs[1].solo||!jobs[5].done||jobs[5].err==nil{t.Fatal("source selection changed")}
  t.Logf("MA2588 width=%d windows=%v total=%d",width,counts,len(order))
 }
}
