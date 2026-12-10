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

var ma1086Mode atomic.Int64

func TestMA1086NativeRead(t *testing.T){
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
    ma1086Mode.Store(mode)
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
    if (j==0&&mode==0)|| (j==2&&mode==3){l.exact("native range and whole")}
   }
  }
  l.close()
 }
}

func TestMA1086LevelRuns(t *testing.T){
 for _,md:=range []int{1,2,4,8}{
  for _,shape:=range []int{0,1,2}{
   var flat []byte
   st:=repPQrunState{}
   db:=map[repPQID][]byte{}
   sw:=repPQnewStream("levels",&repPQOptions{Target:4096,Cut:repPQCutFixed,FixedCount:3},func(_ string,id repPQID,b []byte)error{
    db[id]=bytes.Clone(b);return nil
   })
   for j:=0;j<113;j++ {
    k:=1+(157*j)%109
    if shape==0{k+=2000}
    if shape==1{k=1+(37*j)%4}
    for h:=0;h<k;h++ {
     v:=j%(md+1);flat=append(flat,byte(v));mustOK(t,st.add(v,sw.addRun))
    }
   }
   mustOK(t,st.finish(sw.addRun));mustOK(t,sw.finish())
   ref:=repPQstreamRef{nodes:sw.nodes,total:uint64(len(flat))}
   for _,m:=range []int64{0,1,2,3}{
    ma1086Mode.Store(m)
    for _,start:=range []int{0,7,len(flat)/3,len(flat)-1}{
     lr:=&repPQlevelReader{cur:repPQnewCursor(func(id repPQID)([]byte,error){return db[id],nil},&ref,repPQparseRun,nil),maxDef:md}
     if start>0{mustOK(t,lr.seek(uint64(start)))}
     for pos:=start;pos<len(flat);{
       n:=min(len(flat)-pos,1+(pos*211)%4099)
       present:=0
       got,e:=lr.read(n,&present);mustOK(t,e)
       exp:=flat[pos:pos+n];expected:=bytes.Count(exp,[]byte{byte(md)})
       if !bytes.Equal(exp,got)||present!=expected{t.Fatal("level run changed",md,shape,start,pos,m)}
       pos+=n
     }
    }
   }
  }
 }
}
