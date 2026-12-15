package main

import (
 "bytes"
 "crypto/sha256"
 "fmt"
 "os"
 "path/filepath"
 "runtime"
 "testing"
 "time"
)

var ma3938Mode, ma3938Reads, ma3938ReadBytes int

type ma3938Reader struct{ *os.File }
func (r ma3938Reader) ReadAt(p []byte,off int64)(int,error){
 n,e:=r.File.ReadAt(p,off);ma3938Reads++;ma3938ReadBytes+=n;return n,e
}

func TestMA3938VerifyPack(t *testing.T){
 defer func(){ma3938Mode,ma3938Reads,ma3938ReadBytes=0,0,0}()
 for _,n:=range []int{80,1536}{
  t.Run(fmt.Sprint(n),func(t *testing.T){
   dir:=t.TempDir()
   s,e:=OpenStore(dir);mustOK(t,e)
   defer s.Close()
   secret:=sha256.Sum256([]byte("MA3938 metadata page fixture"))
   mustOK(t,os.WriteFile(filepath.Join(dir,"journal","metadata-page-key"),secret[:],0600))
   s.writeMetadataPages=true
   mustOK(t,s.CreateBucket("b"))
   for i:=range n{
     key:=fmt.Sprintf("set%03d/%s/%05d",i/64,bytes.Repeat([]byte{'w'},min(n/8,96)),i)
     _,e:=s.PutObject("b",key,[]byte("same fixture bytes"),"text/plain",nil);mustOK(t,e)
   }
   mustOK(t,s.nsConsolidate(true))
   ma3938Mode=0
   want,e:=s.verifyMetadataPages();mustOK(t,e)
   if want.Rows!=uint64(n)||want.Pages<2 {t.Fatalf("fixture not multipage: %+v",want)}
   nround:=7;if testRace{nround=1}
   for j:=range nround{
     for a:=range 4{
       m:=(a+j)%4
       ma3938Mode,ma3938Reads,ma3938ReadBytes=m,0,0
       var before,after runtime.MemStats
       runtime.ReadMemStats(&before)
       clock:=time.Now();got,e:=s.verifyMetadataPages();ns:=time.Since(clock).Nanoseconds()
       runtime.ReadMemStats(&after)
       mustOK(t,e)
       if got!=want{t.Fatalf("verifier report differs: %+v vs %+v",got,want)}
       if ma3938ReadBytes!=int(got.Bytes)-len(metadataArchiveMagic)-metadataArchiveFooter{t.Fatalf("first pass byte coverage: %d archive=%d",ma3938ReadBytes,got.Bytes)}
       if m&2==0&&ma3938Reads!=2*got.Pages{t.Fatal("direct control no longer reads contiguous frame header and body separately")}
       t.Logf("MA3938 price rows=%d pages=%d archive=%d round=%d arm=%d firstreads=%d bytes=%d ns=%d alloc=%d calls=%d",n,got.Pages,got.Bytes,j,m,ma3938Reads,ma3938ReadBytes,ns,after.TotalAlloc-before.TotalAlloc,after.Mallocs-before.Mallocs)
     }
   }
   t.Logf("MA3938 exact: %d real checkpoint rows and authenticated archive",n)
  })
 }
}
