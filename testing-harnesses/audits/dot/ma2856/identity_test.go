package main

import (
 "bytes"
 "crypto/sha256"
 "fmt"
 "os"
 "path/filepath"
 "runtime"
 "strings"
 "testing"
 "time"
)

func TestMA2856ExactIdentity(t *testing.T) {
 root:=os.Getenv("MA2856_FIXTURE")
 if root==""{t.Skip("native pack fixtures absent")}
 files,e:=listPackInventory(root,storeFormatVersionTiers-1);mustOK(t,e)
 if len(files)!=32{t.Fatal("wrong archive inventory",len(files))}
 var scratch [max(packHeaderSize,packFooterSize)]byte
 eq:=func(p []byte, size int64){
  t.Helper()
  x,e:=readPackIndexIdentity(bytes.NewReader(p),size)
  y,f:=ma2856ReadIdentity(bytes.NewReader(p),size,&scratch)
  if x!=y||fmt.Sprint(e)!=fmt.Sprint(f){t.Fatalf("different decoding outcome %#v %#v %v %v",x,y,e,f)}
 }
 for _,f:=range files{
  body,e:=os.ReadFile(f.path);mustOK(t,e)
  eq(body,int64(len(body)))
  eq(body[:len(body)-2],int64(len(body)))
  eq(body[:4],int64(len(body)))
  eq(body,8)
  for _,i:=range []int{0,4,6,len(body)-packFooterSize,len(body)-1}{
   body[i]^=1;eq(body,int64(len(body)));body[i]^=1
  }
 }
 useLooseLayout(t,"build immutable V1 probe")
 for _,v2:=range []bool{false,true}{
 t.Run(fmt.Sprint(v2),func(t *testing.T){
  if !v2 {t.Setenv("ZEROS3_PACK_FORMAT","1")} else {t.Setenv("ZEROS3_PACK_FORMAT","2")}
  dest:=t.TempDir();s,e:=OpenStore(dest);mustOK(t,e)
  if v2{mustOK(t,s.ensureFeature(packHeaderV2Feature))}
  d:=[]byte("native identity scratch audit v1/v2")
  b,e:=s.newPackBuilder(tierHot,nil,1);mustOK(t,e);b.Add(sha256.Sum256(d),d)
  path,_,e:=b.Finish();mustOK(t,e);body,e:=os.ReadFile(path);mustOK(t,e)
  x,e:=readPackIndexIdentity(bytes.NewReader(body),int64(len(body)));mustOK(t,e)
  if x.v2!=v2{t.Fatal("wrong version",x.v2,v2)}
  eq(body,int64(len(body)))
  mustOK(t,s.Close())
 })
 }
}

func TestMA2856IdentityBatch(t *testing.T) {
 if os.Getenv("MA2777_ARCHIVES")==""{t.Skip("release corpus absent")}
 useLooseLayout(t,"seed physical V2 identity audit")
 raw:=ma2777SourceCorpus(t,os.Getenv("MA2777_ARCHIVES"))
 dst:=t.TempDir()
 st,e:=OpenStore(dst);mustOK(t,e);mustOK(t,st.ensureFeature(packHeaderV2Feature))
 dir:=tierPackDir(dst,tierHot);mustOK(t,os.MkdirAll(dir,0755))
 for i:=range 4096{
  p:=raw[64*i:64*(i+1)]
  b,e:=st.newPackBuilder(tierHot,nil,1);mustOK(t,e);b.Add(sha256.Sum256(p),p)
  f,_,e:=b.Finish();mustOK(t,e)
  mustOK(t,os.Rename(f,filepath.Join(dir,fmt.Sprintf("%x",b.sum)+packFileSuffix)))
 }
 mustOK(t,st.Close())
 files,e:=listPackInventory(dst,storeFormatVersionTiers-1);mustOK(t,e)
 if len(files)!=4096{t.Fatal("wrong native file count",len(files))}
 rs:=newLocRunSet(t.TempDir(),"ma2856",false);defer rs.close()
 want:=make([]packIndexIdentity,len(files));sizes:=make([]int64,len(files))
 for i,f:=range files{
  want[i],sizes[i],e=rs.identity(f.t,strings.TrimSuffix(f.name,packFileSuffix),f.path);mustOK(t,e)
 }
 for _,mode:=range []string{"warm","fresh-identity"}{
  for pair:=range 7 {
   for order:=range 3{
    arm:=(pair+order)%3
    runtime.GC()
    var a,z runtime.MemStats;runtime.ReadMemStats(&a)
    c,w:=df72CPU(),time.Now()
    for rep:=range 3{
     if mode=="fresh-identity"{rs.ident=make(map[locPackKey]packIndexIdentity)}
     var shared [max(packHeaderSize,packFooterSize)]byte
     for i,f:=range files {
      id:=strings.TrimSuffix(f.name,packFileSuffix)
      var v packIndexIdentity;var sz int64;var err error
      switch arm{
      case 0: v,sz,err=rs.identity(f.t,id,f.path)
      case 1: var scratch [max(packHeaderSize,packFooterSize)]byte;v,sz,err=rs.ma2856Identity(f.t,id,f.path,&scratch)
      case 2: v,sz,err=rs.ma2856Identity(f.t,id,f.path,&shared)
      }
      if err!=nil||v!=want[i]||sz!=sizes[i]{t.Fatalf("pack identity differs rep=%d pack=%d err=%v",rep,i,err)}
     }
    }
    cpu,wall:=df72CPU()-c,time.Since(w);runtime.ReadMemStats(&z)
    t.Logf("MA2856 mode=%s pair=%d arm=%s cpu=%d wall=%d alloc=%d mallocs=%d",mode,pair,[]string{"stock","one","shared"}[arm],cpu.Nanoseconds(),wall.Nanoseconds(),z.TotalAlloc-a.TotalAlloc,z.Mallocs-a.Mallocs)
   }
  }
 }
}
