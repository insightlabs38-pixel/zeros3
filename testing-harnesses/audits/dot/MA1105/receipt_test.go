package main
import(
 "archive/zip"
 "bytes"
 "crypto/sha256"
 "fmt"
 "hash/crc32"
 "os"
 "runtime"
 "sync/atomic"
 "syscall"
 "testing"
 "time"
)

var ma1105Policy atomic.Bool
func ma1105CPU() int64 {
 var r syscall.Rusage
 if syscall.Getrusage(syscall.RUSAGE_SELF,&r)!=nil{return 0}
 return int64(r.Utime.Sec+r.Stime.Sec)*1e9+int64(r.Utime.Usec+r.Stime.Usec)*1000
}

func ma1105Zip(t *testing.T,variant int)[]byte{
 var out bytes.Buffer
 z:=zip.NewWriter(&out)
 for i:=0;i<1024;i++{
  h:=&zip.FileHeader{Name:fmt.Sprintf("v%02d/folder-%04d/annotated-source-%05d.data",variant,i%197,i),Method:zip.Store}
  data:=bytes.Repeat([]byte(fmt.Sprintf("record %04d / variant %03d / real zip writer\n",i,variant)),8+i%8)
  h.CRC32=crc32.ChecksumIEEE(data);h.CompressedSize64=uint64(len(data));h.UncompressedSize64=uint64(len(data))
  w,e:=z.CreateRaw(h);mustOK(t,e)
  _,e=w.Write(data);mustOK(t,e)
 }
 mustOK(t,z.Close())
 return out.Bytes()
}

func TestMA1105MixedKinds(t *testing.T){
 l:=newAuthLab(t)
 var data [][]byte
 for _,name:=range []string{"wide_plain","wide_snappy"}{
  b,e:=os.ReadFile("../../ma863/data/"+name+".parquet");mustOK(t,e)
  data=append(data,b)
 }
 data=append(data,ma1105Zip(t,931),ma1105Zip(t,41))
 for i,b:=range data{
  ext:="parquet";wantKind:=repKindParquet
  if i>=2{ext,wantKind="zip",repKindZip}
  key:=fmt.Sprintf("multi%d.%s",i,ext);l.put(key,b)
  root,_,e:=l.s.repConstructAt(l.man(key),nil,nil,0,true);mustOK(t,e)
  src:=l.s.newRepSource(root.Descs,nil)
  c,e:=(&repEnv{Src:src,Limits:repProdLimits}).open(root.Rep);mustOK(t,e)
  if c.Rep.Kind!=wantKind{t.Fatalf("fixture %d not native %v, got %v",i,wantKind,c.Rep.Kind)}
  src.close()
  mustOK(t,l.s.authPublish(&authRecord{SHA:sha256.Sum256(b),Size:int64(len(b)),Gen:1,Form:authFormRep,Root:root,Sketch:make([]uint64,16)}))
 }
 l.reclaim();signed:=gf2SignedReader(t,l)
 cache:=l.s.repCache()
 cache.mu.Lock();prev:=cache.max;cache.mu.Unlock()
 defer func(){cache.purge();cache.mu.Lock();cache.max=prev;cache.mu.Unlock()}()
 for _,budget:=range []int64{4<<20,8<<20}{
  for r,modes:=range [][]bool{{false,true,false},{true,false,false},{false,true,false}}{
   for _,compact:=range modes{
    cache.purge();cache.mu.Lock();cache.max=budget;cache.mu.Unlock()
    ma1105Policy.Store(compact)
    runtime.GC()
    var a,b runtime.MemStats;runtime.ReadMemStats(&a);st:=time.Now();c0:=ma1105CPU()
    for j:=0;j<48;j++{
     i:=j%len(data);d:=data[i];off:=(13+j*191171+r*17)%(len(d)-4096)
     ext:="parquet";if i>=2{ext="zip"}
     if b:=signed(fmt.Sprintf("multi%d.%s",i,ext),off,4096);!bytes.Equal(b,d[off:off+4096]){t.Fatal("mixed signed range differs",r,i,compact)}
    }
    ns,cpu:=time.Since(st).Nanoseconds(),ma1105CPU()-c0;runtime.ReadMemStats(&b)
    cache.mu.Lock()
    nt,nz:=0,0;var ct,cz int64
    for _,e:=range cache.derived{
     switch e.v.(type){case *repPQRecipe:nt++;ct+=e.cost;case []zipSeg:nz++;cz+=e.cost}
    }
    cost:=cache.cost;cache.mu.Unlock()
    if cost>budget||ct+cz>cost{t.Fatal("cache budgets exceeded")}
    t.Logf("cap=%d r=%d compact=%v typed=%d zip=%d typed_charge=%d zip_charge=%d total=%d cpu=%d ns=%d alloc=%d",budget,r,compact,nt,nz,ct,cz,cost,cpu,ns,b.TotalAlloc-a.TotalAlloc)
   }
  }
 }
 l.verifyOK("mixed cache")
 l.close()
}
