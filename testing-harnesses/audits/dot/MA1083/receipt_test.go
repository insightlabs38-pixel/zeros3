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

var ma1083Mode atomic.Int64

func TestMA1083NativeRead(t *testing.T){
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
    ma1083Mode.Store(mode)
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

func TestMA1083SeekGroups(t *testing.T){
 const n=19317
 for _,width:=range []int{1,2,4,5,8,12,16,37}{
  for _,per:=range []int{1,3,37,128,2047}{
   db:=map[repPQID][]byte{}
   w:=repPQnewStream("vals",&repPQOptions{Target:8192,Cut:repPQCutFixed,FixedCount:per},func(_ string,id repPQID,b []byte)error{
    db[id]=bytes.Clone(b);return nil
   })
   raw:=make([]byte,width*n)
   for i:=range raw{raw[i]=byte(i^(i>>7)^(i>>15))}
   for i:=0;i<n;i++{mustOK(t,w.add(raw[i*width:(i+1)*width],1))}
   mustOK(t,w.finish())
   ref:=repPQstreamRef{nodes:w.nodes,total:n}
   c:=repPQcolSpec{Phys:repPQTFixedLen,TypeLen:width}
   get:=func(id repPQID)([]byte,error){ return db[id],nil }
   for zz:=0;zz<127;zz++{
    at:=(zz*193)%n
    if zz==10{at=n-1}
    if zz==11{at=0}
    var orig repPQRangeStats
    for _,m:=range []int64{0,1}{
     var st repPQRangeStats
     ma1083Mode.Store(m)
     ct:=repPQnewCursor(get,&ref,c.valueParser(),&st)
     skip,e:=ct.seekValue(uint64(at),c);mustOK(t,e)
     rec,it,e:=ct.next();mustOK(t,e)
     if skip!=0||it!=1||!bytes.Equal(rec,raw[at*width:(at+1)*width]){t.Fatal("seek changed",at,width,per)}
     if m==0{orig=st}
     if orig!=st{t.Fatal("fetch counts changed")}
    }
   }
  }
 }
}
