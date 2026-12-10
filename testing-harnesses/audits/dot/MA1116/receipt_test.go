package main

import(
 "bytes"
 "crypto/sha256"
 "os"
 "fmt"
 "reflect"
 "testing"
)

func TestMA1116ExplicitLayouts(t *testing.T) {
 l:=newAuthLab(t)
 b,e:=os.ReadFile("../../ma863/data/wide_plain.parquet");mustOK(t,e)
 l.put("plain",b)
 root,_,e:=l.s.repConstructAt(l.man("plain"),nil,nil,0,true);mustOK(t,e)
 src:=l.s.newRepSource(root.Descs,nil);defer src.close()
 c,e:=(&repEnv{Src:src,Limits:repProdLimits}).open(root.Rep);mustOK(t,e)
 if c.Rep.Kind!=repKindParquet{t.Fatal("not native Parquet")}
 _,r,e:=repSCparseParquetRecipe(c);mustOK(t,e)
 lim:=repStructuredParquetLimits()
 var spots []int64
 lvl,val:=0,0
 for i:=range r.Segs {
  s:=&r.Segs[i]
  if s.Kind!=repPQSegData||s.Comp!=repPQCompNone||s.Page.Type!=repPQPageData||i%11!=3{continue}
  col:=r.Cols[s.Col];spec:=repPQcolSpec{Phys:col.Phys,TypeLen:col.TypeLen,MaxDef:col.MaxDef}
  at:=s.Off;end:=at+s.Total
  lev,vals,e:=repPQsplitV1(spec,b[at+int64(len(s.Hdr)):end]);mustOK(t,e)
  hit:=false
  if !s.Lay.LvlExpl&&spec.MaxDef>0&&len(lev)>=4 {
   _,heads,pad,n,e:=repPQhybridDecode(lev[4:],spec.levelBW(),int(s.Page.NumValues));mustOK(t,e)
   if n!=len(lev)-4{t.Fatal("level bytes not fully consumed")}
   s.Lay.LvlExpl=true;s.Lay.LvlHdrs=heads;s.Lay.LvlPad=pad;lvl++;hit=true
  }
  if !s.Lay.ValExpl&&repPQdictEnc(s.Page.Enc)&&len(vals)>0 {
   w:=int(vals[0]);_,heads,pad,n,e:=repPQhybridDecode(vals[1:],w,s.Present);mustOK(t,e)
   if n!=len(vals)-1{t.Fatal("dict bytes not fully consumed")}
   s.Lay.ValExpl=true;s.Lay.ValWidth=false;s.Lay.ValBW=w;s.Lay.ValHdrs=heads;s.Lay.ValPad=pad;val++;hit=true
  }
  if hit&&len(spots)<16{spots=append(spots,max(0,at-19))}
 }
 if lvl<16||val<16{t.Fatal("not enough standard pages relabeled explicitly",lvl,val)}
 wire,_:=r.Marshal()
 ref,e:=repPQParseRecipe(wire,lim);mustOK(t,e)
 z,e:=repPQParseRecipeLayout(wire,lim,true);mustOK(t,e)
 if z.segmentCount()!=len(ref.Segs)||len(z.Segs)!=0{t.Fatal("wrong segment arrays")}
 for i,s:=range ref.Segs{
  if pg:=s.Page;pg!=nil{s.Page=&repPQPage{NumValues:pg.NumValues,Comp:pg.Comp,Type:pg.Type,Enc:pg.Enc}}
  if p:=z.segmentAt(i);!reflect.DeepEqual(s,*p){t.Fatal("projected sidecar does not reconstruct replay fields",i)}
 }
 for _,at:=range spots {
  n:=min(int64(4096),int64(len(b))-at)
  var bu bytes.Buffer
  st,e:=repPQdecodeRange(&bu,z,c.structuredGet,at,n,lim);mustOK(t,e)
  if !bytes.Equal(bu.Bytes(),b[at:at+n]){t.Fatal("physical page reconstruction changed",at,st)}
 }
 h:=sha256.New()
 _,e=repPQdecodeRange(h,z,c.structuredGet,0,int64(len(b)),lim);mustOK(t,e)
 want:=sha256.Sum256(b)
 if !bytes.Equal(h.Sum(nil),want[:]){t.Fatal("whole replay differs")}
 t.Logf("native explicit definition pages=%d value pages=%d sidecars=%d range_controls=%d",lvl,val,len(z.projectedRows),len(spots))
 l.close()
}

func TestMA1116ServingCompact(t *testing.T){
 l:=newAuthLab(t);l.s.rep.hardCodecs.Store(true)
 var data [][]byte;var keys [][32]byte
 for i,name:=range []string{"ma863/data/wide_plain.parquet","ma863/data/wide_snappy.parquet","ma1095/fixture/v2-brotli.parquet"}{
  b,e:=os.ReadFile("../../"+name);mustOK(t,e)
  key:=fmt.Sprintf("typed-%d.parquet",i);l.put(key,b)
  root,_,e:=l.s.repConstructAt(l.man(key),nil,nil,0,true);mustOK(t,e)
  mustOK(t,l.s.authPublish(&authRecord{SHA:sha256.Sum256(b),Size:int64(len(b)),Gen:1,Form:authFormRep,Root:root,Sketch:make([]uint64,16)}))
  data=append(data,b);keys=append(keys,root.Rep)
 }
 l.reclaim();reader:=gf2SignedReader(t,l)
 cache:=l.s.repCache()
 cache.mu.Lock();prior:=cache.max;cache.max=2<<20;cache.mu.Unlock()
 defer func(){cache.purge();cache.mu.Lock();cache.max=prior;cache.mu.Unlock()}()
 for _,d:=range data{if len(d)<4096{t.Fatal("short signed fixture")}}
 for j:=0;j<36;j++{
  i:=j%len(data)
  d:=data[i];off:=(j*14177+17)%(len(d)-4096)
  if b:=reader(fmt.Sprintf("typed-%d.parquet",i),off,4096);!bytes.Equal(b,d[off:off+4096]){t.Fatal("signed compact output differs",i,j)}
 }
 cache.mu.Lock()
 var pq int64
 for _,k:=range keys{
  v,ok:=cache.derived[k]
  if !ok{cache.mu.Unlock();t.Fatal("not resident",k)}
  r,ok:=v.v.(*repPQRecipe)
  if !ok||r.projectedRows==nil||len(r.Segs)!=0{cache.mu.Unlock();t.Fatal("not compact",k)}
  pq+=v.cost
 }
 total:=cache.cost
 cache.mu.Unlock()
 if total>2<<20||pq>total{t.Fatal("cache over cap")}
 hits:=cache.hits.Load()
 l.verifyOK("compact serving qualification")
 if cache.hits.Load()!=hits{t.Fatal("Verify uses serving cache")}
 l.close()
 t.Logf("signed=36 resident=%d typed_charge=%d total_charge=%d",len(keys),pq,total)
}
