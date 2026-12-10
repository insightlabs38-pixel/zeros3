package main

import(
 "bytes"
 "crypto/sha256"
 "os"
 "runtime"
 "sync/atomic"
 "testing"
 "time"
)

var ma1077Mode atomic.Int64

func TestMA1077V2Assembly(t *testing.T){
 for _,width:=range []int{0,19,4096,118366}{
  v:=bytes.Repeat([]byte{1,7,3,9},width)
  for _,levels:=range [][]byte{nil,{1,1,2,7,0},bytes.Repeat([]byte{6,7,9},420)}{
   pg:=&repPQPage{Type:repPQPageDataV2,Comp:int32(len(levels)+len(v))}
   seg:=&repPQSeg{Page:pg,Hdr:[]byte{6,3,4,2,1}}
   j:=&repPQpageJob{s:seg,levels:levels,values:v,rec:repPQCompRec{ID:repPQCompNone}}
   want:=bytes.Join([][]byte{seg.Hdr,levels,v},nil)
   for _,mode:=range []int64{0,4}{
    ma1077Mode.Store(mode)
    b,e:=repPQpageFinish(repPQNewCompressor(repPQCodecNone,repPQLimits{}),j);mustOK(t,e)
    if !bytes.Equal(b,want){t.Fatal("V2 assembly changed")}
   }
  }
 }
}

func TestMA1077NativeRead(t *testing.T){
 t.Setenv("ZEROS3_PQ_WORKERS","4")
 for _,file:=range []string{"ma863/source/testdata/p7/pa_brotli_q6.parquet","ma863/source/testdata/p7/pa_lz4_raw.parquet","ma863/data/wide_snappy.parquet","ma863/data/wide_plain.parquet"}{
  f,e:=os.ReadFile("../../"+file);mustOK(t,e)
  if len(f)<32768{t.Fatal("narrow fixture")}
  l:=newAuthLab(t);l.put("probe.parquet",f);l.s.rep.hardCodecs.Store(true)
  m:=l.man("probe.parquet"); root,_,e:=l.s.repConstructAt(m,nil,nil,0,true);mustOK(t,e)
  if e:=l.s.authPublish(&authRecord{SHA:sha256.Sum256(f),Size:int64(len(f)),Gen:1,Form:authFormRep,Root:root,Sketch:make([]uint64,16)});e!=nil{t.Fatal(e)}
  cases:=[3][2]int64{{0,int64(len(f))},{int64(len(f))/3,4096},{int64(len(f))/3,32768}}
  var stats [3]repPQRangeStats
  for j,modes:=range [][]int64{{0,1,2,7,0},{7,0,2,0,1},{0,2,1,7,0}}{
   for _,mode:=range modes{
    ma1077Mode.Store(mode)
    src:=l.s.newRepSource(root.Descs,nil)
    c,e:=(&repEnv{Src:src,Limits:repProdLimits}).open(root.Rep);mustOK(t,e)
    if c.Rep.Kind!=repKindParquet{t.Fatal("not native Parquet")}
    rec,e:=repSCparquetRecipe(c);mustOK(t,e)
    var a,b runtime.MemStats
    for k,x:=range cases{
     runtime.ReadMemStats(&a);st:=time.Now();h:=sha256.New()
     s,e:=repPQDecodeRange(h,rec,func(id repPQID)([]byte,error){return c.structuredGet(id)},x[0],x[1],repStructuredParquetLimits())
     elapsed:=time.Since(st).Nanoseconds();runtime.ReadMemStats(&b);mustOK(t,e)
     exact:=sha256.Sum256(f[x[0]:x[0]+x[1]])
     if !bytes.Equal(h.Sum(nil),exact[:]){t.Fatal("exact bytes change")}
     if j==0&&mode==0&&stats[k]==(repPQRangeStats{}){stats[k]=s}
     if s!=stats[k]{t.Fatalf("fetches change m=%d k=%d: %v %v",mode,k,s,stats[k])}
     t.Logf("m=%d r=%d k=%d file=%s ns=%d alloc=%d pages=%d",mode,j,k,file,elapsed,b.TotalAlloc-a.TotalAlloc,s.Pages)
    }
    src.close()
    if (j==0&&mode==0)|| (j==2&&mode==7){l.exact("signed range and whole")}
   }
  }
  l.close()
 }
}
