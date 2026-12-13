package main
import("fmt";"slices";"testing")
func TestMA2582HolderRosterIdentity(t *testing.T){
 for _,num:=range []int{0,1,32,128,1000}{
  jobs:=make([]*dirSyncJob,num)
  missing,previous:=map[string]bool{},map[string]bool{}
  for j:=range jobs{
   job:=&dirSyncJob{plan:syncPlan{offsetBySHA:map[string]int64{}}}
   jobs[j]=job
   for i:=range 24{
    var id string
    if i%3==0{id=fmt.Sprintf("shared-%d-%d",j%37,i)}else{id=fmt.Sprintf("private-%d-%d",j,i)}
    job.plan.unique=append(job.plan.unique,syncChunkDescriptor{SHA256:id,Length:int64(101+i)})
    job.plan.offsetBySHA[id]=int64(1024*i)
    if i%5!=0{missing[id]=true}
    if i%7==0{previous[id]=true}
   }
  }
  got:=makeDirChunkRoster(jobs,missing,previous)
  var order []syncChunkDescriptor
  want:=map[string][]uint16{}
  for idx,job:=range jobs{
   for _,d:=range job.plan.unique{
    if !missing[d.SHA256]||previous[d.SHA256]{continue}
    if len(want[d.SHA256])==0{order=append(order,d)}
    want[d.SHA256]=append(want[d.SHA256],uint16(idx))
   }
  }
  if !slices.Equal(order,got.want){t.Fatal("unique wanted order differs",num)}
  for _,d:=range order{
   if !slices.Equal(want[d.SHA256],got.files(d.SHA256)){t.Fatal("exact source holder order differs")}
  }
  if got.files("never offered")!=nil{t.Fatal("missing key resolved")}
  t.Logf("MA2582 jobs=%d digests=%d holder_refs=%d index_bytes=%d",num,len(order),len(got.holder),len(got.start)*4+len(got.holder)*2)
 }
}
