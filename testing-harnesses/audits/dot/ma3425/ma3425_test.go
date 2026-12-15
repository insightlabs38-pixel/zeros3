package main
import(
 "bytes"
 "crypto/sha256"
 "fmt"
 "hash/crc32"
 "os"
 "path/filepath"
 "reflect"
 "runtime"
 "slices"
 "testing"
 "time"
)
func ma3425Segments(v2 bool,n int)(active,sealed []byte){
 buf:=new(bytes.Buffer)
 hdr:=make([]byte,packHeaderSize);putPackHeaderV(hdr,v2);buf.Write(hdr)
 index:=make([]byte,0,n*packIndexEntrySize)
 for i:=0;i<n;i++{
   body:=genRandomBytes(int64(3425000+i),128+i%295)
   e:=packEntry{sha:sha256.Sum256(body),off:uint64(buf.Len())+uint64(packRecHdr(v2)),stored:uint32(len(body)),logical:uint32(len(body)),codec:packCodecRaw,v2:v2}
   var h [packRecordHeaderSize]byte;putPackRecordHeader(h[:],e);buf.Write(h[:e.recHdr()]);buf.Write(body)
   var ie [packIndexEntrySize]byte;putPackIndexEntry(ie[:],e);index=append(index,ie[:]...)
 }
 active=slices.Clone(buf.Bytes())
 buf.Write(index);sum:=sha256.Sum256(buf.Bytes())
 var footer [packFooterSize]byte
 putPackFooterV(footer[:],uint64(n),uint64(len(active)),sum,crc32.Checksum(index,packCRC),v2)
 buf.Write(footer[:])
 return active,buf.Bytes()
}
func TestMA3425SealPrefilter(t *testing.T){
 defer ma3425CheckFooter.Store(false)
 for _,v2:=range []bool{false,true}{
  t.Run(fmt.Sprint(v2),func(t *testing.T){
   n:=1024;if os.Getenv("MA3425_RACE")=="1"{n=128}
   a,b:=ma3425Segments(v2,n)
   fc:=slices.Clone(a);copy(fc[len(fc)-packFooterSize:],packFooterMagic)
   wrongCRC:=slices.Clone(b);wrongCRC[len(wrongCRC)-1]^=1
   cases:=[]struct{name string; data []byte; sealed bool; count int; fallback bool}{
     {"empty",nil,false,0,false},{"partial-header",a[:5],false,0,false},
     {"complete-active",a,false,n,false},{"complete-seal",b,true,n,true},
     {"torn-footer",b[:len(b)-6],false,n,false},
     {"footer-magic-wrong-crc",wrongCRC,false,n,true},
     {"footer-magic-collision",fc,false,n-1,true},
   }
   suffix:=segFileSuffix;if v2{suffix=segFileSuffixV2}
   for _,tc:=range cases{
    p:=filepath.Join(t.TempDir(),"0000000000000001"+suffix)
    mustOK(t,os.WriteFile(p,tc.data,0600))
    ma3425CheckFooter.Store(false)
    want,e:=scanSegmentFile(p);mustOK(t,e)
    if want.sealed!=tc.sealed||len(want.entries)!=tc.count{t.Fatalf("%s fixture kind=%v rows=%d",tc.name,want.sealed,len(want.entries))}
    ma3425CheckFooter.Store(true);before:=packOpens.Load()
    got,e:=scanSegmentFile(p);mustOK(t,e)
    if !reflect.DeepEqual(got,want)||(packOpens.Load()!=before)!=tc.fallback{t.Fatalf("%s changed proof/entries or wrong branch",tc.name)}
    if tc.name!="complete-active"&&tc.name!="complete-seal"{continue}
    for round:=0;round<6;round++{
     for _,m:=range []int{round%2,1-round%2}{
      ma3425CheckFooter.Store(m!=0);runtime.GC()
      var a,b runtime.MemStats
      before:=packOpens.Load();runtime.ReadMemStats(&a);start:=time.Now()
      for j:=0;j<8;j++{
         x,e:=scanSegmentFile(p);mustOK(t,e)
         if len(x.entries)!=n||x.sealed!=want.sealed||x.valid!=want.valid{t.Fatal("scan changed")}
      }
      ns:=time.Since(start).Nanoseconds();runtime.ReadMemStats(&b)
      t.Logf("MA3425 price v2=%t case=%s round=%d mode=%d ns=%d bytes=%d opens=%d",v2,tc.name,round,m,ns,b.TotalAlloc-a.TotalAlloc,packOpens.Load()-before)
     }
    }
   }
  })
 }
 t.Log("MA3425 exact: seven physical segment forms in each format")
}
func TestMA3425LiveSeal(t *testing.T){
 ma3425CheckFooter.Store(true);defer ma3425CheckFooter.Store(false)
 t.Run("writer-retires-segment",TestP1C_SharedReaderSurvivesSealByOwner)
 t.Run("reader-spans-rollover",TestP3_SharedOpenerFindsSegmentDuringSeal)
 t.Log("MA3425 exact: live seal tests with footer prefilter")
}
