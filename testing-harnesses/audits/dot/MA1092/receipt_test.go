package main

import(
 "bytes"
 "crypto/sha256"
 "encoding/binary"
 "os"
 "runtime"
 "syscall"
 "sync/atomic"
 "testing"
 "time"
)

var ma1092Mode,ma1092Copied atomic.Int64

func TestMA1092NativeRead(t *testing.T){
 t.Setenv("ZEROS3_PQ_WORKERS","4")
 for _,file:=range []string{"ma863/source/testdata/p7/pa_brotli_q6.parquet","ma863/source/testdata/p7/pa_lz4_raw.parquet","ma863/data/wide_snappy.parquet","ma863/data/wide_plain.parquet"}{
  f,e:=os.ReadFile("../../"+file);mustOK(t,e)
  if len(f)<32768{t.Fatal("narrow fixture")}
  l:=newAuthLab(t);l.put("probe.parquet",f);l.s.rep.hardCodecs.Store(true)
  m:=l.man("probe.parquet"); root,_,e:=l.s.repConstructAt(m,nil,nil,0,true);mustOK(t,e)
  if e:=l.s.authPublish(&authRecord{SHA:sha256.Sum256(f),Size:int64(len(f)),Gen:1,Form:authFormRep,Root:root,Sketch:make([]uint64,16)});e!=nil{t.Fatal(e)}
  cases:=[3][2]int64{{0,int64(len(f))},{int64(len(f))/3,4096},{int64(len(f))/3,32768}}
  var stats [3]repPQRangeStats
  for j,modes:=range [][]int64{{0,1,2,3,0},{3,0,2,0,1},{0,2,1,3,0}}{
   for _,mode:=range modes{
    ma1092Mode.Store(mode)
    src:=l.s.newRepSource(root.Descs,nil)
    c,e:=(&repEnv{Src:src,Limits:repProdLimits}).open(root.Rep);mustOK(t,e)
    if c.Rep.Kind!=repKindParquet{t.Fatal("not native Parquet")}
    rec,e:=repSCparquetRecipe(c);mustOK(t,e)
    var a,b runtime.MemStats
    for k,x:=range cases{
     runtime.ReadMemStats(&a);st:=time.Now();cpu0:=ma1092CPU();h:=sha256.New();ma1092Copied.Store(0)
     s,e:=repPQDecodeRange(h,rec,func(id repPQID)([]byte,error){return c.structuredGet(id)},x[0],x[1],repStructuredParquetLimits())
     elapsed:=time.Since(st).Nanoseconds();cpu:=ma1092CPU()-cpu0;runtime.ReadMemStats(&b);mustOK(t,e)
     exact:=sha256.Sum256(f[x[0]:x[0]+x[1]])
     if !bytes.Equal(h.Sum(nil),exact[:]){t.Fatal("exact bytes change")}
     if j==0&&mode==0&&stats[k]==(repPQRangeStats{}){stats[k]=s}
     if s!=stats[k]{t.Fatalf("fetches change m=%d k=%d: %v %v",mode,k,s,stats[k])}
     t.Logf("m=%d r=%d k=%d file=%s ns=%d cpu=%d alloc=%d pages=%d copied=%d",mode,j,k,file,elapsed,cpu,b.TotalAlloc-a.TotalAlloc,s.Pages,ma1092Copied.Load())
    }
    src.close()
    if (j==0&&mode==0)|| (j==2&&mode==3){l.exact("native range and whole")}
   }
  }
  l.close()
 }
}

func ma1092CPU() int64 {
 var r syscall.Rusage
 if syscall.Getrusage(syscall.RUSAGE_SELF,&r)!=nil{return 0}
 return int64(r.Utime.Sec+r.Stime.Sec)*1e9+int64(r.Utime.Usec+r.Stime.Usec)*1000
}

func TestMA1092VarlenGroups(t *testing.T){
 const n=7197
 for _,per:=range []int{1,3,64,71,499,1200}{
  db:=map[repPQID][]byte{}
  sw:=repPQnewStream("val",&repPQOptions{Target:4096,Cut:repPQCutFixed,FixedCount:per},func(_ string,id repPQID,b []byte)error{
   db[id]=bytes.Clone(b);return nil
  })
  var expected [][]byte
  for j:=0;j<n;j++{
   k:=(j^(j>>5))%219
   b:=binary.LittleEndian.AppendUint32(nil,uint32(k))
   for i:=0;i<k;i++{b=append(b,byte(j^i))}
   expected=append(expected,b);mustOK(t,sw.add(b,1))
  }
  mustOK(t,sw.finish())
  ref:=repPQstreamRef{nodes:sw.nodes,total:n}
  c:=repPQcolSpec{Phys:repPQTByteArr}
  get:=func(id repPQID)([]byte,error){return db[id],nil}
  for _,m:=range []int64{0,1,2,3}{
   ma1092Mode.Store(m)
   var st repPQRangeStats
   d:=repPQdecoder{lim:repPQLimits{}.norm()}
   cs:=repPQcolState{v:repPQnewCursor(get,&ref,c.valueParser(),&st),spec:c}
   for j:=0;j<n;{
    k:=min(n-j,9+(j*183)%1678)
    r,e:=d.readValues(&cs,k);mustOK(t,e)
    if r.n!=k||len(r.ends)!=k||cs.vnext!=uint64(j+k){t.Fatal("canonical value count changed")}
    for i:=0;i<k;i++{if !bytes.Equal(r.at(i),expected[j+i]){t.Fatal("variable record differs",j+i)}}
    j+=k
   }
  }
 }
}
