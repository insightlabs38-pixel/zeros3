package main

import (
 "encoding/hex"
 "fmt"
 "io/fs"
 "math/rand"
 "os"
 "path/filepath"
 "slices"
 "testing"
 "time"
)
type price104 struct {raw, page, sealed int64; rawLogical, pageLogical int64; files int}
func bytes104(root string)price104{
 dir:=filepath.Join(root,"journal")
 out:=price104{}
 files:=func(path string)(logical,alloc int64,count int){
  filepath.WalkDir(path,func(p string,d fs.DirEntry,e error)error{
   if e!=nil||d==nil||d.IsDir(){return nil}
   if st,e:=d.Info();e==nil{logical+=st.Size();alloc+=allocatedBytes(p);count++}
   return nil
  })
  return
 }
 log:=filepath.Join(dir,"visibility.log")
 if st,e:=os.Stat(log);e==nil{out.rawLogical=st.Size();out.raw=allocatedBytes(log)}
 out.pageLogical,out.page,out.files=files(filepath.Join(dir,journalPartPagesDir))
 _,out.sealed,_=files(filepath.Join(dir,journalHistoryDir))
 return out
}
func TestLR104RecipeModelAndSingleUse(t *testing.T){
 oldPub:=nsPublishFloor;nsPublishFloor=1;defer func(){nsPublishFloor=oldPub}()
 rng:=rand.New(rand.NewSource(764104))
 common:=make([]byte,11<<20);_,_=rng.Read(common)
 mix:=func(kind string,i int)[]byte{
  b:=slices.Clone(common)
  if kind=="overlap"&&i>0{_,_=rand.New(rand.NewSource(int64(80231+i))).Read(b[len(b)-513027:])}
  if (kind=="distinct"||kind=="unique-once")&&i>0{_,_=rand.New(rand.NewSource(int64(80231+i))).Read(b)}
  return b
 }
 for _,kind:=range []string{"repeat","overlap","distinct","unique-once"}{
  for _,arm:=range []struct{name string;mode,j2 bool}{{"v1-inline-seal",false,false},{"j2-inline",false,true},{"j2-pages",true,true}}{
   t.Run(kind+"-"+arm.name,func(t *testing.T){
    mode:=arm.mode
    if arm.j2{t.Setenv("ZEROS3_JOURNAL_FORMAT","j2")}else{t.Setenv("ZEROS3_JOURNAL_FORMAT","")}
    if kind!="unique-once"&&!arm.j2{return};if kind!="unique-once"&&arm.mode{return}
    root:=t.TempDir()
    s,e:=OpenStore(root);if e!=nil{t.Fatal(e)}
    const bucket="recipes"
    if e=s.CreateBucket(bucket);e!=nil{t.Fatal(e)}
    const recipes=12
    var pool []ingestResult
    for j:=range recipes{
     key:=fmt.Sprintf("seed-%02d",j)
     id,e:=s.CreateMultipartUpload(bucket,key,"text/plain",nil);if e!=nil{t.Fatal(e)}
     _,e=s.UploadPart(bucket,key,id,1,mix(kind,j));if e!=nil{t.Fatal(e)}
     pp,e:=s.ListParts(bucket,key,id);if e!=nil{t.Fatal(e)}
     p:=pp[0];hash,e:=hex.DecodeString(p.etag);if e!=nil{t.Fatal(e)}
     if len(p.chunks)<journalPartPageMin{t.Fatal("fixture must qualify for pages",len(p.chunks))}
     g:=ingestResult{size:p.size,chunks:p.chunks};copy(g.etagMD5[:],hash);pool=append(pool,g)
    }
    s.sealSegments()
    if mode {if e=s.enableMultipartPages();e!=nil{t.Fatal(e)}}
    id,e:=s.CreateMultipartUpload(bucket,"target","text/plain",nil);if e!=nil{t.Fatal(e)}
    before:=bytes104(root)
    now:=time.Now()
    n:=72
    if kind=="unique-once"{n=12}
    if arm.j2&&!mode {measureRecipe104(t,kind,pool,n)}
    for j:=range n {
     if _,e=s.commitPart(bucket,"target",id,j%7+1,pool[j%recipes]);e!=nil{t.Fatal(e)}
    }
    mutate:=time.Since(now)
    after:=bytes104(root)
    if _,e=s.PutObject(bucket,"checkpoint-anchor",[]byte("tiny anchor"),"text/plain",nil);e!=nil{t.Fatal(e)}
    s.nsKick();s.ns.wg.Wait()
    var seal SealReport
    if !arm.j2&&s.ns.gen!=nil&&s.ns.gen.meta.Published{
     seal,e=s.sealJournal(sealOptions{min:1});if e!=nil{t.Fatal(e)}
    }
    done:=bytes104(root)
    if e=s.Close();e!=nil{t.Fatal(e)}
    var verify [3]int64
    for j:=range verify{
     now:=time.Now()
     s,e=OpenStoreShared(root);verify[j]=time.Since(now).Nanoseconds()
     if e!=nil{t.Fatal(e)}
     parts,e:=s.ListParts(bucket,"target",id);if e!=nil||len(parts)!=7{t.Fatal("replay lost parts",e)}
     for i,p:=range parts{
      idx:=i; for idx+7<n{idx+=7}
      if !slices.Equal(p.chunks,pool[idx%recipes].chunks)||p.size!=pool[idx%recipes].size{t.Fatal("changed replay refs")}
     }
     if e=s.Close();e!=nil{t.Fatal(e)}
    }
    fmt.Printf("LR104FOOT %s %s %d %d %d %d %d %d %d %d %d %d %d %d %d\n",kind,arm.name,mutate.Nanoseconds(),after.rawLogical-before.rawLogical,after.raw-before.raw,after.pageLogical-before.pageLogical,after.page-before.page,after.files-before.files,done.raw,done.page,done.sealed,seal.SealedEnd,verify[0],verify[1],verify[2])
   })
  }
 }
}
