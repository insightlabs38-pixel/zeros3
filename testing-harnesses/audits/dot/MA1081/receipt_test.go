package main

import(
 "bytes"
 "crypto/sha256"
 "os"
 "testing"
)

func TestMA1081Groups(t *testing.T){
 const n=1947
 for _,width:=range []int{1,2,4,5,8,12,16,33,1024}{
  for _,per:=range []int{1,3,32,33,71,101}{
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
   var s repPQRangeStats
   get:=func(id repPQID)([]byte,error){ return db[id],nil }
   cur:=repPQnewCursor(get,&ref,c.valueParser(),&s)
   ctl:=repPQnewCursor(get,&ref,c.valueParser(),nil)
   d:=repPQdecoder{lim:repPQLimits{}.norm()}
   cs:=repPQcolState{v:cur,spec:c}
   at:=0
   for _,chunk:=range []int{5,31,32,107,19,479,147,689,438}{
    got,e:=d.readValues(&cs,chunk);mustOK(t,e)
    want:=raw[at*width:(at+chunk)*width]
    if cs.vnext!=uint64(at+chunk)||got.n!=chunk||!bytes.Equal(got.buf,want){t.Fatal("cursor rows changed",width,per,at,chunk)}
    for z:=0;z<chunk;z++{_,_,e:=ctl.next();mustOK(t,e)}
    if cur.gp!=ctl.gp||cur.ni!=ctl.ni||cur.ei!=ctl.ei{t.Fatal("cursor position changed")}
    at+=chunk
   }
   if at!=n{t.Fatal("test did not cover all rows",at)}
  }
 }
}

func TestMA1081SignedPacked(t *testing.T){
 t.Setenv("ZEROS3_PQ_WORKERS","4")
 for _,name:=range []string{"ma863/data/pa_rg500.parquet","ma863/data/wide_snappy.parquet","ma863/source/testdata/p7/pa_lz4_raw.parquet","ma1080/fixtures/datapage_v2.snappy.parquet"}{
  raw,e:=os.ReadFile("../../"+name);mustOK(t,e)
  l:=newAuthLab(t)
  l.put("obj.parquet",raw)
  p:=l.migrate(AuthPolicy{Strategy:"forced",AllowRep:true,MinSaving:-10,MinObject:1,MinRepGroup:1,HardCodecs:true})
  if len(p.Plans)!=1||p.Plans[0].Form!="rep"{t.Fatal("not admitted",name,p.Plans)}
  rec,e:=l.s.authLoad(sha256.Sum256(raw));mustOK(t,e)
  src:=l.s.newRepSource(rec.Root.Descs,nil)
  c,e:=(&repEnv{Src:src,Limits:repProdLimits}).open(rec.Root.Rep);mustOK(t,e)
  if c.Rep.Kind!=repKindParquet{t.Fatal("not Parquet",name)}
  src.close()
  l.reclaim()
  rd:=gf2SignedReader(t,l)
  if !bytes.Equal(rd("obj.parquet",0,0),raw){t.Fatal("signed whole differs",name)}
  for _,off:=range []int{0,len(raw)/8,len(raw)/3,len(raw)-min(4096,len(raw))}{
   n:=min(4096,len(raw)-off)
   if !bytes.Equal(rd("obj.parquet",off,n),raw[off:off+n]){t.Fatal("signed range differs",name,off)}
  }
  l.verifyOK("bulk page reconstruction")
  l.close()
  t.Logf("fixture=%s stored=%d root=%x",name,len(raw),rec.Root.Rep)
 }
}
