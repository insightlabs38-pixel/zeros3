package main

import (
 "archive/tar"
 "bytes"
 "compress/gzip"
 "fmt"
 "io"
 "os"
 "path/filepath"
 "runtime"
 "slices"
 "strings"
 "syscall"
 "testing"
 "time"
)

func ma3048Paths(t *testing.T, archive string) []string {
 t.Helper()
 f,e:=os.Open(archive);if e!=nil{t.Fatal(e)};defer f.Close()
 gz,e:=gzip.NewReader(f);if e!=nil{t.Fatal(e)};defer gz.Close()
 tars:=tar.NewReader(gz)
 var out []string
 for { h,e:=tars.Next();if e==io.EOF{break};if e!=nil{t.Fatal(e)};if h.Typeflag==tar.TypeReg {out=append(out,h.Name)} }
 slices.Sort(out)
 return slices.Compact(out)
}
func ma3048CPU() int64 {
 var r syscall.Rusage
 if syscall.Getrusage(syscall.RUSAGE_SELF,&r)!=nil{panic("rusage")}
 return r.Utime.Nano()+r.Stime.Nano()
}
var ma3048Index *snapshotIndex
var ma3048Check int

func TestMA3048IndexGeometry(t *testing.T){
 paths,e:=filepath.Glob(filepath.Join(os.Getenv("MA2777_ARCHIVES"),"libarchive-*.tar.gz"))
 if e!=nil||len(paths)!=3{t.Fatalf("archive inputs: %v %v",paths,e)}
 checks:=0
 for _,p:=range paths {
 keys:=ma3048Paths(t,p)
 for _,wide:=range []bool{false,true} {
  name:=fmt.Sprintf("%s-wide%t",filepath.Base(p),wide)
  t.Run(name,func(t *testing.T){
   d:=snapshotDescriptorV1{SnapshotFormatVersion:snapshotFormatVersion,SnapshotID:newUUIDv7(),SourceBucket:"b"}
   for c:=0;c<1 || (wide && c<18);c++ {for i,k:=range keys {
    d.Entries=append(d.Entries,snapshotEntryV1{Key:fmt.Sprintf("%02d/%s",c,k), ManifestUUID:fmt.Sprintf("%08x-0000-7000-8000-%012x",c,i), ManifestSHA256:fmt.Sprintf("%064x",c*len(keys)+i)})
   }}
   f,e:=encodeSnapshotDescriptor(d);if e!=nil{t.Fatal(e)}
   d,e=decodeSnapshotDescriptor(f);if e!=nil{t.Fatal(e)}
   a,e:=newSnapshotIndex(d.SnapshotID,d,nil);if e!=nil{t.Fatal(e)}
   b,e:=ma3048NewIndex(d.SnapshotID,d,nil);if e!=nil{t.Fatal(e)}
   if b.cost*100>85*a.cost {t.Fatalf("charge %d %d",a.cost,b.cost)}
   for i,r:=range d.Entries {
    j,ok:=b.find(r.Key)
    if !ok||j!=i||a.manifestAt(i)!=b.manifestAt(j)||a.sums[i]!=b.sums[j] {t.Fatalf("row %d",i)}
    if _,ok=b.find(r.Key+"\x00");ok {t.Fatalf("unexpected match at %d",i)}
    checks+=2
   }
   t.Logf("MA3048 shape=%s rows=%d charge_stock=%d charge_slab=%d",name,len(d.Entries),a.cost,b.cost)
   maker:=[]func(string,snapshotDescriptorV1,os.FileInfo)(*snapshotIndex,error){newSnapshotIndex,ma3048NewIndex}
   rounds:=7
   var toggle bool
   for round:=0;round<rounds;round++ {
    order:=[]int{0,1,0};if toggle{order=[]int{1,0,0}};toggle=!toggle
    for _,arm:=range order {
     ma3048Index=nil;runtime.GC()
     var before,after runtime.MemStats
     runtime.ReadMemStats(&before)
     cpu,start:=ma3048CPU(),time.Now()
     for i:=0;i<20;i++{ma3048Index,e=maker[arm](d.SnapshotID,d,nil);if e!=nil{t.Fatal(e)}}
     cpBuild,wallBuild:=ma3048CPU()-cpu,time.Since(start).Nanoseconds()
     runtime.ReadMemStats(&after)
     idx:=ma3048Index
     cpu,start=ma3048CPU(),time.Now()
     found:=0
     for j:=0;j<196608;j++ {
      i:=(j*48271+round*67)%len(d.Entries)
      k:=d.Entries[i].Key
      if j&3==0 { k="~" }
      h,ok:=idx.find(k)
      if ok{ if h!=i{t.Fatal("match ordinal")};found+=int(idx.manifestAt(h)[35]) }
     }
     cpLookup,wallLookup:=ma3048CPU()-cpu,time.Since(start).Nanoseconds()
     ma3048Check=found
     t.Logf("MA3048 sample shape=%s round=%d arm=%d buildcpu=%d buildwall=%d alloc=%d lookupcpu=%d lookupwall=%d proof=%d",name,round,arm,cpBuild,wallBuild,after.TotalAlloc-before.TotalAlloc,cpLookup,wallLookup,found)
    }
   }
   ma3048Index=nil
  })
 }
 }
 t.Logf("MA3048 exact model lookup and misses=%d",checks)
}

