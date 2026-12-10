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

var ma1084Mode atomic.Int64

func TestMA1084NativeRead(t *testing.T){
 t.Setenv("ZEROS3_PQ_WORKERS","4")
 for _,file:=range []string{"ma863/source/testdata/p7/pa_brotli_q6.parquet","ma863/source/testdata/p7/pa_lz4_raw.parquet","ma863/data/wide_snappy.parquet","ma863/data/wide_plain.parquet"}{
  f,e:=os.ReadFile("../../"+file);mustOK(t,e)
  if len(f)<32768{t.Fatal("narrow fixture")}
  l:=newAuthLab(t);l.put("probe.parquet",f);l.s.rep.hardCodecs.Store(true)
  m:=l.man("probe.parquet"); root,_,e:=l.s.repConstructAt(m,nil,nil,0,true);mustOK(t,e)
  if e:=l.s.authPublish(&authRecord{SHA:sha256.Sum256(f),Size:int64(len(f)),Gen:1,Form:authFormRep,Root:root,Sketch:make([]uint64,16)});e!=nil{t.Fatal(e)}
  cases:=[3][2]int64{{0,int64(len(f))},{int64(len(f))/3,4096},{int64(len(f))/3,32768}}
  var stats [3]repPQRangeStats
  for j,modes:=range [][]int64{{0,1,0},{1,0,0},{0,1,0}}{
   for _,mode:=range modes{
    ma1084Mode.Store(mode)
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
    if (j==0&&mode==0)|| (j==2&&mode==1){l.exact("native range and whole")}
   }
  }
  l.close()
 }
}

func TestMA1084ExactLayouts(t *testing.T){
 for maxDef:=1;maxDef<=8;maxDef++{
  for _,n:=range []int{0,1,7,8,9,217,16384,32768}{
   for sh:=0;sh<4;sh++{
    defs:=make([]uint8,n)
    for i:=range defs{
     switch sh{
     case 0:defs[i]=uint8(maxDef)
     case 1:defs[i]=uint8(i%(maxDef+1))
     case 2:defs[i]=uint8((i/23)%(maxDef+1))
     case 3:defs[i]=uint8((i^(i>>7)^91)%(maxDef+1))
     }
    }
    c:=repPQcolSpec{MaxDef:maxDef};bw:=c.levelBW()
    v:=repPQhybridEncodeStd(repPQdefsToU32(defs),bw)
    _,hdr,pad,_,e:=repPQhybridDecode(v,bw,n);mustOK(t,e)
    las:=[]repPQlayout{{},{LvlExpl:true,LvlHdrs:hdr,LvlPad:pad}}
    if n>0{
     // Explicit bit-packed tail retains producer pad values.
     groups:=(n+7)/8
     extra:=make([]uint32,groups*8-n)
     for j:=range extra{extra[j]=uint32(maxDef)}
     las=append(las,repPQlayout{LvlExpl:true,LvlHdrs:[]uint64{uint64(groups*2+1)},LvlPad:extra})
    }
    for _,l:=range las{for _,typ:=range []int32{repPQPageData,repPQPageDataV2}{
     p:=&repPQPage{Type:typ}
     ma1084Mode.Store(0);a,ok:=repPQencodeLevels(p,c,defs,l);if !ok{t.Fatal("stock layout failed")}
     ma1084Mode.Store(1);b,ok:=repPQencodeLevels(p,c,defs,l);if !ok||!bytes.Equal(a,b){t.Fatal("level bits changed",maxDef,n,sh,typ)}
    }}
   }
  }
 }
}
