package main
import(
 "bytes"
 "crypto/sha256"
 "fmt"
 "os"
 "reflect"
 "runtime"
 "syscall"
 "testing"
 "time"
)

func TestMA1085TypedNative(t *testing.T){
 for _,name:=range []string{"ma863/data/wide_plain.parquet","ma863/data/wide_snappy.parquet","ma863/source/testdata/p7/pa_lz4_raw.parquet","ma1080/fixtures/datapage_v2.snappy.parquet"}{
  f,e:=os.ReadFile("../../"+name);mustOK(t,e)
  l:=newAuthLab(t);l.put("fixed.parquet",f)
  rep:=l.migrate(AuthPolicy{Strategy:"forced",AllowRep:true,MinSaving:-10,MinObject:1,MinRepGroup:1,HardCodecs:true})
  if len(rep.Plans)!=1||rep.Plans[0].Form!="rep"{t.Fatal("native admission failed",name)}
  auth,e:=l.s.authLoad(sha256.Sum256(f));mustOK(t,e)
  open:=func()(*repCall,func()){
   src:=l.s.newRepSource(auth.Root.Descs,nil)
   c,e:=(&repEnv{Src:src,Limits:repProdLimits}).open(auth.Root.Rep);mustOK(t,e)
   if c.Rep.Kind!=repKindParquet{t.Fatal("not native Parquet",name)}
   return c,src.close
  }
  a,close0:=open();b,close1:=open()
  raw,e:=repSCparquetRecipe(a);mustOK(t,e)
  var prior,newIDs [][32]byte
  mustOK(t,repPQComponents(raw,a.structuredGet,repStructuredParquetLimits(),func(id repPQID){prior=append(prior,id)}))
  mustOK(t,(repSCparquetDecoder{}).Expand(b,func(id [32]byte){newIDs=append(newIDs,id)}))
  if !reflect.DeepEqual(prior,newIDs){t.Fatal("ordered reachable leaves differ",name)}
  close0();close1()
  exactStats:=map[int64]repPQRangeStats{}
  for k,ms:=range [][]int{{0,1,0},{1,0,0},{0,1,0}}{
   for _,mode:=range ms{
    var m0,m1 runtime.MemStats
    var elapsed time.Duration
 var cpuUsed int64
    var allocated uint64
    for _,off:=range []int64{0,int64(len(f))/7,int64(len(f))/3,int64(len(f))*2/3,int64(len(f))-1}{
     n:=min(int64(4096),int64(len(f))-off)
     c,closeC:=open()
     runtime.ReadMemStats(&m0);start:=time.Now();cpu0:=ma1085CPU();var out bytes.Buffer
     var st repPQRangeStats
     if mode==0{
      plan,e:=repSCparquetRecipe(c);mustOK(t,e)
      st,e=repPQDecodeRange(&out,plan,c.structuredGet,off,n,repStructuredParquetLimits());mustOK(t,e)
     }else{
      st,e=repSCParquetRangeTo(c,&out,off,n);mustOK(t,e)
     }
     elapsed+=time.Since(start);cpuUsed+=ma1085CPU()-cpu0;runtime.ReadMemStats(&m1);allocated+=m1.TotalAlloc-m0.TotalAlloc
     if !bytes.Equal(out.Bytes(),f[off:off+n]){t.Fatal("native checked bytes differ",name,off,mode)}
     closeC()
     if old,ok:=exactStats[off];ok&&old!=st{t.Fatal("physical replay stats changed",name,off,mode,old,st)}
     exactStats[off]=st
     if mode==0&&k==0{
      t.Logf("range file=%s off=%d pages=%d comps=%d",name,off,st.Pages,st.Components)
     }
    }
    t.Logf("case=%s r=%d mode=%d ns=%d cpu=%d alloc=%d",name,k,mode,elapsed.Nanoseconds(),cpuUsed,allocated)
   }
  }
  l.reclaim();get:=gf2SignedReader(t,l)
  if b:=get("fixed.parquet",0,0);!bytes.Equal(b,f){t.Fatal("signed whole differs",name)}
  for _,o:=range []int{0,len(f)/3,len(f)-1}{
   n:=min(4096,len(f)-o)
   if b:=get("fixed.parquet",o,n);!bytes.Equal(b,f[o:o+n]){t.Fatal(fmt.Sprintf("signed range differs %s/%d",name,o))}
  }
  l.verifyOK("Parquet range portfolio")
  l.close()
 }
}

func ma1085CPU() int64 {
 var ru syscall.Rusage
 if syscall.Getrusage(syscall.RUSAGE_SELF,&ru)!=nil{return 0}
 return int64(ru.Utime.Sec+ru.Stime.Sec)*1_000_000_000+int64(ru.Utime.Usec+ru.Stime.Usec)*1000
}