func TestMA3048SignedCompact(t *testing.T){
 ma3048Compact=true;defer func(){ma3048Compact=false}()
 srv,_,cfg,id,done:=fb02SnapshotFixture(t,515);defer done()
 keys:=[]string{"src/k0000","src/k0039","src/k0016","src/k0040","src/k0016Á","src/k0016\x00","src/k00","a","zzz"}
 for _,name:=range []string{"src/q\"","src/α","src/a/b","src/a+ b","src/á","src/"+strings.Repeat("q",511)} {
  if _,e:=srv.store.PutObject("b",name,[]byte(name),"text/plain",nil);e!=nil{t.Fatal(e)}
  keys=append(keys,name)
 }
 snap,e:=createSnapshotRemote(cfg,"b","src");if e!=nil{t.Fatal(e)}
 checked:=0
 for _,sid:=range []string{id,snap.SnapshotID} {
  code,o:=fb02OpenSession(t,cfg,sid);if code!=200{t.Fatalf("open %d",code)}
  for _,k:=range keys {
   ac,a:=fb02SnapshotGet(t,cfg,sid,k,"");bc,b:=fb02SnapshotGet(t,cfg,sid,k,o.Session)
   if ac!=bc||!bytes.Equal(a,b){t.Fatalf("key=%q %d:%s != %d:%s",k,ac,a,bc,b)}
   checked++
  }
  closeSnapshotSession(cfg,o.Session)
 }
 if fb02Sessions(srv)!=0 || srv.snapSessions.bytes!=0 {t.Fatal("close accounting")}
 TestFB02_SnapshotSessionDeletedMidRestore(t)
 TestFB02_SnapshotSessionMissingManifest(t)
 TestFB02_SnapshotSessionCorruptDescriptor(t)
 TestFB02_SnapshotSessionBounds(t)
 TestFB02_SnapshotSessionRestoreDecodesOnce(t)
 t.Logf("MA3048 exact signed describes=%d",checked)
}

func TestMA3048FullSignedOpen(t *testing.T){
 srv,_,cfg,_,end:=fb02SnapshotFixture(t,1);defer end()
 defer func(){ma3048Compact=false}()
 names:=ma3048Paths(t,filepath.Join(os.Getenv("MA2777_ARCHIVES"),"libarchive-3.8.9.tar.gz"))
 for _,width:=range []int{500,len(names),len(names)*14}{
  d:=snapshotDescriptorV1{SnapshotFormatVersion:snapshotFormatVersion,SnapshotID:newUUIDv7(),SourceBucket:"b",CreatedAt:time.Now()}
  for i:=0;i<width;i++{
   k:=fmt.Sprintf("%03d/%s",i/len(names),names[i%len(names)])
   d.Entries=append(d.Entries,snapshotEntryV1{Key:k,ManifestUUID:fmt.Sprintf("%08x-0000-7000-8000-%012x",i,i),ManifestSHA256:fmt.Sprintf("%064x",i)})
  }
  if err:=srv.store.publishSnapshot(d);err!=nil{t.Fatal(err)}
  for pair:=0;pair<7;pair++{
   order:=[3]int{0,1,0};if pair%2!=0{order=[3]int{1,0,0}}
   for _,a:=range order{
    ma3048Compact=a==1
    runtime.GC()
    var b,e runtime.MemStats
    runtime.ReadMemStats(&b)
    cpu,start:=ma3048CPU(),time.Now()
    openStatus,session:=fb02OpenSession(t,cfg,d.SnapshotID)
    if openStatus!=200||session.Entries!=width{t.Fatalf("open %d %+v",openStatus,session)}
    closeSnapshotSession(cfg,session.Session)
    spent,w:=ma3048CPU()-cpu,time.Since(start).Nanoseconds()
    runtime.ReadMemStats(&e)
    t.Logf("MA3048 signed open rows=%d pair=%d arm=%d cpu=%d wall=%d alloc=%d",width,pair,a,spent,w,e.TotalAlloc-b.TotalAlloc)
   }
  }
 }
 t.Log("MA3048 exact signed open receipts=63")
}
