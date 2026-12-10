package main

import(
 "bytes"
 "crypto/sha256"
 "os"
 "runtime"
 "syscall"
 "sync/atomic"
 "testing"
 "time"
)

var ma1088Mode,ma1088FastPages,ma1088Rows atomic.Int64

func TestMA1088NativeRead(t *testing.T){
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
    ma1088Mode.Store(mode)
    src:=l.s.newRepSource(root.Descs,nil)
    c,e:=(&repEnv{Src:src,Limits:repProdLimits}).open(root.Rep);mustOK(t,e)
    if c.Rep.Kind!=repKindParquet{t.Fatal("not native Parquet")}
    rec,e:=repSCparquetRecipe(c);mustOK(t,e)
    var a,b runtime.MemStats
    for k,x:=range cases{
     runtime.ReadMemStats(&a);st:=time.Now();cpu0:=ma1088CPU();h:=sha256.New();ma1088FastPages.Store(0);ma1088Rows.Store(0)
     s,e:=repPQDecodeRange(h,rec,func(id repPQID)([]byte,error){return c.structuredGet(id)},x[0],x[1],repStructuredParquetLimits())
     elapsed:=time.Since(st).Nanoseconds();cpu:=ma1088CPU()-cpu0;runtime.ReadMemStats(&b);mustOK(t,e)
     exact:=sha256.Sum256(f[x[0]:x[0]+x[1]])
     if !bytes.Equal(h.Sum(nil),exact[:]){t.Fatal("exact bytes change")}
     if j==0&&mode==0&&stats[k]==(repPQRangeStats{}){stats[k]=s}
     if s!=stats[k]{t.Fatalf("fetches change m=%d k=%d: %v %v",mode,k,s,stats[k])}
     t.Logf("m=%d r=%d k=%d file=%s ns=%d cpu=%d alloc=%d pages=%d direct=%d rows=%d",mode,j,k,file,elapsed,cpu,b.TotalAlloc-a.TotalAlloc,s.Pages,ma1088FastPages.Load(),ma1088Rows.Load())
    }
    src.close()
    if (j==0&&mode==0)|| (j==2&&mode==1){l.exact("native range and whole")}
   }
  }
  l.close()
 }
}

func TestMA1088ExactRuns(t *testing.T) {
 for _,md:=range []int{1,2,4,8}{
  for shape:=0;shape<9;shape++{
   var flat []byte
   var state repPQrunState
   db:=map[repPQID][]byte{}
   sw:=repPQnewStream("levels",&repPQOptions{Target:4096,Cut:repPQCutFixed,FixedCount:3},func(_ string,id repPQID,data []byte)error{
    db[id]=bytes.Clone(data);return nil
   })
   for j:=0;j<136;j++{
    n:=1+(j*157)%(shape*13+9)
    if shape==0{n=1728+j*4}
    if shape==1{n=1+j%11}
    v:=(j+j/7)%(md+1)
    for i:=0;i<n;i++{flat=append(flat,byte(v));mustOK(t,state.add(v,sw.addRun))}
   }
   mustOK(t,state.finish(sw.addRun));mustOK(t,sw.finish())
   ref:=repPQstreamRef{nodes:sw.nodes,total:uint64(len(flat))}
   c:=repPQcolSpec{MaxDef:md}
   for _,pt:=range []int32{repPQPageData,repPQPageDataV2}{
    for _,start:=range []int{0,1,7,len(flat)/3,len(flat)-1}{
     get:=func(id repPQID)([]byte,error){return db[id],nil}
     r:=&repPQlevelReader{cur:repPQnewCursor(get,&ref,repPQparseRun,nil),maxDef:md}
     if start>0{mustOK(t,r.seek(uint64(start)))}
     for at:=start;at<len(flat);{
      n:=min(len(flat)-at,1+(at*281+17)%5601)
      pg:=repPQPage{Type:pt}
      want,ok:=repPQencodeLevels(&pg,c,flat[at:at+n],repPQlayout{})
      if !ok{t.Fatal("stock lane failed")}
      x,present,e:=r.encodeStandard(n,&pg,c);mustOK(t,e)
      if !bytes.Equal(x,want)||present!=bytes.Count(flat[at:at+n],[]byte{byte(md)}){
       t.Fatalf("producer bytes/count changed width=%d shape=%d pt=%d start=%d at=%d n=%d",md,shape,pt,start,at,n)
      }
      at+=n
     }
    }
   }
  }
 }
}

func ma1088CPU() int64 {
 var r syscall.Rusage
 if syscall.Getrusage(syscall.RUSAGE_SELF,&r)!=nil{return 0}
 return int64(r.Utime.Sec+r.Stime.Sec)*1e9+int64(r.Utime.Usec+r.Stime.Usec)*1000
}
