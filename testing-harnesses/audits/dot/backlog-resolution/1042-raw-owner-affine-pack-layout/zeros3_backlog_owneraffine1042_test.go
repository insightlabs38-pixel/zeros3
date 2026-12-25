package main

import(
 "bytes"
 "crypto/sha256"
 "fmt"
 "os"
 "path/filepath"
 "sort"
 "testing"
 "time"
)
type ownerrec1042 struct{key [32]byte;first int;mask uint8}
func TestBacklogOwnerAffine1042(t *testing.T){
 root:=os.Getenv("ZEROS3_BACKLOG_1042_ROOT")
 sources:=[][]string{
  {"wholetrace47/corpus/410606201f1b97f87b007ecedd0cd6629031b185.go.txt","wholetrace47/corpus/8ac0aa78d7a14b41367e2120a29530ae62e2fdc3.go.txt"},
  {"wholetrace47/corpus/8ac0aa78d7a14b41367e2120a29530ae62e2fdc3.go.txt","wholetrace47/corpus/6a8f18084021014b79f5b379c56c77554baa746e.go.txt"},
  {"elf116-corpus/rg-14.1.1.elf","elf116-corpus/rg-15.0.0.elf"},
  {"dex111-corpus/kiss-228.dex","dex111-corpus/calendar-23.dex"},
 }
 data:=map[[32]byte][]byte{};masks:=map[[32]byte]uint8{};streams:=make([][][32]byte,len(sources))
 for i,fs:=range sources{for _,f:=range fs{
  b,e:=os.ReadFile(filepath.Join(root,f));if e!=nil{t.Fatal(e)}
  n:=min(len(b),2<<20);b=b[(len(b)-n)/3:][:n]
  id:=sha256.Sum256(b);o,at:=buildCut(id,b,f);if o.how!=buildChunks{t.Fatal("native source chunks")}
  for _,x:=range at{d:=b[x.off:x.off+x.n];if sha256.Sum256(d)!=x.sum{t.Fatal("native chunk identity")};data[x.sum]=d;masks[x.sum]|=1<<i;streams[i]=append(streams[i],x.sum)}
 }}
 var arrival []ownerrec1042;seen:=map[[32]byte]bool{}
 for j:=0;;j++{more:=false;for i,s:=range streams{if j<len(s){more=true;k:=s[j];if !seen[k]{seen[k]=true;arrival=append(arrival,ownerrec1042{k,i,masks[k]})}}};if !more{break}}
 if len(arrival)!=len(data){t.Fatal("all unique records")}
 var ex [4]int64;var shared int64;for k,b:=range data{mask:=masks[k];if mask&(mask-1)==0{for i:=range ex{if mask==1<<i{ex[i]+=int64(len(b))}}}else{shared+=int64(len(b))}}
 if shared==0{t.Fatal("shared corpus missing")}
 for _,target:=range []int64{1<<20,4<<20}{
  for _,mode:=range []string{"global","first-owner","final-owner"}{
   t.Run(fmt.Sprintf("%d-%s",target,mode),func(t *testing.T){
    s,e:=OpenStore(t.TempDir());if e!=nil{t.Fatal(e)};defer s.Close()
    var group=map[int][]compactCandidate{};logical:=map[int]int64{};verified:=map[[32]byte]bool{}
    var physical,stageNs int64;var packs,pure int;var reclaim [4]int64;var groupPeak int
    flush:=func(g int){batch:=group[g];if len(batch)==0{return};st:=time.Now();p,entries,e:=s.stagePack(tierWarm,batch,func(k [32]byte)([]byte,error){b,ok:=data[k];if !ok{return nil,fmt.Errorf("owned input missing")};return b,nil},func(_ compactCandidate,e error)error{return e},nil);stageNs+=time.Since(st).Nanoseconds();if e!=nil{t.Fatal(e)}
     fi,e:=os.Stat(p);if e!=nil{t.Fatal(e)};mask:=uint8(0);n:=0;_,_,e=verifyPackFileWhile(p,func(ent packEntry,b,stored []byte)bool{if orig,ok:=data[ent.sha];!ok||!bytes.Equal(orig,b)||verified[ent.sha]{t.Error("native whole pack exact");return false};verified[ent.sha]=true;mask|=masks[ent.sha];n++;return true})
     if e!=nil||n!=len(entries)||n!=len(batch){t.Fatal("pack proof",e,n,len(batch))};packs++;physical+=fi.Size();if mask&(mask-1)==0{pure++;for i:=range reclaim{if mask==1<<i{reclaim[i]+=fi.Size()}}};if e=os.Remove(p);e!=nil{t.Fatal(e)};delete(group,g);delete(logical,g)
    }
    for _,r:=range arrival{
     g:=0;if mode=="first-owner"{g=r.first}else if mode=="final-owner"{g=4;if r.mask&(r.mask-1)==0{for i:=range ex{if r.mask==1<<i{g=i}}}}
     b:=data[r.key];group[g]=append(group[g],compactCandidate{sum:r.key,size:int64(len(b))});logical[g]+=int64(len(b));groupPeak=max(groupPeak,len(group));if logical[g]>=target{flush(g)}
    }
    // Deterministic tail flush; no simulated owner data deletion.
    var gs []int;for g:=range group{gs=append(gs,g)};sort.Ints(gs);for _,g:=range gs{flush(g)}
    if len(verified)!=len(data){t.Fatal("global record set")}
    var all int64;for _,b:=range data{all+=int64(len(b))}
    t.Logf("owneraffine1042 target=%d mode=%s chunks=%d logical=%d shared=%d packs=%d pure=%d physical=%d hypothetical_exclusive=%v wholepack_reclaim=%v open_group_peak=%d stage_ns=%d",target,mode,len(data),all,shared,packs,pure,physical,ex,reclaim,groupPeak,stageNs)
   })
  }
 }
}
